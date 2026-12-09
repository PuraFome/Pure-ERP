package sales

import (
	"context"
	"errors"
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

type CashSessionRecord struct {
	ID                        string
	RegisterID                string
	RegisterCode              string
	RegisterName              string
	OpenedBy                  string
	OpeningFloat              int64
	CashSales                 int64
	CashRefunds               int64
	Supplies                  int64
	Withdrawals               int64
	ExpectedCash              int64
	CountedCash               *int64
	CashDifference            *int64
	UnresolvedFiscalDocuments int64
	OpenedAt                  time.Time
	ClosedAt                  *time.Time
}

type CashMovementRecord struct {
	ID             string
	SessionID      string
	Kind           CashMovementKind
	Amount         int64
	Reason         string
	IdempotencyKey string
	ActorUserID    string
	CreatedAt      time.Time
}

type CashMovementRequestRecord struct {
	ID, SessionID                          string
	Kind                                   CashMovementKind
	Amount                                 int64
	Reason, RequestedBy, Status, DecidedBy string
	CreatedAt                              time.Time
	DecidedAt                              *time.Time
}

type cashSessionAuthenticator interface {
	Authenticate(context.Context, http.Header) (auth.Principal, error)
}

type cashSessionStore interface {
	GetActive(context.Context, tenant.ID, string) (CashSessionRecord, bool, error)
	Open(context.Context, tenant.ID, string, string, int64, string) (CashSessionRecord, bool, error)
	Record(context.Context, tenant.ID, string, string, CashMovementKind, int64, string, string) (CashMovementRecord, int64, bool, error)
	Close(context.Context, tenant.ID, string, string, int64) (CashSessionRecord, error)
	Request(context.Context, tenant.ID, string, string, CashMovementKind, int64, string, string) (CashMovementRequestRecord, bool, error)
	ListRequests(context.Context, tenant.ID, string, string, bool) ([]CashMovementRequestRecord, error)
	Decide(context.Context, tenant.ID, string, string, bool, string) (CashMovementRequestRecord, *CashMovementRecord, bool, error)
}

type CashSessionService struct {
	identity cashSessionAuthenticator
	store    cashSessionStore
}

var _ stockv1connect.CashSessionServiceHandler = (*CashSessionService)(nil)

func NewCashSessionService(identity *auth.IdentityService, db *tenant.DB) *CashSessionService {
	return newCashSessionService(identity, cashSessionDB{db: db})
}

func newCashSessionService(identity cashSessionAuthenticator, store cashSessionStore) *CashSessionService {
	return &CashSessionService{identity: identity, store: store}
}

func (s *CashSessionService) GetActiveCashSession(ctx context.Context, req *connect.Request[stockv1.GetActiveCashSessionRequest]) (*connect.Response[stockv1.GetActiveCashSessionResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "sales")
	if err != nil {
		return nil, err
	}
	registerID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetRegisterId()))
	if err != nil {
		return nil, invalidCashRegisterArgument()
	}
	record, found, err := s.store.GetActive(ctx, principal.TenantID, string(registerID))
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	response := &stockv1.GetActiveCashSessionResponse{}
	if found {
		response.Session = cashSessionToProto(record)
	}
	return connect.NewResponse(response), nil
}

func (s *CashSessionService) OpenCashSession(ctx context.Context, req *connect.Request[stockv1.OpenCashSessionRequest]) (*connect.Response[stockv1.OpenCashSessionResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "sales")
	if err != nil {
		return nil, err
	}
	registerID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetRegisterId()))
	if err != nil {
		return nil, invalidCashRegisterArgument()
	}
	key, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetIdempotencyKey()))
	if err != nil || req.Msg.GetOpeningFloat() < 0 {
		return nil, cashSessionInvalidArgument("fundo inicial ou chave de idempotência inválidos")
	}
	record, replayed, err := s.store.Open(ctx, principal.TenantID, principal.UserID, string(registerID), req.Msg.GetOpeningFloat(), string(key))
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	return connect.NewResponse(&stockv1.OpenCashSessionResponse{Session: cashSessionToProto(record), Replayed: replayed}), nil
}

