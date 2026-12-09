package sales

import (
	"context"
	"net/http"
	"testing"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type cashRegisterTestAuth struct {
	principal auth.Principal
	err       error
}

func (a cashRegisterTestAuth) Authenticate(context.Context, http.Header) (auth.Principal, error) {
	return a.principal, a.err
}

type cashRegisterTestStore struct {
	registers     []CashRegisterRecord
	createdCode   string
	createdName   string
	updatedID     string
	updatedName   string
	updatedActive bool
	err           error
}

func (s *cashRegisterTestStore) List(context.Context, tenant.ID, bool) ([]CashRegisterRecord, error) {
	return s.registers, s.err
}

func (s *cashRegisterTestStore) Create(_ context.Context, _ tenant.ID, _ string, code, name string) (CashRegisterRecord, error) {
	s.createdCode, s.createdName = code, name
	return CashRegisterRecord{ID: "11111111-1111-4111-8111-111111111111", Code: code, Name: name, Active: true}, s.err
}

func (s *cashRegisterTestStore) Update(_ context.Context, _ tenant.ID, _ string, id, name string, active bool) (CashRegisterRecord, error) {
	s.updatedID, s.updatedName, s.updatedActive = id, name, active
	return CashRegisterRecord{ID: id, Code: "CX-01", Name: name, Active: active}, s.err
}

func TestListCashRegistersRequiresAuthenticatedCashRole(t *testing.T) {
	service, _ := newCashRegisterTestService([]string{"sales"}, nil)
	_, err := service.ListCashRegisters(context.Background(), connect.NewRequest(&stockv1.ListCashRegistersRequest{}))
	if err != nil {
		t.Fatalf("ListCashRegisters() rejected sales role: %v", err)
	}

	service, _ = newCashRegisterTestService([]string{"stock"}, nil)
	_, err = service.ListCashRegisters(context.Background(), connect.NewRequest(&stockv1.ListCashRegistersRequest{}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("ListCashRegisters() error = %v, want permission denied", err)
	}
}

func TestCreateCashRegisterValidatesInputAndRequiresAdministrator(t *testing.T) {
	service, store := newCashRegisterTestService([]string{"admin"}, nil)
	response, err := service.CreateCashRegister(context.Background(), connect.NewRequest(&stockv1.CreateCashRegisterRequest{Code: " cx-01 ", Name: " Caixa principal "}))
	if err != nil {
		t.Fatal(err)
	}
	if store.createdCode != "CX-01" || store.createdName != "Caixa principal" || response.Msg.GetRegister().GetCode() != "CX-01" {
		t.Fatalf("register create did not normalize and persist input: %#v", store)
	}

	_, err = service.CreateCashRegister(context.Background(), connect.NewRequest(&stockv1.CreateCashRegisterRequest{Code: "", Name: "Caixa"}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid create error = %v, want invalid argument", err)
	}

	service, _ = newCashRegisterTestService([]string{"sales"}, nil)
	_, err = service.CreateCashRegister(context.Background(), connect.NewRequest(&stockv1.CreateCashRegisterRequest{Code: "CX-01", Name: "Caixa"}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("non-admin create error = %v, want permission denied", err)
	}
}

func TestUpdateCashRegisterValidatesAndRequiresAdministrator(t *testing.T) {
	service, store := newCashRegisterTestService([]string{"admin"}, nil)
	_, err := service.UpdateCashRegister(context.Background(), connect.NewRequest(&stockv1.UpdateCashRegisterRequest{Id: "11111111-1111-4111-8111-111111111111", Name: "Caixa lateral", Active: false}))
	if err != nil {
		t.Fatal(err)
	}
	if store.updatedID == "" || store.updatedName != "Caixa lateral" || store.updatedActive {
		t.Fatalf("register update was not passed to store: %#v", store)
	}

	_, err = service.UpdateCashRegister(context.Background(), connect.NewRequest(&stockv1.UpdateCashRegisterRequest{Id: "invalid", Name: "Caixa", Active: true}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid update error = %v, want invalid argument", err)
	}

	service, _ = newCashRegisterTestService([]string{"sales"}, nil)
	_, err = service.UpdateCashRegister(context.Background(), connect.NewRequest(&stockv1.UpdateCashRegisterRequest{Id: "11111111-1111-4111-8111-111111111111", Name: "Caixa", Active: true}))
	if connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("non-admin update error = %v, want permission denied", err)
	}
}

func newCashRegisterTestService(roles []string, storeErr error) (*CashRegisterService, *cashRegisterTestStore) {
	store := &cashRegisterTestStore{
		registers: []CashRegisterRecord{{ID: "11111111-1111-4111-8111-111111111111", Code: "CX-01", Name: "Caixa principal", Active: true, CreatedAt: timestamppb.Now().AsTime(), UpdatedAt: timestamppb.Now().AsTime()}},
		err:       storeErr,
	}
	principal := auth.Principal{UserID: "22222222-2222-4222-8222-222222222222", TenantID: tenant.ID("33333333-3333-4333-8333-333333333333"), Roles: roles}
	service := newCashRegisterService(cashRegisterTestAuth{principal: principal}, store)
	return service, store
}
