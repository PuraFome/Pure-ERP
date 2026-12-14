package sales

import (
	"context"
	"fmt"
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

func TestCashRegisterAPITenantIsolationDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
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
	db, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	slug := fmt.Sprintf("cash-register-isolation-%d", time.Now().UnixNano())
	tenantIDs := make([]string, 2)
	adminIDs := make([]string, 2)
	registerIDs := make([]string, 2)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanupCancel()
		for _, tenantID := range tenantIDs {
			if tenantID == "" {
				continue
			}
			if _, err := migrator.Exec(cleanupCtx, "SET application_name = 'estoque."+tenantID+"'"); err != nil {
				t.Errorf("set cleanup tenant: %v", err)
				return
			}
			for _, table := range []string{"cash_sessions", "cash_registers", "tenant_membership_roles", "tenant_memberships"} {
				if _, err := migrator.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id = $1", tenantID); err != nil {
					t.Errorf("cleanup %s: %v", table, err)
					return
				}
			}
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM tenants WHERE id = $1`, tenantID); err != nil {
				t.Errorf("cleanup tenant: %v", err)
			}
		}
		for _, adminID := range adminIDs {
			if adminID != "" {
				if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, adminID); err != nil {
					t.Errorf("cleanup admin: %v", err)
				}
			}
		}
	})
	for i := range tenantIDs {
		if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, fmt.Sprintf("%s-%d", slug, i)).Scan(&tenantIDs[i]); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, "SET application_name = 'estoque."+tenantIDs[i]+"'"); err != nil {
			t.Fatal(err)
		}
		if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),$1,$2,'test-only') RETURNING id::STRING`, "Cash register admin", fmt.Sprintf("admin-%d-%s@example.invalid", i, slug)).Scan(&adminIDs[i]); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantIDs[i], adminIDs[i]); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantIDs[i], adminIDs[i]); err != nil {
			t.Fatal(err)
		}
	}
	for i := range tenantIDs {
		code := "CX-SHARED"
		if i == 0 {
			code = "CX-A"
		}
		if _, err := migrator.Exec(ctx, "SET application_name = 'estoque."+tenantIDs[i]+"'"); err != nil {
			t.Fatal(err)
		}
		if err := migrator.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,code,name,created_by,updated_by) VALUES ($1,$2,$3,$4,$4) RETURNING id::STRING`, tenantIDs[i], code, fmt.Sprintf("Register %d", i), adminIDs[i]).Scan(&registerIDs[i]); err != nil {
			t.Fatal(err)
		}
	}

	service := newCashRegisterService(cashRegisterTestAuth{principal: auth.Principal{
		UserID: adminIDs[0], TenantID: tenant.ID(tenantIDs[0]), Roles: []string{"admin"},
	}}, cashRegisterDB{db: db})
	listed, err := service.ListCashRegisters(ctx, connect.NewRequest(&stockv1.ListCashRegistersRequest{IncludeInactive: true}))
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Msg.GetRegisters()) != 1 || listed.Msg.GetRegisters()[0].GetId() != registerIDs[0] {
		t.Fatalf("tenant A list = %#v; want only its own register", listed.Msg.GetRegisters())
	}
	updated, err := service.UpdateCashRegister(ctx, connect.NewRequest(&stockv1.UpdateCashRegisterRequest{
		Id: registerIDs[1], Name: "Tampered by tenant A", Active: false,
	}))
	if connect.CodeOf(err) != connect.CodeNotFound || updated != nil {
		t.Fatalf("cross-tenant update response = %#v, err = %v; want NOT_FOUND", updated, err)
	}
	created, err := service.CreateCashRegister(ctx, connect.NewRequest(&stockv1.CreateCashRegisterRequest{
		Code: "CX-SHARED", Name: "Register A duplicate code",
	}))
	if err != nil {
		t.Fatalf("tenant A could not reuse tenant B's register code: %v", err)
	}
	if created.Msg.GetRegister().GetId() == registerIDs[1] {
		t.Fatal("tenant A create returned tenant B's register")
	}
	var foreignName string
	var foreignActive bool
	if err := db.WithTenant(ctx, tenant.ID(tenantIDs[1]), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name,active FROM cash_registers WHERE tenant_id=$1 AND id=$2`, tenantIDs[1], registerIDs[1]).Scan(&foreignName, &foreignActive)
	}); err != nil {
		t.Fatal(err)
	}
	if foreignName != "Register 1" || !foreignActive {
		t.Fatalf("tenant B register changed after tenant A calls: name=%q active=%v", foreignName, foreignActive)
	}
}
