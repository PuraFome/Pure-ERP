package fiscalprofile

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/fiscal"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"
)

var (
	taxIDPattern        = regexp.MustCompile(`^[A-Z0-9]{12}[0-9]{2}$`)
	postalCodePattern   = regexp.MustCompile(`^[0-9]{8}$`)
	municipalityPattern = regexp.MustCompile(`^[0-9]{7}$`)
	seriesPattern       = regexp.MustCompile(`^[0-9]{1,3}$`)
	statePattern        = regexp.MustCompile(`^[A-Z]{2}$`)
)

type authenticator interface {
	Authenticate(context.Context, http.Header) (auth.Principal, error)
}

type Service struct {
	identity authenticator
	db       *tenant.DB
}

var _ stockv1connect.FiscalProfileServiceHandler = (*Service)(nil)

func NewService(identity *auth.IdentityService, db *tenant.DB) *Service {
	return &Service{identity: identity, db: db}
}

func (s *Service) GetFiscalProfile(ctx context.Context, req *connect.Request[stockv1.GetFiscalProfileRequest]) (*connect.Response[stockv1.GetFiscalProfileResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	profile := &stockv1.FiscalProfile{}
	var environment *int32
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT company_name, COALESCE(tax_id,''), COALESCE(state_registration,''), COALESCE(tax_regime,''), COALESCE(address_street,''), COALESCE(address_number,''), COALESCE(address_complement,''), COALESCE(address_district,''), COALESCE(address_city,''), COALESCE(municipality_code,''), COALESCE(postal_code,''), COALESCE(fiscal_state,''), COALESCE(nfce_series,''), nfce_environment FROM company_settings WHERE tenant_id=$1`, string(principal.TenantID)).Scan(&profile.CompanyName, &profile.TaxId, &profile.StateRegistration, &profile.TaxRegime, &profile.AddressStreet, &profile.AddressNumber, &profile.AddressComplement, &profile.AddressDistrict, &profile.AddressCity, &profile.MunicipalityCode, &profile.PostalCode, &profile.State, &profile.NfceSeries, &environment)
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("não foi possível carregar o perfil fiscal"))
	}
	profile.NfceEnvironment = environment
	return connect.NewResponse(&stockv1.GetFiscalProfileResponse{Profile: profile}), nil
}

func (s *Service) UpdateFiscalProfile(ctx context.Context, req *connect.Request[stockv1.UpdateFiscalProfileRequest]) (*connect.Response[stockv1.UpdateFiscalProfileResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	profile, err := validate(req.Msg.GetProfile())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE company_settings SET tax_id=NULLIF($2,''), state_registration=NULLIF($3,''), tax_regime=NULLIF($4,''), address_street=NULLIF($5,''), address_number=NULLIF($6,''), address_complement=NULLIF($7,''), address_district=NULLIF($8,''), address_city=NULLIF($9,''), municipality_code=NULLIF($10,''), postal_code=NULLIF($11,''), fiscal_state=NULLIF($12,''), nfce_series=NULLIF($13,''), nfce_environment=$14, updated_at=now() WHERE tenant_id=$1`, string(principal.TenantID), profile.TaxId, profile.StateRegistration, profile.TaxRegime, profile.AddressStreet, profile.AddressNumber, profile.AddressComplement, profile.AddressDistrict, profile.AddressCity, profile.MunicipalityCode, profile.PostalCode, profile.State, profile.NfceSeries, profile.NfceEnvironment)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return pgx.ErrNoRows
		}
		_, err = tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id) VALUES ($1,gen_random_uuid(),'user',$2,'company_settings',$1,'company.fiscal_profile.update',gen_random_uuid()::STRING)`, string(principal.TenantID), principal.UserID)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT company_name FROM company_settings WHERE tenant_id=$1`, string(principal.TenantID)).Scan(&profile.CompanyName)
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("não foi possível salvar o perfil fiscal"))
	}
	return connect.NewResponse(&stockv1.UpdateFiscalProfileResponse{Profile: profile}), nil
}

func (s *Service) authenticate(ctx context.Context, header http.Header) (auth.Principal, error) {
	principal, err := s.identity.Authenticate(ctx, header)
	if err != nil {
		return auth.Principal{}, err
	}
	if !principal.HasRole("admin") {
		return auth.Principal{}, connect.NewError(connect.CodePermissionDenied, errors.New("apenas administradores podem gerenciar o perfil fiscal"))
	}
	return principal, nil
}

func validate(input *stockv1.FiscalProfile) (*stockv1.FiscalProfile, error) {
	if input == nil {
		return nil, errors.New("perfil fiscal obrigatório")
	}
	profile := proto.Clone(input).(*stockv1.FiscalProfile)
	profile.TaxId = strings.ToUpper(strings.TrimSpace(profile.TaxId))
	profile.StateRegistration = strings.TrimSpace(profile.StateRegistration)
	profile.TaxRegime = strings.TrimSpace(profile.TaxRegime)
	profile.AddressStreet = strings.TrimSpace(profile.AddressStreet)
	profile.AddressNumber = strings.TrimSpace(profile.AddressNumber)
	profile.AddressComplement = strings.TrimSpace(profile.AddressComplement)
	profile.AddressDistrict = strings.TrimSpace(profile.AddressDistrict)
	profile.AddressCity = strings.TrimSpace(profile.AddressCity)
	profile.MunicipalityCode = strings.TrimSpace(profile.MunicipalityCode)
	profile.PostalCode = strings.TrimSpace(profile.PostalCode)
	profile.State = strings.ToUpper(strings.TrimSpace(profile.State))
	profile.NfceSeries = strings.TrimSpace(profile.NfceSeries)
	for _, value := range []string{profile.TaxId, profile.StateRegistration, profile.TaxRegime, profile.AddressStreet, profile.AddressNumber, profile.AddressComplement, profile.AddressDistrict, profile.AddressCity, profile.MunicipalityCode, profile.PostalCode, profile.State, profile.NfceSeries} {
		if len(value) > 120 {
			return nil, errors.New("campo do perfil fiscal excede o limite")
		}
	}
	if profile.TaxId != "" && (!taxIDPattern.MatchString(profile.TaxId) || !fiscal.IsValidCNPJ(profile.TaxId)) {
		return nil, errors.New("CNPJ inválido: confira os 14 caracteres e os dígitos verificadores")
	}
	if profile.TaxRegime != "" && profile.TaxRegime != "1" && profile.TaxRegime != "2" && profile.TaxRegime != "3" {
		return nil, errors.New("CRT deve ser 1, 2 ou 3")
	}
	if profile.PostalCode != "" && !postalCodePattern.MatchString(profile.PostalCode) {
		return nil, errors.New("CEP deve conter 8 dígitos")
	}
	if profile.MunicipalityCode != "" && !municipalityPattern.MatchString(profile.MunicipalityCode) {
		return nil, errors.New("código do município deve conter 7 dígitos")
	}
	if profile.State != "" && !statePattern.MatchString(profile.State) {
		return nil, errors.New("UF deve conter 2 letras")
	}
	if profile.NfceSeries != "" && !seriesPattern.MatchString(profile.NfceSeries) {
		return nil, errors.New("série NFC-e deve conter de 1 a 3 dígitos")
	}
	if profile.NfceEnvironment != nil && (*profile.NfceEnvironment != 1 && *profile.NfceEnvironment != 2) {
		return nil, errors.New("ambiente NFC-e deve ser 1 (produção) ou 2 (homologação)")
	}
	return profile, nil
}
