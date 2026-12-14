package fiscalprofile

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fiscalProfileTestAuthenticator struct {
	principal auth.Principal
}

func (a fiscalProfileTestAuthenticator) Authenticate(context.Context, http.Header) (auth.Principal, error) {
	return a.principal, nil
}

func TestFiscalProfileAPITenantIsolationDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runtimeDB, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtimeDB.Close)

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

	marker := fmt.Sprintf("fiscal-profile-isolation-%d", time.Now().UnixNano())
	var ownTenantID, foreignTenantID, userID string
	for index, target := range []*string{&ownTenantID, &foreignTenantID} {
		if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, fmt.Sprintf("%s-%d", marker, index)).Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Fiscal profile test',$1,'test-only') RETURNING id::STRING`, marker+"@example.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		for _, tenantID := range []string{ownTenantID, foreignTenantID} {
			if tenantID == "" {
				continue
			}
			if err := tenant.Wrap(migrator).WithTenant(cleanupCtx, tenant.ID(tenantID), func(tx pgx.Tx) error {
				for _, table := range []string{"audit_events", "company_settings", "tenant_membership_roles", "tenant_memberships"} {
					if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID); err != nil {
						return fmt.Errorf("cleanup %s: %w", table, err)
					}
				}
				_, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID)
				return err
			}); err != nil {
				t.Errorf("cleanup tenant %s: %v", tenantID, err)
			}
		}
		if userID != "" {
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
				t.Errorf("cleanup user: %v", err)
			}
		}
	})

	seedSettings := func(tenantID, name, region string) {
		t.Helper()
		tx, err := migrator.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required,tax_id,address_city,fiscal_state,nfce_series,nfce_environment) VALUES ($1,$2,'BR',$3,'pt-BR','BRL','America/Sao_Paulo',false,$4,$5,$3,'1',2)`, tenantID, name, region, "11222333000181", name+" city"); err != nil {
			t.Fatal(err)
		}
		if tenantID == ownTenantID {
			if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantID, userID); err != nil {
				t.Fatal(err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	seedSettings(ownTenantID, "Own Company", "SP")
	seedSettings(foreignTenantID, "Foreign Company", "RJ")

	serviceFor := func(tenantID string) *Service {
		return &Service{
			identity: fiscalProfileTestAuthenticator{principal: auth.Principal{UserID: userID, TenantID: tenant.ID(tenantID), Roles: []string{"admin"}}},
			db:       runtimeDB,
		}
	}
	ownService := serviceFor(ownTenantID)
	foreignService := serviceFor(foreignTenantID)
	ownGet, err := ownService.GetFiscalProfile(ctx, connect.NewRequest(&stockv1.GetFiscalProfileRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	foreignGet, err := foreignService.GetFiscalProfile(ctx, connect.NewRequest(&stockv1.GetFiscalProfileRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if ownGet.Msg.Profile.CompanyName != "Own Company" || ownGet.Msg.Profile.AddressCity != "Own Company city" || ownGet.Msg.Profile.State != "SP" {
		t.Fatalf("own fiscal profile = %#v", ownGet.Msg.Profile)
	}
	if foreignGet.Msg.Profile.CompanyName != "Foreign Company" || foreignGet.Msg.Profile.AddressCity != "Foreign Company city" || foreignGet.Msg.Profile.State != "RJ" {
		t.Fatalf("foreign fiscal profile = %#v", foreignGet.Msg.Profile)
	}
	if _, err := ownService.UpdateFiscalProfile(ctx, connect.NewRequest(&stockv1.UpdateFiscalProfileRequest{Profile: &stockv1.FiscalProfile{
		TaxId: "11444777000161", StateRegistration: "123456789", TaxRegime: "1", AddressStreet: "Rua da Loja",
		AddressNumber: "10", AddressDistrict: "Centro", AddressCity: "Own Updated City", MunicipalityCode: "3550308",
		PostalCode: "01001000", State: "SP", NfceSeries: "2", NfceEnvironment: int32Pointer(2),
	}})); err != nil {
		t.Fatalf("update own fiscal profile: %v", err)
	}
	foreignAfterUpdate, err := foreignService.GetFiscalProfile(ctx, connect.NewRequest(&stockv1.GetFiscalProfileRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if foreignAfterUpdate.Msg.Profile.CompanyName != "Foreign Company" || foreignAfterUpdate.Msg.Profile.AddressCity != "Foreign Company city" || foreignAfterUpdate.Msg.Profile.State != "RJ" || foreignAfterUpdate.Msg.Profile.TaxId != "11222333000181" {
		t.Fatalf("foreign fiscal profile changed after own tenant update: %#v", foreignAfterUpdate.Msg.Profile)
	}
}

func int32Pointer(value int32) *int32 { return &value }
