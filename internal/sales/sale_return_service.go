package sales

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var _ stockv1connect.SalesServiceHandler = (*SaleService)(nil)

func (s *SaleService) CompleteSaleReturn(ctx context.Context, req *connect.Request[stockv1.CompleteSaleReturnRequest]) (*connect.Response[stockv1.CompleteSaleReturnResponse], error) {
	principal, err := s.identity.Authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	if !principal.HasRole("sales") && !principal.HasRole("admin") {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("perfil sem permissão para esta operação"))
	}
	saleID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSaleId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	key, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetIdempotencyKey()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	reason := strings.TrimSpace(req.Msg.GetReason())
	if utf8.RuneCountInString(reason) < 3 || utf8.RuneCountInString(reason) > 500 || hasReturnControlCharacters(reason) || req.Msg.GetRequestedRefundMinor() < 0 || len(req.Msg.GetItems()) == 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	items := make([]returnItemInput, 0, len(req.Msg.GetItems()))
	seen := make(map[string]bool, len(req.Msg.GetItems()))
	for _, item := range req.Msg.GetItems() {
		if item == nil || item.GetQuantityReturned() <= 0 || item.GetQuantityRestockable() < 0 || item.GetQuantityRestockable() > item.GetQuantityReturned() {
			return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
		}
		productID, parseErr := tenant.ParseID(strings.TrimSpace(item.GetProductId()))
		if parseErr != nil || seen[string(productID)] {
			return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
		}
		seen[string(productID)] = true
		items = append(items, returnItemInput{ProductID: string(productID), Returned: item.GetQuantityReturned(), Restockable: item.GetQuantityRestockable()})
	}
	result, replayed, err := (saleReturnDB{db: s.db}).Complete(ctx, principal, string(saleID), string(sessionID), string(key), reason, req.Msg.GetRequestedRefundMinor(), items)
	if err != nil {
		return nil, saleReturnAPIError(err)
	}
	return connect.NewResponse(&stockv1.CompleteSaleReturnResponse{SaleReturn: result, Replayed: replayed}), nil
}

func (s *SaleService) ApproveSaleReturnRefund(ctx context.Context, req *connect.Request[stockv1.ApproveSaleReturnRefundRequest]) (*connect.Response[stockv1.ApproveSaleReturnRefundResponse], error) {
	principal, err := s.identity.Authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	if !principal.HasRole("admin") {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("somente admin aprova reembolsos"))
	}
	returnID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSaleReturnId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	method := PaymentMethod(strings.TrimSpace(req.Msg.GetMethod()))
	reference := strings.TrimSpace(req.Msg.GetReference())
	if req.Msg.GetAmountMinor() <= 0 || !validPaymentMethod(method) || utf8.RuneCountInString(reference) > 200 || hasReturnControlCharacters(reference) {
		return nil, connect.NewError(connect.CodeInvalidArgument, ErrInvalidSaleReturn)
	}
	result, err := (saleReturnDB{db: s.db}).ApproveRefund(ctx, principal, string(returnID), string(sessionID), req.Msg.GetAmountMinor(), method, reference)
	if err != nil {
		return nil, saleReturnAPIError(err)
	}
	return connect.NewResponse(&stockv1.ApproveSaleReturnRefundResponse{SaleReturn: result}), nil
}

type returnItemInput struct {
	ProductID             string
	Returned, Restockable int64
}
type saleReturnDB struct{ db *tenant.DB }

