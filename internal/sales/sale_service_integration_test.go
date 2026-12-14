package sales

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSaleCompleteDB(t *testing.T) {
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
	defer migrator.Close()
	db, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var tenantID, foreignTenantID, sellerID, registerID, sessionID, locationID, productID string
	slug := fmt.Sprintf("sale-test-%d", time.Now().UnixNano())
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug+"-other").Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, "SET application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanupCancel()
		for _, table := range []string{"payment_records", "sale_return_items", "sale_returns", "sale_fiscal_events", "sale_payments", "sale_items", "stock_movements", "sales", "audit_events", "stock_balances", "products", "cash_sessions", "cash_registers", "stock_locations", "company_settings", "tenant_membership_roles", "tenant_memberships"} {
			if _, err := migrator.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id = $1", tenantID); err != nil {
				t.Errorf("cleanup %s: %v", table, err)
			}
		}
		if sellerID != "" {
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, sellerID); err != nil {
				t.Errorf("cleanup user: %v", err)
			}
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
			t.Errorf("cleanup tenant: %v", err)
		}
		if _, err := migrator.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, foreignTenantID); err != nil {
			t.Errorf("cleanup foreign tenant: %v", err)
		}
	}()

	email := fmt.Sprintf("seller-%s@example.invalid", slug)
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Seller',$1,'test-only') RETURNING id::STRING`, email).Scan(&sellerID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, sellerID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'sales')`, tenantID, sellerID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantID, sellerID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Test','BR','SP','pt-BR','BRL','America/Sao_Paulo',true)`, tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Main') RETURNING id::STRING`, tenantID).Scan(&locationID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,code,name,created_by,updated_by) VALUES ($1,'CX-TEST','Test',$2,$2) RETURNING id::STRING`, tenantID, sellerID).Scan(&registerID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id,register_id,opened_by,opening_float) VALUES ($1,$2,$3,1000) RETURNING id::STRING`, tenantID, registerID, sellerID).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price,ncm_code,cfop_code,tax_situation_code,tax_origin,pis_tax_situation_code,cofins_tax_situation_code) VALUES ($1,gen_random_uuid(),'TEST-1','Test product','pt-BR',10.50,'12345678','5102','102',0,'01','49') RETURNING id::STRING`, tenantID).Scan(&productID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,5)`, tenantID, locationID, productID); err != nil {
		t.Fatal(err)
	}

	principal := auth.Principal{UserID: sellerID, TenantID: tenant.ID(tenantID), Roles: []string{"sales"}}
	store := saleDB{db: db}
	items := []SaleItem{{ProductID: productID, Quantity: 2}}
	prices := []PriceConfirmation{{ProductID: productID, UnitPrice: "10.50"}}
	payments := []Payment{{Method: PaymentCash, Amount: 2100}}
	key := "11111111-1111-4111-8111-111111111111"
	sale, replayed, err := store.Complete(ctx, principal, sessionID, key, items, prices, "BRL", payments)
	if err != nil || replayed || sale == nil || sale.TotalMinor != 2100 || sale.FiscalStatus != "pending" || len(sale.Items) != 1 || len(sale.Payments) != 1 {
		t.Fatalf("sale=%#v replayed=%v err=%v", sale, replayed, err)
	}
	foreignPrincipal := auth.Principal{UserID: sellerID, TenantID: tenant.ID(foreignTenantID), Roles: []string{"sales"}}
	if _, _, err := store.Complete(ctx, foreignPrincipal, sessionID, "abababab-abab-4bab-8bab-abababababab", items, prices, "BRL", payments); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("cross-tenant sale using foreign session returned %v, want no matching session", err)
	}
	var initialBalance, initialCashSales, initialLedgerCount, initialSaleCount int64
	if err := migrator.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&initialBalance); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT cash_sales FROM cash_sessions WHERE tenant_id=$1 AND id=$2`, tenantID, sessionID).Scan(&initialCashSales); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2 AND movement_type='sale'`, tenantID, productID).Scan(&initialLedgerCount); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM sales WHERE tenant_id=$1 AND session_id=$2`, tenantID, sessionID).Scan(&initialSaleCount); err != nil {
		t.Fatal(err)
	}
	if initialBalance != 3 || initialCashSales != 2100 || initialLedgerCount != 1 || initialSaleCount != 1 {
		t.Fatalf("cross-tenant sale changed owner data: balance=%d cash sales=%d ledger=%d sales=%d", initialBalance, initialCashSales, initialLedgerCount, initialSaleCount)
	}
	workerStore := fiscalWorkerDB{sales: store}
	readinessCode, err := workerStore.FiscalReadinessError(ctx, principal.TenantID, sale.Id)
	if err != nil || readinessCode != "fiscal_profile_incomplete" {
		t.Fatalf("incomplete profile readiness code=%q err=%v", readinessCode, err)
	}
	if _, err := migrator.Exec(ctx, `UPDATE company_settings SET tax_id='12ABC34501DE35',state_registration='123',tax_regime='1',address_street='Rua A',address_number='1',address_district='Centro',address_city='São Paulo',municipality_code='3550308',postal_code='01001000',fiscal_state='SP',nfce_series='1',nfce_environment=2 WHERE tenant_id=$1`, tenantID); err != nil {
		t.Fatal(err)
	}
	readinessCode, err = workerStore.FiscalReadinessError(ctx, principal.TenantID, sale.Id)
	if err != nil || readinessCode != "fiscal_emitter_unconfigured" {
		t.Fatalf("complete sale snapshot readiness code=%q err=%v", readinessCode, err)
	}
	if _, err := migrator.Exec(ctx, `UPDATE products SET ncm_code='87654321',cfop_code='6102',tax_situation_code='500',tax_origin=1,pis_tax_situation_code='02',cofins_tax_situation_code='50' WHERE tenant_id=$1 AND id=$2`, tenantID, productID); err != nil {
		t.Fatal(err)
	}
	readinessCode, err = workerStore.FiscalReadinessError(ctx, principal.TenantID, sale.Id)
	if err != nil || readinessCode != "fiscal_emitter_unconfigured" {
		t.Fatalf("editing product changed sale readiness code=%q err=%v", readinessCode, err)
	}
	var ncmSnapshot, cfopSnapshot, taxSnapshot, pisSnapshot, cofinsSnapshot string
	var originSnapshot int32
	if err := migrator.QueryRow(ctx, `SELECT ncm_code,cfop_code,tax_situation_code,tax_origin,pis_tax_situation_code,cofins_tax_situation_code FROM sale_items WHERE tenant_id=$1 AND sale_id=$2 AND product_id=$3`, tenantID, sale.Id, productID).Scan(&ncmSnapshot, &cfopSnapshot, &taxSnapshot, &originSnapshot, &pisSnapshot, &cofinsSnapshot); err != nil {
		t.Fatal(err)
	}
	if ncmSnapshot != "12345678" || cfopSnapshot != "5102" || taxSnapshot != "102" || originSnapshot != 0 || pisSnapshot != "01" || cofinsSnapshot != "49" {
		t.Fatalf("sale fiscal snapshot changed with product: ncm=%q cfop=%q tax=%q origin=%d pis=%q cofins=%q", ncmSnapshot, cfopSnapshot, taxSnapshot, originSnapshot, pisSnapshot, cofinsSnapshot)
	}
	replayedSale, replayed, err := store.Complete(ctx, principal, sessionID, key, items, prices, "BRL", payments)
	if err != nil || !replayed || replayedSale.Id != sale.Id {
		t.Fatalf("replay=%#v replayed=%v err=%v", replayedSale, replayed, err)
	}
	if _, _, err := store.Complete(ctx, principal, sessionID, key, []SaleItem{{ProductID: productID, Quantity: 1}}, prices, "BRL", []Payment{{Method: PaymentCash, Amount: 1050}}); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("idempotency mismatch error=%v", err)
	}
	if _, _, err := store.Complete(ctx, principal, sessionID, key, items, prices, "USD", payments); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("idempotency currency mismatch error=%v", err)
	}
	if _, err := (cashSessionDB{db: db}).Close(ctx, principal.TenantID, sellerID, sessionID, 3100); !errors.Is(err, ErrFiscalDocumentsPending) {
		t.Fatalf("close with pending fiscal doc=%v", err)
	}
	type fiscalClaimAttempt struct {
		item *fiscalWorkItem
		err  error
	}
	claimResults := make(chan fiscalClaimAttempt, 2)
	for range 2 {
		go func() {
			item, err := store.ClaimNextFiscalSale(ctx, principal.TenantID, 30*time.Second)
			claimResults <- fiscalClaimAttempt{item: item, err: err}
		}()
	}
	var work *fiscalWorkItem
	claimWinners := 0
	for range 2 {
		attempt := <-claimResults
		if attempt.err != nil {
			t.Fatalf("concurrent fiscal claim: %v", attempt.err)
		}
		if attempt.item != nil {
			work = attempt.item
			claimWinners++
		}
	}
	if claimWinners != 1 || work.SaleID != sale.Id || work.IdempotencyKey != sale.Id || work.LeaseToken == "" || work.TotalMinor != sale.TotalMinor || work.Attempt != 1 {
		if claimWinners == 0 {
			work = claimFiscalSaleEventually(t, store, ctx, principal.TenantID)
			claimWinners = 1
		}
	}
	if claimWinners != 1 || work.SaleID != sale.Id || work.IdempotencyKey != sale.Id || work.LeaseToken == "" || work.TotalMinor != sale.TotalMinor || work.Attempt != 1 {
		t.Fatalf("claim winners=%d fiscal work=%#v", claimWinners, work)
	}
	staleLeaseToken := work.LeaseToken
	if foreignWork, err := store.ClaimNextFiscalSale(ctx, tenant.ID(foreignTenantID), 30*time.Second); err != nil || foreignWork != nil {
		t.Fatalf("foreign tenant claim=%#v err=%v", foreignWork, err)
	}
	if err := store.RescheduleFiscalSale(ctx, tenant.ID(foreignTenantID), sale.Id, work.LeaseToken, "cross_tenant", time.Minute); !errors.Is(err, ErrFiscalWorkNotLeased) {
		t.Fatalf("foreign tenant reschedule=%v", err)
	}
	if _, err := migrator.Exec(ctx, `UPDATE sales SET fiscal_lease_until=now()-INTERVAL '1 second' WHERE tenant_id=$1 AND id=$2`, tenantID, sale.Id); err != nil {
		t.Fatal(err)
	}
	work = claimFiscalSaleEventually(t, store, ctx, principal.TenantID)
	if work.Attempt != 2 {
		t.Fatalf("claim after lease expiry=%#v", work)
	}
	if err := store.MarkFiscalIssueStarted(ctx, tenant.ID(foreignTenantID), sale.Id, work.LeaseToken); !errors.Is(err, ErrFiscalWorkNotLeased) {
		t.Fatalf("foreign tenant issue marker=%v", err)
	}
	if err := store.MarkFiscalIssueStarted(ctx, principal.TenantID, sale.Id, work.LeaseToken); err != nil {
		t.Fatalf("mark fiscal issue started: %v", err)
	}
	if err := store.MarkFiscalIssueStarted(ctx, principal.TenantID, sale.Id, work.LeaseToken); !errors.Is(err, ErrFiscalWorkNotLeased) {
		t.Fatalf("duplicate issue marker=%v, want ErrFiscalWorkNotLeased", err)
	}
	if err := store.RescheduleFiscalSale(ctx, principal.TenantID, sale.Id, staleLeaseToken, "stale_worker", time.Minute); !errors.Is(err, ErrFiscalWorkNotLeased) {
		t.Fatalf("expired worker reschedule=%v", err)
	}
	if err := store.RescheduleFiscalSale(ctx, principal.TenantID, sale.Id, work.LeaseToken, "provider_timeout", time.Hour); err != nil {
		t.Fatalf("reschedule fiscal work: %v", err)
	}
	if err := store.RescheduleFiscalSale(ctx, principal.TenantID, sale.Id, work.LeaseToken, "provider_timeout", time.Hour); !errors.Is(err, ErrFiscalWorkNotLeased) {
		t.Fatalf("reschedule unleased fiscal work=%v", err)
	}
	if err := store.RescheduleFiscalSale(ctx, principal.TenantID, sale.Id, work.LeaseToken, "contains pii!", time.Minute); !errors.Is(err, ErrInvalidFiscalRetry) {
		t.Fatalf("invalid fiscal retry code=%v", err)
	}
	if _, err := migrator.Exec(ctx, `UPDATE sales SET fiscal_next_attempt_at=now()-INTERVAL '1 second' WHERE tenant_id=$1 AND id=$2`, tenantID, sale.Id); err != nil {
		t.Fatal(err)
	}
	work = claimFiscalSaleEventually(t, store, ctx, principal.TenantID)
	if work.Attempt != 3 || !work.IssueStarted {
		t.Fatalf("reclaimed fiscal work=%#v", work)
	}
	fiscalStore := fiscalResultDB{db: db}
	if _, _, err := fiscalStore.Apply(ctx, principal.TenantID, sale.Id, fiscalResponse{
		IdempotencyKey: "12121212-1212-4212-8212-121212121212", LeaseToken: staleLeaseToken, Status: "rejected", ResponseCode: "539",
	}); !errors.Is(err, ErrFiscalWorkNotLeased) {
		t.Fatalf("stale worker result=%v", err)
	}
	rejected, replayed, err := fiscalStore.Apply(ctx, principal.TenantID, sale.Id, fiscalResponse{
		IdempotencyKey: "33333333-3333-4333-8333-333333333333", LeaseToken: work.LeaseToken, Status: "rejected", ResponseCode: "539",
	})
	if err != nil || replayed || rejected.FiscalStatus != "rejected" {
		t.Fatalf("rejection=%#v replayed=%v err=%v", rejected, replayed, err)
	}
	var leaseUntil any
	if err := migrator.QueryRow(ctx, `SELECT fiscal_lease_until FROM sales WHERE tenant_id=$1 AND id=$2`, tenantID, sale.Id).Scan(&leaseUntil); err != nil || leaseUntil != nil {
		t.Fatalf("fiscal lease after response=%v err=%v", leaseUntil, err)
	}
	if _, err := (cashSessionDB{db: db}).Close(ctx, principal.TenantID, sellerID, sessionID, 3100); !errors.Is(err, ErrFiscalDocumentsPending) {
		t.Fatalf("close with rejected fiscal doc=%v", err)
	}
	totalMismatch := int64(2000)
	issuedKey := "44444444-4444-4444-8444-444444444444"
	if _, err := migrator.Exec(ctx, `UPDATE sales SET fiscal_status='pending',fiscal_next_attempt_at=now() WHERE tenant_id=$1 AND id=$2`, tenantID, sale.Id); err != nil {
		t.Fatal(err)
	}
	work = claimFiscalSaleEventually(t, store, ctx, principal.TenantID)
	if work.Attempt != 4 {
		t.Fatalf("retry fiscal claim=%#v", work)
	}
	if _, _, err := fiscalStore.Apply(ctx, principal.TenantID, sale.Id, fiscalResponse{
		IdempotencyKey: issuedKey, LeaseToken: work.LeaseToken, Status: "issued", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "12345678901234567", TotalMinor: &totalMismatch,
	}); !errors.Is(err, ErrFiscalTotalMismatch) {
		t.Fatalf("issued total mismatch=%v", err)
	}
	issuedTotal := int64(2100)
	issued, replayed, err := fiscalStore.Apply(ctx, principal.TenantID, sale.Id, fiscalResponse{
		IdempotencyKey: issuedKey, LeaseToken: work.LeaseToken, Status: "issued", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "12345678901234567", TotalMinor: &issuedTotal,
	})
	if err != nil || replayed || issued.FiscalStatus != "issued" {
		t.Fatalf("authorization=%#v replayed=%v err=%v", issued, replayed, err)
	}
	if _, replayed, err := fiscalStore.Apply(ctx, principal.TenantID, sale.Id, fiscalResponse{
		IdempotencyKey: issuedKey, LeaseToken: work.LeaseToken, Status: "issued", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "12345678901234567", TotalMinor: &issuedTotal,
	}); err != nil || !replayed {
		t.Fatalf("authorization replayed=%v err=%v", replayed, err)
	}
	if _, _, err := fiscalStore.Apply(ctx, principal.TenantID, sale.Id, fiscalResponse{
		IdempotencyKey: issuedKey, LeaseToken: work.LeaseToken, Status: "rejected", ResponseCode: "539",
	}); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("conflicting fiscal replay=%v", err)
	}
	var quantity, cashSales, pending, movementCount, saleCount int64
	if err := migrator.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&quantity); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT cash_sales,unresolved_fiscal_documents FROM cash_sessions WHERE tenant_id=$1 AND id=$2`, tenantID, sessionID).Scan(&cashSales, &pending); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2 AND movement_type='sale'`, tenantID, productID).Scan(&movementCount); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM sales WHERE tenant_id=$1 AND session_id=$2`, tenantID, sessionID).Scan(&saleCount); err != nil {
		t.Fatal(err)
	}
	if quantity != 3 || cashSales != 2100 || pending != 0 || movementCount != 1 || saleCount != 1 {
		t.Fatalf("quantity=%d cashSales=%d pending=%d movements=%d sales=%d", quantity, cashSales, pending, movementCount, saleCount)
	}

	if _, err := migrator.Exec(ctx, `UPDATE company_settings SET fiscal_document_required=false WHERE tenant_id=$1`, tenantID); err != nil {
		t.Fatal(err)
	}
	secondSale, replayed, err := store.Complete(ctx, principal, sessionID, "22222222-2222-4222-8222-222222222222", []SaleItem{{ProductID: productID, Quantity: 1}}, prices, "BRL", []Payment{{Method: PaymentCash, Amount: 1050}})
	if err != nil || replayed || secondSale.FiscalStatus != "not_required" {
		t.Fatalf("second sale=%#v replayed=%v err=%v", secondSale, replayed, err)
	}
	returns := saleReturnDB{db: db}
	returnItems := []returnItemInput{{ProductID: productID, Returned: 1, Restockable: 1}}
	completedReturn, replayed, err := returns.Complete(ctx, principal, secondSale.Id, sessionID, "33333333-3333-4333-8333-333333333333", "Produto devolvido em boas condições", 1050, returnItems)
	if err != nil || replayed || completedReturn.Status != "refund_pending" || len(completedReturn.Items) != 1 || completedReturn.Items[0].QuantityRestockable != 1 {
		t.Fatalf("return=%#v replayed=%v err=%v", completedReturn, replayed, err)
	}
	if _, replayed, err := returns.Complete(ctx, principal, secondSale.Id, sessionID, "33333333-3333-4333-8333-333333333333", "Produto devolvido em boas condições", 1050, returnItems); err != nil || !replayed {
		t.Fatalf("return replayed=%v err=%v", replayed, err)
	}
	if _, _, err := returns.Complete(ctx, principal, secondSale.Id, sessionID, "44444444-4444-4444-8444-444444444444", "Segunda devolução", 0, []returnItemInput{{ProductID: productID, Returned: 1}}); !errors.Is(err, ErrSaleReturnQuantityExceeded) {
		t.Fatalf("over-return error=%v", err)
	}
	if _, _, err := returns.Complete(ctx, principal, secondSale.Id, sessionID, "55555555-5555-4555-8555-555555555555", "Reembolso acima do recebido", 1051, returnItems); !errors.Is(err, ErrRefundExceedsReceipts) {
		t.Fatalf("over-refund error=%v", err)
	}
	adminPrincipal := principal
	adminPrincipal.Roles = []string{"admin"}
	approvedReturn, err := returns.ApproveRefund(ctx, adminPrincipal, completedReturn.Id, sessionID, 1050, PaymentCash, "REF-001")
	if err != nil || approvedReturn.Status != "refunded" || approvedReturn.RefundAmountMinor != 1050 {
		t.Fatalf("approved return=%#v err=%v", approvedReturn, err)
	}
	var finalQuantity, finalRefunds int64
	if err := migrator.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&finalQuantity); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT cash_refunds FROM cash_sessions WHERE tenant_id=$1 AND id=$2`, tenantID, sessionID).Scan(&finalRefunds); err != nil {
		t.Fatal(err)
	}
	if finalQuantity != 3 || finalRefunds != 1050 {
		t.Fatalf("quantity after return=%d cash refunds=%d", finalQuantity, finalRefunds)
	}
	api := &SaleService{identity: staticSalesAuthenticator{principal: adminPrincipal}, db: db}
	listing, err := api.ListSales(ctx, connect.NewRequest(&stockv1.ListSalesRequest{SearchQuery: secondSale.Id[:8], Limit: 10}))
	if err != nil || listing.Msg.TotalCount != 1 || len(listing.Msg.Sales) != 1 || listing.Msg.Sales[0].TotalRefundedMinor != 1050 || len(listing.Msg.Sales[0].Returns) != 1 {
		t.Fatalf("sales listing=%#v err=%v", listing, err)
	}
	foreignAPI := &SaleService{identity: staticSalesAuthenticator{principal: foreignPrincipal}, db: db}
	foreignListing, err := foreignAPI.ListSales(ctx, connect.NewRequest(&stockv1.ListSalesRequest{}))
	if err != nil || foreignListing.Msg.TotalCount != 0 || len(foreignListing.Msg.Sales) != 0 {
		t.Fatalf("foreign tenant sales listing=%#v err=%v; want no visible sales", foreignListing, err)
	}

	var raceProductID string
	if err := migrator.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price) VALUES ($1,gen_random_uuid(),'RACE-1','Última unidade','pt-BR',1.00) RETURNING id::STRING`, tenantID).Scan(&raceProductID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,1)`, tenantID, locationID, raceProductID); err != nil {
		t.Fatal(err)
	}

	type saleAttempt struct {
		sale *stockv1.Sale
		err  error
	}
	start := make(chan struct{})
	results := make(chan saleAttempt, 2)
	var ready sync.WaitGroup
	for _, key := range []string{"66666666-6666-4666-8666-666666666666", "77777777-7777-4777-8777-777777777777"} {
		ready.Add(1)
		go func(key string) {
			ready.Done()
			<-start
			sale, _, err := store.Complete(ctx, principal, sessionID, key,
				[]SaleItem{{ProductID: raceProductID, Quantity: 1}},
				[]PriceConfirmation{{ProductID: raceProductID, UnitPrice: "1.00"}}, "BRL",
				[]Payment{{Method: PaymentCash, Amount: 100}})
			results <- saleAttempt{sale: sale, err: err}
		}(key)
	}
	ready.Wait()
	close(start)

	var successfulSales, insufficientStock int
	for range 2 {
		attempt := <-results
		switch {
		case attempt.err == nil && attempt.sale != nil:
			successfulSales++
		case errors.Is(attempt.err, ErrInsufficientStock):
			insufficientStock++
		default:
			t.Fatalf("concurrent sale=%#v err=%v", attempt.sale, attempt.err)
		}
	}
	if successfulSales != 1 || insufficientStock != 1 {
		t.Fatalf("successful sales=%d insufficient stock=%d; want one of each", successfulSales, insufficientStock)
	}
	var raceBalance, raceLedger, raceMovements, raceSales int64
	if err := migrator.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, raceProductID).Scan(&raceBalance); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT COALESCE(sum(quantity_delta),0), count(*) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2 AND movement_type='sale'`, tenantID, raceProductID).Scan(&raceLedger, &raceMovements); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM sale_items WHERE tenant_id=$1 AND product_id=$2`, tenantID, raceProductID).Scan(&raceSales); err != nil {
		t.Fatal(err)
	}
	if raceBalance != 0 || raceLedger != -1 || raceMovements != 1 || raceSales != 1 {
		t.Fatalf("race balance=%d ledger=%d movements=%d sale items=%d; want 0, -1, 1, 1", raceBalance, raceLedger, raceMovements, raceSales)
	}
	if closed, err := (cashSessionDB{db: db}).Close(ctx, principal.TenantID, sellerID, sessionID, 3200); err != nil || closed.ExpectedCash != 3200 {
		t.Fatalf("close after fiscal authorization=%#v err=%v", closed, err)
	}

	if _, err := migrator.Exec(ctx, `UPDATE company_settings SET fiscal_document_required=true WHERE tenant_id=$1`, tenantID); err != nil {
		t.Fatal(err)
	}
	var cancelRegisterID, cancelSessionID string
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,code,name,created_by,updated_by) VALUES ($1,'CX-CANCEL','Fiscal cancel test',$2,$2) RETURNING id::STRING`, tenantID, sellerID).Scan(&cancelRegisterID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id,register_id,opened_by,opening_float) VALUES ($1,$2,$3,0) RETURNING id::STRING`, tenantID, cancelRegisterID, sellerID).Scan(&cancelSessionID); err != nil {
		t.Fatal(err)
	}
	cancelSale, replayed, err := store.Complete(ctx, principal, cancelSessionID, "88888888-8888-4888-8888-888888888888", []SaleItem{{ProductID: productID, Quantity: 1}}, prices, "BRL", []Payment{{Method: PaymentCash, Amount: 1050}})
	if err != nil || replayed || cancelSale.FiscalStatus != "pending" {
		t.Fatalf("sale for fiscal cancellation=%#v replayed=%v err=%v", cancelSale, replayed, err)
	}
	cancelWork, err := store.ClaimNextFiscalSale(ctx, principal.TenantID, 30*time.Second)
	if err != nil {
		t.Fatalf("claim sale for fiscal cancellation: %v", err)
	}
	if cancelWork == nil {
		cancelWork = claimFiscalSaleEventually(t, store, ctx, principal.TenantID)
	}
	if cancelWork.SaleID != cancelSale.Id {
		t.Fatalf("claimed sale for fiscal cancellation=%s, want %s", cancelWork.SaleID, cancelSale.Id)
	}
	cancelTotal := int64(1050)
	cancelledSale, replayed, err := fiscalStore.Apply(ctx, principal.TenantID, cancelSale.Id, fiscalResponse{
		IdempotencyKey: "99999999-9999-4999-8999-999999999999", LeaseToken: cancelWork.LeaseToken, Status: "issued", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "22345678901234567", TotalMinor: &cancelTotal,
	})
	if err != nil || replayed || cancelledSale.FiscalStatus != "issued" {
		t.Fatalf("sale authorization before cancellation=%#v replayed=%v err=%v", cancelledSale, replayed, err)
	}
	voidedKey := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	if _, _, err := fiscalStore.Apply(ctx, principal.TenantID, cancelSale.Id, fiscalResponse{
		IdempotencyKey: voidedKey, Status: "voided", Reference: "35260712ABC34501DE35650010000000021000000022", Protocol: "32345678901234567",
	}); !errors.Is(err, ErrFiscalTransition) {
		t.Fatalf("cancellation for another document=%v", err)
	}
	voided, replayed, err := fiscalStore.Apply(ctx, principal.TenantID, cancelSale.Id, fiscalResponse{
		IdempotencyKey: voidedKey, Status: "voided", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "32345678901234567",
	})
	if err != nil || replayed || voided.FiscalStatus != "voided" {
		t.Fatalf("fiscal cancellation=%#v replayed=%v err=%v", voided, replayed, err)
	}
	if _, replayed, err := fiscalStore.Apply(ctx, principal.TenantID, cancelSale.Id, fiscalResponse{
		IdempotencyKey: voidedKey, Status: "voided", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "32345678901234567",
	}); err != nil || !replayed {
		t.Fatalf("fiscal cancellation replayed=%v err=%v", replayed, err)
	}
	if _, err := (cashSessionDB{db: db}).Close(ctx, principal.TenantID, sellerID, cancelSessionID, 1050); !errors.Is(err, ErrFiscalDocumentsPending) {
		t.Fatalf("close before commercial cancellation reversal=%v", err)
	}
	var unresolved int64
	if err := migrator.QueryRow(ctx, `SELECT unresolved_fiscal_documents FROM cash_sessions WHERE tenant_id=$1 AND id=$2`, tenantID, cancelSessionID).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("unresolved after fiscal cancellation=%d err=%v", unresolved, err)
	}

	fiscalReversal, replayed, err := returns.Complete(ctx, adminPrincipal, cancelSale.Id, cancelSessionID, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", "Estorno integral da venda cancelada", 1050, []returnItemInput{{ProductID: productID, Returned: 1, Restockable: 1}})
	if err != nil || replayed || fiscalReversal.Status != "refund_pending" {
		t.Fatalf("commercial reversal=%#v replayed=%v err=%v", fiscalReversal, replayed, err)
	}
	if _, _, err := returns.Complete(ctx, adminPrincipal, cancelSale.Id, sessionID, "cccccccc-cccc-4ccc-8ccc-cccccccccccc", "Sessão divergente", 1050, []returnItemInput{{ProductID: productID, Returned: 1, Restockable: 1}}); !errors.Is(err, ErrInvalidSaleReturn) {
		t.Fatalf("commercial reversal in another session=%v", err)
	}
	if _, err := (cashSessionDB{db: db}).Close(ctx, principal.TenantID, sellerID, cancelSessionID, 0); !errors.Is(err, ErrFiscalDocumentsPending) {
		t.Fatalf("close before refund approval=%v", err)
	}
	if _, err := returns.ApproveRefund(ctx, adminPrincipal, fiscalReversal.Id, sessionID, 1050, PaymentCash, "REF-WRONG-SESSION"); !errors.Is(err, ErrInvalidSaleReturn) {
		t.Fatalf("commercial refund in another session=%v", err)
	}
	approvedFiscalReversal, err := returns.ApproveRefund(ctx, adminPrincipal, fiscalReversal.Id, cancelSessionID, 1050, PaymentCash, "REF-FISCAL-001")
	if err != nil || approvedFiscalReversal.Status != "refunded" {
		t.Fatalf("approved commercial reversal=%#v err=%v", approvedFiscalReversal, err)
	}
	if err := migrator.QueryRow(ctx, `SELECT unresolved_fiscal_documents FROM cash_sessions WHERE tenant_id=$1 AND id=$2`, tenantID, cancelSessionID).Scan(&unresolved); err != nil || unresolved != 0 {
		t.Fatalf("unresolved after approved reversal=%d err=%v", unresolved, err)
	}
	var reversedAt *time.Time
	if err := migrator.QueryRow(ctx, `SELECT commercial_reversed_at FROM sales WHERE tenant_id=$1 AND id=$2`, tenantID, cancelSale.Id).Scan(&reversedAt); err != nil || reversedAt == nil {
		t.Fatalf("commercial reversal timestamp=%v err=%v", reversedAt, err)
	}
	if closed, err := (cashSessionDB{db: db}).Close(ctx, principal.TenantID, sellerID, cancelSessionID, 0); err != nil || closed.ExpectedCash != 0 {
		t.Fatalf("close after approved reversal=%#v err=%v", closed, err)
	}
}

type staticSalesAuthenticator struct{ principal auth.Principal }

func claimFiscalSaleEventually(t *testing.T, store saleDB, ctx context.Context, tenantID tenant.ID) *fiscalWorkItem {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		item, err := store.ClaimNextFiscalSale(ctx, tenantID, 30*time.Second)
		if err != nil {
			t.Fatalf("claim fiscal sale: %v", err)
		}
		if item != nil {
			return item
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("fiscal sale was not claimable before the deadline")
	return nil
}

func (a staticSalesAuthenticator) Authenticate(context.Context, http.Header) (auth.Principal, error) {
	return a.principal, nil
}
