package inventory

import (
	"context"
	"fmt"
	"io"
	"log"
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

func TestInventoryAPITenantIsolationDB(t *testing.T) {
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

	marker := fmt.Sprintf("inventory-api-isolation-%d", time.Now().UnixNano())
	tenantIDs := make([]string, 2)
	productIDs := make([]string, 2)
	locationIDs := make([]string, 2)
	var userID string
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanupCancel()
		for _, tenantID := range tenantIDs {
			if tenantID == "" {
				continue
			}
			if err := tenant.Wrap(migrator).WithTenant(cleanupCtx, tenant.ID(tenantID), func(tx pgx.Tx) error {
				for _, table := range []string{"auth_sessions", "audit_events", "stock_movements", "stock_balances", "products", "stock_locations", "company_settings", "tenant_membership_roles", "tenant_memberships", "auth_user_tenant_index"} {
					if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID); err != nil {
						return fmt.Errorf("cleanup %s: %w", table, err)
					}
				}
				if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
					return fmt.Errorf("cleanup tenant: %w", err)
				}
				return nil
			}); err != nil {
				t.Errorf("cleanup tenant transaction: %v", err)
				return
			}
		}
		if userID != "" {
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
				t.Errorf("cleanup user: %v", err)
			}
		}
	})

	for index := range tenantIDs {
		if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, fmt.Sprintf("%s-%d", marker, index)).Scan(&tenantIDs[index]); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Inventory isolation test',$1,'test-only') RETURNING id::STRING`, marker+"@example.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	token, tokenHash, err := auth.NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	for index, tenantID := range tenantIDs {
		tx, err := migrator.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'stock')`, tenantID, userID); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth_user_tenant_index (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,$2,'BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, tenantID, fmt.Sprintf("Inventory company %d", index)); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Main') RETURNING id::STRING`, tenantID).Scan(&locationIDs[index]); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price) VALUES ($1,gen_random_uuid(),$2,$3,'pt-BR',1.00) RETURNING id::STRING`, tenantID, fmt.Sprintf("ISO-%d", index), fmt.Sprintf("Inventory product %d", index)).Scan(&productIDs[index]); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		ledgerBalance := int64(3)
		projectedBalance := int64(3)
		if index == 1 {
			ledgerBalance, projectedBalance = 7, 8 // Make only tenant B's reconciliation report a discrepancy.
		}
		if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (tenant_id,location_id,product_id,movement_type,quantity_delta,reason,idempotency_key,actor_user_id) VALUES ($1,$2,$3,'manual_receipt',$4,'Seed inventory',gen_random_uuid(),$5)`, tenantID, locationIDs[index], productIDs[index], ledgerBalance, userID); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,$4)`, tenantID, locationIDs[index], productIDs[index], projectedBalance); err != nil {
			tx.Rollback(ctx)
			t.Fatal(err)
		}
		if index == 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','password',$3)`, userID, tokenHash[:], tenantID); err != nil {
				tx.Rollback(ctx)
				t.Fatal(err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}

	identity, err := auth.NewIdentityService(runtime, make([]byte, 32), auth.SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(identity, tenant.Wrap(runtime))

	stockRequest := connect.NewRequest(&stockv1.ListStockRequest{})
	stockRequest.Header().Set("Cookie", "__Host-pure-erp-session="+token)
	stock, err := service.ListStock(ctx, stockRequest)
	if err != nil {
		t.Fatal(err)
	}
	if stock.Msg.GetTotalCount() != 1 || len(stock.Msg.GetItems()) != 1 || stock.Msg.GetItems()[0].GetProduct().GetId() != productIDs[0] || stock.Msg.GetItems()[0].GetPhysicalBalance() != 3 {
		t.Fatalf("tenant A stock list = %#v; want only its product and balance", stock.Msg)
	}
	movementsRequest := connect.NewRequest(&stockv1.ListMovementsRequest{})
	movementsRequest.Header().Set("Cookie", "__Host-pure-erp-session="+token)
	movements, err := service.ListMovements(ctx, movementsRequest)
	if err != nil {
		t.Fatal(err)
	}
	if movements.Msg.GetTotalCount() != 1 || len(movements.Msg.GetMovements()) != 1 || movements.Msg.GetMovements()[0].GetProductId() != productIDs[0] {
		t.Fatalf("tenant A movement list = %#v; want only its own movement", movements.Msg)
	}
	foreignMovementsRequest := connect.NewRequest(&stockv1.ListMovementsRequest{ProductId: productIDs[1]})
	foreignMovementsRequest.Header().Set("Cookie", "__Host-pure-erp-session="+token)
	foreignMovements, err := service.ListMovements(ctx, foreignMovementsRequest)
	if err != nil {
		t.Fatal(err)
	}
	if foreignMovements.Msg.GetTotalCount() != 0 || len(foreignMovements.Msg.GetMovements()) != 0 {
		t.Fatalf("tenant A query by tenant B product returned %#v", foreignMovements.Msg)
	}
	reconcileRequest := connect.NewRequest(&stockv1.ReconcileStockRequest{})
	reconcileRequest.Header().Set("Cookie", "__Host-pure-erp-session="+token)
	reconciliation, err := service.ReconcileStock(ctx, reconcileRequest)
	if err != nil || len(reconciliation.Msg.GetDiscrepancies()) != 0 {
		t.Fatalf("tenant A reconciliation included foreign discrepancy: %#v, err=%v", reconciliation, err)
	}
	foreignMovement := connect.NewRequest(&stockv1.RecordMovementRequest{
		ProductId: productIDs[1], Kind: stockv1.MovementKind_MOVEMENT_KIND_MANUAL_RECEIPT,
		Quantity: 1, Reason: "Cross tenant attempt", IdempotencyKey: "44444444-4444-4444-8444-444444444444",
	})
	foreignMovement.Header().Set("Cookie", "__Host-pure-erp-session="+token)
	if response, err := service.RecordMovement(ctx, foreignMovement); connect.CodeOf(err) != connect.CodeInvalidArgument || response != nil {
		t.Fatalf("cross-tenant movement response=%#v err=%v; want invalid argument and no write", response, err)
	}
	if err := tenant.Wrap(runtime).WithTenant(ctx, tenant.ID(tenantIDs[1]), func(tx pgx.Tx) error {
		var movementCount int
		var balance int64
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2`, tenantIDs[1], productIDs[1]).Scan(&movementCount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantIDs[1], productIDs[1]).Scan(&balance); err != nil {
			return err
		}
		if movementCount != 1 || balance != 8 {
			return fmt.Errorf("foreign movement count=%d balance=%d; want 1 and 8", movementCount, balance)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify tenant B unchanged after cross-tenant movement: %v", err)
	}
}