func (s *CashSessionService) RecordCashMovement(ctx context.Context, req *connect.Request[stockv1.RecordCashMovementRequest]) (*connect.Response[stockv1.RecordCashMovementResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("sessão inválida"))
	}
	key, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetIdempotencyKey()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("chave de idempotência inválida"))
	}
	kind, err := cashMovementKindFromProto(req.Msg.GetKind())
	if err != nil {
		return nil, err
	}
	if err := ValidateCashMovementInput(kind, req.Msg.GetAmount(), req.Msg.GetReason(), true, true); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	movement, expected, replayed, err := s.store.Record(ctx, principal.TenantID, principal.UserID, string(sessionID), kind, req.Msg.GetAmount(), strings.TrimSpace(req.Msg.GetReason()), string(key))
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	return connect.NewResponse(&stockv1.RecordCashMovementResponse{Movement: cashMovementToProto(movement), ExpectedCash: expected, Replayed: replayed}), nil
}

func (s *CashSessionService) RequestCashMovement(ctx context.Context, req *connect.Request[stockv1.RequestCashMovementRequest]) (*connect.Response[stockv1.RequestCashMovementResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "sales")
	if err != nil {
		return nil, err
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil {
		return nil, cashSessionInvalidArgument("sessão inválida")
	}
	key, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetIdempotencyKey()))
	if err != nil {
		return nil, cashSessionInvalidArgument("chave de idempotência inválida")
	}
	kind, err := cashMovementKindFromProto(req.Msg.GetKind())
	if err != nil {
		return nil, err
	}
	if err := ValidateCashMovementInput(kind, req.Msg.GetAmount(), req.Msg.GetReason(), true, true); err != nil {
		return nil, cashSessionInvalidArgument(err.Error())
	}
	record, replayed, err := s.store.Request(ctx, principal.TenantID, principal.UserID, string(sessionID), kind, req.Msg.GetAmount(), strings.TrimSpace(req.Msg.GetReason()), string(key))
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	return connect.NewResponse(&stockv1.RequestCashMovementResponse{Request: cashMovementRequestToProto(record), Replayed: replayed}), nil
}

func (s *CashSessionService) ListCashMovementRequests(ctx context.Context, req *connect.Request[stockv1.ListCashMovementRequestsRequest]) (*connect.Response[stockv1.ListCashMovementRequestsResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "sales")
	if err != nil {
		return nil, err
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil {
		return nil, cashSessionInvalidArgument("sessão inválida")
	}
	records, err := s.store.ListRequests(ctx, principal.TenantID, string(sessionID), principal.UserID, principal.HasRole("admin"))
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	response := &stockv1.ListCashMovementRequestsResponse{}
	for _, record := range records {
		response.Requests = append(response.Requests, cashMovementRequestToProto(record))
	}
	return connect.NewResponse(response), nil
}

func (s *CashSessionService) DecideCashMovementRequest(ctx context.Context, req *connect.Request[stockv1.DecideCashMovementRequestRequest]) (*connect.Response[stockv1.DecideCashMovementRequestResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	requestID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetRequestId()))
	if err != nil {
		return nil, cashSessionInvalidArgument("solicitação inválida")
	}
	key, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetIdempotencyKey()))
	if err != nil {
		return nil, cashSessionInvalidArgument("chave de idempotência inválida")
	}
	record, movement, replayed, err := s.store.Decide(ctx, principal.TenantID, principal.UserID, string(requestID), req.Msg.GetApprove(), string(key))
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	response := &stockv1.DecideCashMovementRequestResponse{Request: cashMovementRequestToProto(record), Replayed: replayed}
	if movement != nil {
		response.Movement = cashMovementToProto(*movement)
	}
	return connect.NewResponse(response), nil
}

func cashMovementRequestToProto(record CashMovementRequestRecord) *stockv1.CashMovementRequest {
	response := &stockv1.CashMovementRequest{Id: record.ID, SessionId: record.SessionID, Kind: cashMovementKindToProto(record.Kind), Amount: record.Amount, Reason: record.Reason, RequestedBy: record.RequestedBy, Status: record.Status, DecidedBy: record.DecidedBy, CreatedAt: timestamppb.New(record.CreatedAt.UTC())}
	if record.DecidedAt != nil {
		response.DecidedAt = timestamppb.New(record.DecidedAt.UTC())
	}
	return response
}

