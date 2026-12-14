package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/ratelimit"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	loginCookieName   = "__Host-pure-erp-login"
	sessionCookieName = "__Host-pure-erp-session"
	challengeLifetime = 10 * time.Minute
)

type IdentityService struct {
	pool       *pgxpool.Pool
	tenantDB   *tenant.DB
	mfaKey     []byte
	dummyHash  string
	logger     *log.Logger
	session    SessionConfig
	argonSlots chan struct{}
	mailer     EmailSender
	terms      TermsConfig
}

var _ stockv1connect.IdentityServiceHandler = (*IdentityService)(nil)

func NewIdentityService(pool *pgxpool.Pool, mfaKey []byte, session SessionConfig, logger *log.Logger) (*IdentityService, error) {
	terms, err := TermsConfigFromEnv()
	if err != nil {
		return nil, err
	}
	mailConfig, err := SMTPConfigFromEnv(os.Getenv("PUBLIC_ORIGIN"))
	if err != nil {
		return nil, err
	}
	var mailer EmailSender
	if mailConfig != nil {
		mailer = NewSMTPMailer(*mailConfig)
	}
	return newIdentityServiceWithTerms(pool, mfaKey, session, logger, mailer, terms)
}

func newIdentityService(pool *pgxpool.Pool, mfaKey []byte, session SessionConfig, logger *log.Logger, mailer EmailSender) (*IdentityService, error) {
	return newIdentityServiceWithTerms(pool, mfaKey, session, logger, mailer, TermsConfig{})
}

func newIdentityServiceWithTerms(pool *pgxpool.Pool, mfaKey []byte, session SessionConfig, logger *log.Logger, mailer EmailSender, terms TermsConfig) (*IdentityService, error) {
	dummyHash, err := HashPassword("not-a-real-user-password")
	if err != nil {
		return nil, fmt.Errorf("prepare constant-time login verifier: %w", err)
	}
	if logger == nil {
		logger = log.New(log.Writer(), "", log.LstdFlags|log.LUTC)
	}
	return &IdentityService{pool: pool, tenantDB: tenant.Wrap(pool), mfaKey: mfaKey, dummyHash: dummyHash, logger: logger, session: session, argonSlots: make(chan struct{}, 4), mailer: mailer, terms: terms}, nil
}

