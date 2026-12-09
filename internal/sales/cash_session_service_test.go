package sales

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
)

type cashSessionTestStore struct {
	session        CashSessionRecord
	movement       CashMovementRecord
	replayed       bool
	pending        bool
	err            error
	openRegisterID string
	openActorID    string
	openFloat      int64
	openKey        string
	recordKind     CashMovementKind
	recordAmount   int64
	recordReason   string
	recordKey      string
	closeID        string
	closeCount     int64
	listAdmin      bool
	listActor      string
}

func (s *cashSessionTestStore) GetActive(context.Context, tenant.ID, string) (CashSessionRecord, bool, error) {
	return s.session, s.session.ID != "", s.err
}

func (s *cashSessionTestStore) Open(_ context.Context, _ tenant.ID, actorID, registerID string, openingFloat int64, key string) (CashSessionRecord, bool, error) {
	s.openActorID, s.openRegisterID, s.openFloat, s.openKey = actorID, registerID, openingFloat, key
	return s.session, s.replayed, s.err
}

func (s *cashSessionTestStore) Record(_ context.Context, _ tenant.ID, actorID, sessionID string, kind CashMovementKind, amount int64, reason, key string) (CashMovementRecord, int64, bool, error) {
	s.recordKind, s.recordAmount, s.recordReason, s.recordKey = kind, amount, reason, key
	return s.movement, s.session.ExpectedCash, s.replayed, s.err
}

func (s *cashSessionTestStore) Close(_ context.Context, _ tenant.ID, actorID, sessionID string, counted int64) (CashSessionRecord, error) {
	s.closeID, s.closeCount = sessionID, counted
	if s.pending {
		return CashSessionRecord{}, ErrFiscalDocumentsPending
	}
	return s.session, s.err
}

func (s *cashSessionTestStore) Request(_ context.Context, _ tenant.ID, actorID, sessionID string, kind CashMovementKind, amount int64, reason, key string) (CashMovementRequestRecord, bool, error) {
	return CashMovementRequestRecord{ID: "77777777-7777-4777-8777-777777777777", SessionID: sessionID, Kind: kind, Amount: amount, Reason: reason, RequestedBy: actorID, Status: "pending", CreatedAt: time.Now()}, false, s.err
}
func (s *cashSessionTestStore) ListRequests(_ context.Context, _ tenant.ID, sessionID, actorID string, admin bool) ([]CashMovementRequestRecord, error) {
	s.listAdmin, s.listActor = admin, actorID
	return []CashMovementRequestRecord{{ID: "77777777-7777-4777-8777-777777777777", SessionID: sessionID, Status: "pending", CreatedAt: time.Now()}}, s.err
}
func (s *cashSessionTestStore) Decide(_ context.Context, _ tenant.ID, actorID, requestID string, approve bool, key string) (CashMovementRequestRecord, *CashMovementRecord, bool, error) {
	return CashMovementRequestRecord{ID: requestID, Status: "approved", DecidedBy: actorID, CreatedAt: time.Now()}, nil, false, s.err
}

