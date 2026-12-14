package sales

import (
	"context"
	"errors"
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

func TestCashMovementRequestDB(t *testing.T) {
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
	defer migrator.Close()
	db, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var tenantID, foreignTenantID, adminID, sellerID, registerID, sessionID, foreignRegisterID, foreignSessionID string
	slug := fmt.Sprintf("cash-request-test-%d", time.Now().UnixNano())
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug+"-foreign").Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, "SET application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cleanupCancel()
		for _, fixtureTenantID := range []string{tenantID, foreignTenantID} {
			if fixtureTenantID == "" {
				continue
			}
			if _, err := migrator.Exec(cleanupCtx, "SET application_name = 'estoque."+fixtureTenantID+"'"); err != nil {
				t.Errorf("set cleanup tenant: %v", err)
				return
			}
			for _, table := range []string{"cash_movement_requests", "cash_movements", "cash_sessions", "cash_registers", "tenant_membership_roles", "tenant_memberships"} {
				if _, err := migrator.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id = $1", fixtureTenantID); err != nil {
					t.Errorf("cleanup %s: %v", table, err)
					return
				}
			}
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM tenants WHERE id = $1`, fixtureTenantID); err != nil {
				t.Errorf("cleanup tenant: %v", err)
			}
		}
		for _, id := range []string{adminID, sellerID} {
			if id != "" {
				if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, id); err != nil {
					t.Errorf("cleanup user: %v", err)
				}
			}
		}
	}()
	for _, actor := range []struct {
		name string
		id   *string
		role string
	}{
		{"Admin", &adminID, "admin"}, {"Seller", &sellerID, "sales"},
	} {
		email := fmt.Sprintf("%s-%s@example.invalid", actor.role, slug)
		if err := migrator.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),$1,$2,'test-only') RETURNING id::STRING`, actor.name, email).Scan(actor.id); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, *actor.id); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,$3)`, tenantID, *actor.id, actor.role); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,code,name,created_by,updated_by) VALUES ($1,'CX-TEST','Test register',$2,$2) RETURNING id::STRING`, tenantID, adminID).Scan(&registerID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id,register_id,opened_by,opening_float) VALUES ($1,$2,$3,10000) RETURNING id::STRING`, tenantID, registerID, sellerID).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, "SET application_name = 'estoque."+foreignTenantID+"'"); err != nil {
		t.Fatal(err)
	}
	for _, actor := range []struct {
		id   string
		role string
	}{{adminID, "admin"}, {sellerID, "sales"}} {
		if _, err := migrator.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, foreignTenantID, actor.id); err != nil {
			t.Fatal(err)
		}
		if _, err := migrator.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,$3)`, foreignTenantID, actor.id, actor.role); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id,code,name,created_by,updated_by) VALUES ($1,'CX-OTHER','Other test register',$2,$2) RETURNING id::STRING`, foreignTenantID, adminID).Scan(&foreignRegisterID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id,register_id,opened_by,opening_float) VALUES ($1,$2,$3,20000) RETURNING id::STRING`, foreignTenantID, foreignRegisterID, sellerID).Scan(&foreignSessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, "SET application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}

	store := cashSessionDB{db: db}
	scope := tenant.ID(tenantID)
	adminSessionService := newCashSessionService(cashRegisterTestAuth{principal: auth.Principal{
		UserID: adminID, TenantID: scope, Roles: []string{"admin"},
	}}, store)
	foreignMovementRequest := connect.NewRequest(&stockv1.RecordCashMovementRequest{
		SessionId: foreignSessionID, Kind: stockv1.CashMovementKind_CASH_MOVEMENT_KIND_SUPPLY,
		Amount: 500, Reason: "Cross tenant movement", IdempotencyKey: "77777777-7777-4777-8777-777777777777",
	})
	if response, err := adminSessionService.RecordCashMovement(ctx, foreignMovementRequest); connect.CodeOf(err) != connect.CodeNotFound || response != nil {
		t.Fatalf("cross-tenant cash movement response=%#v err=%v; want NOT_FOUND", response, err)
	}
	foreignCloseRequest := connect.NewRequest(&stockv1.CloseCashSessionRequest{SessionId: foreignSessionID, CountedCash: 20000})
	if response, err := adminSessionService.CloseCashSession(ctx, foreignCloseRequest); connect.CodeOf(err) != connect.CodeNotFound || response != nil {
		t.Fatalf("cross-tenant cash close response=%#v err=%v; want NOT_FOUND", response, err)
	}
	foreignActiveRequest := connect.NewRequest(&stockv1.GetActiveCashSessionRequest{RegisterId: foreignRegisterID})
	foreignActive, err := adminSessionService.GetActiveCashSession(ctx, foreignActiveRequest)
	if err != nil || foreignActive.Msg.GetSession() != nil {
		t.Fatalf("cross-tenant active-session lookup=%#v err=%v; want no visible session", foreignActive, err)
	}
	otherTenant := tenant.ID(foreignTenantID)
	if err := db.WithTenant(ctx, otherTenant, func(tx pgx.Tx) error {
		var open bool
		var movementCount int
		if err := tx.QueryRow(ctx, `SELECT closed_at IS NULL FROM cash_sessions WHERE tenant_id=$1 AND id=$2`, foreignTenantID, foreignSessionID).Scan(&open); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM cash_movements WHERE tenant_id=$1 AND session_id=$2`, foreignTenantID, foreignSessionID).Scan(&movementCount); err != nil {
			return err
		}
		if !open || movementCount != 0 {
			return fmt.Errorf("foreign session open=%v movement count=%d; want open and empty ledger", open, movementCount)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify foreign cash session unchanged after cross-tenant calls: %v", err)
	}
	requestKey := "11111111-1111-4111-8111-111111111111"
	request, replayed, err := store.Request(ctx, scope, sellerID, sessionID, CashSupply, 500, "Troco adicional", requestKey)
	if err != nil || replayed || request.Status != "pending" {
		t.Fatalf("request = %#v replay=%v err=%v", request, replayed, err)
	}
	_, replayed, err = store.Request(ctx, scope, sellerID, sessionID, CashSupply, 500, "Troco adicional", requestKey)
	if err != nil || !replayed {
		t.Fatalf("request replay=%v err=%v", replayed, err)
	}
	visible, err := store.ListRequests(ctx, scope, sessionID, sellerID, false)
	if err != nil || len(visible) != 1 || visible[0].ID != request.ID {
		t.Fatalf("seller list=%#v err=%v", visible, err)
	}
	foreignRequest, replayed, err := store.Request(ctx, otherTenant, sellerID, foreignSessionID, CashSupply, 700, "Pedido da outra loja", "66666666-6666-4666-8666-666666666666")
	if err != nil || replayed || foreignRequest.Status != "pending" {
		t.Fatalf("foreign request=%#v replay=%v err=%v", foreignRequest, replayed, err)
	}
	foreign, err := store.ListRequests(ctx, scope, foreignSessionID, adminID, true)
	if err != nil || len(foreign) != 0 {
		t.Fatalf("own tenant listed foreign request=%#v err=%v", foreign, err)
	}
	own, err := store.ListRequests(ctx, otherTenant, sessionID, adminID, true)
	if err != nil || len(own) != 0 {
		t.Fatalf("foreign tenant listed own request=%#v err=%v", own, err)
	}
	foreignDecisionService := newCashSessionService(cashRegisterTestAuth{principal: auth.Principal{
		UserID: adminID, TenantID: scope, Roles: []string{"admin"},
	}}, store)
	foreignDecision, err := foreignDecisionService.DecideCashMovementRequest(ctx, connect.NewRequest(&stockv1.DecideCashMovementRequestRequest{
		RequestId: foreignRequest.ID, Approve: true,
		IdempotencyKey: "99999999-9999-4999-8999-999999999999",
	}))
	if connect.CodeOf(err) != connect.CodeNotFound || foreignDecision != nil {
		t.Fatalf("cross-tenant decision response=%#v err=%v, want not found", foreignDecision, err)
	}
	foreignAfterAttack, err := store.ListRequests(ctx, otherTenant, foreignSessionID, adminID, true)
	if err != nil || len(foreignAfterAttack) != 1 || foreignAfterAttack[0].ID != foreignRequest.ID || foreignAfterAttack[0].Status != "pending" {
		t.Fatalf("foreign request after cross-tenant decision=%#v err=%v", foreignAfterAttack, err)
	}
	if err := db.WithTenant(ctx, otherTenant, func(tx pgx.Tx) error {
		var movementCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM cash_movements WHERE tenant_id = $1 AND session_id = $2`, foreignTenantID, foreignSessionID).Scan(&movementCount); err != nil {
			return err
		}
		if movementCount != 0 {
			return fmt.Errorf("cross-tenant decision created %d cash movements", movementCount)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify foreign cash ledger after cross-tenant decision: %v", err)
	}
	if _, err := store.Close(ctx, scope, sellerID, sessionID, 10000); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("close while pending=%v", err)
	}
	decisionKey := "22222222-2222-4222-8222-222222222222"
	decided, movement, replayed, err := store.Decide(ctx, scope, adminID, request.ID, true, decisionKey)
	if err != nil || replayed || decided.Status != "approved" || movement == nil || movement.Amount != 500 {
		t.Fatalf("approval=%#v movement=%#v replay=%v err=%v", decided, movement, replayed, err)
	}
	_, _, replayed, err = store.Decide(ctx, scope, adminID, request.ID, true, decisionKey)
	if err != nil || !replayed {
		t.Fatalf("approval replay=%v err=%v", replayed, err)
	}
	rejectedRequest, _, err := store.Request(ctx, scope, sellerID, sessionID, CashWithdrawal, 200, "Retirada recusada", "44444444-4444-4444-8444-444444444444")
	if err != nil {
		t.Fatalf("request for rejection: %v", err)
	}
	if _, err := store.Close(ctx, scope, sellerID, sessionID, 10500); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("close before rejection=%v", err)
	}
	rejected, noMovement, _, err := store.Decide(ctx, scope, adminID, rejectedRequest.ID, false, "55555555-5555-4555-8555-555555555555")
	if err != nil || rejected.Status != "rejected" || noMovement != nil {
		t.Fatalf("rejection=%#v movement=%#v err=%v", rejected, noMovement, err)
	}
	closed, err := store.Close(ctx, scope, sellerID, sessionID, 10500)
	if err != nil || closed.ExpectedCash != 10500 || closed.CashDifference == nil || *closed.CashDifference != 0 {
		t.Fatalf("closed=%#v err=%v", closed, err)
	}
	var count int
	if err := migrator.QueryRow(ctx, `SELECT count(*) FROM cash_movements WHERE tenant_id = $1 AND session_id = $2`, tenantID, sessionID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("movements=%d err=%v", count, err)
	}
	if _, _, err := store.Request(ctx, scope, sellerID, sessionID, CashSupply, 100, "Depois do fecho", "33333333-3333-4333-8333-333333333333"); !errors.Is(err, ErrCashSessionClosed) {
		t.Fatalf("request after close=%v", err)
	}
}