func (s *IdentityService) Login(ctx context.Context, req *connect.Request[stockv1.LoginRequest]) (*connect.Response[stockv1.LoginResponse], error) {
	email := strings.ToLower(strings.TrimSpace(req.Msg.GetEmail()))
	parsed, parseErr := mail.ParseAddress(email)
	if parseErr != nil || parsed.Address != email || len(email) > 254 {
		email = strings.ToLower(strings.TrimSpace(req.Msg.GetEmail()))
		if len(email) > 254 {
			email = "invalid"
		}
	}
	password := req.Msg.GetPassword()
	ip := req.Peer().Addr
	if ip == "" {
		ip = "unknown"
	} else if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	ipAllowed, err := s.allowAttempt(ctx, "ip:"+ip, 30)
	if err != nil {
		return nil, internalError()
	}
	emailAllowed, err := s.allowAttempt(ctx, "email:"+email, 10)
	if err != nil {
		return nil, internalError()
	}
	if !ipAllowed || !emailAllowed {
		s.logger.Print("event=auth_login_rate_limited")
		return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("muitas tentativas; aguarde antes de tentar novamente"))
	}
	if len(password) > 1024 {
		_, _ = s.verifyPassword(ctx, s.dummyHash, "")
		return nil, unauthenticated()
	}

	var userID, encodedHash string
	var active bool
	err = s.pool.QueryRow(ctx, `SELECT id::STRING, password_hash, active FROM users WHERE email = $1`, email).Scan(&userID, &encodedHash, &active)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = s.verifyPassword(ctx, s.dummyHash, password)
		return nil, unauthenticated()
	}
	if err != nil {
		return nil, internalError()
	}
	valid, err := s.verifyPassword(ctx, encodedHash, password)
	if err != nil {
		_, _ = s.verifyPassword(ctx, s.dummyHash, password)
		return nil, unauthenticated()
	}
	if !valid || !active {
		return nil, unauthenticated()
	}

	choices, err := s.tenantChoices(ctx, userID)
	if err != nil {
		return nil, internalError()
	}
	if len(choices) == 0 {
		return nil, unauthenticated()
	}
	if err := s.clearRateLimit(ctx, "email:"+email); err != nil {
		return nil, internalError()
	}
	token, tokenHash, err := NewOpaqueToken()
	if err != nil {
		return nil, internalError()
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO auth_login_challenges (id, user_id, token_hash, expires_at) VALUES (gen_random_uuid(), $1, $2, now() + INTERVAL '10 minutes')`, userID, tokenHash[:]); err != nil {
		return nil, internalError()
	}

	response := connect.NewResponse(&stockv1.LoginResponse{TenantChoices: choices})
	response.Header().Add("Set-Cookie", loginCookie(token, challengeLifetime).String())
	s.logger.Print("event=auth_login_password_verified")
	return response, nil
}

func (s *IdentityService) SelectTenant(ctx context.Context, req *connect.Request[stockv1.SelectTenantRequest]) (*connect.Response[stockv1.SelectTenantResponse], error) {
	challengeToken := requestCookie(req.Header(), loginCookieName)
	challenge, err := s.loadChallenge(ctx, challengeToken)
	if err != nil || challenge.userID == "" {
		return nil, unauthenticated()
	}
	tenantID, err := tenant.ParseID(req.Msg.GetTenantId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("loja inválida"))
	}
	if challenge.selectedTenant != "" && challenge.selectedTenant != string(tenantID) {
		return nil, unauthenticated()
	}
	var inDirectory bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth_user_tenant_index i JOIN tenants t ON t.id = i.tenant_id WHERE i.user_id = $1 AND i.tenant_id = $2 AND t.status = 'active')`, challenge.userID, string(tenantID)).Scan(&inDirectory); err != nil {
		return nil, internalError()
	}
	if !inDirectory {
		s.noteChallengeAttempt(ctx, challenge.tokenHash)
		return nil, unauthenticated()
	}
	roles, err := s.membershipRoles(ctx, tenantID, challenge.userID)
	if err != nil || len(roles) == 0 {
		return nil, unauthenticated()
	}
	if challenge.selectedTenant == "" {
		var challengeID string
		if err := s.pool.QueryRow(ctx, `UPDATE auth_login_challenges SET selected_tenant_id = $1 WHERE token_hash = $2 AND consumed_at IS NULL AND expires_at > now() RETURNING id::STRING`, string(tenantID), challenge.tokenHash).Scan(&challengeID); err != nil {
			return nil, internalError()
		}
	}

	credential, err := s.findTOTP(ctx, challenge.userID, true)
	if err != nil {
		return nil, internalError()
	}
	if credential != nil {
		return connect.NewResponse(&stockv1.SelectTenantResponse{NextStep: stockv1.AuthenticationStep_AUTHENTICATION_STEP_TOTP_REQUIRED}), nil
	}
	if contains(roles, "admin") {
		if len(s.mfaKey) != 32 {
			return nil, internalError()
		}
		pending, err := s.findTOTP(ctx, challenge.userID, false)
		if err != nil {
			return nil, internalError()
		}
		var secret string
		if pending != nil {
			secret, err = DecryptTOTPSecret(pending.encryptedSecret, s.mfaKey)
			if err != nil {
				return nil, internalError()
			}
		} else {
			secret, err = NewTOTPSecret()
			if err != nil {
				return nil, internalError()
			}
			ciphertext, err := EncryptTOTPSecret(secret, s.mfaKey)
			if err != nil {
				return nil, internalError()
			}
			if _, err := s.pool.Exec(ctx, `INSERT INTO mfa_credentials (id, user_id, type, secret_encrypted) VALUES (gen_random_uuid(), $1, 'totp', $2)`, challenge.userID, ciphertext); err != nil {
				return nil, internalError()
			}
		}
		var email string
		if err := s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, challenge.userID).Scan(&email); err != nil {
			return nil, internalError()
		}
		return connect.NewResponse(&stockv1.SelectTenantResponse{
			NextStep:            stockv1.AuthenticationStep_AUTHENTICATION_STEP_TOTP_SETUP_REQUIRED,
			TotpProvisioningUri: TOTPProvisioningURI(secret, email),
			TotpSecret:          secret,
		}), nil
	}

	sessionToken, err := s.finishLogin(ctx, challenge, tenantID, "password", nil)
	if err != nil {
		return nil, internalError()
	}
	response := connect.NewResponse(&stockv1.SelectTenantResponse{NextStep: stockv1.AuthenticationStep_AUTHENTICATION_STEP_AUTHENTICATED})
	setAuthenticatedCookies(s, response, sessionToken)
	return response, nil
}