func (s *CashSessionService) CloseCashSession(ctx context.Context, req *connect.Request[stockv1.CloseCashSessionRequest]) (*connect.Response[stockv1.CloseCashSessionResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "sales")
	if err != nil {
		return nil, err
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil || req.Msg.GetCountedCash() < 0 {
		return nil, cashSessionInvalidArgument("sessão ou contagem de numerário inválida")
	}
	record, err := s.store.Close(ctx, principal.TenantID, principal.UserID, string(sessionID), req.Msg.GetCountedCash())
	if err != nil {
		return nil, cashSessionAPIError(err)
	}
	return connect.NewResponse(&stockv1.CloseCashSessionResponse{Session: cashSessionToProto(record)}), nil
}

func (s *CashSessionService) authenticate(ctx context.Context, header http.Header, roles ...string) (auth.Principal, error) {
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

func cashMovementKindFromProto(kind stockv1.CashMovementKind) (CashMovementKind, error) {
	switch kind {
	case stockv1.CashMovementKind_CASH_MOVEMENT_KIND_SUPPLY:
		return CashSupply, nil
	case stockv1.CashMovementKind_CASH_MOVEMENT_KIND_WITHDRAWAL:
		return CashWithdrawal, nil
	default:
		return "", cashSessionInvalidArgument("tipo de movimento de numerário inválido")
	}
}

func cashMovementKindToProto(kind CashMovementKind) stockv1.CashMovementKind {
	switch kind {
	case CashSupply:
		return stockv1.CashMovementKind_CASH_MOVEMENT_KIND_SUPPLY
	case CashWithdrawal:
		return stockv1.CashMovementKind_CASH_MOVEMENT_KIND_WITHDRAWAL
	default:
		return stockv1.CashMovementKind_CASH_MOVEMENT_KIND_UNSPECIFIED
	}
}

func cashSessionInvalidArgument(message string) error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(message))
}

func cashSessionToProto(record CashSessionRecord) *stockv1.CashSession {
	response := &stockv1.CashSession{
		Id: record.ID, RegisterId: record.RegisterID, RegisterCode: record.RegisterCode,
		RegisterName: record.RegisterName, OpenedBy: record.OpenedBy,
		OpeningFloat: record.OpeningFloat, ExpectedCash: record.ExpectedCash,
		OpenedAt: timestamppb.New(record.OpenedAt.UTC()),
	}
	if record.ClosedAt != nil {
		response.ClosedAt = timestamppb.New(record.ClosedAt.UTC())
	}
	if record.CountedCash != nil {
		response.CountedCash = *record.CountedCash
	}
	if record.CashDifference != nil {
		response.CashDifference = *record.CashDifference
	}
	return response
}

func cashMovementToProto(record CashMovementRecord) *stockv1.CashMovement {
	return &stockv1.CashMovement{
		Id: record.ID, SessionId: record.SessionID, Kind: cashMovementKindToProto(record.Kind),
		Amount: record.Amount, Reason: record.Reason, IdempotencyKey: record.IdempotencyKey,
		ActorUserId: record.ActorUserID, CreatedAt: timestamppb.New(record.CreatedAt.UTC()),
	}
}

func cashSessionAPIError(err error) error {
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return connectErr
	}
	if errors.Is(err, ErrInvalidCashCount) || errors.Is(err, ErrInvalidOpeningFloat) || errors.Is(err, ErrInvalidCashMovement) {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	if errors.Is(err, ErrCashRegisterInactive) || errors.Is(err, ErrCashSessionAlreadyOpen) || errors.Is(err, ErrCashSessionClosed) || errors.Is(err, ErrCashSessionAlreadyClosed) || errors.Is(err, ErrFiscalDocumentsPending) || errors.Is(err, ErrCashWouldBeNegative) || errors.Is(err, ErrCashAmountOverflow) {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return connect.NewError(connect.CodeNotFound, errors.New("terminal ou sessão de caixa não encontrado"))
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return connect.NewError(connect.CodeAlreadyExists, errors.New("a sessão ou operação de caixa já existe"))
		}
		if pgErr.Code == "23503" || pgErr.Code == "23514" || pgErr.Code == "22P02" {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("referência ou valor inválido"))
		}
	}
	return connect.NewError(connect.CodeInternal, errors.New("não foi possível concluir a operação"))
}

type cashSessionDB struct{ db *tenant.DB }

func (s cashSessionDB) GetActive(ctx context.Context, tenantID tenant.ID, registerID string) (CashSessionRecord, bool, error) {
	var record CashSessionRecord
	var found bool
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		record, err = scanCashSession(tx.QueryRow(ctx, cashSessionQuery+` WHERE s.tenant_id = $1 AND s.register_id = $2 AND s.closed_at IS NULL`, string(tenantID), registerID))
		if errors.Is(err, pgx.ErrNoRows) {
			found = false
			return nil
		}
		found = err == nil
		return err
	})
	return record, found, err
}

