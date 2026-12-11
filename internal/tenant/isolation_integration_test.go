package tenant

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type isolationTenantFixture struct {
	id, slug, userID, categoryID, locationID, productID string
}

var tenantRLSTables = []string{
	"tenant_memberships", "invitations", "company_settings", "categories", "products",
	"tenant_membership_roles", "audit_events", "stock_locations", "stock_balances", "stock_movements",
	"cash_registers", "cash_sessions", "cash_movements", "cash_movement_requests", "sales", "sale_items",
	"sale_payments", "sale_returns", "sale_return_items", "payment_records", "catalog_csv_imports",
}

var tenantIDTableExclusions = map[string]string{
	"auth_sessions":          "authentication session lookup uses the opaque session token before tenant context is established",
	"auth_user_tenant_index": "identity discovery is restricted by the authenticated user ID",
	"tenant_retry_spike":     "temporary database spike outside versioned migrations",
	"tenant_rls_spike":       "temporary database spike outside versioned migrations",
}

func TestTenantTableRLSPoliciesDB(t *testing.T) {
	migratorURL := os.Getenv("MIGRATOR_DATABASE_URL")
	if migratorURL == "" {
		t.Skip("MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = 1
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expected := make(map[string]struct{}, len(tenantRLSTables))
	for _, table := range tenantRLSTables {
		expected[table] = struct{}{}
	}
	rows, err := db.Query(ctx, `SELECT table_name FROM information_schema.columns WHERE table_schema='public' AND column_name='tenant_id' ORDER BY table_name`)
	if err != nil {
		t.Fatalf("list public tenant_id columns: %v", err)
	}
	actual := make(map[string]struct{})
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			rows.Close()
			t.Fatalf("read public tenant_id table: %v", err)
		}
		if reason, excluded := tenantIDTableExclusions[table]; excluded {
			if strings.TrimSpace(reason) == "" {
				t.Errorf("tenant_id table %s has no documented scope exception", table)
			}
			continue
		}
		actual[table] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate public tenant_id tables: %v", err)
	}
	rows.Close()
	for table := range actual {
		if _, exists := expected[table]; !exists {
			t.Errorf("public table %s has tenant_id but is not in the RLS inventory or exclusion list", table)
		}
	}
	for table := range expected {
		if _, exists := actual[table]; !exists {
			t.Errorf("RLS inventory table %s is missing its public tenant_id column", table)
		}
	}

	for _, table := range tenantRLSTables {
		t.Run(table, func(t *testing.T) {
			var actualTable, ddl string
			query := "SHOW CREATE TABLE " + pgx.Identifier{"public", table}.Sanitize()
			if err := db.QueryRow(ctx, query).Scan(&actualTable, &ddl); err != nil {
				t.Fatalf("read table definition: %v", err)
			}
			definition := strings.ToUpper(ddl)
			for _, required := range []string{
				"ENABLE ROW LEVEL SECURITY",
				"FORCE ROW LEVEL SECURITY",
				"CREATE POLICY " + strings.ToUpper(table) + "_ISOLATION",
				"USING (TENANT_ID = NULLIF(SPLIT_PART(CURRENT_SETTING(",
				"WITH CHECK (TENANT_ID = NULLIF(SPLIT_PART(CURRENT_SETTING(",
				"APPLICATION_NAME",
			} {
				if !strings.Contains(definition, required) {
					t.Errorf("%s definition does not contain %q", actualTable, required)
				}
			}
		})
	}
}