func (s *IdentityService) CompleteTOTP(ctx context.Context, req *connect.Request[stockv1.CompleteTOTPRequest]) (*connect.Response[stockv1.CompleteTOTPResponse], error) {
	challengeToken := requestCookie(req.Header(), loginCookieName)
	challenge, err := s.loadChallenge(ctx, challengeToken)
	if err != nil || challenge.userID == "" || challenge.selectedTenant == "" {
		return nil, unauthenticated()
	}
	tenantID, err := tenant.ParseID(challenge.selectedTenant)
	if err != nil {
		return nil, unauthenticated()
	}
	if err := s.noteChallengeAttempt(ctx, challenge.tokenHash); err != nil {
		return nil, unauthenticated()
	}
	if roles, err := s.membershipRoles(ctx, tenantID, challenge.userID); err != nil || len(roles) == 0 {
		return nil, unauthenticated()
	}
	credential, err := s.findTOTP(ctx, challenge.userID, false)
	if err != nil || credential == nil {
		return nil, unauthenticated()
	}
	secret, err := DecryptTOTPSecret(credential.encryptedSecret, s.mfaKey)
	if err != nil {
		return nil, internalError()
	}
	step, valid := MatchTOTP(secret, req.Msg.GetCode(), time.Now().UTC())
	if !valid {
		s.logger.Print("event=auth_totp_verification_failed")
		return nil, unauthenticated()
	}
	sessionToken, err := s.finishLogin(ctx, challenge, tenantID, "totp", &totpUse{credentialID: credential.id, step: step})
	if err != nil {
		return nil, unauthenticated()
	}
	response := connect.NewResponse(&stockv1.CompleteTOTPResponse{})
	setAuthenticatedCookies(s, response, sessionToken)
	s.logger.Print("event=auth_login_mfa_verified")
	return response, nil
}