func (s saleReturnDB) Complete(ctx context.Context, principal auth.Principal, saleID, sessionID, key, reason string, refund int64, items []returnItemInput) (*stockv1.SaleReturn, bool, error) {
	request, _ := json.Marshal(struct {
		Sale, Session, Reason string
		Refund                int64
		Items                 []returnItemInput
	}{saleID, sessionID, reason, refund, items})
	fingerprint := sha256.Sum256(request)
	var response *stockv1.SaleReturn
	var replayed bool
	err := s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var oldID string
		var oldFingerprint []byte
		err := tx.QueryRow(ctx, `SELECT id::STRING,request_fingerprint FROM sale_returns WHERE tenant_id=$1 AND idempotency_key=$2`, string(principal.TenantID), key).Scan(&oldID, &oldFingerprint)
		if err == nil {
			if string(oldFingerprint) != string(fingerprint[:]) {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência usada em outra devolução"))
			}
			response, err = loadSaleReturn(ctx, tx, principal.TenantID, oldID)
			replayed = err == nil
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var saleStatus, fiscalStatus, saleSessionID string
		if err := tx.QueryRow(ctx, `SELECT status,fiscal_status,session_id::STRING FROM sales WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(principal.TenantID), saleID).Scan(&saleStatus, &fiscalStatus, &saleSessionID); err != nil {
			return err
		}
		if saleStatus != "completed" || (fiscalStatus != "not_required" && fiscalStatus != "voided") {
			return ErrInvalidSaleReturn
		}
		if fiscalStatus == "voided" && sessionID != saleSessionID {
			return ErrInvalidSaleReturn
		}
		var closedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT closed_at FROM cash_sessions WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(principal.TenantID), sessionID).Scan(&closedAt); err != nil {
			return err
		}
		if closedAt != nil {
			return ErrCashSessionClosed
		}
		var received, refunded int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='collection'`, string(principal.TenantID), saleID).Scan(&received); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='refund'`, string(principal.TenantID), saleID).Scan(&refunded); err != nil {
			return err
		}
		if err := ValidateRefund(received, refunded, refund); err != nil {
			return err
		}
		var id string
		status := "completed"
		if refund > 0 {
			status = "refund_pending"
		}
		if err := tx.QueryRow(ctx, `INSERT INTO sale_returns (tenant_id,sale_id,cash_session_id,status,reason,idempotency_key,request_fingerprint,requested_refund_minor,actor_user_id) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id::STRING`, string(principal.TenantID), saleID, sessionID, status, reason, key, fingerprint[:], refund, principal.UserID).Scan(&id); err != nil {
			return err
		}
		for _, item := range items {
			var sku, name string
			var sold, already int64
			if err := tx.QueryRow(ctx, `SELECT si.sku,si.product_name,si.quantity,COALESCE((SELECT sum(sri.quantity_returned) FROM sale_return_items sri JOIN sale_returns sr ON sr.tenant_id=sri.tenant_id AND sr.id=sri.sale_return_id WHERE sri.tenant_id=si.tenant_id AND sri.sale_id=si.sale_id AND sri.product_id=si.product_id),0) FROM sale_items si WHERE si.tenant_id=$1 AND si.sale_id=$2 AND si.product_id=$3`, string(principal.TenantID), saleID, item.ProductID).Scan(&sku, &name, &sold, &already); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrInvalidSaleReturn
				}
				return err
			}
			if err := ValidateReturnQuantity(sold, already, item.Returned, item.Restockable); err != nil {
				return err
			}
			discarded := item.Returned - item.Restockable
			if _, err := tx.Exec(ctx, `INSERT INTO sale_return_items (tenant_id,sale_return_id,sale_id,product_id,sku,product_name,quantity_returned,quantity_restockable,quantity_discarded) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, string(principal.TenantID), id, saleID, item.ProductID, sku, name, item.Returned, item.Restockable, discarded); err != nil {
				return err
			}
			if item.Restockable > 0 {
				balance, err := tx.Exec(ctx, `UPDATE stock_balances SET quantity=quantity+$3,updated_at=now() WHERE tenant_id=$1 AND product_id=$2`, string(principal.TenantID), item.ProductID, item.Restockable)
				if err != nil {
					return err
				}
				if balance.RowsAffected() != 1 {
					return ErrInvalidSaleReturn
				}
				if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (tenant_id,location_id,product_id,movement_type,quantity_delta,reason,source_reference,idempotency_key,actor_user_id) VALUES ($1,(SELECT id FROM stock_locations WHERE tenant_id=$1),$2,'return',$3,$4,$5,gen_random_uuid(),$6)`, string(principal.TenantID), item.ProductID, item.Restockable, reason, id, principal.UserID); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'sale_return',$3,'sale_return.complete',gen_random_uuid()::STRING,jsonb_build_object('sale_id',$4::STRING,'requested_refund_minor',$5::INT8))`, string(principal.TenantID), principal.UserID, id, saleID, refund); err != nil {
			return err
		}
		if fiscalStatus == "voided" && refund == 0 {
			if err := finalizeFiscalCommercialReversal(ctx, tx, principal.TenantID, saleID); err != nil {
				return err
			}
		}
		response, err = loadSaleReturn(ctx, tx, principal.TenantID, id)
		return err
	})
	return response, replayed, err
}