func TestGetActiveCashSessionRequiresSalesRole(t *testing.T) {
	service, _ := newCashSessionTestService([]string{"sales"}, &cashSessionTestStore{})
	_, err := service.GetActiveCashSession(context.Background(), connect.NewRequest(&stockv1.GetActiveCashSessionRequest{RegisterId: "11111111-1111-4111-8111-111111111111"}))
	if err != nil {
		t.Fatalf("sales could not query active session: %v", err)
	}
	service, _ = newCashSessionTestService([]string{"stock"}, &cashSessionTestStore{})
	_, err = service.GetActiveCashSession(context.Background(), connect.NewRequest(&stockv1.GetActiveCashSessionRequest{RegisterId: "11111111-1111-4111-8111-111111111111"}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("role error = %v, want permission denied", err)
	}
}

func TestOpenCashSessionValidatesAndPersistsIdempotency(t *testing.T) {
	store := &cashSessionTestStore{session: testCashSession()}
	service, _ := newCashSessionTestService([]string{"sales"}, store)
	response, err := service.OpenCashSession(context.Background(), connect.NewRequest(&stockv1.OpenCashSessionRequest{
		RegisterId: "11111111-1111-4111-8111-111111111111", OpeningFloat: 12000, IdempotencyKey: "22222222-2222-4222-8222-222222222222",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if response.Msg.Session == nil || store.openFloat != 12000 || store.openActorID == "" || store.openKey == "" {
		t.Fatalf("open request not passed to store: %#v", store)
	}

	_, err = service.OpenCashSession(context.Background(), connect.NewRequest(&stockv1.OpenCashSessionRequest{RegisterId: "invalid", OpeningFloat: -1}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid request error = %v, want invalid argument", err)
	}
}

func TestRecordCashMovementIsAdminOnlyAndMapsMovement(t *testing.T) {
	store := &cashSessionTestStore{session: testCashSession()}
	service, _ := newCashSessionTestService([]string{"admin"}, store)
	_, err := service.RecordCashMovement(context.Background(), connect.NewRequest(&stockv1.RecordCashMovementRequest{
		SessionId: "33333333-3333-4333-8333-333333333333", Kind: stockv1.CashMovementKind_CASH_MOVEMENT_KIND_WITHDRAWAL,
		Amount: 500, Reason: "Compra de troco", IdempotencyKey: "44444444-4444-4444-8444-444444444444",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if store.recordKind != CashWithdrawal || store.recordAmount != 500 || store.recordReason != "Compra de troco" {
		t.Fatalf("cash movement not mapped: %#v", store)
	}

	service, _ = newCashSessionTestService([]string{"sales"}, store)
	_, err = service.RecordCashMovement(context.Background(), connect.NewRequest(&stockv1.RecordCashMovementRequest{}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("non-admin movement error = %v, want permission denied", err)
	}
}

func TestCloseCashSessionValidatesCountAndBlocksUnresolvedFiscalDocuments(t *testing.T) {
	store := &cashSessionTestStore{session: testCashSession()}
	service, _ := newCashSessionTestService([]string{"sales"}, store)
	_, err := service.CloseCashSession(context.Background(), connect.NewRequest(&stockv1.CloseCashSessionRequest{SessionId: "33333333-3333-4333-8333-333333333333", CountedCash: -1}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("negative count error = %v, want invalid argument", err)
	}

	store.pending = true
	_, err = service.CloseCashSession(context.Background(), connect.NewRequest(&stockv1.CloseCashSessionRequest{SessionId: "33333333-3333-4333-8333-333333333333", CountedCash: 10000}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("pending fiscal documents error = %v, want failed precondition", err)
	}
}

func TestCashMovementRequestRequiresSellerAndSeparateAdminDecision(t *testing.T) {
	store := &cashSessionTestStore{session: testCashSession()}
	seller, _ := newCashSessionTestService([]string{"sales"}, store)
	request := connect.NewRequest(&stockv1.RequestCashMovementRequest{
		SessionId: testCashSession().ID, Kind: stockv1.CashMovementKind_CASH_MOVEMENT_KIND_WITHDRAWAL,
		Amount: 500, Reason: "Compra de troco", IdempotencyKey: "44444444-4444-4444-8444-444444444444",
	})
	if _, err := seller.RequestCashMovement(context.Background(), request); err != nil {
		t.Fatalf("seller request: %v", err)
	}
	listed, err := seller.ListCashMovementRequests(context.Background(), connect.NewRequest(&stockv1.ListCashMovementRequestsRequest{SessionId: testCashSession().ID}))
	if err != nil || len(listed.Msg.GetRequests()) != 1 || store.listAdmin || store.listActor == "" {
		t.Fatalf("seller request list = %v, %v, admin=%v actor=%q", listed, err, store.listAdmin, store.listActor)
	}
	decision := connect.NewRequest(&stockv1.DecideCashMovementRequestRequest{
		RequestId: "77777777-7777-4777-8777-777777777777", Approve: true,
		IdempotencyKey: "88888888-8888-4888-8888-888888888888",
	})
	if _, err := seller.DecideCashMovementRequest(context.Background(), decision); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("seller decision = %v, want permission denied", err)
	}
	admin, _ := newCashSessionTestService([]string{"admin"}, store)
	if _, err := admin.DecideCashMovementRequest(context.Background(), decision); err != nil {
		t.Fatalf("admin decision: %v", err)
	}
	if _, err := admin.ListCashMovementRequests(context.Background(), connect.NewRequest(&stockv1.ListCashMovementRequestsRequest{SessionId: testCashSession().ID})); err != nil || !store.listAdmin {
		t.Fatalf("admin request list error=%v admin=%v", err, store.listAdmin)
	}
}

func newCashSessionTestService(roles []string, store *cashSessionTestStore) (*CashSessionService, *cashSessionTestStore) {
	principal := auth.Principal{UserID: "55555555-5555-4555-8555-555555555555", TenantID: tenant.ID("66666666-6666-4666-8666-666666666666"), Roles: roles}
	service := newCashSessionService(cashRegisterTestAuth{principal: principal}, store)
	return service, store
}

func testCashSession() CashSessionRecord {
	return CashSessionRecord{ID: "33333333-3333-4333-8333-333333333333", RegisterID: "11111111-1111-4111-8111-111111111111", RegisterCode: "CX-01", RegisterName: "Caixa principal", OpenedBy: "55555555-5555-4555-8555-555555555555", OpeningFloat: 10000, ExpectedCash: 10000, OpenedAt: time.Now().UTC()}
}

var _ cashSessionAuthenticator = cashRegisterTestAuth{}
var _ cashSessionStore = (*cashSessionTestStore)(nil)