func (s *IdentityService) GetCurrentIdentity(ctx context.Context, req *connect.Request[stockv1.GetCurrentIdentityRequest]) (*connect.Response[stockv1.GetCurrentIdentityResponse], error) {
	principal, err := s.authenticateSession(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	var country, currency, locale string
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT country_code, currency_code, default_locale FROM company_settings WHERE tenant_id = $1`, string(principal.TenantID)).Scan(&country, &currency, &locale)
	})
	if err != nil {
		return nil, internalError()
	}
	activeTermsVersion, acceptedTermsVersion, err := s.termsStatus(ctx, principal, locale)
	if err != nil {
		return nil, internalError()
	}
	return connect.NewResponse(&stockv1.GetCurrentIdentityResponse{
		UserId: principal.UserID, TenantId: string(principal.TenantID), RoleCodes: principal.Roles,
		CurrencyCode: currency, DefaultLocale: locale, CountryCode: country,
		ActiveTermsVersion: activeTermsVersion, AcceptedTermsVersion: acceptedTermsVersion,
	}), nil
}

type Principal struct {
	UserID   string
	TenantID tenant.ID
	MFALevel string
	Roles    []string
}

func (principal Principal) HasRole(role string) bool {
	return contains(principal.Roles, role)
}

func (s *IdentityService) Authenticate(ctx context.Context, header http.Header) (Principal, error) {
	principal, err := s.authenticateSession(ctx, header)
	if err != nil {
		return Principal{}, err
	}
	if err := s.requireTermsAcceptance(ctx, principal); err != nil {
		return Principal{}, err
	}
	return principal, nil
}

func (s *IdentityService) authenticateSession(ctx context.Context, header http.Header) (Principal, error) {
	token := requestCookie(header, sessionCookieName)
	if token == "" {
		return Principal{}, unauthenticated()
	}
	hash := HashOpaqueToken(token)
	var sessionID, userID, tenantText, mfaLevel, tenantStatus string
	idleCutoff := time.Now().UTC().Add(-s.session.Idle)
	err := s.pool.QueryRow(ctx, `SELECT s.id::STRING, s.user_id::STRING, s.tenant_id::STRING, s.mfa_level, t.status FROM auth_sessions s JOIN users u ON u.id = s.user_id JOIN tenants t ON t.id = s.tenant_id WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > now() AND s.last_seen_at > $2 AND u.active`, hash[:], idleCutoff).Scan(&sessionID, &userID, &tenantText, &mfaLevel, &tenantStatus)
	if err != nil {
		return Principal{}, unauthenticated()
	}
	if tenantStatus != "active" {
		if _, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, sessionID); err != nil {
			return Principal{}, internalError()
		}
		return Principal{}, unauthenticated()
	}
	tenantID, err := tenant.ParseID(tenantText)
	if err != nil {
		return Principal{}, unauthenticated()
	}
	roles := make([]string, 0, 1)
	if err := s.tenantDB.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT r.role_code FROM tenant_membership_roles r JOIN tenant_memberships m ON m.tenant_id = r.tenant_id AND m.user_id = r.user_id WHERE r.tenant_id = $1 AND r.user_id = $2 AND m.active ORDER BY r.role_code`, string(tenantID), userID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			if err := rows.Scan(&code); err != nil {
				return err
			}
			roles = append(roles, code)
		}
		return rows.Err()
	}); err != nil || len(roles) == 0 {
		_, _ = s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = now() WHERE id = $1`, sessionID)
		return Principal{}, unauthenticated()
	}
	if contains(roles, "admin") && mfaLevel != "totp" {
		_, _ = s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = now() WHERE id = $1`, sessionID)
		return Principal{}, unauthenticated()
	}
	if _, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET last_seen_at = now() WHERE id = $1`, sessionID); err != nil {
		return Principal{}, internalError()
	}
	return Principal{UserID: userID, TenantID: tenantID, MFALevel: mfaLevel, Roles: roles}, nil
}

func (s *IdentityService) Logout(ctx context.Context, req *connect.Request[stockv1.LogoutRequest]) (*connect.Response[stockv1.LogoutResponse], error) {
	token := requestCookie(req.Header(), sessionCookieName)
	if token != "" {
		hash := HashOpaqueToken(token)
		if _, err := s.pool.Exec(ctx, `UPDATE auth_sessions SET revoked_at = COALESCE(revoked_at, now()) WHERE token_hash = $1`, hash[:]); err != nil {
			return nil, internalError()
		}
	}
	response := connect.NewResponse(&stockv1.LogoutResponse{})
	response.Header().Add("Set-Cookie", clearCookie(sessionCookieName).String())
	response.Header().Add("Set-Cookie", clearCookie(loginCookieName).String())
	return response, nil
}

type challenge struct {
	tokenHash      []byte
	userID         string
	selectedTenant string
}

func (s *IdentityService) loadChallenge(ctx context.Context, token string) (challenge, error) {
	if token == "" {
		return challenge{}, errors.New("missing authentication challenge")
	}
	hash := HashOpaqueToken(token)
	var value challenge
	value.tokenHash = hash[:]
	err := s.pool.QueryRow(ctx, `SELECT user_id::STRING, COALESCE(selected_tenant_id::STRING, '') FROM auth_login_challenges WHERE token_hash = $1 AND consumed_at IS NULL AND expires_at > now() AND attempts < 10`, hash[:]).Scan(&value.userID, &value.selectedTenant)
	return value, err
}

func (s *IdentityService) tenantChoices(ctx context.Context, userID string) ([]*stockv1.TenantChoice, error) {
	rows, err := s.pool.Query(ctx, `SELECT t.id::STRING, t.slug FROM auth_user_tenant_index i JOIN tenants t ON t.id = i.tenant_id WHERE i.user_id = $1 AND t.status = 'active' ORDER BY lower(t.slug)`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	choices := make([]*stockv1.TenantChoice, 0, 1)
	for rows.Next() {
		var choice stockv1.TenantChoice
		if err := rows.Scan(&choice.TenantId, &choice.Slug); err != nil {
			return nil, err
		}
		choices = append(choices, &choice)
	}
	return choices, rows.Err()
}

func (s *IdentityService) membershipRoles(ctx context.Context, tenantID tenant.ID, userID string) ([]string, error) {
	roles := make([]string, 0, 2)
	err := s.tenantDB.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT r.role_code FROM tenant_membership_roles r JOIN tenant_memberships m ON m.tenant_id = r.tenant_id AND m.user_id = r.user_id WHERE r.tenant_id = $1 AND r.user_id = $2 AND m.active ORDER BY r.role_code`, string(tenantID), userID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var code string
			if err := rows.Scan(&code); err != nil {
				return err
			}
			roles = append(roles, code)
		}
		return rows.Err()
	})
	return roles, err
}

type totpCredential struct {
	id              string
	encryptedSecret []byte
	confirmedAt     *time.Time
}