func TestCoreTenantIsolationDB(t *testing.T) {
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

	runtimeConfig, err := pgxpool.ParseConfig(runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	runtimeConfig.MaxConns = 1 // Reuse one connection to exercise SET LOCAL cleanup.
	runtimePool, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimePool.Close()
	if err := runtimePool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	db := Wrap(runtimePool)

	marker := fmt.Sprintf("tenant-isolation-%d", time.Now().UnixNano())
	fixtures := make([]isolationTenantFixture, 2)
	for index := range fixtures {
		fixture := isolationTenantFixture{slug: fmt.Sprintf("%s-%d", marker, index)}
		if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, fixture.slug).Scan(&fixture.id); err != nil {
			t.Fatal(err)
		}
		fixtures[index] = fixture
	}
	t.Cleanup(func() { cleanupIsolationFixtures(t, migrator, fixtures) })
	for index := range fixtures {
		fixtures[index], err = seedIsolationTenant(ctx, migrator, fixtures[index], index)
		if err != nil {
			t.Fatal(err)
		}
	}

	for index, own := range fixtures {
		other := fixtures[1-index]
		err := db.WithTenant(ctx, ID(own.id), func(tx pgx.Tx) error {
			var categories, products, balances, movements int64
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM categories`).Scan(&categories); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&products); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_balances`).Scan(&balances); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_movements`).Scan(&movements); err != nil {
				return err
			}
			if categories != 1 || products != 1 || balances != 1 || movements != 1 {
				return fmt.Errorf("tenant %s sees categories=%d products=%d balances=%d movements=%d; want one of each", own.slug, categories, products, balances, movements)
			}

			var knownCategoryRows, knownProductRows, knownBalanceRows, knownMovementRows int64
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM categories WHERE id=$1`, other.categoryID).Scan(&knownCategoryRows); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM products WHERE id=$1`, other.productID).Scan(&knownProductRows); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_balances WHERE product_id=$1`, other.productID).Scan(&knownBalanceRows); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE product_id=$1`, other.productID).Scan(&knownMovementRows); err != nil {
				return err
			}
			if knownCategoryRows != 0 || knownProductRows != 0 || knownBalanceRows != 0 || knownMovementRows != 0 {
				return fmt.Errorf("tenant %s enumerated known IDs from tenant %s: categories=%d products=%d balances=%d movements=%d", own.slug, other.slug, knownCategoryRows, knownProductRows, knownBalanceRows, knownMovementRows)
			}

			var joinedProduct, joinedSKU string
			var joinedBalance int64
			if err := tx.QueryRow(ctx, `SELECT p.name,p.sku,b.quantity FROM products p JOIN stock_balances b ON b.tenant_id=p.tenant_id AND b.product_id=p.id WHERE p.id=$1`, own.productID).Scan(&joinedProduct, &joinedSKU, &joinedBalance); err != nil {
				return err
			}
			if joinedProduct != own.slug || joinedSKU != own.slug || joinedBalance != int64(index+3) {
				return fmt.Errorf("tenant-scoped join returned product=%q sku=%q balance=%d", joinedProduct, joinedSKU, joinedBalance)
			}

			command, err := tx.Exec(ctx, `UPDATE products SET name='cross-tenant-edit' WHERE tenant_id=$1 AND id=$2`, other.id, other.productID)
			if err != nil {
				return err
			}
			if command.RowsAffected() != 0 {
				return fmt.Errorf("tenant %s updated a product belonging to tenant %s", own.slug, other.slug)
			}
			command, err = tx.Exec(ctx, `DELETE FROM categories WHERE tenant_id=$1 AND id=$2`, other.id, other.categoryID)
			if err != nil {
				return err
			}
			if command.RowsAffected() != 0 {
				return fmt.Errorf("tenant %s deleted a category belonging to tenant %s", own.slug, other.slug)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("isolation checks for tenant %s: %v", own.slug, err)
		}
		if err := db.WithTenant(ctx, ID(own.id), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO categories (tenant_id,id,name) VALUES ($1,gen_random_uuid(),$2)`, other.id, "cross-tenant-write")
			return err
		}); err == nil {
			t.Fatalf("tenant %s inserted a category for tenant %s", own.slug, other.slug)
		}
		if err := db.WithTenant(ctx, ID(own.id), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,99)`, other.id, other.locationID, other.productID)
			return err
		}); err == nil {
			t.Fatalf("tenant %s inserted a stock balance for tenant %s", own.slug, other.slug)
		}
	}

	withoutTenant, err := runtimePool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		t.Fatal(err)
	}
	defer withoutTenant.Rollback(ctx)
	var unscopedRows int64
	if err := withoutTenant.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&unscopedRows); err != nil {
		t.Fatal(err)
	}
	if unscopedRows != 0 {
		t.Fatalf("query without tenant context returned %d products", unscopedRows)
	}
}

func seedIsolationTenant(ctx context.Context, migrator *pgxpool.Pool, fixture isolationTenantFixture, index int) (isolationTenantFixture, error) {
	tx, err := migrator.Begin(ctx)
	if err != nil {
		return fixture, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SET LOCAL application_name = 'estoque.`+fixture.id+`'`); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,$2,'BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, fixture.id, fixture.slug); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),$1,$2,'test-only') RETURNING id::STRING`, fixture.slug, fixture.slug+"@example.invalid").Scan(&fixture.userID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, fixture.id, fixture.userID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO categories (tenant_id,id,name) VALUES ($1,gen_random_uuid(),$2) RETURNING id::STRING`, fixture.id, fixture.slug).Scan(&fixture.categoryID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Principal') RETURNING id::STRING`, fixture.id).Scan(&fixture.locationID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,category_id,sale_price) VALUES ($1,gen_random_uuid(),$2,$2,'pt-BR',$3,10.00) RETURNING id::STRING`, fixture.id, fixture.slug, fixture.categoryID).Scan(&fixture.productID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,$4)`, fixture.id, fixture.locationID, fixture.productID, index+3); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (tenant_id,location_id,product_id,movement_type,quantity_delta,reason,idempotency_key,actor_user_id) VALUES ($1,$2,$3,'manual_receipt',1,'fixture',gen_random_uuid(),$4)`, fixture.id, fixture.locationID, fixture.productID, fixture.userID); err != nil {
		return fixture, err
	}
	if err := tx.Commit(ctx); err != nil {
		return fixture, err
	}
	return fixture, nil
}

