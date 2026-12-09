package sales

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CashRegisterRecord struct {
	ID        string
	Code      string
	Name      string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type cashRegisterAuthenticator interface {
	Authenticate(context.Context, http.Header) (auth.Principal, error)
}

type cashRegisterStore interface {
	List(context.Context, tenant.ID, bool) ([]CashRegisterRecord, error)
	Create(context.Context, tenant.ID, string, string, string) (CashRegisterRecord, error)
	Update(context.Context, tenant.ID, string, string, string, bool) (CashRegisterRecord, error)
}

type CashRegisterService struct {
	identity cashRegisterAuthenticator
	store    cashRegisterStore
}

var _ stockv1connect.CashRegisterServiceHandler = (*CashRegisterService)(nil)

func NewCashRegisterService(identity *auth.IdentityService, tenantDB *tenant.DB) *CashRegisterService {
	return newCashRegisterService(identity, cashRegisterDB{db: tenantDB})
}

func newCashRegisterService(identity cashRegisterAuthenticator, store cashRegisterStore) *CashRegisterService {
	return &CashRegisterService{identity: identity, store: store}
}

func (s *CashRegisterService) ListCashRegisters(ctx context.Context, req *connect.Request[stockv1.ListCashRegistersRequest]) (*connect.Response[stockv1.ListCashRegistersResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "sales")
	if err != nil {
		return nil, err
	}
	records, err := s.store.List(ctx, principal.TenantID, req.Msg.GetIncludeInactive())
	if err != nil {
		return nil, cashRegisterAPIError(err)
	}
	response := &stockv1.ListCashRegistersResponse{Registers: make([]*stockv1.CashRegister, 0, len(records))}
	for _, record := range records {
		response.Registers = append(response.Registers, cashRegisterToProto(record))
	}
	return connect.NewResponse(response), nil
}

func (s *CashRegisterService) CreateCashRegister(ctx context.Context, req *connect.Request[stockv1.CreateCashRegisterRequest]) (*connect.Response[stockv1.CreateCashRegisterResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	code, name, err := ValidateCashRegisterInput(req.Msg.GetCode(), req.Msg.GetName(), false)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	record, err := s.store.Create(ctx, principal.TenantID, principal.UserID, code, name)
	if err != nil {
		return nil, cashRegisterAPIError(err)
	}
	return connect.NewResponse(&stockv1.CreateCashRegisterResponse{Register: cashRegisterToProto(record)}), nil
}

func (s *CashRegisterService) UpdateCashRegister(ctx context.Context, req *connect.Request[stockv1.UpdateCashRegisterRequest]) (*connect.Response[stockv1.UpdateCashRegisterResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetId()))
	if err != nil {
		return nil, invalidCashRegisterArgument()
	}
	name := strings.TrimSpace(req.Msg.GetName())
	if !validCashRegisterLabel(name) {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidCashRegister)
	}
	record, err := s.store.Update(ctx, principal.TenantID, principal.UserID, string(id), name, req.Msg.GetActive())
	if err != nil {
		return nil, cashRegisterAPIError(err)
	}
	return connect.NewResponse(&stockv1.UpdateCashRegisterResponse{Register: cashRegisterToProto(record)}), nil
}

func (s *CashRegisterService) authenticate(ctx context.Context, header http.Header, roles ...string) (auth.Principal, error) {
	principal, err := s.identity.Authenticate(ctx, header)
	if err != nil {
		return auth.Principal{}, err
	}
	for _, role := range roles {
		if principal.HasRole(role) {
			return principal, nil
		}
	}
	return auth.Principal{}, connect.NewError(connect.CodePermissionDenied, errors.New("perfil sem permissão para esta operação"))
}

func cashRegisterToProto(record CashRegisterRecord) *stockv1.CashRegister {
	return &stockv1.CashRegister{Id: record.ID, Code: record.Code, Name: record.Name, Active: record.Active, CreatedAt: timestamppb.New(record.CreatedAt.UTC()), UpdatedAt: timestamppb.New(record.UpdatedAt.UTC())}
}

func invalidCashRegisterArgument() error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New("terminal de caixa inválido"))
}

func cashRegisterAPIError(err error) error {
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return connectErr
	}
	if errors.Is(err, ErrInvalidCashRegister) || errors.Is(err, ErrCashRegisterInactive) || errors.Is(err, ErrCashRegisterHasOpenSession) {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return connect.NewError(connect.CodeNotFound, errors.New("terminal de caixa não encontrado"))
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return connect.NewError(connect.CodeAlreadyExists, ErrCashRegisterCodeInUse)
	}
	return connect.NewError(connect.CodeInternal, errors.New("não foi possível concluir a operação"))
}

type cashRegisterDB struct {
	db *tenant.DB
}

func (s cashRegisterDB) List(ctx context.Context, tenantID tenant.ID, includeInactive bool) ([]CashRegisterRecord, error) {
	result := make([]CashRegisterRecord, 0)
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id::STRING, code, name, active, created_at, updated_at FROM cash_registers WHERE tenant_id = $1 AND ($2 OR active) ORDER BY lower(name), code`, string(tenantID), includeInactive)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var record CashRegisterRecord
			if err := rows.Scan(&record.ID, &record.Code, &record.Name, &record.Active, &record.CreatedAt, &record.UpdatedAt); err != nil {
				return err
			}
			result = append(result, record)
		}
		return rows.Err()
	})
	return result, err
}

func (s cashRegisterDB) Create(ctx context.Context, tenantID tenant.ID, actorID, code, name string) (CashRegisterRecord, error) {
	var record CashRegisterRecord
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO cash_registers (tenant_id, code, name, created_by, updated_by) VALUES ($1, $2, $3, $4, $4) RETURNING id::STRING, code, name, active, created_at, updated_at`, string(tenantID), code, name, actorID).Scan(&record.ID, &record.Code, &record.Name, &record.Active, &record.CreatedAt, &record.UpdatedAt)
	})
	return record, err
}

func (s cashRegisterDB) Update(ctx context.Context, tenantID tenant.ID, actorID, id, name string, active bool) (CashRegisterRecord, error) {
	var record CashRegisterRecord
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if !active {
			var hasOpenSession bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cash_sessions WHERE tenant_id = $1 AND register_id = $2 AND closed_at IS NULL)`, string(tenantID), id).Scan(&hasOpenSession); err != nil {
				return err
			}
			if hasOpenSession {
				return ErrCashRegisterHasOpenSession
			}
		}
		err := tx.QueryRow(ctx, `UPDATE cash_registers SET name = $4, active = $5, updated_by = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2 RETURNING id::STRING, code, name, active, created_at, updated_at`, string(tenantID), id, actorID, name, active).Scan(&record.ID, &record.Code, &record.Name, &record.Active, &record.CreatedAt, &record.UpdatedAt)
		if err != nil {
			return fmt.Errorf("update cash register: %w", err)
		}
		return nil
	})
	return record, err
}