func (s *IdentityService) findTOTP(ctx context.Context, userID string, confirmed bool) (*totpCredential, error) {
	query := `SELECT id::STRING, secret_encrypted, confirmed_at FROM mfa_credentials WHERE user_id = $1 AND type = 'totp' AND revoked_at IS NULL AND confirmed_at IS NOT NULL ORDER BY created_at DESC LIMIT 1`
	if !confirmed {
		query = `SELECT id::STRING, secret_encrypted, confirmed_at FROM mfa_credentials WHERE user_id = $1 AND type = 'totp' AND revoked_at IS NULL ORDER BY confirmed_at DESC NULLS LAST, created_at DESC LIMIT 1`
	}
	var credential totpCredential
	err := s.pool.QueryRow(ctx, query, userID).Scan(&credential.id, &credential.encryptedSecret, &credential.confirmedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &credential, nil
}

type totpUse struct {
	credentialID string
	step         int64
}

func (s *IdentityService) finishLogin(ctx context.Context, challengeValue challenge, tenantID tenant.ID, mfaLevel string, totp *totpUse) (string, error) {
	token, tokenHash, err := NewOpaqueToken()
	if err != nil {
		return "", err
	}
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var tenantStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id=$1`, string(tenantID)).Scan(&tenantStatus); err != nil {
		return "", err
	}
	if tenantStatus != "active" {
		return "", errors.New("tenant is not active")
	}
	var userID string
	// Tenant closure consumes these same challenge rows in its transaction. This
	// write serializes session creation with closure without granting runtime
	// UPDATE access to the global tenants table.
	err = tx.QueryRow(ctx, `UPDATE auth_login_challenges SET consumed_at = now() WHERE token_hash = $1 AND selected_tenant_id = $2 AND consumed_at IS NULL AND expires_at > now() AND attempts < 10 RETURNING user_id::STRING`, challengeValue.tokenHash, string(tenantID)).Scan(&userID)
	if err != nil {
		return "", err
	}
	if totp != nil {
		tag, err := tx.Exec(ctx, `UPDATE mfa_credentials SET confirmed_at = COALESCE(confirmed_at, now()), last_used_step = $1 WHERE id = $2 AND user_id = $3 AND revoked_at IS NULL AND (last_used_step IS NULL OR last_used_step < $1)`, totp.step, totp.credentialID, userID)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() != 1 {
			return "", errors.New("TOTP code already used")
		}
	}
	expiresAt := time.Now().UTC().Add(s.session.Absolute)
	if _, err := tx.Exec(ctx, `INSERT INTO auth_sessions (id, user_id, token_hash, expires_at, mfa_level, tenant_id) VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)`, userID, tokenHash[:], expiresAt, mfaLevel, string(tenantID)); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return token, nil
}

func setAuthenticatedCookies[T any](s *IdentityService, response *connect.Response[T], sessionToken string) {
	response.Header().Add("Set-Cookie", sessionCookie(sessionToken, s.session.Absolute).String())
	response.Header().Add("Set-Cookie", clearCookie(loginCookieName).String())
}

func loginCookie(value string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{Name: loginCookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds())}
}

func sessionCookie(value string, maxAge time.Duration) *http.Cookie {
	return &http.Cookie{Name: sessionCookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds())}
}

func clearCookie(name string) *http.Cookie {
	return &http.Cookie{Name: name, Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1}
}

func requestCookie(header http.Header, name string) string {
	request := http.Request{Header: header}
	cookie, err := request.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (s *IdentityService) allowAttempt(ctx context.Context, key string, limit int64) (bool, error) {
	return ratelimit.Allow(ctx, s.pool, "auth-rate:v1", key, limit, 15*time.Minute)
}

func (s *IdentityService) clearRateLimit(ctx context.Context, key string) error {
	return ratelimit.Clear(ctx, s.pool, "auth-rate:v1", key)
}

func (s *IdentityService) verifyPassword(ctx context.Context, encoded, password string) (bool, error) {
	select {
	case s.argonSlots <- struct{}{}:
		defer func() { <-s.argonSlots }()
	case <-ctx.Done():
		return false, ctx.Err()
	}
	return VerifyPassword(encoded, password)
}

func (s *IdentityService) noteChallengeAttempt(ctx context.Context, tokenHash []byte) error {
	var count int64
	err := s.pool.QueryRow(ctx, `UPDATE auth_login_challenges SET attempts = attempts + 1 WHERE token_hash = $1 AND consumed_at IS NULL AND expires_at > now() RETURNING attempts`, tokenHash).Scan(&count)
	if err != nil || count >= 10 {
		return unauthenticated()
	}
	return nil
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func unauthenticated() error {
	return connect.NewError(connect.CodeUnauthenticated, errors.New("credenciais ou sessão inválidas"))
}

func internalError() error {
	return connect.NewError(connect.CodeInternal, errors.New("não foi possível concluir a operação"))
}