func cleanupIsolationFixtures(t *testing.T, migrator *pgxpool.Pool, fixtures []isolationTenantFixture) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
fixturesLoop:
	for _, fixture := range fixtures {
		if fixture.id == "" {
			continue
		}
		tx, err := migrator.Begin(ctx)
		if err != nil {
			t.Errorf("begin cleanup for %s: %v", fixture.slug, err)
			continue
		}
		if _, err := tx.Exec(ctx, `SET LOCAL application_name = 'estoque.`+fixture.id+`'`); err != nil {
			_ = tx.Rollback(ctx)
			t.Errorf("set cleanup tenant %s: %v", fixture.slug, err)
			continue
		}
		for _, table := range []string{"stock_movements", "stock_balances", "products", "categories", "stock_locations", "company_settings", "tenant_memberships"} {
			if _, err := tx.Exec(ctx, `DELETE FROM `+table+` WHERE tenant_id=$1`, fixture.id); err != nil {
				_ = tx.Rollback(ctx)
				t.Errorf("cleanup %s for %s: %v", table, fixture.slug, err)
				continue fixturesLoop
			}
		}
		if fixture.userID != "" {
			if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id=$1`, fixture.userID); err != nil {
				_ = tx.Rollback(ctx)
				t.Errorf("cleanup user for %s: %v", fixture.slug, err)
				continue
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM tenants WHERE id=$1`, fixture.id); err != nil {
			_ = tx.Rollback(ctx)
			t.Errorf("cleanup tenant %s: %v", fixture.slug, err)
			continue
		}
		if err := tx.Commit(ctx); err != nil {
			t.Errorf("commit cleanup for %s: %v", fixture.slug, err)
		}
	}
}