func (s cashSessionDB) Open(ctx context.Context, tenantID tenant.ID, actorID, registerID string, openingFloat int64, key string) (CashSessionRecord, bool, error) {
	var record CashSessionRecord
	var replayed bool
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var scanErr error
		var priorRecord CashSessionRecord
		var priorRegister string
		var priorFloat int64
		priorErr := tx.QueryRow(ctx, `SELECT id::STRING, register_id::STRING, opening_float FROM cash_sessions WHERE tenant_id = $1 AND idempotency_key = $2`, string(tenantID), key).Scan(&priorRecord.ID, &priorRegister, &priorFloat)
		if priorErr == nil {
			if priorRegister != registerID || priorFloat != openingFloat {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada para outra abertura"))
			}
			record, scanErr = scanCashSession(tx.QueryRow(ctx, cashSessionQuery+` WHERE s.tenant_id = $1 AND s.id = $2`, string(tenantID), priorRecord.ID))
			replayed = scanErr == nil
			return scanErr
		}
		if !errors.Is(priorErr, pgx.ErrNoRows) {
			return priorErr
		}
		var active bool
		if err := tx.QueryRow(ctx, `SELECT active FROM cash_registers WHERE tenant_id = $1 AND id = $2`, string(tenantID), registerID).Scan(&active); err != nil {
			return err
		}
		if !active {
			return ErrCashRegisterInactive
		}
		var hasOpen bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cash_sessions WHERE tenant_id = $1 AND register_id = $2 AND closed_at IS NULL)`, string(tenantID), registerID).Scan(&hasOpen); err != nil {
			return err
		}
		if err := CanOpenCashSession(active, hasOpen, openingFloat); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO cash_sessions (tenant_id, register_id, opened_by, opening_float, idempotency_key) VALUES ($1, $2, $3, $4, $5) RETURNING id::STRING`, string(tenantID), registerID, actorID, openingFloat, key).Scan(&id); err != nil {
			return err
		}
		record, scanErr = scanCashSession(tx.QueryRow(ctx, cashSessionQuery+` WHERE s.tenant_id = $1 AND s.id = $2`, string(tenantID), id))
		return scanErr
	})
	return record, replayed, err
}

func (s cashSessionDB) Record(ctx context.Context, tenantID tenant.ID, actorID, sessionID string, kind CashMovementKind, amount int64, reason, key string) (CashMovementRecord, int64, bool, error) {
	var movement CashMovementRecord
	var expected int64
	var replayed bool
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var prior CashMovementRecord
		var priorKind string
		var priorExpected int64
		priorErr := tx.QueryRow(ctx, `SELECT id::STRING, session_id::STRING, movement_type, amount, reason, idempotency_key::STRING, actor_user_id::STRING, created_at, expected_cash_after FROM cash_movements WHERE tenant_id = $1 AND idempotency_key = $2`, string(tenantID), key).Scan(&prior.ID, &prior.SessionID, &priorKind, &prior.Amount, &prior.Reason, &prior.IdempotencyKey, &prior.ActorUserID, &prior.CreatedAt, &priorExpected)
		if priorErr == nil {
			if prior.SessionID != sessionID || priorKind != string(kind) || prior.Amount != amount || prior.Reason != reason {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada em outro movimento"))
			}
			prior.Kind = CashMovementKind(priorKind)
			movement, expected, replayed = prior, priorExpected, true
			return nil
		}
		if !errors.Is(priorErr, pgx.ErrNoRows) {
			return priorErr
		}
		var session CashSession
		var closedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT opening_float, cash_sales, cash_refunds, closed_at FROM cash_sessions WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(tenantID), sessionID).Scan(&session.OpeningFloat, &session.CashSales, &session.CashRefunds, &closedAt); err != nil {
			return err
		}
		if closedAt != nil {
			return ErrCashSessionClosed
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount) FILTER (WHERE movement_type = 'supply'), 0)::INT8, COALESCE(sum(amount) FILTER (WHERE movement_type = 'withdrawal'), 0)::INT8 FROM cash_movements WHERE tenant_id = $1 AND session_id = $2`, string(tenantID), sessionID).Scan(&session.Supplies, &session.Withdrawals); err != nil {
			return err
		}
		updatedSession, err := ApplyCashMovement(session, kind, amount, reason, true, true)
		if err != nil {
			return err
		}
		session = updatedSession
		expected, err = ExpectedCash(session)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO cash_movements (tenant_id, session_id, movement_type, amount, reason, idempotency_key, actor_user_id, expected_cash_after) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id::STRING, created_at`, string(tenantID), sessionID, string(kind), amount, reason, key, actorID, expected).Scan(&movement.ID, &movement.CreatedAt)
		if err != nil {
			return err
		}
		movement.SessionID, movement.Kind, movement.Amount, movement.Reason, movement.IdempotencyKey, movement.ActorUserID = sessionID, kind, amount, reason, key, actorID
		return nil
	})
	return movement, expected, replayed, err
}