func (s saleReturnDB) ApproveRefund(ctx context.Context, principal auth.Principal, returnID, sessionID string, amount int64, method PaymentMethod, reference string) (*stockv1.SaleReturn, error) {
	var response *stockv1.SaleReturn
	err := s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var saleID, status, currency string
		var requested int64
		if err := tx.QueryRow(ctx, `SELECT sale_id::STRING FROM sale_returns WHERE tenant_id=$1 AND id=$2`, string(principal.TenantID), returnID).Scan(&saleID); err != nil {
			return err
		}
		var fiscalStatus, saleSessionID string
		if err := tx.QueryRow(ctx, `SELECT fiscal_status,session_id::STRING FROM sales WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(principal.TenantID), saleID).Scan(&fiscalStatus, &saleSessionID); err != nil {
			return err
		}
		if fiscalStatus == "voided" && sessionID != saleSessionID {
			return ErrInvalidSaleReturn
		}
		if err := tx.QueryRow(ctx, `SELECT sale_id::STRING,status,requested_refund_minor FROM sale_returns WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(principal.TenantID), returnID).Scan(&saleID, &status, &requested); err != nil {
			return err
		}
		if status != "refund_pending" || amount > requested {
			return ErrSaleReturnNotRefundable
		}
		var closedAt *time.Time
		cash := CashSession{}
		if err := tx.QueryRow(ctx, `SELECT closed_at,opening_float,cash_sales,cash_refunds,COALESCE((SELECT sum(amount) FROM cash_movements WHERE tenant_id=$1 AND session_id=$2 AND movement_type='supply'),0),COALESCE((SELECT sum(amount) FROM cash_movements WHERE tenant_id=$1 AND session_id=$2 AND movement_type='withdrawal'),0) FROM cash_sessions WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(principal.TenantID), sessionID).Scan(&closedAt, &cash.OpeningFloat, &cash.CashSales, &cash.CashRefunds, &cash.Supplies, &cash.Withdrawals); err != nil {
			return err
		}
		if closedAt != nil {
			return ErrCashSessionClosed
		}
		var received, refunded int64
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='collection'`, string(principal.TenantID), saleID).Scan(&received); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='refund'`, string(principal.TenantID), saleID).Scan(&refunded); err != nil {
			return err
		}
		if err := ValidateRefund(received, refunded, amount); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT currency_code FROM sales WHERE tenant_id=$1 AND id=$2`, string(principal.TenantID), saleID).Scan(&currency); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO payment_records (tenant_id,sale_id,sale_return_id,cash_session_id,direction,method,amount_minor,currency_code_snapshot,recorded_by,reference) VALUES ($1,$2,$3,$4,'refund',$5,$6,$7,$8,NULLIF($9,''))`, string(principal.TenantID), saleID, returnID, sessionID, string(method), amount, currency, principal.UserID, reference); err != nil {
			return err
		}
		if method == PaymentCash {
			cash.CashRefunds += amount
			if _, err := ExpectedCash(cash); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE cash_sessions SET cash_refunds=cash_refunds+$3 WHERE tenant_id=$1 AND id=$2 AND closed_at IS NULL`, string(principal.TenantID), sessionID, amount); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE sale_returns SET status='refunded',refund_amount_minor=$3,refund_method=$4,refund_reference=NULLIF($5,''),cash_session_id=$6,approved_by=$7,refunded_at=now() WHERE tenant_id=$1 AND id=$2`, string(principal.TenantID), returnID, amount, string(method), reference, sessionID, principal.UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'sale_return',$3,'sale_return.refund',gen_random_uuid()::STRING,jsonb_build_object('amount_minor',$4::INT8,'method',$5::STRING))`, string(principal.TenantID), principal.UserID, returnID, amount, string(method)); err != nil {
			return err
		}
		if fiscalStatus == "voided" {
			if err := finalizeFiscalCommercialReversal(ctx, tx, principal.TenantID, saleID); err != nil {
				return err
			}
		}
		loaded, loadErr := loadSaleReturn(ctx, tx, principal.TenantID, returnID)
		response = loaded
		return loadErr
	})
	return response, err
}

