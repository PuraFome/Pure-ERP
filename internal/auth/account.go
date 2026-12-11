package auth

import (
	"context"
	"errors"
	"net"
	"net/mail"
	"strings"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
)

const (
	invitationLifetime = 24 * time.Hour
	resetLifetime      = time.Hour
)

func (s *IdentityService) CreateInvitation(ctx context.Context, req *connect.Request[stockv1.CreateInvitationRequest]) (*connect.Response[stockv1.CreateInvitationResponse], error) {
	principal, err := s.Authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	if !contains(principal.Roles, "admin") {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("somente administradores podem convidar usuários"))
	}
	if s.mailer == nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("o envio de e-mail ainda não está configurado"))
	}
	if req.Msg.GetRoleCode() != "admin" && req.Msg.GetRoleCode() != "stock" && req.Msg.GetRoleCode() != "sales" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("perfil inválido"))
	}
	email, err := normalizeAccountEmail(req.Msg.GetEmail())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	allowed, err := s.allowAttempt(ctx, "invite:"+principal.UserID, 20)
	if err != nil {
		return nil, internalError()
	}
	if !allowed {
		return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("muitas solicitações; aguarde antes de tentar novamente"))
	}
	token, tokenHash, err := NewOpaqueToken()
	if err != nil {
		return nil, internalError()
	}
	var invitationID string
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO invitations (id,tenant_id,email,role_code,token_hash,expires_at,invited_by) VALUES (gen_random_uuid(),$1,$2,$3,$4,$5,$6) RETURNING id::STRING`, string(principal.TenantID), email, req.Msg.GetRoleCode(), tokenHash[:], time.Now().UTC().Add(invitationLifetime), principal.UserID).Scan(&invitationID)
	})
	if err != nil {
		return nil, internalError()
	}
	if err := s.mailer.SendAccountLink(ctx, email, "/invite/"+string(principal.TenantID), token, invitationLifetime); err != nil {
		_ = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
			_, deleteErr := tx.Exec(ctx, `DELETE FROM invitations WHERE tenant_id=$1 AND id=$2`, string(principal.TenantID), invitationID)
			return deleteErr
		})
		return nil, internalError()
	}
	s.logger.Print("event=auth_invitation_sent")
	return connect.NewResponse(&stockv1.CreateInvitationResponse{}), nil
}

func (s *IdentityService) AcceptInvitation(ctx context.Context, req *connect.Request[stockv1.AcceptInvitationRequest]) (*connect.Response[stockv1.AcceptInvitationResponse], error) {
	tenantID, err := tenant.ParseID(req.Msg.GetTenantId())
	if err != nil || len(req.Msg.GetToken()) > 128 || req.Msg.GetToken() == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("convite inválido ou expirado"))
	}
	allowed, err := s.allowAttempt(ctx, "invite-accept-ip:"+requestIP(req.Peer().Addr), 30)
	if err != nil {
		return nil, internalError()
	}
	if !allowed {
		return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("muitas solicitações; aguarde antes de tentar novamente"))
	}
	name := strings.TrimSpace(req.Msg.GetName())
	password := req.Msg.GetPassword()
	var passwordHash string
	if password != "" {
		if err := ValidatePassword(password); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		passwordHash, err = HashPassword(password)
		if err != nil {
			return nil, internalError()
		}
	}
	tokenHash := HashOpaqueToken(req.Msg.GetToken())
	accountExists := false
	err = s.tenantDB.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var tenantStatus string
		if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id=$1`, string(tenantID)).Scan(&tenantStatus); err != nil || tenantStatus != "active" {
			return errors.New("tenant is not active")
		}
		var email, roleCode string
		var invitationID string
		if err := tx.QueryRow(ctx, `SELECT id::STRING,email,role_code FROM invitations WHERE tenant_id=$1 AND token_hash=$2 AND accepted_at IS NULL AND expires_at>now() FOR UPDATE`, string(tenantID), tokenHash[:]).Scan(&invitationID, &email, &roleCode); err != nil {
			return err
		}
		var userID string
		var active bool
		err := tx.QueryRow(ctx, `SELECT id::STRING,active FROM users WHERE email=$1`, email).Scan(&userID, &active)
		if err == nil {
			if !active {
				return errors.New("account is inactive")
			}
			accountExists = true
		} else if errors.Is(err, pgx.ErrNoRows) {
			if name == "" || len([]rune(name)) > 120 || passwordHash == "" {
				return errors.New("name and password are required for a new account")
			}
			if err := tx.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),$1,$2,$3) RETURNING id::STRING`, name, email, passwordHash).Scan(&userID); err != nil {
				return err
			}
		} else {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id,active) VALUES ($1,$2,true) ON CONFLICT (tenant_id,user_id) DO UPDATE SET active=true`, string(tenantID), userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,$3) ON CONFLICT (tenant_id,user_id,role_code) DO NOTHING`, string(tenantID), userID, roleCode); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth_user_tenant_index (tenant_id,user_id) VALUES ($1,$2) ON CONFLICT (user_id,tenant_id) DO NOTHING`, string(tenantID), userID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE invitations SET accepted_at=now() WHERE tenant_id=$1 AND id=$2 AND accepted_at IS NULL`, string(tenantID), invitationID)
		return err
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("convite inválido ou expirado"))
	}
	s.logger.Print("event=auth_invitation_accepted")
	return connect.NewResponse(&stockv1.AcceptInvitationResponse{AccountExists: accountExists}), nil
}

func (s *IdentityService) RequestPasswordReset(ctx context.Context, req *connect.Request[stockv1.RequestPasswordResetRequest]) (*connect.Response[stockv1.RequestPasswordResetResponse], error) {
	email, err := normalizeAccountEmail(req.Msg.GetEmail())
	if err != nil {
		return connect.NewResponse(&stockv1.RequestPasswordResetResponse{}), nil
	}
	ip := requestIP(req.Peer().Addr)
	ipAllowed, err := s.allowAttempt(ctx, "reset-ip:"+ip, 20)
	if err != nil {
		return nil, internalError()
	}
	emailAllowed, err := s.allowAttempt(ctx, "reset-email:"+email, 5)
	if err != nil {
		return nil, internalError()
	}
	if !ipAllowed || !emailAllowed || s.mailer == nil {
		return connect.NewResponse(&stockv1.RequestPasswordResetResponse{}), nil
	}
	var userID string
	err = s.pool.QueryRow(ctx, `SELECT u.id::STRING FROM users u WHERE u.email=$1 AND u.active AND EXISTS (SELECT 1 FROM auth_user_tenant_index i JOIN tenants t ON t.id=i.tenant_id WHERE i.user_id=u.id AND t.status='active')`, email).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return connect.NewResponse(&stockv1.RequestPasswordResetResponse{}), nil
	}
	if err != nil {
		return nil, internalError()
	}
	token, tokenHash, err := NewOpaqueToken()
	if err != nil {
		return nil, internalError()
	}
	var resetID string
	if err := s.pool.QueryRow(ctx, `INSERT INTO password_reset_tokens (id,user_id,token_hash,expires_at) VALUES (gen_random_uuid(),$1,$2,$3) RETURNING id::STRING`, userID, tokenHash[:], time.Now().UTC().Add(resetLifetime)).Scan(&resetID); err != nil {
		return nil, internalError()
	}
	if err := s.mailer.SendAccountLink(ctx, email, "/reset-password", token, resetLifetime); err != nil {
		_, _ = s.pool.Exec(ctx, `DELETE FROM password_reset_tokens WHERE id=$1`, resetID)
		s.logger.Print("event=auth_password_reset_delivery_failed")
		return connect.NewResponse(&stockv1.RequestPasswordResetResponse{}), nil
	}
	s.logger.Print("event=auth_password_reset_requested")
	return connect.NewResponse(&stockv1.RequestPasswordResetResponse{}), nil
}

func (s *IdentityService) ResetPassword(ctx context.Context, req *connect.Request[stockv1.ResetPasswordRequest]) (*connect.Response[stockv1.ResetPasswordResponse], error) {
	if len(req.Msg.GetToken()) > 128 || req.Msg.GetToken() == "" {
		return nil, unauthenticated()
	}
	allowed, err := s.allowAttempt(ctx, "reset-complete-ip:"+requestIP(req.Peer().Addr), 15)
	if err != nil {
		return nil, internalError()
	}
	if !allowed {
		return nil, connect.NewError(connect.CodeResourceExhausted, errors.New("muitas solicitações; aguarde antes de tentar novamente"))
	}
	if err := ValidatePassword(req.Msg.GetPassword()); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	passwordHash, err := HashPassword(req.Msg.GetPassword())
	if err != nil {
		return nil, internalError()
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, internalError()
	}
	defer tx.Rollback(ctx)
	tokenHash := HashOpaqueToken(req.Msg.GetToken())
	var userID string
	if err := tx.QueryRow(ctx, `SELECT user_id::STRING FROM password_reset_tokens WHERE token_hash=$1 AND consumed_at IS NULL AND expires_at>now() FOR UPDATE`, tokenHash[:]).Scan(&userID); err != nil {
		return nil, unauthenticated()
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET password_hash=$1 WHERE id=$2 AND active`, passwordHash, userID); err != nil {
		return nil, internalError()
	}
	if _, err := tx.Exec(ctx, `UPDATE auth_sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL`, userID); err != nil {
		return nil, internalError()
	}
	if _, err := tx.Exec(ctx, `UPDATE password_reset_tokens SET consumed_at=now() WHERE user_id=$1 AND consumed_at IS NULL`, userID); err != nil {
		return nil, internalError()
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, internalError()
	}
	s.logger.Print("event=auth_password_reset_completed")
	return connect.NewResponse(&stockv1.ResetPasswordResponse{}), nil
}

func normalizeAccountEmail(value string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(value))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return "", errors.New("e-mail inválido")
	}
	return email, nil
}

func requestIP(value string) string {
	if host, _, err := net.SplitHostPort(value); err == nil {
		return host
	}
	if value == "" {
		return "unknown"
	}
	return value
}
