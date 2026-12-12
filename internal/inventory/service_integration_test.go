package inventory

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRecordMovementConcurrentDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	runtimeConfig, err := pgxpool.ParseConfig(runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	runtimeConfig.MaxConns = 4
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

	slug := fmt.Sprintf("inventory-concurrency-%d", time.Now().UnixNano())
	var tenantID, userID, adminUserID, locationID, productID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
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
		for _, table := range []string{"auth_sessions", "audit_events", "stock_movements", "stock_balances", "products", "stock_locations", "company_settings", "tenant_membership_roles", "tenant_memberships", "auth_user_tenant_index"} {
			if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID); err != nil {
				t.Errorf("cleanup %s: %v", table, err)
				return
			}
		}
		for _, id := range []string{userID, adminUserID} {
			if id == "" {
				continue
			}
			if _, err := tx.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, id); err != nil {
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

	userEmail := slug + "@example.invalid"
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Inventory test',$1,'test-only') RETURNING id::STRING`, userEmail).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	adminEmail := "admin-" + slug + "@example.invalid"
	if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Inventory admin test',$1,'test-only') RETURNING id::STRING`, adminEmail).Scan(&adminUserID); err != nil {
		t.Fatal(err)
	}
	tokens := make([]string, 2)
	tokenHashes := make([][32]byte, 2)
	for i := range tokens {
		tokens[i], tokenHashes[i], err = auth.NewOpaqueToken()
		if err != nil {
			t.Fatal(err)
		}
	}
	adminToken, adminTokenHash, err := auth.NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'stock')`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth_user_tenant_index (tenant_id,user_id) VALUES ($1,$2)`, tenantID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, adminUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, tenantID, adminUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth_user_tenant_index (tenant_id,user_id) VALUES ($1,$2)`, tenantID, adminUserID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Inventory concurrency test','BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, tenantID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Main') RETURNING id::STRING`, tenantID).Scan(&locationID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price) VALUES ($1,gen_random_uuid(),'CONCURRENT-1','Concurrent product','pt-BR',1.00) RETURNING id::STRING`, tenantID).Scan(&productID); err != nil {
		t.Fatal(err)
	}
	for _, tokenHash := range tokenHashes {
		if _, err := tx.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','password',$3)`, userID, tokenHash[:], tenantID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','totp',$3)`, adminUserID, adminTokenHash[:], tenantID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	identity, err := auth.NewIdentityService(runtime, make([]byte, 32), auth.SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(identity, tenant.Wrap(runtime))
	for _, token := range tokens {
		header := make(http.Header)
		header.Set("Cookie", "__Host-pure-erp-session="+token)
		if principal, err := identity.Authenticate(ctx, header); err != nil || principal.TenantID != tenant.ID(tenantID) || !principal.HasRole("stock") {
			t.Fatalf("authenticate inventory session = %#v, %v", principal, err)
		}
	}
	adminHeader := make(http.Header)
	adminHeader.Set("Cookie", "__Host-pure-erp-session="+adminToken)
	if principal, err := identity.Authenticate(ctx, adminHeader); err != nil || principal.TenantID != tenant.ID(tenantID) || !principal.HasRole("admin") {
		t.Fatalf("authenticate administrator session = %#v, %v", principal, err)
	}
	keys := []string{"22222222-2222-4222-8222-222222222221", "22222222-2222-4222-8222-222222222222"}
	start := make(chan struct{})
	type result struct {
		response *connect.Response[stockv1.RecordMovementResponse]
		err      error
	}
	results := make(chan result, len(tokens))
	var workers sync.WaitGroup
	for i := range tokens {
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			<-start
			request := connect.NewRequest(&stockv1.RecordMovementRequest{ProductId: productID, Kind: stockv1.MovementKind_MOVEMENT_KIND_MANUAL_RECEIPT, Quantity: 5, Reason: "Concurrent delivery", IdempotencyKey: keys[index]})
			request.Header().Set("Cookie", "__Host-pure-erp-session="+tokens[index])
			response, err := service.RecordMovement(ctx, request)
			results <- result{response: response, err: err}
		}(i)
	}
	close(start)
	workers.Wait()
	close(results)
	responses := make([]*stockv1.RecordMovementResponse, 0, len(tokens))
	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent stock movement failed: %v", result.err)
		}
		if result.response != nil {
			responses = append(responses, result.response.Msg)
		}
	}
	if len(responses) != 2 || responses[0] == nil || responses[1] == nil || responses[0].GetReplayed() || responses[1].GetReplayed() || responses[0].GetMovement().GetId() == responses[1].GetMovement().GetId() {
		t.Fatalf("concurrent movements = %#v; want two distinct committed movements", responses)
	}

	verifyTx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer verifyTx.Rollback(ctx)
	if _, err := verifyTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	var movementCount, ledgerBalance, projectedBalance int64
	if err := verifyTx.QueryRow(ctx, `SELECT count(*),COALESCE(sum(quantity_delta),0) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&movementCount, &ledgerBalance); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&projectedBalance); err != nil {
		t.Fatal(err)
	}
	if movementCount != 2 || ledgerBalance != 10 || projectedBalance != 10 {
		t.Fatalf("movement count=%d ledger=%d projected=%d; want 2, 10, 10", movementCount, ledgerBalance, projectedBalance)
	}
	if err := verifyTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	replayRequest := connect.NewRequest(&stockv1.RecordMovementRequest{ProductId: productID, Kind: stockv1.MovementKind_MOVEMENT_KIND_MANUAL_RECEIPT, Quantity: 5, Reason: "Concurrent delivery", IdempotencyKey: keys[0]})
	replayRequest.Header().Set("Cookie", "__Host-pure-erp-session="+tokens[0])
	replay, err := service.RecordMovement(ctx, replayRequest)
	if err != nil || !replay.Msg.GetReplayed() || replay.Msg.GetNewBalance() != 10 || replay.Msg.GetMovement().GetId() != responses[0].GetMovement().GetId() && replay.Msg.GetMovement().GetId() != responses[1].GetMovement().GetId() {
		t.Fatalf("idempotent replay=%#v err=%v", replay, err)
	}
	mismatchRequest := connect.NewRequest(&stockv1.RecordMovementRequest{ProductId: productID, Kind: stockv1.MovementKind_MOVEMENT_KIND_MANUAL_RECEIPT, Quantity: 7, Reason: "Concurrent delivery", IdempotencyKey: keys[0]})
	mismatchRequest.Header().Set("Cookie", "__Host-pure-erp-session="+tokens[0])
	if _, err := service.RecordMovement(ctx, mismatchRequest); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("idempotency key mismatch error=%v; want already exists", err)
	}

	countedQuantity := int64(5)
	stockAdjustment := connect.NewRequest(&stockv1.RecordMovementRequest{ProductId: productID, Kind: stockv1.MovementKind_MOVEMENT_KIND_ADJUSTMENT, CountedQuantity: &countedQuantity, Reason: "Physical count correction", IdempotencyKey: "33333333-3333-4333-8333-333333333331"})
	stockAdjustment.Header().Set("Cookie", "__Host-pure-erp-session="+tokens[0])
	if _, err := service.RecordMovement(ctx, stockAdjustment); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("stock user's negative physical-count adjustment error=%v; want permission denied", err)
	}

	adminAdjustment := connect.NewRequest(&stockv1.RecordMovementRequest{ProductId: productID, Kind: stockv1.MovementKind_MOVEMENT_KIND_ADJUSTMENT, CountedQuantity: &countedQuantity, Reason: "Physical count correction", IdempotencyKey: "33333333-3333-4333-8333-333333333332"})
	adminAdjustment.Header().Set("Cookie", "__Host-pure-erp-session="+adminToken)
	adjustment, err := service.RecordMovement(ctx, adminAdjustment)
	if err != nil {
		t.Fatalf("administrator's negative physical-count adjustment failed: %v", err)
	}
	if movement := adjustment.Msg.GetMovement(); movement.GetQuantityDelta() != -5 || movement.GetCountedQuantity() != 5 || movement.GetActorUserId() != adminUserID || adjustment.Msg.GetNewBalance() != 5 {
		t.Fatalf("administrator adjustment=%#v new balance=%d; want delta -5, count 5, admin actor and balance 5", movement, adjustment.Msg.GetNewBalance())
	}

	verifyAdjustmentTx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer verifyAdjustmentTx.Rollback(ctx)
	if _, err := verifyAdjustmentTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	var adjustedMovementCount, adjustedLedgerBalance, adjustedProjectedBalance int64
	if err := verifyAdjustmentTx.QueryRow(ctx, `SELECT count(*),COALESCE(sum(quantity_delta),0) FROM stock_movements WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&adjustedMovementCount, &adjustedLedgerBalance); err != nil {
		t.Fatal(err)
	}
	if err := verifyAdjustmentTx.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&adjustedProjectedBalance); err != nil {
		t.Fatal(err)
	}
	if adjustedMovementCount != 3 || adjustedLedgerBalance != 5 || adjustedProjectedBalance != 5 {
		t.Fatalf("after role-checked adjustment movement count=%d ledger=%d projected=%d; want 3, 5, 5", adjustedMovementCount, adjustedLedgerBalance, adjustedProjectedBalance)
	}
	if err := verifyAdjustmentTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	reconcileRequest := connect.NewRequest(&stockv1.ReconcileStockRequest{})
	reconcileRequest.Header().Set("Cookie", "__Host-pure-erp-session="+tokens[0])
	reconciliation, err := service.ReconcileStock(ctx, reconcileRequest)
	if err != nil || len(reconciliation.Msg.GetDiscrepancies()) != 0 {
		t.Fatalf("stock reconciliation=%#v err=%v", reconciliation, err)
	}
}
