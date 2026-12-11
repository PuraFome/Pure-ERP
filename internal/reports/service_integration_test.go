package reports

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type reportsTestAuthenticator struct {
	principal auth.Principal
}

func (a reportsTestAuthenticator) Authenticate(context.Context, http.Header) (auth.Principal, error) {
	return a.principal, nil
}

func TestReportsDB(t *testing.T) {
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
	runtime, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)

	slug := fmt.Sprintf("reports-test-%d", time.Now().UnixNano())
	var tenantID, userID, locationID, productID, registerID, sessionID, saleID, returnID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	foreignSlug := slug + "-other"
	var foreignTenantID, foreignProductID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, foreignSlug).Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		tx, err := migrator.Begin(cleanupCtx)
		if err != nil {
			t.Errorf("begin foreign cleanup: %v", err)
			return
		}
		if _, err := tx.Exec(cleanupCtx, "SET LOCAL application_name = 'estoque."+foreignTenantID+"'"); err != nil {
			_ = tx.Rollback(cleanupCtx)
			t.Errorf("bind foreign cleanup tenant: %v", err)
			return
		}
		for _, table := range []string{"products", "company_settings"} {
			if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", foreignTenantID); err != nil {
				_ = tx.Rollback(cleanupCtx)
				t.Errorf("cleanup foreign %s: %v", table, err)
				return
			}
		}
		if err := tx.Commit(cleanupCtx); err != nil {
			t.Errorf("commit foreign cleanup: %v", err)
			return
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, foreignTenantID); err != nil {
			t.Errorf("cleanup foreign tenant: %v", err)
		}
	})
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
		for _, table := range []string{"payment_records", "sale_return_items", "sale_returns", "sale_items", "sale_payments", "sales", "cash_sessions", "cash_registers", "stock_movements", "stock_balances", "products", "categories", "stock_locations", "company_settings", "tenant_membership_roles", "tenant_memberships"} {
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
	if err := tx.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Report admin',$1,'test-only') RETURNING id::STRING`, slug+"@example.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Reports test','BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, tenantID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Depósito principal') RETURNING id::STRING`, tenantID).Scan(&locationID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price,low_stock_threshold,public_visible) VALUES ($1,gen_random_uuid(),'=BAD','Café','pt-BR',10.00,5,false) RETURNING id::STRING`, tenantID).Scan(&productID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,2)`, tenantID, locationID, productID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,id,code,name,created_by,updated_by) VALUES ($1,gen_random_uuid(),'CX-01','Principal',$2,$2) RETURNING id::STRING`, tenantID, userID).Scan(&registerID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id,id,register_id,opened_by,opening_float) VALUES ($1,gen_random_uuid(),$2,$3,10000) RETURNING id::STRING`, tenantID, registerID, userID).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO sales (tenant_id,id,session_id,status,fiscal_status,currency_code,currency_scale,total_minor,idempotency_key,request_fingerprint,actor_user_id) VALUES ($1,gen_random_uuid(),$2,'completed','not_required','BRL',2,10000,gen_random_uuid(),$3,$4) RETURNING id::STRING`, tenantID, sessionID, []byte("fingerprint"), userID).Scan(&saleID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sale_items (tenant_id,sale_id,product_id,sku,product_name,quantity,unit_price,line_total_minor) VALUES ($1,$2,$3,'=BAD','Café',1,100.00,10000)`, tenantID, saleID, productID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO sale_returns (tenant_id,id,sale_id,cash_session_id,status,reason,idempotency_key,request_fingerprint,requested_refund_minor,refund_amount_minor,refund_method,actor_user_id,approved_by,refunded_at) VALUES ($1,gen_random_uuid(),$2,$3,'refunded','Produto devolvido',gen_random_uuid(),$4,2000,2000,'cash',$5,$5,now()) RETURNING id::STRING`, tenantID, saleID, sessionID, []byte("return"), userID).Scan(&returnID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sale_return_items (tenant_id,sale_return_id,sale_id,product_id,sku,product_name,quantity_returned,quantity_restockable,quantity_discarded) VALUES ($1,$2,$3,$4,'SKU-RETURN','Café',2,1,1)`, tenantID, returnID, saleID, productID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payment_records (tenant_id,sale_id,sale_return_id,cash_session_id,direction,method,amount_minor,currency_code_snapshot,recorded_by) VALUES ($1,$2,NULL,$3,'collection','pix',10000,'BRL',$4),($1,$2,$5,$3,'refund','cash',2000,'BRL',$4)`, tenantID, saleID, sessionID, userID, returnID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	foreignTx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer foreignTx.Rollback(ctx)
	if _, err := foreignTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+foreignTenantID+"'"); err != nil {
		t.Fatal(err)
	}
	if _, err := foreignTx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Other reports test','BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, foreignTenantID); err != nil {
		t.Fatal(err)
	}
	if err := foreignTx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price) VALUES ($1,gen_random_uuid(),'OTHER-SKU','Other tenant product','pt-BR',99.00) RETURNING id::STRING`, foreignTenantID).Scan(&foreignProductID); err != nil {
		t.Fatal(err)
	}
	if err := foreignTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Read through the runtime role and its tenant-scoped transaction.
	var summary *stockv1.GetDailySummaryResponse
	if err := runtime.WithTenant(ctx, tenant.ID(tenantID), func(reportTx pgx.Tx) error {
		var err error
		summary, err = dailySummary(ctx, reportTx, tenant.ID(tenantID), time.Now().UTC())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if summary.CurrencyCode != "BRL" || summary.CurrencyScale != 2 || summary.GrossMinor != 10000 || summary.RefundedMinor != 2000 || summary.NetMinor != 8000 || summary.CompletedSaleCount != 1 || summary.OpenCashSessionCount != 1 || summary.LowStockCount != 1 || len(summary.LowStockProducts) != 1 || len(summary.Payments) != 1 || summary.Payments[0].Method != "pix" || summary.Payments[0].AmountMinor != 10000 {
		t.Fatalf("unexpected summary: %#v", summary)
	}

	response := httptest.NewRecorder()
	if err := runtime.WithTenant(ctx, tenant.ID(tenantID), func(reportTx pgx.Tx) error {
		return writeExportCSV(ctx, response, reportTx, tenant.ID(tenantID), "products", exportFilter{})
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(response.Body.String(), "\uFEFF") || !strings.Contains(response.Body.String(), "'=BAD") || !strings.Contains(response.Body.String(), "Café") {
		t.Fatalf("product export missing BOM, formula protection, or data: %q", response.Body.String())
	}
	for _, fixture := range []struct {
		tenantID, expectedSKU, hiddenSKU string
	}{
		{tenantID, "'=BAD", "OTHER-SKU"},
		{foreignTenantID, "OTHER-SKU", "'=BAD"},
	} {
		service := &Service{
			identity: reportsTestAuthenticator{principal: auth.Principal{UserID: userID, TenantID: tenant.ID(fixture.tenantID), Roles: []string{"admin"}}},
			db:       runtime,
		}
		request := httptest.NewRequest(http.MethodGet, "/reports/exports/products", nil)
		request.SetPathValue("dataset", "products")
		export := httptest.NewRecorder()
		service.ExportCSV(export, request)
		if export.Code != http.StatusOK || !strings.Contains(export.Body.String(), fixture.expectedSKU) || strings.Contains(export.Body.String(), fixture.hiddenSKU) {
			t.Fatalf("tenant %s product export status=%d expected SKU=%s hidden SKU=%s body=%q", fixture.tenantID, export.Code, fixture.expectedSKU, fixture.hiddenSKU, export.Body.String())
		}
	}

	salesResponse := httptest.NewRecorder()
	if err := runtime.WithTenant(ctx, tenant.ID(tenantID), func(reportTx pgx.Tx) error {
		return writeExportCSV(ctx, salesResponse, reportTx, tenant.ID(tenantID), "sales", exportFilter{method: "pix"})
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(salesResponse.Body.String(), "\uFEFF"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][len(rows[0])-1] != "returns_json" || rows[1][0] != saleID || rows[1][7] != "8000" || rows[1][8] != "pix" {
		t.Fatalf("sales export missing sale, net, payment method or returned items column: %#v", rows)
	}
	var returns []struct {
		Status       string `json:"status"`
		Reason       string `json:"reason"`
		RefundAmount int64  `json:"refund_amount_minor"`
		RefundMethod string `json:"refund_method"`
		Items        []struct {
			Returned    int64 `json:"quantity_returned"`
			Restockable int64 `json:"quantity_restockable"`
			Discarded   int64 `json:"quantity_discarded"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(rows[1][10]), &returns); err != nil {
		t.Fatalf("decode returned items from CSV: %v (%q)", err, rows[1][10])
	}
	if len(returns) != 1 || returns[0].Status != "refunded" || returns[0].Reason != "Produto devolvido" || returns[0].RefundAmount != 2000 || returns[0].RefundMethod != "cash" || len(returns[0].Items) != 1 || returns[0].Items[0].Returned != 2 || returns[0].Items[0].Restockable != 1 || returns[0].Items[0].Discarded != 1 {
		t.Fatalf("sales export missing returned item details: %#v", returns)
	}
	filteredResponse := httptest.NewRecorder()
	if err := runtime.WithTenant(ctx, tenant.ID(tenantID), func(reportTx pgx.Tx) error {
		return writeExportCSV(ctx, filteredResponse, reportTx, tenant.ID(tenantID), "sales", exportFilter{method: "card"})
	}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(filteredResponse.Body.String(), saleID) {
		t.Fatalf("payment filter included a sale paid with pix: %q", filteredResponse.Body.String())
	}
}
