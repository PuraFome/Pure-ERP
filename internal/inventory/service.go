package inventory

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	identity *auth.IdentityService
	tenantDB *tenant.DB
}

var _ stockv1connect.InventoryServiceHandler = (*Service)(nil)

func NewService(identity *auth.IdentityService, tenantDB *tenant.DB) *Service {
	return &Service{identity: identity, tenantDB: tenantDB}
}

func (s *Service) ListStock(ctx context.Context, req *connect.Request[stockv1.ListStockRequest]) (*connect.Response[stockv1.ListStockResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock", "sales")
	if err != nil {
		return nil, err
	}
	limit := req.Msg.GetLimit()
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || req.Msg.GetOffset() < 0 {
		return nil, invalidArgument("limite ou deslocamento inválido")
	}
	query := strings.ToLower(strings.TrimSpace(req.Msg.GetSearchQuery()))
	if utf8.RuneCountInString(query) > 120 {
		return nil, invalidArgument("pesquisa inválida")
	}
	response := &stockv1.ListStockResponse{Items: make([]*stockv1.StockItem, 0)}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		response.Items = response.Items[:0]
		where := `p.tenant_id = $1 AND ($2 = '' OR left(lower(p.name), length($2)) = $2 OR left(lower(p.sku), length($2)) = $2 OR left(lower(COALESCE(p.barcode, '')), length($2)) = $2) AND (NOT $3 OR (p.low_stock_threshold IS NOT NULL AND COALESCE(b.quantity, 0) <= p.low_stock_threshold))`
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM products p LEFT JOIN stock_balances b ON b.tenant_id = p.tenant_id AND b.product_id = p.id WHERE `+where, string(principal.TenantID), query, req.Msg.GetLowStockOnly()).Scan(&response.TotalCount); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT p.id::STRING, p.sku, COALESCE(p.barcode, ''), p.name, p.content_locale, p.low_stock_threshold, p.active, COALESCE(b.quantity, 0), p.low_stock_threshold IS NOT NULL AND COALESCE(b.quantity, 0) <= p.low_stock_threshold FROM products p LEFT JOIN stock_balances b ON b.tenant_id = p.tenant_id AND b.product_id = p.id WHERE `+where+` ORDER BY lower(p.name), p.id LIMIT $4 OFFSET $5`, string(principal.TenantID), query, req.Msg.GetLowStockOnly(), limit, req.Msg.GetOffset())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var product stockv1.Product
			var threshold *int64
			var balance int64
			var low bool
			if err := rows.Scan(&product.Id, &product.Sku, &product.Barcode, &product.Name, &product.ContentLocale, &threshold, &product.Active, &balance, &low); err != nil {
				return err
			}
			product.LowStockThreshold = threshold
			response.Items = append(response.Items, &stockv1.StockItem{Product: &product, PhysicalBalance: balance, LowStock: low})
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *Service) ListMovements(ctx context.Context, req *connect.Request[stockv1.ListMovementsRequest]) (*connect.Response[stockv1.ListMovementsResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock", "sales")
	if err != nil {
		return nil, err
	}
	limit := req.Msg.GetLimit()
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || req.Msg.GetOffset() < 0 {
		return nil, invalidArgument("limite ou deslocamento inválido")
	}
	productID := strings.TrimSpace(req.Msg.GetProductId())
	if productID != "" {
		parsed, err := tenant.ParseID(productID)
		if err != nil {
			return nil, invalidArgument("produto inválido")
		}
		productID = string(parsed)
	}
	response := &stockv1.ListMovementsResponse{Movements: make([]*stockv1.StockMovement, 0)}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		response.Movements = response.Movements[:0]
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE tenant_id = $1 AND ($2 = '' OR product_id = $2::UUID)`, string(principal.TenantID), productID).Scan(&response.TotalCount); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT m.id::STRING, m.product_id::STRING, p.name, p.sku, m.movement_type, m.quantity_delta, m.counted_quantity, m.reason, COALESCE(m.source_reference, ''), m.idempotency_key::STRING, m.actor_user_id::STRING, m.created_at FROM stock_movements m JOIN products p ON p.tenant_id = m.tenant_id AND p.id = m.product_id WHERE m.tenant_id = $1 AND ($2 = '' OR m.product_id = $2::UUID) ORDER BY m.created_at DESC, m.id DESC LIMIT $3 OFFSET $4`, string(principal.TenantID), productID, limit, req.Msg.GetOffset())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			movement := new(stockv1.StockMovement)
			var kind string
			var counted *int64
			var createdAt time.Time
			if err := rows.Scan(&movement.Id, &movement.ProductId, &movement.ProductName, &movement.Sku, &kind, &movement.QuantityDelta, &counted, &movement.Reason, &movement.SourceReference, &movement.IdempotencyKey, &movement.ActorUserId, &createdAt); err != nil {
				return err
			}
			movement.Kind = kindToProto(kind)
			movement.CountedQuantity = counted
			movement.CreatedAt = timestamppb.New(createdAt.UTC())
			response.Movements = append(response.Movements, movement)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *Service) RecordMovement(ctx context.Context, req *connect.Request[stockv1.RecordMovementRequest]) (*connect.Response[stockv1.RecordMovementResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	productID, err := tenant.ParseID(req.Msg.GetProductId())
	if err != nil {
		return nil, invalidArgument("produto inválido")
	}
	key, err := tenant.ParseID(req.Msg.GetIdempotencyKey())
	if err != nil {
		return nil, invalidArgument("chave de idempotência inválida")
	}
	kind, err := kindFromProto(req.Msg.GetKind())
	if err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(req.Msg.GetReason())
	reference := strings.TrimSpace(req.Msg.GetSourceReference())
	if utf8.RuneCountInString(reason) < 3 || utf8.RuneCountInString(reason) > 300 || utf8.RuneCountInString(reference) > 120 {
		return nil, invalidArgument("motivo ou referência inválidos")
	}
	quantity := req.Msg.GetQuantity()
	var counted *int64
	switch kind {
	case MovementOpeningBalance, MovementManualReceipt:
		if quantity <= 0 || req.Msg.CountedQuantity != nil {
			return nil, invalidArgument("quantidade de entrada inválida")
		}
	case MovementAdjustment:
		if req.Msg.CountedQuantity == nil || *req.Msg.CountedQuantity < 0 || quantity != 0 {
			return nil, invalidArgument("ajuste exige contagem física não negativa")
		}
		value := req.Msg.GetCountedQuantity()
		counted = &value
	}

	var response *stockv1.RecordMovementResponse
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var locationID string
		if err := tx.QueryRow(ctx, `SELECT id::STRING FROM stock_locations WHERE tenant_id = $1`, string(principal.TenantID)).Scan(&locationID); err != nil {
			return err
		}
		var prior stockv1.StockMovement
		var priorKind string
		var priorCounted *int64
		var priorCreated time.Time
		priorErr := tx.QueryRow(ctx, `SELECT id::STRING, product_id::STRING, movement_type, quantity_delta, counted_quantity, reason, COALESCE(source_reference, ''), idempotency_key::STRING, actor_user_id::STRING, created_at FROM stock_movements WHERE tenant_id = $1 AND idempotency_key = $2`, string(principal.TenantID), string(key)).Scan(&prior.Id, &prior.ProductId, &priorKind, &prior.QuantityDelta, &priorCounted, &prior.Reason, &prior.SourceReference, &prior.IdempotencyKey, &prior.ActorUserId, &priorCreated)
		if priorErr == nil {
			if prior.ProductId != string(productID) || priorKind != string(kind) || priorCounted == nil != (counted == nil) || priorCounted != nil && *priorCounted != *counted || prior.Reason != reason || prior.SourceReference != reference || kind != MovementAdjustment && prior.QuantityDelta != quantity {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada por outro movimento"))
			}
			var balance int64
			if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT quantity FROM stock_balances WHERE tenant_id = $1 AND product_id = $2 AND location_id = $3), 0)`, string(principal.TenantID), string(productID), locationID).Scan(&balance); err != nil {
				return err
			}
			prior.Kind = kindToProto(priorKind)
			prior.CountedQuantity = priorCounted
			prior.CreatedAt = timestamppb.New(priorCreated.UTC())
			response = &stockv1.RecordMovementResponse{Movement: &prior, NewBalance: balance, Replayed: true}
			return nil
		}
		if !errors.Is(priorErr, pgx.ErrNoRows) {
			return priorErr
		}
		var balance int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT quantity FROM stock_balances WHERE tenant_id = $1 AND product_id = $2 AND location_id = $3), 0)`, string(principal.TenantID), string(productID), locationID).Scan(&balance); err != nil {
			return err
		}
		delta := quantity
		if kind == MovementAdjustment {
			delta = *counted - balance
			if delta == 0 {
				return invalidArgument("a contagem física não altera o saldo")
			}
			if RequiresAdministratorApproval(kind, delta) && !principal.HasRole("admin") {
				return connect.NewError(connect.CodePermissionDenied, errors.New("ajustes que reduzem o saldo exigem confirmação de administrador"))
			}
		}
		if kind == MovementOpeningBalance {
			var openings int64
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM stock_movements WHERE tenant_id = $1 AND product_id = $2 AND movement_type = 'opening_balance'`, string(principal.TenantID), string(productID)).Scan(&openings); err != nil {
				return err
			}
			if openings > 0 {
				return ErrOpeningBalanceExists
			}
		}
		newBalance, err := ApplyMovement(balance, kind, delta)
		if err != nil {
			return err
		}
		var movement stockv1.StockMovement
		var createdAt time.Time
		if err := tx.QueryRow(ctx, `INSERT INTO stock_movements (tenant_id, location_id, product_id, movement_type, quantity_delta, counted_quantity, reason, source_reference, idempotency_key, actor_user_id) VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, $10) RETURNING id::STRING, created_at`, string(principal.TenantID), locationID, string(productID), string(kind), delta, counted, reason, reference, string(key), principal.UserID).Scan(&movement.Id, &createdAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id, location_id, product_id, quantity) VALUES ($1, $2, $3, $4) ON CONFLICT (tenant_id, location_id, product_id) DO UPDATE SET quantity = excluded.quantity, updated_at = now()`, string(principal.TenantID), locationID, string(productID), newBalance); err != nil {
			return err
		}
		movement.ProductId = string(productID)
		movement.Kind = kindToProto(string(kind))
		movement.QuantityDelta = delta
		movement.CountedQuantity = counted
		movement.Reason = reason
		movement.SourceReference = reference
		movement.IdempotencyKey = string(key)
		movement.ActorUserId = principal.UserID
		movement.CreatedAt = timestamppb.New(createdAt.UTC())
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id, id, actor_type, actor_user_id, entity_type, entity_id, action, correlation_id, metadata_minimal) VALUES ($1, gen_random_uuid(), 'user', $2, 'stock_movement', $3, 'stock.movement.record', gen_random_uuid()::STRING, jsonb_build_object('type', $4::TEXT, 'quantity_delta', $5::BIGINT))`, string(principal.TenantID), principal.UserID, movement.Id, string(kind), delta); err != nil {
			return err
		}
		response = &stockv1.RecordMovementResponse{Movement: &movement, NewBalance: newBalance}
		return nil
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *Service) ReconcileStock(ctx context.Context, req *connect.Request[stockv1.ReconcileStockRequest]) (*connect.Response[stockv1.ReconcileStockResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	response := &stockv1.ReconcileStockResponse{Discrepancies: make([]*stockv1.StockDiscrepancy, 0)}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		response.Discrepancies = response.Discrepancies[:0]
		rows, err := tx.Query(ctx, `SELECT p.id::STRING, p.sku, p.name, COALESCE(sum(m.quantity_delta), 0)::INT8, COALESCE(b.quantity, 0) FROM products p LEFT JOIN stock_movements m ON m.tenant_id = p.tenant_id AND m.product_id = p.id LEFT JOIN stock_balances b ON b.tenant_id = p.tenant_id AND b.product_id = p.id WHERE p.tenant_id = $1 GROUP BY p.tenant_id, p.id, p.sku, p.name, b.quantity HAVING COALESCE(sum(m.quantity_delta), 0) != COALESCE(b.quantity, 0) ORDER BY lower(p.name), p.id`, string(principal.TenantID))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			discrepancy := new(stockv1.StockDiscrepancy)
			if err := rows.Scan(&discrepancy.ProductId, &discrepancy.Sku, &discrepancy.ProductName, &discrepancy.LedgerBalance, &discrepancy.ProjectedBalance); err != nil {
				return err
			}
			response.Discrepancies = append(response.Discrepancies, discrepancy)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	response.CheckedAt = timestamppb.New(time.Now().UTC())
	return connect.NewResponse(response), nil
}

func (s *Service) authenticate(ctx context.Context, header http.Header, roles ...string) (auth.Principal, error) {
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

func kindFromProto(kind stockv1.MovementKind) (MovementKind, error) {
	switch kind {
	case stockv1.MovementKind_MOVEMENT_KIND_OPENING_BALANCE:
		return MovementOpeningBalance, nil
	case stockv1.MovementKind_MOVEMENT_KIND_MANUAL_RECEIPT:
		return MovementManualReceipt, nil
	case stockv1.MovementKind_MOVEMENT_KIND_ADJUSTMENT:
		return MovementAdjustment, nil
	default:
		return "", invalidArgument("tipo de movimento inválido")
	}
}

func kindToProto(kind string) stockv1.MovementKind {
	switch MovementKind(kind) {
	case MovementOpeningBalance:
		return stockv1.MovementKind_MOVEMENT_KIND_OPENING_BALANCE
	case MovementManualReceipt:
		return stockv1.MovementKind_MOVEMENT_KIND_MANUAL_RECEIPT
	case MovementAdjustment:
		return stockv1.MovementKind_MOVEMENT_KIND_ADJUSTMENT
	default:
		return stockv1.MovementKind_MOVEMENT_KIND_UNSPECIFIED
	}
}

func apiError(err error) error {
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return connectErr
	}
	if errors.Is(err, ErrInvalidMovement) || errors.Is(err, ErrNegativeBalance) || errors.Is(err, ErrOpeningBalanceExists) {
		return invalidArgument(err.Error())
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada"))
		case "23503", "23514", "22P02":
			return invalidArgument("referência ou valor inválido")
		}
	}
	return connect.NewError(connect.CodeInternal, errors.New("não foi possível concluir a operação"))
}

func invalidArgument(message string) error {
	return connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("%s", message))
}
