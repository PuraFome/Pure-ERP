package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PrivacyService struct {
	identity *auth.IdentityService
	db       *tenant.DB
}

var _ stockv1connect.PrivacyServiceHandler = (*PrivacyService)(nil)

func NewPrivacyService(identity *auth.IdentityService, db *tenant.DB) *PrivacyService {
	return &PrivacyService{identity: identity, db: db}
}

func (s *PrivacyService) GetPrivacySettings(ctx context.Context, req *connect.Request[stockv1.GetPrivacySettingsRequest]) (*connect.Response[stockv1.GetPrivacySettingsResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	settings := &stockv1.PrivacySettings{}
	var effectiveAt *time.Time
	var retention *int32
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT COALESCE(privacy_controller_name,''),COALESCE(privacy_contact,''),COALESCE(privacy_notice_url,''),COALESCE(privacy_notice_version,''),privacy_policy_effective_at,request_retention_days FROM company_settings WHERE tenant_id=$1`, string(principal.TenantID)).Scan(&settings.ControllerName, &settings.PrivacyContact, &settings.NoticeUrl, &settings.NoticeVersion, &effectiveAt, &retention)
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("não foi possível carregar as configurações de privacidade"))
	}
	if effectiveAt != nil {
		settings.EffectiveAt = timestamppb.New(effectiveAt.UTC())
	}
	settings.RequestRetentionDays = retention
	return connect.NewResponse(&stockv1.GetPrivacySettingsResponse{Settings: settings}), nil
}

func (s *PrivacyService) UpdatePrivacySettings(ctx context.Context, req *connect.Request[stockv1.UpdatePrivacySettingsRequest]) (*connect.Response[stockv1.UpdatePrivacySettingsResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	settings, err := validatePrivacySettings(req.Msg.GetSettings())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE company_settings SET privacy_controller_name=NULLIF($2,''),privacy_contact=NULLIF($3,''),privacy_notice_url=NULLIF($4,''),privacy_notice_version=NULLIF($5,''),privacy_policy_effective_at=$6,request_retention_days=$7,updated_at=now() WHERE tenant_id=$1`, string(principal.TenantID), settings.ControllerName, settings.PrivacyContact, settings.NoticeUrl, settings.NoticeVersion, nullableTimestamp(settings.EffectiveAt), settings.RequestRetentionDays)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return pgx.ErrNoRows
		}
		_, err = tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id) VALUES ($1,gen_random_uuid(),'user',$2,'company_settings',$1,'company.privacy_settings.update',gen_random_uuid()::STRING)`, string(principal.TenantID), principal.UserID)
		return err
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("não foi possível salvar as configurações de privacidade"))
	}
	return connect.NewResponse(&stockv1.UpdatePrivacySettingsResponse{Settings: settings}), nil
}

func (s *PrivacyService) authenticate(ctx context.Context, header http.Header) (auth.Principal, error) {
	principal, err := s.identity.Authenticate(ctx, header)
	if err != nil {
		return auth.Principal{}, err
	}
	if !principal.HasRole("admin") {
		return auth.Principal{}, permissionDenied()
	}
	return principal, nil
}

func validatePrivacySettings(input *stockv1.PrivacySettings) (*stockv1.PrivacySettings, error) {
	if input == nil {
		return nil, errors.New("configurações de privacidade obrigatórias")
	}
	settings := &stockv1.PrivacySettings{ControllerName: strings.TrimSpace(input.ControllerName), PrivacyContact: strings.TrimSpace(input.PrivacyContact), NoticeUrl: strings.TrimSpace(input.NoticeUrl), NoticeVersion: strings.TrimSpace(input.NoticeVersion), EffectiveAt: input.EffectiveAt, RequestRetentionDays: input.RequestRetentionDays}
	for _, value := range []string{settings.ControllerName, settings.PrivacyContact, settings.NoticeUrl, settings.NoticeVersion} {
		if utf8.RuneCountInString(value) > 254 || hasControlCharacters(value) {
			return nil, errors.New("campo de privacidade excede o limite ou contém caracteres inválidos")
		}
	}
	complete := settings.ControllerName != "" || settings.PrivacyContact != "" || settings.NoticeUrl != "" || settings.NoticeVersion != "" || settings.EffectiveAt != nil
	if complete {
		if settings.ControllerName == "" || settings.PrivacyContact == "" || settings.NoticeVersion == "" || settings.EffectiveAt == nil {
			return nil, errors.New("controlador, contato, versão e data de vigência são obrigatórios")
		}
		u, err := url.ParseRequestURI(settings.NoticeUrl)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return nil, errors.New("URL do aviso de privacidade deve usar HTTPS")
		}
		if settings.EffectiveAt.CheckValid() != nil || settings.EffectiveAt.AsTime().After(time.Now().Add(time.Minute)) {
			return nil, errors.New("data de vigência inválida")
		}
	}
	if settings.RequestRetentionDays != nil && (*settings.RequestRetentionDays < 1 || *settings.RequestRetentionDays > 3650) {
		return nil, errors.New("prazo de retenção deve estar entre 1 e 3650 dias")
	}
	return settings, nil
}

func nullableTimestamp(value *timestamppb.Timestamp) any {
	if value == nil {
		return nil
	}
	return value.AsTime().UTC()
}
