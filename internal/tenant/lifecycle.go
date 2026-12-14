package tenant

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type tenantExport struct {
	Format     string                       `json:"format"`
	ExportedAt time.Time                    `json:"exported_at"`
	Tenant     json.RawMessage              `json:"tenant"`
	Members    []json.RawMessage            `json:"members"`
	Tables     map[string][]json.RawMessage `json:"tables"`
}

var exportExcludedTables = map[string]struct{}{
	"auth_sessions":          {},
	"auth_user_tenant_index": {},
}

var tenantExportTables = []string{
	"tenant_memberships", "invitations", "company_settings", "categories", "products",
	"tenant_membership_roles", "audit_events", "stock_locations", "stock_balances", "stock_movements",
	"cash_registers", "cash_sessions", "cash_movements", "cash_movement_requests", "sales", "sale_items",
	"sale_payments", "sale_returns", "sale_return_items", "payment_records", "catalog_csv_imports", "catalog_requests",
	"sale_fiscal_events", "terms_acceptances", "privacy_cases", "privacy_case_catalog_requests",
}

var exportExcludedFields = map[string][]string{
	"invitations":            {"token_hash"},
	"stock_movements":        {"idempotency_key"},
	"cash_sessions":          {"idempotency_key"},
	"cash_movements":         {"idempotency_key"},
	"cash_movement_requests": {"idempotency_key", "decision_key"},
	"sales":                  {"idempotency_key", "request_fingerprint", "fiscal_lease_token", "fiscal_lease_until"},
	"sale_returns":           {"idempotency_key", "request_fingerprint"},
	"sale_fiscal_events":     {"idempotency_key", "request_fingerprint"},
	"catalog_csv_imports":    {"idempotency_key", "request_fingerprint"},
	"catalog_requests":       {"idempotency_key_hash", "request_fingerprint"},
}

// Export returns a JSON snapshot for one tenant. The caller must use an
// operator connection; every tenant-owned row is still filtered by its ID.
func Export(ctx context.Context, pool *pgxpool.Pool, id ID) ([]byte, error) {
	if _, err := ParseID(string(id)); err != nil {
		return nil, err
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("begin tenant export snapshot: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := bindTenant(tx, ctx, id); err != nil {
		return nil, err
	}
	var result tenantExport
	result.Format = "pure-erp-tenant-export-v1"
	result.ExportedAt = time.Now().UTC()
	if err := tx.QueryRow(ctx, `SELECT to_jsonb(t) FROM tenants AS t WHERE t.id=$1`, string(id)).Scan(&result.Tenant); err != nil {
		return nil, fmt.Errorf("load tenant for export: %w", err)
	}
	result.Members = make([]json.RawMessage, 0)
	memberRows, err := tx.Query(ctx, `SELECT to_jsonb(u)-'password_hash' FROM users AS u JOIN tenant_memberships AS m ON m.user_id=u.id WHERE m.tenant_id=$1 ORDER BY u.email`, string(id))
	if err != nil {
		return nil, fmt.Errorf("load tenant members for export: %w", err)
	}
	for memberRows.Next() {
		var member []byte
		if err := memberRows.Scan(&member); err != nil {
			memberRows.Close()
			return nil, fmt.Errorf("read tenant member for export: %w", err)
		}
		result.Members = append(result.Members, append(json.RawMessage(nil), member...))
	}
	if err := memberRows.Err(); err != nil {
		memberRows.Close()
		return nil, fmt.Errorf("iterate tenant members for export: %w", err)
	}
	memberRows.Close()

	result.Tables = make(map[string][]json.RawMessage, len(tenantExportTables))
	for _, table := range tenantExportTables {
		fields := exportExcludedFields[table]
		if fields == nil {
			fields = []string{}
		}
		query := "SELECT to_jsonb(row_data) - $2::STRING[] FROM " + pgx.Identifier{"public", table}.Sanitize() + " AS row_data WHERE tenant_id=$1"
		rows, err := tx.Query(ctx, query, string(id), fields)
		if err != nil {
			return nil, fmt.Errorf("export tenant table %s: %w", table, err)
		}
		records := make([]json.RawMessage, 0)
		for rows.Next() {
			var record []byte
			if err := rows.Scan(&record); err != nil {
				rows.Close()
				return nil, fmt.Errorf("read tenant table %s: %w", table, err)
			}
			records = append(records, append(json.RawMessage(nil), record...))
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("iterate tenant table %s: %w", table, err)
		}
		rows.Close()
		sort.Slice(records, func(i, j int) bool { return string(records[i]) < string(records[j]) })
		result.Tables[table] = records
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("finish tenant export snapshot: %w", err)
	}
	content, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode tenant export: %w", err)
	}
	return append(content, '\n'), nil
}

// Close changes the selected tenant to closing and revokes its live sessions.
// It preserves all tenant data for the retention-approved export and purge step.
func Close(ctx context.Context, pool *pgxpool.Pool, id ID) error {
	if _, err := ParseID(string(id)); err != nil {
		return err
	}
	return Wrap(pool).WithTenant(ctx, id, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM tenants WHERE id=$1 FOR UPDATE`, string(id)).Scan(&status); err != nil {
			return fmt.Errorf("load tenant for closure: %w", err)
		}
		if status != "active" && status != "suspended" && status != "closing" {
			return fmt.Errorf("cannot close tenant in %q state", status)
		}
		if status != "closing" {
			if _, err := tx.Exec(ctx, `UPDATE tenants SET status='closing' WHERE id=$1`, string(id)); err != nil {
				return fmt.Errorf("mark tenant as closing: %w", err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'system','tenant',$1,'tenant.closing',gen_random_uuid()::STRING,'{}'::JSONB)`, string(id)); err != nil {
				return fmt.Errorf("audit tenant closure: %w", err)
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE auth_sessions SET revoked_at=now() WHERE tenant_id=$1 AND revoked_at IS NULL`, string(id)); err != nil {
			return fmt.Errorf("revoke tenant sessions: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE auth_login_challenges SET consumed_at=now() WHERE selected_tenant_id=$1 AND consumed_at IS NULL`, string(id)); err != nil {
			return fmt.Errorf("invalidate tenant login challenges: %w", err)
		}
		return nil
	})
}

func bindTenant(tx pgx.Tx, ctx context.Context, id ID) error {
	if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+string(id)+"'"); err != nil {
		return fmt.Errorf("bind tenant lifecycle context: %w", err)
	}
	return nil
}