// finalizeFiscalCommercialReversal resolves the cash-session blocker only after
// every sold unit has been returned and every collected amount refunded.
func finalizeFiscalCommercialReversal(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, saleID string) error {
	var complete bool
	if err := tx.QueryRow(ctx, `SELECT
		NOT EXISTS (
			SELECT 1 FROM sale_items si
			LEFT JOIN (
				SELECT sri.tenant_id,sri.sale_id,sri.product_id,sum(sri.quantity_returned) AS returned
				FROM sale_return_items sri
			JOIN sale_returns sr ON sr.tenant_id=sri.tenant_id AND sr.id=sri.sale_return_id
			WHERE sri.tenant_id=$1 AND sri.sale_id=$2 AND sr.status IN ('completed','refunded')
				GROUP BY sri.tenant_id,sri.sale_id,sri.product_id
			) returned ON returned.tenant_id=si.tenant_id AND returned.sale_id=si.sale_id AND returned.product_id=si.product_id
			WHERE si.tenant_id=$1 AND si.sale_id=$2 AND COALESCE(returned.returned,0) <> si.quantity
		)
		AND (SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='collection')
			= (SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='refund')`, string(tenantID), saleID).Scan(&complete); err != nil {
		return err
	}
	if !complete {
		return nil
	}
	var sessionID string
	if err := tx.QueryRow(ctx, `UPDATE sales SET commercial_reversed_at=statement_timestamp() WHERE tenant_id=$1 AND id=$2 AND fiscal_status='voided' AND commercial_reversed_at IS NULL RETURNING session_id::STRING`, string(tenantID), saleID).Scan(&sessionID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}
	ct, err := tx.Exec(ctx, `UPDATE cash_sessions SET unresolved_fiscal_documents=unresolved_fiscal_documents-1 WHERE tenant_id=$1 AND id=$2 AND unresolved_fiscal_documents>0`, string(tenantID), sessionID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() != 1 {
		return ErrFiscalCounterInconsistent
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'system','sale',$2,'sale.fiscal.commercial_reversal',gen_random_uuid()::STRING,'{}'::JSONB)`, string(tenantID), saleID); err != nil {
		return err
	}
	return nil
}

func loadSaleReturn(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, id string) (*stockv1.SaleReturn, error) {
	response := new(stockv1.SaleReturn)
	var created time.Time
	if err := tx.QueryRow(ctx, `SELECT id::STRING,sale_id::STRING,cash_session_id::STRING,status,reason,refund_amount_minor,COALESCE(refund_method,''),actor_user_id::STRING,created_at,requested_refund_minor FROM sale_returns WHERE tenant_id=$1 AND id=$2`, string(tenantID), id).Scan(&response.Id, &response.SaleId, &response.SessionId, &response.Status, &response.Reason, &response.RefundAmountMinor, &response.RefundMethod, &response.ActorUserId, &created, &response.RequestedRefundMinor); err != nil {
		return nil, err
	}
	response.CreatedAt = timestamppb.New(created.UTC())
	rows, err := tx.Query(ctx, `SELECT product_id::STRING,sku,product_name,quantity_returned,quantity_restockable,quantity_discarded FROM sale_return_items WHERE tenant_id=$1 AND sale_return_id=$2 ORDER BY product_id`, string(tenantID), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item := new(stockv1.SaleReturnItem)
		if err := rows.Scan(&item.ProductId, &item.Sku, &item.ProductName, &item.QuantityReturned, &item.QuantityRestockable, &item.QuantityDiscarded); err != nil {
			return nil, err
		}
		response.Items = append(response.Items, item)
	}
	return response, rows.Err()
}

func saleReturnAPIError(err error) error {
	var ce *connect.Error
	if errors.As(err, &ce) {
		return ce
	}
	switch {
	case errors.Is(err, ErrInvalidSaleReturn), errors.Is(err, ErrSaleReturnQuantityExceeded), errors.Is(err, ErrInvalidRefund), errors.Is(err, ErrRefundExceedsReceipts):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, ErrSaleReturnNotRefundable):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, ErrCashSessionClosed), errors.Is(err, ErrCashWouldBeNegative):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return connect.NewError(connect.CodeInternal, fmt.Errorf("falha ao registrar devolução: %w", err))
}

func hasReturnControlCharacters(value string) bool {
	for _, r := range value {
		if r < ' ' || r == 0x7f {
			return true
		}
	}
	return false
}
