package tenant

import (
	"context"
	"crypto/sha256"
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
	registerID, sessionID, saleID, returnID             string
}

var tenantRLSTables = []string{
	"tenant_memberships", "invitations", "company_settings", "categories", "products",
	"tenant_membership_roles", "audit_events", "stock_locations", "stock_balances", "stock_movements",
	"cash_registers", "cash_sessions", "cash_movements", "cash_movement_requests", "sales", "sale_items",
	"sale_payments", "sale_returns", "sale_return_items", "payment_records", "catalog_csv_imports", "catalog_requests",
	"sale_fiscal_events", "terms_acceptances", "privacy_cases", "privacy_case_catalog_requests",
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

func TestRuntimeRoleCannotBypassTenantRLSDB(t *testing.T) {
	auditURL := os.Getenv("AUDIT_DATABASE_URL")
	if auditURL == "" {
		t.Skip("AUDIT_DATABASE_URL required for CockroachDB role audit")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(auditURL)
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = 1
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(ctx); err != nil {
		t.Fatalf("connect with the role-audit identity: %v", err)
	}

	type roleInfo struct {
		options  string
		memberOf []string
	}
	roles := make(map[string]roleInfo)
	rows, err := db.Query(ctx, `SELECT username, options::STRING, member_of::STRING FROM [SHOW ROLES]`)
	if err != nil {
		t.Fatalf("inspect CockroachDB roles: %v", err)
	}
	for rows.Next() {
		var username, options, memberOf string
		if err := rows.Scan(&username, &options, &memberOf); err != nil {
			rows.Close()
			t.Fatalf("read CockroachDB role: %v", err)
		}
		roles[strings.ToLower(username)] = roleInfo{
			options:  options,
			memberOf: parseCockroachStringArray(memberOf),
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate CockroachDB roles: %v", err)
	}
	rows.Close()
	runtimeRole, exists := roles["runtime"]
	if !exists {
		t.Fatal("CockroachDB role runtime does not exist")
	}
	for _, option := range parseCockroachStringArray(runtimeRole.options) {
		for _, privilegedOption := range []string{"ADMIN", "SUPERUSER", "BYPASSRLS"} {
			if strings.EqualFold(option, privilegedOption) {
				t.Errorf("runtime has privileged role option %q", option)
			}
		}
	}

	var reachesAdmin func(string, map[string]bool) bool
	reachesAdmin = func(role string, visited map[string]bool) bool {
		role = strings.ToLower(role)
		if role == "admin" || role == "root" {
			return true
		}
		if visited[role] {
			return false
		}
		visited[role] = true
		for _, parent := range roles[role].memberOf {
			if reachesAdmin(parent, visited) {
				return true
			}
		}
		return false
	}
	if reachesAdmin("runtime", make(map[string]bool)) {
		t.Errorf("runtime inherits CockroachDB administrative role through memberships: %+v", runtimeRole.memberOf)
	}

	rows, err = db.Query(ctx, `SELECT table_name, owner FROM [SHOW TABLES FROM pure_erp.public] WHERE type = 'table'`)
	if err != nil {
		t.Fatalf("inspect public table owners: %v", err)
	}
	tableCount := 0
	for rows.Next() {
		var tableName, owner string
		if err := rows.Scan(&tableName, &owner); err != nil {
			rows.Close()
			t.Fatalf("read public table owner: %v", err)
		}
		tableCount++
		if strings.EqualFold(owner, "runtime") {
			t.Errorf("runtime owns public table %s and could bypass row policies", tableName)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate public table owners: %v", err)
	}
	rows.Close()
	if tableCount == 0 {
		t.Fatal("role audit found no public tables to check")
	}

	for _, query := range []struct {
		name string
		stmt string
	}{
		{name: "database pure_erp", stmt: `SELECT owner FROM [SHOW DATABASES] WHERE database_name = 'pure_erp'`},
		{name: "public schema", stmt: `SELECT owner FROM [SHOW SCHEMAS FROM pure_erp] WHERE schema_name = 'public'`},
	} {
		var owner string
		if err := db.QueryRow(ctx, query.stmt).Scan(&owner); err != nil {
			t.Fatalf("inspect %s owner: %v", query.name, err)
		}
		if strings.EqualFold(owner, "runtime") {
			t.Errorf("runtime owns %s", query.name)
		}
	}
}

func parseCockroachStringArray(value string) []string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "{")
	value = strings.TrimSuffix(value, "}")
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	for i := range parts {
		parts[i] = strings.Trim(strings.TrimSpace(parts[i]), `"`)
	}
	return parts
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
			for _, table := range tenantRLSTables {
				expectedRows := int64(1)
				if table == "payment_records" {
					expectedRows = 2
				}
				var ownRows, otherRows int64
				query := "SELECT count(*) FROM " + pgx.Identifier{"public", table}.Sanitize() + " WHERE tenant_id=$1"
				if err := tx.QueryRow(ctx, query, own.id).Scan(&ownRows); err != nil {
					return fmt.Errorf("read own rows from %s: %w", table, err)
				}
				if err := tx.QueryRow(ctx, query, other.id).Scan(&otherRows); err != nil {
					return fmt.Errorf("probe foreign tenant rows in %s: %w", table, err)
				}
				if ownRows != expectedRows || otherRows != 0 {
					return fmt.Errorf("tenant %s sees %d own and %d foreign rows in %s; want %d and 0", own.slug, ownRows, otherRows, table, expectedRows)
				}
			}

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
	termsHash := sha256.Sum256([]byte("accepted terms for " + fixture.slug))
	if _, err := tx.Exec(ctx, `INSERT INTO terms_acceptances (tenant_id,user_id,terms_version,locale,channel,document_sha256) VALUES ($1,$2,'v1','pt-BR','web',$3)`, fixture.id, fixture.userID, termsHash[:]); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, fixture.id, fixture.userID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO invitations (tenant_id,id,email,role_code,token_hash,expires_at,invited_by) VALUES ($1,gen_random_uuid(),$2,'sales',$3,now()+INTERVAL '1 hour',$4)`, fixture.id, "invite-"+fixture.slug+"@example.invalid", []byte(fixture.slug), fixture.userID); err != nil {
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
	if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id) VALUES ($1,gen_random_uuid(),'user',$2,'product',$3,'created',$4)`, fixture.id, fixture.userID, fixture.productID, fixture.slug); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,$4)`, fixture.id, fixture.locationID, fixture.productID, index+3); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (tenant_id,location_id,product_id,movement_type,quantity_delta,reason,idempotency_key,actor_user_id) VALUES ($1,$2,$3,'manual_receipt',1,'fixture',gen_random_uuid(),$4)`, fixture.id, fixture.locationID, fixture.productID, fixture.userID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,id,code,name,created_by,updated_by) VALUES ($1,gen_random_uuid(),'CX-01','Principal',$2,$2) RETURNING id::STRING`, fixture.id, fixture.userID).Scan(&fixture.registerID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id,id,register_id,opened_by,opening_float) VALUES ($1,gen_random_uuid(),$2,$3,1000) RETURNING id::STRING`, fixture.id, fixture.registerID, fixture.userID).Scan(&fixture.sessionID); err != nil {
		return fixture, err
	}
	var cashMovementID string
	if err := tx.QueryRow(ctx, `INSERT INTO cash_movements (tenant_id,id,session_id,movement_type,amount,expected_cash_after,reason,idempotency_key,actor_user_id) VALUES ($1,gen_random_uuid(),$2,'supply',100,1100,'fixture movement',gen_random_uuid(),$3) RETURNING id::STRING`, fixture.id, fixture.sessionID, fixture.userID).Scan(&cashMovementID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO cash_movement_requests (tenant_id,id,session_id,movement_type,amount,reason,idempotency_key,requested_by,status,decided_by,decision_key,decided_at,movement_id) VALUES ($1,gen_random_uuid(),$2,'supply',100,'fixture request',gen_random_uuid(),$3,'approved',$3,gen_random_uuid(),now(),$4)`, fixture.id, fixture.sessionID, fixture.userID, cashMovementID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO sales (tenant_id,id,session_id,status,fiscal_status,currency_code,currency_scale,total_minor,idempotency_key,request_fingerprint,actor_user_id) VALUES ($1,gen_random_uuid(),$2,'completed','issued','BRL',2,1000,gen_random_uuid(),$3,$4) RETURNING id::STRING`, fixture.id, fixture.sessionID, []byte("sale-"+fixture.slug), fixture.userID).Scan(&fixture.saleID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sale_fiscal_events (tenant_id,sale_id,idempotency_key,request_fingerprint,result_status,external_reference,protocol,total_minor) VALUES ($1,$2,gen_random_uuid(),$3,'issued','35260712ABC34501DE35650010000000011000000017','12345678901234567',1000)`, fixture.id, fixture.saleID, []byte("fiscal-"+fixture.slug)); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sale_items (tenant_id,sale_id,product_id,sku,product_name,quantity,unit_price,line_total_minor) VALUES ($1,$2,$3,$4,$4,1,10.00,1000)`, fixture.id, fixture.saleID, fixture.productID, fixture.slug); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sale_payments (tenant_id,sale_id,payment_index,method,amount_minor) VALUES ($1,$2,0,'cash',1000)`, fixture.id, fixture.saleID); err != nil {
		return fixture, err
	}
	if err := tx.QueryRow(ctx, `INSERT INTO sale_returns (tenant_id,id,sale_id,cash_session_id,status,reason,idempotency_key,request_fingerprint,requested_refund_minor,refund_amount_minor,refund_method,actor_user_id,approved_by,refunded_at) VALUES ($1,gen_random_uuid(),$2,$3,'refunded','fixture return',gen_random_uuid(),$4,1000,1000,'cash',$5,$5,now()) RETURNING id::STRING`, fixture.id, fixture.saleID, fixture.sessionID, []byte("return-"+fixture.slug), fixture.userID).Scan(&fixture.returnID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sale_return_items (tenant_id,sale_return_id,sale_id,product_id,sku,product_name,quantity_returned,quantity_restockable,quantity_discarded) VALUES ($1,$2,$3,$4,$5,$5,1,1,0)`, fixture.id, fixture.returnID, fixture.saleID, fixture.productID, fixture.slug); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payment_records (tenant_id,sale_id,cash_session_id,direction,method,amount_minor,currency_code_snapshot,recorded_by) VALUES ($1,$2,$3,'collection','cash',1000,'BRL',$4)`, fixture.id, fixture.saleID, fixture.sessionID, fixture.userID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payment_records (tenant_id,sale_id,sale_return_id,cash_session_id,direction,method,amount_minor,currency_code_snapshot,recorded_by) VALUES ($1,$2,$3,$4,'refund','cash',1000,'BRL',$5)`, fixture.id, fixture.saleID, fixture.returnID, fixture.sessionID, fixture.userID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO catalog_csv_imports (tenant_id,idempotency_key,request_fingerprint,product_count,opening_movement_count,actor_user_id) VALUES ($1,gen_random_uuid(),$2,1,1,$3)`, fixture.id, []byte("import-"+fixture.slug), fixture.userID); err != nil {
		return fixture, err
	}
	var catalogRequestID string
	if err := tx.QueryRow(ctx, `INSERT INTO catalog_requests (tenant_id,id,product_id,quantity,customer_name,contact,notice_version,request_retention_days,retention_until,idempotency_key_hash,request_fingerprint) VALUES ($1,gen_random_uuid(),$2,1,'Fixture customer','fixture@example.invalid','v1',30,now()+INTERVAL '30 days',$3,$4) RETURNING id::STRING`, fixture.id, fixture.productID, []byte("request-key-"+fixture.slug), []byte("request-fingerprint-"+fixture.slug)).Scan(&catalogRequestID); err != nil {
		return fixture, err
	}
	var privacyCaseID string
	if err := tx.QueryRow(ctx, `INSERT INTO privacy_cases (tenant_id,right_type,created_by) VALUES ($1,'access',$2) RETURNING id::STRING`, fixture.id, fixture.userID).Scan(&privacyCaseID); err != nil {
		return fixture, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO privacy_case_catalog_requests (tenant_id,privacy_case_id,catalog_request_id) VALUES ($1,$2,$3)`, fixture.id, privacyCaseID, catalogRequestID); err != nil {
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
	for _, fixture := range fixtures {
		if fixture.id == "" {
			continue
		}
		if err := Wrap(migrator).WithTenant(ctx, ID(fixture.id), func(tx pgx.Tx) error {
			for _, table := range []string{
				"sale_return_items", "payment_records", "sale_returns", "sale_fiscal_events", "sale_payments", "sale_items", "sales",
				"cash_movement_requests", "cash_movements", "cash_sessions", "cash_registers",
				"stock_movements", "stock_balances", "privacy_case_catalog_requests", "privacy_cases", "terms_acceptances", "catalog_requests", "products", "categories", "stock_locations",
				"catalog_csv_imports", "audit_events", "invitations", "tenant_membership_roles",
				"company_settings", "tenant_memberships",
			} {
				if _, err := tx.Exec(ctx, `DELETE FROM `+table+` WHERE tenant_id=$1`, fixture.id); err != nil {
					return fmt.Errorf("cleanup %s: %w", table, err)
				}
			}
			if fixture.userID != "" {
				if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id=$1`, fixture.userID); err != nil {
					return fmt.Errorf("cleanup user: %w", err)
				}
			}
			if _, err := tx.Exec(ctx, `DELETE FROM tenants WHERE id=$1`, fixture.id); err != nil {
				return fmt.Errorf("cleanup tenant: %w", err)
			}
			return nil
		}); err != nil {
			t.Errorf("cleanup tenant %s transaction: %v", fixture.slug, err)
		}
	}
}
