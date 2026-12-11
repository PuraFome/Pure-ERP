package catalog

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCatalogCSVImportDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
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
	defer db.Close()

	slug := fmt.Sprintf("csv-import-test-%d", time.Now().UnixNano())
	var tenantID, userID, categoryID, locationID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		tx, err := migrator.Begin(cleanupCtx)
		if err != nil {
			t.Errorf("begin cleanup: %v", err)
			return
		}
		defer tx.Rollback(cleanupCtx)
		if _, err := tx.Exec(cleanupCtx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
			t.Errorf("bind cleanup tenant: %v", err)
			return
		}
		for _, table := range []string{"catalog_csv_imports", "audit_events", "stock_movements", "stock_balances", "products", "categories", "stock_locations", "company_settings", "tenant_membership_roles", "tenant_memberships"} {
			if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID); err != nil {
				t.Errorf("cleanup %s: %v", table, err)
				return
			}
		}
		if userID != "" {
			if _, err := tx.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
				t.Errorf("cleanup user: %v", err)
				return
			}
		}
		if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
			t.Errorf("cleanup tenant: %v", err)
			return
		}
		if err := tx.Commit(cleanupCtx); err != nil {
			t.Errorf("commit cleanup: %v", err)
		}
	})

	tx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'CSV admin',$1,'test-only') RETURNING id::STRING`, slug+"@example.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'CSV test','BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, tenantID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO categories (tenant_id,id,name) VALUES ($1,gen_random_uuid(),'Bebidas') RETURNING id::STRING`, tenantID).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Principal') RETURNING id::STRING`, tenantID).Scan(&locationID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	principal := auth.Principal{UserID: userID, TenantID: tenant.ID(tenantID), Roles: []string{"admin"}}
	key := tenant.ID("88888888-8888-4888-8888-888888888888")
	content := csvImportHeader + "\nSKU-1,Café,Torra média,Bebidas,18.90,3,2,001234,pt-BR\nSKU-2,Chá,,,0,0,,,\n"
	result, err := commitCatalogCSVImport(ctx, db, principal, key, content)
	if err != nil {
		t.Fatal(err)
	}
	if result.Msg.ProductCount != 2 || result.Msg.OpeningMovementCount != 1 || result.Msg.ImportId == "" || result.Msg.Replayed {
		t.Fatalf("first import result = %#v", result.Msg)
	}
	replay, err := commitCatalogCSVImport(ctx, db, principal, key, content)
	if err != nil || !replay.Msg.Replayed || replay.Msg.ImportId != result.Msg.ImportId {
		t.Fatalf("replay=%#v err=%v", replay, err)
	}
	if _, err := commitCatalogCSVImport(ctx, db, principal, key, content+"\n"); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("idempotency content mismatch error = %v", err)
	}

	invalidContent := csvImportHeader + "\nPARTIAL,Produto parcial,,,2.00,4,,,pt-BR\nSKU-1,Duplicado,,,1.00,1,,,pt-BR\n"
	if _, err := commitCatalogCSVImport(ctx, db, principal, tenant.ID("99999999-9999-4999-8999-999999999999"), invalidContent); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid batch error = %v", err)
	}
	verifyTx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer verifyTx.Rollback(ctx)
	if _, err := verifyTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}

	var productCount, balanceCount, balanceTotal, openingCount, importCount, auditCount int64
	if err := verifyTx.QueryRow(ctx, `SELECT count(*) FROM products WHERE tenant_id=$1`, tenantID).Scan(&productCount); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRow(ctx, `SELECT count(*),COALESCE(sum(quantity),0) FROM stock_balances WHERE tenant_id=$1`, tenantID).Scan(&balanceCount, &balanceTotal); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE tenant_id=$1 AND movement_type='opening_balance'`, tenantID).Scan(&openingCount); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRow(ctx, `SELECT count(*) FROM catalog_csv_imports WHERE tenant_id=$1`, tenantID).Scan(&importCount); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE tenant_id=$1`, tenantID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if productCount != 2 || balanceCount != 2 || balanceTotal != 3 || openingCount != 1 || importCount != 1 || auditCount != 4 {
		t.Fatalf("products=%d balances=%d balanceTotal=%d openings=%d imports=%d audit=%d", productCount, balanceCount, balanceTotal, openingCount, importCount, auditCount)
	}
	var publicVisible bool
	if err := verifyTx.QueryRow(ctx, `SELECT public_visible FROM products WHERE tenant_id=$1 AND sku='SKU-1'`, tenantID).Scan(&publicVisible); err != nil {
		t.Fatal(err)
	}
	if publicVisible {
		t.Fatal("CSV imports must not publish products to the public catalogue")
	}
	var importedCategoryID, importedLocationID string
	if err := verifyTx.QueryRow(ctx, `SELECT category_id::STRING FROM products WHERE tenant_id=$1 AND sku='SKU-1'`, tenantID).Scan(&importedCategoryID); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRow(ctx, `SELECT location_id::STRING FROM stock_balances WHERE tenant_id=$1 AND product_id=(SELECT id FROM products WHERE tenant_id=$1 AND sku='SKU-1')`, tenantID).Scan(&importedLocationID); err != nil {
		t.Fatal(err)
	}
	if importedCategoryID != categoryID || importedLocationID != locationID {
		t.Fatalf("imported category=%s location=%s; want category=%s location=%s", importedCategoryID, importedLocationID, categoryID, locationID)
	}
	var partialProducts int64
	if err := verifyTx.QueryRow(ctx, `SELECT count(*) FROM products WHERE tenant_id=$1 AND sku='PARTIAL'`, tenantID).Scan(&partialProducts); err != nil {
		t.Fatal(err)
	}
	if partialProducts != 0 {
		t.Fatalf("invalid CSV committed %d partial products", partialProducts)
	}
}