func (s cashSessionDB) Close(ctx context.Context, tenantID tenant.ID, actorID, sessionID string, counted int64) (CashSessionRecord, error) {
	var record CashSessionRecord
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var session CashSession
		var pending int64
		var closedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT opening_float, cash_sales, cash_refunds, unresolved_fiscal_documents, closed_at FROM cash_sessions WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(tenantID), sessionID).Scan(&session.OpeningFloat, &session.CashSales, &session.CashRefunds, &pending, &closedAt); err != nil {
			return err
		}
		if closedAt != nil {
			return ErrCashSessionAlreadyClosed
		}
		var pendingRequests bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cash_movement_requests WHERE tenant_id = $1 AND session_id = $2 AND status = 'pending')`, string(tenantID), sessionID).Scan(&pendingRequests); err != nil {
			return err
		}
		if pendingRequests {
			return connect.NewError(connect.CodeFailedPrecondition, errors.New("resolva as solicitações de caixa antes de fechar a sessão"))
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount) FILTER (WHERE movement_type = 'supply'), 0)::INT8, COALESCE(sum(amount) FILTER (WHERE movement_type = 'withdrawal'), 0)::INT8 FROM cash_movements WHERE tenant_id = $1 AND session_id = $2`, string(tenantID), sessionID).Scan(&session.Supplies, &session.Withdrawals); err != nil {
			return err
		}
		_, err := CloseCashSession(session, counted, pending > 0)
		if err != nil {
			return err
		}
		expected, err := ExpectedCash(session)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE cash_sessions SET closed_by = $3, counted_cash = $4, expected_cash = $5, cash_difference = $4 - $5, closed_at = now() WHERE tenant_id = $1 AND id = $2 AND closed_at IS NULL`, string(tenantID), sessionID, actorID, counted, expected)
		if err != nil {
			return err
		}
		record, err = scanCashSession(tx.QueryRow(ctx, cashSessionQuery+` WHERE s.tenant_id = $1 AND s.id = $2`, string(tenantID), sessionID))
		return err
	})
	return record, err
}

const cashSessionQuery = `SELECT s.id::STRING, s.register_id::STRING, r.code, r.name, s.opened_by::STRING, s.opening_float, s.cash_sales, s.cash_refunds,
	COALESCE((SELECT sum(m.amount) FROM cash_movements m WHERE m.tenant_id = s.tenant_id AND m.session_id = s.id AND m.movement_type = 'supply'), 0)::INT8,
	COALESCE((SELECT sum(m.amount) FROM cash_movements m WHERE m.tenant_id = s.tenant_id AND m.session_id = s.id AND m.movement_type = 'withdrawal'), 0)::INT8,
	s.opening_float + s.cash_sales - s.cash_refunds
	+ COALESCE((SELECT sum(m.amount) FROM cash_movements m WHERE m.tenant_id = s.tenant_id AND m.session_id = s.id AND m.movement_type = 'supply'), 0)
	- COALESCE((SELECT sum(m.amount) FROM cash_movements m WHERE m.tenant_id = s.tenant_id AND m.session_id = s.id AND m.movement_type = 'withdrawal'), 0),
	s.counted_cash, s.cash_difference, s.unresolved_fiscal_documents, s.opened_at, s.closed_at
	FROM cash_sessions s JOIN cash_registers r ON r.tenant_id = s.tenant_id AND r.id = s.register_id`

type cashSessionScanner interface{ Scan(...any) error }

func scanCashSession(row cashSessionScanner) (CashSessionRecord, error) {
	var record CashSessionRecord
	var closedAt *time.Time
	err := row.Scan(&record.ID, &record.RegisterID, &record.RegisterCode, &record.RegisterName, &record.OpenedBy, &record.OpeningFloat, &record.CashSales, &record.CashRefunds, &record.Supplies, &record.Withdrawals, &record.ExpectedCash, &record.CountedCash, &record.CashDifference, &record.UnresolvedFiscalDocuments, &record.OpenedAt, &closedAt)
	if err != nil {
		return record, err
	}
	record.ClosedAt = closedAt
	return record, nil
}
