package tenant

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var tenantExportSensitiveColumn = regexp.MustCompile(`(?i)(password|token|secret|credential|idempotency|fingerprint|lease|hash|(^|_)key($|_))`)

func TestTenantExportInventoryCoversTenantScopedTables(t *testing.T) {
	included := make(map[string]struct{}, len(tenantExportTables))
	for _, table := range tenantExportTables {
		included[table] = struct{}{}
	}
	for _, table := range tenantRLSTables {
		if _, ok := included[table]; ok {
			continue
		}
		if _, excluded := exportExcludedTables[table]; !excluded {
			t.Errorf("tenant table %s is neither exported nor explicitly excluded", table)
		}
	}
}

func TestTenantExportSensitiveColumnsAreRedactedDB(t *testing.T) {
	migratorURL := os.Getenv("MIGRATOR_DATABASE_URL")
	if migratorURL == "" {
		t.Skip("MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	for _, table := range tenantExportTables {
		rows, err := db.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 ORDER BY ordinal_position`, table)
		if err != nil {
			t.Fatalf("read columns for %s: %v", table, err)
		}
		for rows.Next() {
			var column string
			if err := rows.Scan(&column); err != nil {
				rows.Close()
				t.Fatalf("scan columns for %s: %v", table, err)
			}
			if tenantExportSensitiveColumn.MatchString(column) && !containsString(exportExcludedFields[table], column) {
				t.Errorf("sensitive export field %s.%s is not explicitly redacted", table, column)
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			t.Fatalf("iterate columns for %s: %v", table, err)
		}
		rows.Close()
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) {
			return true
		}
	}
	return false
}

func TestTenantLifecycleExportAndCloseIsolationDB(t *testing.T) {
	migratorURL := os.Getenv("MIGRATOR_DATABASE_URL")
	if migratorURL == "" {
		t.Skip("MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	config.MaxConns = 2
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	marker := fmt.Sprintf("tenant-lifecycle-%d", time.Now().UnixNano())
	fixtures := []isolationTenantFixture{{slug: marker + "-a"}, {slug: marker + "-b"}}
	for index := range fixtures {
		if err := db.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, fixtures[index].slug).Scan(&fixtures[index].id); err != nil {
			t.Fatal(err)
		}
		fixtures[index], err = seedIsolationTenant(ctx, db, fixtures[index], index)
		if err != nil {
			t.Fatal(err)
		}
	}
	sessionHashes := make([][32]byte, 2)
	challengeHashes := make([][32]byte, 2)
	for index, fixture := range fixtures {
		sessionHashes[index] = sha256.Sum256([]byte(marker + " session " + fixture.slug))
		challengeHashes[index] = sha256.Sum256([]byte(marker + " challenge " + fixture.slug))
		if _, err := db.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','totp',$3)`, fixture.userID, sessionHashes[index][:], fixture.id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `INSERT INTO auth_login_challenges (id,user_id,token_hash,expires_at,selected_tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '10 minutes',$3)`, fixture.userID, challengeHashes[index][:], fixture.id); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		for _, fixture := range fixtures {
			if fixture.id != "" {
				if _, err := db.Exec(context.Background(), `DELETE FROM auth_sessions WHERE tenant_id=$1`, fixture.id); err != nil {
					t.Errorf("clean up tenant sessions: %v", err)
				}
				if _, err := db.Exec(context.Background(), `DELETE FROM auth_login_challenges WHERE selected_tenant_id=$1`, fixture.id); err != nil {
					t.Errorf("clean up tenant login challenges: %v", err)
				}
			}
		}
		cleanupIsolationFixtures(t, db, fixtures)
	})

	foreignCounts := make(map[string]int64, len(tenantRLSTables))
	for _, table := range tenantRLSTables {
		query := `SELECT count(*) FROM ` + pgx.Identifier{"public", table}.Sanitize() + ` WHERE tenant_id=$1`
		var count int64
		if err := db.QueryRow(ctx, query, fixtures[1].id).Scan(&count); err != nil {
			t.Fatalf("count tenant B rows in %s: %v", table, err)
		}
		foreignCounts[table] = count
	}

	export, err := Export(ctx, db, ID(fixtures[0].id))
	if err != nil {
		t.Fatalf("export tenant A: %v", err)
	}
	if !strings.Contains(string(export), fixtures[0].slug) || strings.Contains(string(export), fixtures[1].slug) {
		t.Fatalf("tenant export must include tenant A and exclude tenant B: %s", export)
	}
	var exported struct {
		Tables map[string][]map[string]any `json:"tables"`
	}
	if err := json.Unmarshal(export, &exported); err != nil {
		t.Fatalf("decode tenant export: %v", err)
	}
	products := exported.Tables["products"]
	if len(products) != 1 || products[0] == nil || products[0]["sku"] != fixtures[0].slug || products[0]["name"] != fixtures[0].slug {
		t.Fatalf("tenant export products=%v; want tenant A's actual product row", products)
	}
	for _, secret := range []string{"password_hash", "token_hash", "secret_encrypted", "idempotency_key", "fiscal_lease_token", "fiscal_lease_until", "auth_sessions", "auth_user_tenant_index"} {
		if strings.Contains(string(export), secret) {
			t.Errorf("tenant export includes excluded credential field or table %q", secret)
		}
	}

	if err := Close(ctx, db, ID(fixtures[0].id)); err != nil {
		t.Fatalf("close tenant A: %v", err)
	}
	var statusA, statusB string
	if err := db.QueryRow(ctx, `SELECT status FROM tenants WHERE id=$1`, fixtures[0].id).Scan(&statusA); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT status FROM tenants WHERE id=$1`, fixtures[1].id).Scan(&statusB); err != nil {
		t.Fatal(err)
	}
	if statusA != "closing" || statusB != "active" {
		t.Fatalf("closing tenant A changed statuses A=%q B=%q; want closing/active", statusA, statusB)
	}
	for index, fixture := range fixtures {
		var revoked bool
		if err := db.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM auth_sessions WHERE token_hash=$1`, sessionHashes[index][:]).Scan(&revoked); err != nil {
			t.Fatal(err)
		}
		if revoked != (index == 0) {
			t.Errorf("tenant %s session revoked=%v; want %v", fixture.slug, revoked, index == 0)
		}
		var challengeConsumed bool
		if err := db.QueryRow(ctx, `SELECT consumed_at IS NOT NULL FROM auth_login_challenges WHERE token_hash=$1`, challengeHashes[index][:]).Scan(&challengeConsumed); err != nil {
			t.Fatal(err)
		}
		if challengeConsumed != (index == 0) {
			t.Errorf("tenant %s pending login challenge consumed=%v; want %v", fixture.slug, challengeConsumed, index == 0)
		}
	}
	for table, want := range foreignCounts {
		var got int64
		query := `SELECT count(*) FROM ` + pgx.Identifier{"public", table}.Sanitize() + ` WHERE tenant_id=$1`
		if err := db.QueryRow(ctx, query, fixtures[1].id).Scan(&got); err != nil {
			t.Fatalf("recount tenant B rows in %s: %v", table, err)
		}
		if got != want {
			t.Errorf("closing tenant A changed tenant B row count in %s from %d to %d", table, want, got)
		}
	}
}
