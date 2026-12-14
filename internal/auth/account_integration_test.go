package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type recordedAccountLink struct {
	recipient string
	path      string
	token     string
	lifetime  time.Duration
}

type recordingMailer struct {
	links []recordedAccountLink
	err   error
}

func (m *recordingMailer) SendAccountLink(_ context.Context, recipient, path, token string, lifetime time.Duration) error {
	if m.err != nil {
		return m.err
	}
	m.links = append(m.links, recordedAccountLink{recipient: recipient, path: path, token: token, lifetime: lifetime})
	return nil
}

func TestAccountInvitationsAndPasswordRecoveryDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	runtimeConfig, err := pgxpool.ParseConfig(runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	runtimeConfig.MaxConns = 2
	runtime, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)
	migratorConfig, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	migratorConfig.MaxConns = 1
	migrator, err := pgxpool.NewWithConfig(ctx, migratorConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(migrator.Close)

	slug := "account-flow-test-" + time.Now().UTC().Format("20060102150405.000000000")
	accountEmail := slug + "-invite@example.invalid"
	var tenantID, foreignTenantID, adminID, invitedID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug+"-foreign").Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		err := withAuthIntegrationCleanup(cleanupCtx, migrator, tenantID, func(tx pgx.Tx) error {
			for _, table := range []string{"invitations", "terms_acceptances", "audit_events", "tenant_membership_roles", "auth_user_tenant_index", "tenant_memberships", "company_settings"} {
				if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID); err != nil {
					return fmt.Errorf("cleanup %s: %w", table, err)
				}
			}
			for _, userID := range []string{adminID, invitedID} {
				if userID == "" {
					continue
				}
				if _, err := tx.Exec(cleanupCtx, `DELETE FROM auth_login_challenges WHERE user_id=$1`, userID); err != nil {
					return fmt.Errorf("cleanup login challenges: %w", err)
				}
				if _, err := tx.Exec(cleanupCtx, `DELETE FROM password_reset_tokens WHERE user_id=$1`, userID); err != nil {
					return fmt.Errorf("cleanup reset tokens: %w", err)
				}
				if _, err := tx.Exec(cleanupCtx, `DELETE FROM auth_sessions WHERE user_id=$1`, userID); err != nil {
					return fmt.Errorf("cleanup sessions: %w", err)
				}
				if _, err := tx.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
					return fmt.Errorf("cleanup user: %w", err)
				}
			}
			if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
				return fmt.Errorf("cleanup tenant: %w", err)
			}
			return nil
		})
		if err != nil {
			t.Errorf("cleanup tenant: %v", err)
		}
		if foreignTenantID != "" {
			if err := withAuthIntegrationCleanup(cleanupCtx, migrator, foreignTenantID, func(tx pgx.Tx) error {
				_, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, foreignTenantID)
				return err
			}); err != nil {
				t.Errorf("cleanup foreign tenant: %v", err)
			}
		}
	})

	adminToken, adminTokenHash, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Admin test',$1,'test-only') RETURNING id::STRING`, slug+"@example.invalid").Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	setupTx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := setupTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	if _, err := setupTx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, adminID); err != nil {
		t.Fatal(err)
	}
	if _, err := setupTx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantID, adminID); err != nil {
		t.Fatal(err)
	}
	if _, err := setupTx.Exec(ctx, `INSERT INTO auth_user_tenant_index (tenant_id,user_id) VALUES ($1,$2)`, tenantID, adminID); err != nil {
		t.Fatal(err)
	}
	if _, err := setupTx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Company test','PT','11','pt-PT','EUR','Europe/Lisbon',false)`, tenantID); err != nil {
		t.Fatal(err)
	}
	if err := setupTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','totp',$3)`, adminID, adminTokenHash[:], tenantID); err != nil {
		t.Fatal(err)
	}

	mailer := &recordingMailer{}
	service, err := newIdentityService(runtime, nil, SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0), mailer)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"reset-ip:unknown", "reset-email:" + accountEmail, "reset-complete-ip:unknown", "invite-accept-ip:unknown"} {
		if err := service.clearRateLimit(ctx, key); err != nil {
			t.Fatalf("clear rate limit for integration fixture: %v", err)
		}
	}
	identityRequest := connect.NewRequest(&stockv1.GetCurrentIdentityRequest{})
	identityRequest.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	identityResponse, err := service.GetCurrentIdentity(ctx, identityRequest)
	if err != nil {
		t.Fatalf("get current identity: %v", err)
	}
	if identityResponse.Msg.GetCountryCode() != "PT" {
		t.Fatalf("current identity country = %q, want PT", identityResponse.Msg.GetCountryCode())
	}

	termsDirectory := t.TempDir()
	termsPath := filepath.Join(termsDirectory, "v1", "pt-PT.md")
	if err := os.MkdirAll(filepath.Dir(termsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(termsPath), "en-GB.md"), []byte("Alternate locale terms fixture."), 0o600); err != nil {
		t.Fatal(err)
	}
	termsContent := "Approved terms supplied by integration fixture."
	if err := os.WriteFile(termsPath, []byte(termsContent), 0o600); err != nil {
		t.Fatal(err)
	}
	termsService, err := newIdentityServiceWithTerms(runtime, nil, SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0), mailer, TermsConfig{Version: "v1", Directory: termsDirectory})
	if err != nil {
		t.Fatal(err)
	}
	termsIdentity, err := termsService.GetCurrentIdentity(ctx, identityRequest)
	if err != nil || termsIdentity.Msg.GetActiveTermsVersion() != "v1" || termsIdentity.Msg.GetAcceptedTermsVersion() != "" {
		t.Fatalf("identity before accepting terms = %#v, %v", termsIdentity, err)
	}
	if _, err := termsService.Authenticate(ctx, identityRequest.Header()); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("business authentication before terms acceptance = %v, want failed precondition", err)
	}
	wrongLocaleRequest := connect.NewRequest(&stockv1.GetCurrentTermsDocumentRequest{Locale: "en-GB"})
	wrongLocaleRequest.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	if _, err := termsService.GetCurrentTermsDocument(ctx, wrongLocaleRequest); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("get terms in non-default locale = %v, want failed precondition", err)
	}
	wrongLocaleAcceptance := connect.NewRequest(&stockv1.AcceptTermsDocumentRequest{Version: "v1", Locale: "en-GB", Sha256: ""})
	wrongLocaleAcceptance.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	if _, err := termsService.AcceptTermsDocument(ctx, wrongLocaleAcceptance); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("accept terms in non-default locale = %v, want failed precondition", err)
	}
	if _, err := termsService.Authenticate(ctx, identityRequest.Header()); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("non-default locale acceptance must not unblock business authentication = %v, want failed precondition", err)
	}
	documentRequest := connect.NewRequest(&stockv1.GetCurrentTermsDocumentRequest{Locale: "pt-PT"})
	documentRequest.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	document, err := termsService.GetCurrentTermsDocument(ctx, documentRequest)
	if err != nil || document.Msg.GetContent() != termsContent || document.Msg.GetAccepted() || document.Msg.GetVersion() != "v1" {
		t.Fatalf("get current terms = %#v, %v", document, err)
	}
	wrongHash := document.Msg.GetSha256()
	if wrongHash[0] == '0' {
		wrongHash = "1" + wrongHash[1:]
	} else {
		wrongHash = "0" + wrongHash[1:]
	}
	badAcceptance := connect.NewRequest(&stockv1.AcceptTermsDocumentRequest{Version: "v1", Locale: "pt-PT", Sha256: wrongHash})
	badAcceptance.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	if _, err := termsService.AcceptTermsDocument(ctx, badAcceptance); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("terms acceptance with mismatched content hash = %v, want failed precondition", err)
	}
	acceptance := connect.NewRequest(&stockv1.AcceptTermsDocumentRequest{Version: document.Msg.GetVersion(), Locale: document.Msg.GetLocale(), Sha256: document.Msg.GetSha256()})
	acceptance.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	accepted, err := termsService.AcceptTermsDocument(ctx, acceptance)
	if err != nil || !accepted.Msg.GetAccepted() {
		t.Fatalf("accept current terms = %#v, %v", accepted, err)
	}
	if _, err := termsService.Authenticate(ctx, acceptance.Header()); err != nil {
		t.Fatalf("business authentication after acceptance: %v", err)
	}
	if _, err := termsService.AcceptTermsDocument(ctx, acceptance); err != nil {
		t.Fatalf("replay terms acceptance: %v", err)
	}
	var acceptanceCount int
	if err := tenant.Wrap(runtime).WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM terms_acceptances WHERE tenant_id=$1 AND user_id=$2 AND terms_version='v1' AND locale='pt-PT'`, tenantID, adminID).Scan(&acceptanceCount)
	}); err != nil {
		t.Fatal(err)
	}
	if acceptanceCount != 1 {
		t.Fatalf("idempotent terms acceptance count = %d, want 1", acceptanceCount)
	}
	if err := os.WriteFile(termsPath, []byte(termsContent+" changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := termsService.Authenticate(ctx, acceptance.Header()); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("business authentication after document changed without version bump = %v, want failed precondition", err)
	}

	createRequest := connect.NewRequest(&stockv1.CreateInvitationRequest{Email: accountEmail, RoleCode: "sales"})
	createRequest.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	if _, err := service.CreateInvitation(ctx, createRequest); err != nil {
		t.Fatal(err)
	}
	if len(mailer.links) != 1 || mailer.links[0].recipient != accountEmail || mailer.links[0].path != "/invite/"+tenantID || mailer.links[0].lifetime != invitationLifetime {
		t.Fatalf("unexpected invitation email: %#v", mailer.links)
	}
	var existingAccountCount int
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM users WHERE email=$1`, accountEmail).Scan(&existingAccountCount); err != nil {
		t.Fatal(err)
	}
	if existingAccountCount != 0 {
		t.Fatalf("invitation fixture email %q already exists", accountEmail)
	}
	var storedInvitationHash []byte
	if err := tenant.Wrap(runtime).WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT token_hash FROM invitations WHERE tenant_id=$1 AND email=$2`, tenantID, accountEmail).Scan(&storedInvitationHash)
	}); err != nil {
		t.Fatal(err)
	}
	invitationHash := HashOpaqueToken(mailer.links[0].token)
	if storedInvitationHash == nil || !bytes.Equal(storedInvitationHash, invitationHash[:]) {
		t.Fatal("invitation token was not stored as a hash")
	}
	mailer.err = errors.New("SMTP unavailable")
	failedInvite := connect.NewRequest(&stockv1.CreateInvitationRequest{Email: "delivery-failed@example.invalid", RoleCode: "stock"})
	failedInvite.Header().Set("Cookie", sessionCookie(adminToken, time.Hour).String())
	if _, err := service.CreateInvitation(ctx, failedInvite); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("failed SMTP delivery returned %v, want internal error", err)
	}
	mailer.err = nil
	var failedInvitationCount int
	if err := tenant.Wrap(runtime).WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM invitations WHERE tenant_id=$1 AND email='delivery-failed@example.invalid'`, tenantID).Scan(&failedInvitationCount)
	}); err != nil {
		t.Fatal(err)
	}
	if failedInvitationCount != 0 {
		t.Fatalf("failed invitation email left %d usable records", failedInvitationCount)
	}

	foreignAcceptRequest := connect.NewRequest(&stockv1.AcceptInvitationRequest{TenantId: foreignTenantID, Token: mailer.links[0].token, Name: "New User", Password: "correct horse battery"})
	if _, err := service.AcceptInvitation(ctx, foreignAcceptRequest); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("accept invitation under foreign tenant returned %v, want unauthenticated", err)
	}
	acceptRequest := connect.NewRequest(&stockv1.AcceptInvitationRequest{TenantId: tenantID, Token: mailer.links[0].token, Name: "New User", Password: "correct horse battery"})
	acceptResponse, err := service.AcceptInvitation(ctx, acceptRequest)
	if err != nil || acceptResponse.Msg.GetAccountExists() {
		t.Fatalf("accept new invitation: response=%#v err=%v", acceptResponse, err)
	}
	if err := migrator.QueryRow(ctx, `SELECT id::STRING FROM users WHERE email=$1`, accountEmail).Scan(&invitedID); err != nil {
		t.Fatal(err)
	}
	var roleCount, tenantIndexCount int
	if err := tenant.Wrap(runtime).WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM tenant_membership_roles WHERE tenant_id=$1 AND user_id=$2 AND role_code='sales'`, tenantID, invitedID).Scan(&roleCount); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM auth_user_tenant_index WHERE tenant_id=$1 AND user_id=$2`, tenantID, invitedID).Scan(&tenantIndexCount)
	}); err != nil {
		t.Fatal(err)
	}
	if roleCount != 1 || tenantIndexCount != 1 {
		t.Fatalf("invitation did not create membership: role=%d index=%d", roleCount, tenantIndexCount)
	}
	if _, err := service.AcceptInvitation(ctx, acceptRequest); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("reused invitation returned %v, want unauthenticated", err)
	}

	loginRequest := connect.NewRequest(&stockv1.LoginRequest{Email: accountEmail, Password: "correct horse battery"})
	loginResponse, err := service.Login(ctx, loginRequest)
	if err != nil {
		t.Fatalf("login invited account: %v", err)
	}
	var challengeCookie *http.Cookie
	for _, cookie := range (&http.Response{Header: loginResponse.Header()}).Cookies() {
		if cookie.Name == loginCookieName {
			challengeCookie = cookie
			break
		}
	}
	if challengeCookie == nil {
		t.Fatal("login did not issue a challenge cookie")
	}
	foreignSelection := connect.NewRequest(&stockv1.SelectTenantRequest{TenantId: foreignTenantID})
	foreignSelection.Header().Set("Cookie", challengeCookie.String())
	if _, err := service.SelectTenant(ctx, foreignSelection); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("select foreign tenant returned %v, want unauthenticated", err)
	}
	var selectedTenant string
	var challengeConsumed bool
	challengeTokenHash := HashOpaqueToken(challengeCookie.Value)
	if err := migrator.QueryRow(ctx, `SELECT COALESCE(selected_tenant_id::STRING,''), consumed_at IS NOT NULL FROM auth_login_challenges WHERE token_hash=$1`, challengeTokenHash[:]).Scan(&selectedTenant, &challengeConsumed); err != nil {
		t.Fatal(err)
	}
	if selectedTenant != "" || challengeConsumed {
		t.Fatalf("foreign tenant attempt changed challenge: selected tenant=%q consumed=%v", selectedTenant, challengeConsumed)
	}
	validSelection := connect.NewRequest(&stockv1.SelectTenantRequest{TenantId: tenantID})
	validSelection.Header().Set("Cookie", challengeCookie.String())
	selectionResponse, err := service.SelectTenant(ctx, validSelection)
	if err != nil || selectionResponse.Msg.GetNextStep() != stockv1.AuthenticationStep_AUTHENTICATION_STEP_AUTHENTICATED {
		t.Fatalf("select own tenant after rejected foreign selection: response=%#v err=%v", selectionResponse, err)
	}

	unknownReset := connect.NewRequest(&stockv1.RequestPasswordResetRequest{Email: "missing@example.invalid"})
	if _, err := service.RequestPasswordReset(ctx, unknownReset); err != nil || len(mailer.links) != 1 {
		t.Fatalf("unknown address changed response or sent mail: links=%#v err=%v", mailer.links, err)
	}
	mailer.err = errors.New("SMTP unavailable")
	failedReset := connect.NewRequest(&stockv1.RequestPasswordResetRequest{Email: accountEmail})
	if _, err := service.RequestPasswordReset(ctx, failedReset); err != nil || len(mailer.links) != 1 {
		t.Fatalf("failed reset delivery changed public response or sent mail: links=%#v err=%v", mailer.links, err)
	}
	mailer.err = nil
	var failedResetCount int
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM password_reset_tokens WHERE user_id=$1`, invitedID).Scan(&failedResetCount); err != nil {
		t.Fatal(err)
	}
	if failedResetCount != 0 {
		t.Fatalf("failed reset email left %d usable records", failedResetCount)
	}
	resetRequest := connect.NewRequest(&stockv1.RequestPasswordResetRequest{Email: strings.ToUpper(accountEmail)})
	if _, err := service.RequestPasswordReset(ctx, resetRequest); err != nil {
		t.Fatal(err)
	}
	if len(mailer.links) != 2 || mailer.links[1].path != "/reset-password" || mailer.links[1].lifetime != resetLifetime {
		t.Fatalf("unexpected reset email: %#v", mailer.links)
	}
	var storedResetHash []byte
	if err := migrator.QueryRow(ctx, `SELECT token_hash FROM password_reset_tokens WHERE user_id=$1`, invitedID).Scan(&storedResetHash); err != nil {
		t.Fatal(err)
	}
	resetHash := HashOpaqueToken(mailer.links[1].token)
	if !bytes.Equal(storedResetHash, resetHash[:]) {
		t.Fatal("reset token was not stored as a hash")
	}
	_, sessionHash, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','password',$3)`, invitedID, sessionHash[:], tenantID); err != nil {
		t.Fatal(err)
	}
	resetPasswordRequest := connect.NewRequest(&stockv1.ResetPasswordRequest{Token: mailer.links[1].token, Password: "a brand new strong password"})
	if _, err := service.ResetPassword(ctx, resetPasswordRequest); err != nil {
		t.Fatal(err)
	}
	var encodedPassword string
	if err := migrator.QueryRow(ctx, `SELECT password_hash FROM users WHERE id=$1`, invitedID).Scan(&encodedPassword); err != nil {
		t.Fatal(err)
	}
	if valid, err := VerifyPassword(encodedPassword, "a brand new strong password"); err != nil || !valid {
		t.Fatalf("new password was not stored: valid=%v err=%v", valid, err)
	}
	var revoked bool
	if err := migrator.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM auth_sessions WHERE token_hash=$1`, sessionHash[:]).Scan(&revoked); err != nil || !revoked {
		t.Fatalf("reset did not revoke the session: revoked=%v err=%v", revoked, err)
	}
	var consumed bool
	if err := migrator.QueryRow(ctx, `SELECT consumed_at IS NOT NULL FROM password_reset_tokens WHERE token_hash=$1`, resetHash[:]).Scan(&consumed); err != nil || !consumed {
		t.Fatalf("reset token was not consumed: consumed=%v err=%v", consumed, err)
	}
	if _, err := service.ResetPassword(ctx, resetPasswordRequest); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("reused reset token returned %v, want unauthenticated", err)
	}

	for _, status := range []string{"suspended", "closing", "provisioning"} {
		sessionToken, sessionTokenHash, err := NewOpaqueToken()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','totp',$3)`, adminID, sessionTokenHash[:], tenantID); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `UPDATE tenants SET status=$2 WHERE id=$1`, tenantID, status); err != nil {
			t.Fatalf("set tenant status %q: %v", status, err)
		}
		authHeader := make(http.Header)
		authHeader.Set("Cookie", sessionCookie(sessionToken, time.Hour).String())
		if _, err := service.Authenticate(ctx, authHeader); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Fatalf("Authenticate for tenant status %q returned %v, want unauthenticated", status, err)
		}
		var revoked bool
		if err := migrator.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM auth_sessions WHERE token_hash=$1`, sessionTokenHash[:]).Scan(&revoked); err != nil || !revoked {
			t.Fatalf("tenant status %q did not revoke session: revoked=%v err=%v", status, revoked, err)
		}
		if _, err := migrator.Exec(ctx, `UPDATE tenants SET status='active' WHERE id=$1`, tenantID); err != nil {
			t.Fatalf("reactivate tenant after %q: %v", status, err)
		}
		if _, err := service.Authenticate(ctx, authHeader); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Fatalf("session from tenant status %q became valid after reactivation: %v", status, err)
		}
	}

}

func TestFinishLoginDoesNotCreateSessionAfterTenantClosureDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	runtimeConfig, err := pgxpool.ParseConfig(runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)
	migratorConfig, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := pgxpool.NewWithConfig(ctx, migratorConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(migrator.Close)

	slug := "finish-login-closing-" + time.Now().UTC().Format("20060102150405.000000000")
	var tenantID, userID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Login race test',$1,'test-only') RETURNING id::STRING`, slug+"@example.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM auth_sessions WHERE tenant_id=$1`, tenantID); err != nil {
			t.Errorf("cleanup sessions: %v", err)
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM auth_login_challenges WHERE user_id=$1`, userID); err != nil {
			t.Errorf("cleanup login challenges: %v", err)
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
			t.Errorf("cleanup user: %v", err)
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
			t.Errorf("cleanup tenant: %v", err)
		}
	})

	_, challengeHash, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO auth_login_challenges (id,user_id,token_hash,expires_at,selected_tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '10 minutes',$3)`, userID, challengeHash[:], tenantID); err != nil {
		t.Fatal(err)
	}
	service, err := newIdentityService(runtime, nil, SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `UPDATE tenants SET status='closing' WHERE id=$1`, tenantID); err != nil {
		t.Fatal(err)
	}
	loginChallenge := challenge{tokenHash: challengeHash[:], userID: userID, selectedTenant: tenantID}
	if _, err := service.finishLogin(ctx, loginChallenge, tenant.ID(tenantID), "password", nil); err == nil {
		t.Fatal("finishLogin created a session after the tenant entered closing")
	}
	var sessionCount int
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM auth_sessions WHERE tenant_id=$1 AND user_id=$2`, tenantID, userID).Scan(&sessionCount); err != nil {
		t.Fatal(err)
	}
	if sessionCount != 0 {
		t.Fatalf("closing tenant received %d new authentication sessions", sessionCount)
	}
}

func TestFinishLoginAndTenantClosureSerializeDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	runtimeConfig, err := pgxpool.ParseConfig(runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)
	migratorConfig, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	migrator, err := pgxpool.NewWithConfig(ctx, migratorConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(migrator.Close)

	slug := "finish-login-close-race-" + time.Now().UTC().Format("20060102150405.000000000")
	var tenantID, userID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Login close race test',$1,'test-only') RETURNING id::STRING`, slug+"@example.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		if err := withAuthIntegrationCleanup(cleanupCtx, migrator, tenantID, func(tx pgx.Tx) error {
			for _, table := range []string{"auth_sessions", "auth_login_challenges", "audit_events"} {
				query := "DELETE FROM " + table + " WHERE tenant_id=$1"
				if table == "auth_login_challenges" {
					query = "DELETE FROM auth_login_challenges WHERE user_id=$1"
				}
				if table == "auth_sessions" {
					query = "DELETE FROM auth_sessions WHERE user_id=$1"
				}
				arg := tenantID
				if table != "audit_events" {
					arg = userID
				}
				if _, err := tx.Exec(cleanupCtx, query, arg); err != nil {
					return fmt.Errorf("cleanup %s: %w", table, err)
				}
			}
			if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
				return fmt.Errorf("cleanup tenant: %w", err)
			}
			return nil
		}); err != nil {
			t.Errorf("cleanup tenant: %v", err)
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
			t.Errorf("cleanup user: %v", err)
		}
	})

	service, err := newIdentityService(runtime, nil, SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	for attempt := range 10 {
		if attempt > 0 {
			if _, err := migrator.Exec(ctx, `UPDATE tenants SET status='active' WHERE id=$1`, tenantID); err != nil {
				t.Fatal(err)
			}
		}
		challengeToken, challengeHash, err := NewOpaqueToken()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO auth_login_challenges (id,user_id,token_hash,expires_at,selected_tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '10 minutes',$3)`, userID, challengeHash[:], tenantID); err != nil {
			t.Fatal(err)
		}
		challengeValue := challenge{tokenHash: challengeHash[:], userID: userID, selectedTenant: tenantID}
		start := make(chan struct{})
		loginResult := make(chan error, 1)
		closureResult := make(chan error, 1)
		go func() {
			<-start
			_, err := service.finishLogin(ctx, challengeValue, tenant.ID(tenantID), "password", nil)
			loginResult <- err
		}()
		go func() {
			<-start
			closureResult <- tenant.Close(ctx, migrator, tenant.ID(tenantID))
		}()
		close(start)
		loginErr, closureErr := <-loginResult, <-closureResult
		if closureErr != nil {
			t.Fatalf("race attempt %d: close tenant: %v (login: %v; challenge: %s)", attempt, closureErr, loginErr, challengeToken)
		}
		var status string
		var activeSessionCount int
		if err := migrator.QueryRow(ctx, `SELECT status FROM tenants WHERE id=$1`, tenantID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if err := migrator.QueryRow(ctx, `SELECT count(*) FROM auth_sessions WHERE tenant_id=$1 AND user_id=$2 AND revoked_at IS NULL`, tenantID, userID).Scan(&activeSessionCount); err != nil {
			t.Fatal(err)
		}
		if status != "closing" || activeSessionCount != 0 {
			t.Fatalf("race attempt %d: tenant status=%q active sessions=%d; login error=%v", attempt, status, activeSessionCount, loginErr)
		}
	}
}
