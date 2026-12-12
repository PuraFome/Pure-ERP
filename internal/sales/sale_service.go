package sales

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	isocurrency "github.com/gromey/currency"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/genproto/googleapis/type/money"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type saleAuthenticator interface {
	Authenticate(context.Context, http.Header) (auth.Principal, error)
}

type SaleService struct {
	identity saleAuthenticator
	db       *tenant.DB
}

var _ stockv1connect.SalesServiceHandler = (*SaleService)(nil)

func NewSaleService(identity *auth.IdentityService, db *tenant.DB) *SaleService {
	return &SaleService{identity: identity, db: db}
}

func (s *SaleService) CompleteSale(ctx context.Context, req *connect.Request[stockv1.CompleteSaleRequest]) (*connect.Response[stockv1.CompleteSaleResponse], error) {
	principal, err := s.identity.Authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	if !principal.HasRole("sales") && !principal.HasRole("admin") {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("perfil sem permissão para esta operação"))
	}
	sessionID, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetSessionId()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("sessão inválida"))
	}
	key, err := tenant.ParseID(strings.TrimSpace(req.Msg.GetIdempotencyKey()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("chave de idempotência inválida"))
	}
	items, confirmations, confirmedCurrency, err := saleRequestItems(req.Msg.GetItems())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	payments := make([]Payment, 0, len(req.Msg.GetPayments()))
	for _, payment := range req.Msg.GetPayments() {
		payments = append(payments, Payment{Method: PaymentMethod(strings.TrimSpace(payment.GetMethod())), Amount: payment.GetAmountMinor()})
	}
	response, replayed, err := (saleDB{db: s.db}).Complete(ctx, principal, string(sessionID), string(key), items, confirmations, confirmedCurrency, payments)
	if err != nil {
		return nil, saleAPIError(err)
	}
	return connect.NewResponse(&stockv1.CompleteSaleResponse{Sale: response, Replayed: replayed}), nil
}

func (s *SaleService) ListSales(ctx context.Context, req *connect.Request[stockv1.ListSalesRequest]) (*connect.Response[stockv1.ListSalesResponse], error) {
	principal, err := s.identity.Authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	if !principal.HasRole("sales") && !principal.HasRole("admin") {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("perfil sem permissão para esta operação"))
	}
	search := strings.ToLower(strings.TrimSpace(req.Msg.GetSearchQuery()))
	if utf8.RuneCountInString(search) > 120 || req.Msg.GetOffset() < 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("termo de busca muito longo"))
	}
	var createdAfter, createdBefore *time.Time
	if timestamp := req.Msg.GetCreatedAfter(); timestamp != nil {
		if !timestamp.IsValid() {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("intervalo de data inválido"))
		}
		value := timestamp.AsTime()
		createdAfter = &value
	}
	if timestamp := req.Msg.GetCreatedBefore(); timestamp != nil {
		if !timestamp.IsValid() {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("intervalo de data inválido"))
		}
		value := timestamp.AsTime()
		createdBefore = &value
	}
	if createdAfter != nil && createdBefore != nil && !createdBefore.After(*createdAfter) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("intervalo de data inválido"))
	}
	search = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(search)
	limit := req.Msg.GetLimit()
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	response := &stockv1.ListSalesResponse{Sales: make([]*stockv1.Sale, 0)}
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		const where = `tenant_id=$1 AND ($2='' OR lower(id::STRING) LIKE $2 || '%' ESCAPE E'\\' OR lower(actor_user_id::STRING) LIKE $2 || '%' ESCAPE E'\\' OR lower(fiscal_status)= $2) AND created_at >= COALESCE($3::TIMESTAMPTZ,'-infinity'::TIMESTAMPTZ) AND created_at < COALESCE($4::TIMESTAMPTZ,'infinity'::TIMESTAMPTZ)`
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM sales WHERE `+where, string(principal.TenantID), search, createdAfter, createdBefore).Scan(&response.TotalCount); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::STRING FROM sales WHERE `+where+` ORDER BY created_at DESC,id DESC LIMIT $5 OFFSET $6`, string(principal.TenantID), search, createdAfter, createdBefore, limit, req.Msg.GetOffset())
		if err != nil {
			return err
		}
		ids := make([]string, 0, limit)
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		for _, id := range ids {
			sale, err := loadSale(ctx, tx, principal.TenantID, id)
			if err != nil {
				return err
			}
			response.Sales = append(response.Sales, sale)
		}
		return nil
	})
	if err != nil {
		return nil, saleAPIError(err)
	}
	return connect.NewResponse(response), nil
}

func saleRequestItems(input []*stockv1.SaleItemInput) ([]SaleItem, []PriceConfirmation, string, error) {
	if len(input) == 0 {
		return nil, nil, "", ErrEmptySale
	}
	items := make([]SaleItem, 0, len(input))
	prices := make(map[string]string, len(input))
	currency := ""
	for _, item := range input {
		if item == nil {
			return nil, nil, "", ErrInvalidSaleItem
		}
		id, err := tenant.ParseID(strings.TrimSpace(item.GetProductId()))
		if err != nil || item.GetQuantity() <= 0 || item.GetConfirmedUnitPrice() == nil {
			return nil, nil, "", ErrInvalidSaleItem
		}
		price := item.GetConfirmedUnitPrice()
		if price.GetCurrencyCode() == "" || price.GetUnits() < 0 || price.GetNanos() < 0 || price.GetNanos() >= 1_000_000_000 {
			return nil, nil, "", ErrInvalidPrice
		}
		if currency != "" && currency != price.GetCurrencyCode() {
			return nil, nil, "", ErrInvalidPrice
		}
		currency = price.GetCurrencyCode()
		decimal := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%d.%09d", price.GetUnits(), price.GetNanos()), "0"), ".")
		if prior, exists := prices[string(id)]; exists && strings.TrimRight(strings.TrimRight(prior, "0"), ".") != strings.TrimRight(strings.TrimRight(decimal, "0"), ".") {
			return nil, nil, "", ErrInvalidSaleItem
		}
		prices[string(id)] = decimal
		items = append(items, SaleItem{ProductID: string(id), Quantity: item.GetQuantity()})
	}
	aggregated, err := AggregateItems(items)
	if err != nil {
		return nil, nil, "", err
	}
	confirmations := make([]PriceConfirmation, 0, len(prices))
	for _, item := range aggregated {
		confirmations = append(confirmations, PriceConfirmation{ProductID: item.ProductID, UnitPrice: prices[item.ProductID]})
	}
	return aggregated, confirmations, currency, nil
}

type saleDB struct{ db *tenant.DB }

type saleProduct struct {
	ID, SKU, Name, UnitPrice string
	NCM, CFOP, TaxCode       string
	PISCode, COFINSCode      string
	TaxOrigin                *int32
	Unit                     string
	Active                   bool
	Available                int64
}

func (s saleDB) Complete(ctx context.Context, principal auth.Principal, sessionID, key string, items []SaleItem, confirmed []PriceConfirmation, confirmedCurrency string, payments []Payment) (*stockv1.Sale, bool, error) {
	var result *stockv1.Sale
	var replayed bool
	requestData, err := json.Marshal(struct {
		Session  string
		Currency string
		Items    []SaleItem
		Prices   []PriceConfirmation
		Payments []Payment
	}{sessionID, confirmedCurrency, items, confirmed, payments})
	if err != nil {
		return nil, false, err
	}
	fingerprint := sha256.Sum256(requestData)
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var oldID string
		var oldFingerprint []byte
		err := tx.QueryRow(ctx, `SELECT id::STRING, request_fingerprint FROM sales WHERE tenant_id = $1 AND idempotency_key = $2`, string(principal.TenantID), key).Scan(&oldID, &oldFingerprint)
		if err == nil {
			if string(oldFingerprint) != string(fingerprint[:]) {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada em outra venda"))
			}
			result, err = loadSale(ctx, tx, principal.TenantID, oldID)
			replayed = err == nil
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		var closedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT closed_at FROM cash_sessions WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(principal.TenantID), sessionID).Scan(&closedAt); err != nil {
			return err
		}
		if closedAt != nil {
			return ErrCashSessionClosed
		}
		var currency string
		var fiscalRequired bool
		if err := tx.QueryRow(ctx, `SELECT currency_code, fiscal_document_required FROM company_settings WHERE tenant_id = $1`, string(principal.TenantID)).Scan(&currency, &fiscalRequired); err != nil {
			return err
		}
		if currency != confirmedCurrency {
			return ErrPriceChanged
		}
		scale, err := saleCurrencyScale(currency)
		if err != nil {
			return err
		}
		products := make([]saleProduct, 0, len(items))
		currentPrices := make([]CurrentProductPrice, 0, len(items))
		lines := make([]SaleLine, 0, len(items))
		priced := make([]PricedSaleItem, 0, len(items))
		for _, item := range items {
			var product saleProduct
			if err := tx.QueryRow(ctx, `SELECT id::STRING, sku, name, sale_price::STRING, unit, active, COALESCE(ncm_code,''),COALESCE(cfop_code,''),COALESCE(tax_situation_code,''),tax_origin,COALESCE(pis_tax_situation_code,''),COALESCE(cofins_tax_situation_code,'') FROM products WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, string(principal.TenantID), item.ProductID).Scan(&product.ID, &product.SKU, &product.Name, &product.UnitPrice, &product.Unit, &product.Active, &product.NCM, &product.CFOP, &product.TaxCode, &product.TaxOrigin, &product.PISCode, &product.COFINSCode); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id = $1 AND product_id = $2 FOR UPDATE`, string(principal.TenantID), item.ProductID).Scan(&product.Available); errors.Is(err, pgx.ErrNoRows) {
				product.Available = 0
			} else if err != nil {
				return err
			}
			products = append(products, product)
			currentPrices = append(currentPrices, CurrentProductPrice{ProductID: product.ID, UnitPrice: product.UnitPrice, Active: product.Active})
			lines = append(lines, SaleLine{ProductID: product.ID, Active: product.Active, Unit: product.Unit, Quantity: item.Quantity, Available: product.Available})
			priced = append(priced, PricedSaleItem{ProductID: item.ProductID, Quantity: item.Quantity, UnitPrice: product.UnitPrice})
		}
		if err := ValidatePriceConfirmation(confirmed, currentPrices, scale); err != nil {
			return err
		}
		if err := ValidateSaleLines(lines); err != nil {
			return err
		}
		totalDecimal, err := CalculateTotal(priced, scale)
		if err != nil {
			return err
		}
		totalBig, ok := new(big.Int).SetString(strings.ReplaceAll(totalDecimal, ".", ""), 10)
		if !ok || !totalBig.IsInt64() {
			return ErrInvalidPrice
		}
		totalMinor := totalBig.Int64()
		if err := ValidatePayments(totalMinor, payments); err != nil {
			return err
		}
		cashAmount := int64(0)
		for _, payment := range payments {
			if payment.Method == PaymentCash {
				if cashAmount > int64(^uint64(0)>>1)-payment.Amount {
					return ErrInvalidPayment
				}
				cashAmount += payment.Amount
			}
		}
		fiscalStatus := "not_required"
		if fiscalRequired {
			fiscalStatus = "pending"
		}
		var saleID string
		if err := tx.QueryRow(ctx, `INSERT INTO sales (tenant_id, session_id, status, fiscal_status, currency_code, currency_scale, total_minor, idempotency_key, request_fingerprint, actor_user_id) VALUES ($1,$2,'completed',$3,$4,$5,$6,$7,$8,$9) RETURNING id::STRING`, string(principal.TenantID), sessionID, fiscalStatus, currency, scale, totalMinor, key, fingerprint[:], principal.UserID).Scan(&saleID); err != nil {
			return err
		}
		for i, product := range products {
			lineTotal := new(big.Int).Mul(mustPriceMinor(product.UnitPrice, scale), big.NewInt(items[i].Quantity))
			if !lineTotal.IsInt64() {
				return ErrInvalidPrice
			}
			if _, err := tx.Exec(ctx, `INSERT INTO sale_items (tenant_id,sale_id,product_id,sku,product_name,quantity,unit_price,line_total_minor,ncm_code,cfop_code,tax_situation_code,tax_origin,pis_tax_situation_code,cofins_tax_situation_code) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NULLIF($9,''),NULLIF($10,''),NULLIF($11,''),$12,NULLIF($13,''),NULLIF($14,''))`, string(principal.TenantID), saleID, product.ID, product.SKU, product.Name, items[i].Quantity, product.UnitPrice, lineTotal.Int64(), product.NCM, product.CFOP, product.TaxCode, product.TaxOrigin, product.PISCode, product.COFINSCode); err != nil {
				return err
			}
			ct, err := tx.Exec(ctx, `UPDATE stock_balances SET quantity = quantity - $3, updated_at = now() WHERE tenant_id = $1 AND product_id = $2 AND quantity >= $3`, string(principal.TenantID), product.ID, items[i].Quantity)
			if err != nil {
				return err
			}
			if ct.RowsAffected() != 1 {
				return ErrInsufficientStock
			}
			if _, err := tx.Exec(ctx, `INSERT INTO stock_movements (tenant_id, location_id, product_id, movement_type, quantity_delta, reason, source_reference, idempotency_key, actor_user_id) VALUES ($1,(SELECT id FROM stock_locations WHERE tenant_id = $1),$2,'sale',$3,'venda',$4,gen_random_uuid(),$5)`, string(principal.TenantID), product.ID, -items[i].Quantity, saleID, principal.UserID); err != nil {
				return err
			}
		}
		for i, payment := range payments {
			if _, err := tx.Exec(ctx, `INSERT INTO sale_payments (tenant_id,sale_id,payment_index,method,amount_minor) VALUES ($1,$2,$3,$4,$5)`, string(principal.TenantID), saleID, i, string(payment.Method), payment.Amount); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO payment_records (tenant_id,sale_id,cash_session_id,direction,method,amount_minor,currency_code_snapshot,recorded_by) VALUES ($1,$2,$3,'collection',$4,$5,$6,$7)`, string(principal.TenantID), saleID, sessionID, string(payment.Method), payment.Amount, currency, principal.UserID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE cash_sessions SET cash_sales = cash_sales + $3, unresolved_fiscal_documents = unresolved_fiscal_documents + $4 WHERE tenant_id = $1 AND id = $2 AND closed_at IS NULL`, string(principal.TenantID), sessionID, cashAmount, boolInt(fiscalRequired)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'sale',$3,'sale.complete',gen_random_uuid()::STRING,jsonb_build_object('total_minor',$4::INT8,'fiscal_status',$5::STRING))`, string(principal.TenantID), principal.UserID, saleID, totalMinor, fiscalStatus); err != nil {
			return err
		}
		result, err = loadSale(ctx, tx, principal.TenantID, saleID)
		return err
	})
	return result, replayed, err
}

func loadSale(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, id string) (*stockv1.Sale, error) {
	response := new(stockv1.Sale)
	var created time.Time
	if err := tx.QueryRow(ctx, `SELECT id::STRING,session_id::STRING,status,fiscal_status,currency_code,currency_scale,total_minor,idempotency_key::STRING,actor_user_id::STRING,created_at,COALESCE(fiscal_last_error_code,'') FROM sales WHERE tenant_id=$1 AND id=$2`, string(tenantID), id).Scan(&response.Id, &response.SessionId, &response.Status, &response.FiscalStatus, &response.CurrencyCode, &response.CurrencyScale, &response.TotalMinor, &response.IdempotencyKey, &response.ActorUserId, &created, &response.FiscalErrorCode); err != nil {
		return nil, err
	}
	response.CreatedAt = timestamppb.New(created.UTC())
	rows, err := tx.Query(ctx, `SELECT si.product_id::STRING,si.sku,si.product_name,si.quantity,si.unit_price::STRING,si.line_total_minor,COALESCE((SELECT sum(quantity_returned) FROM sale_return_items sri WHERE sri.tenant_id=si.tenant_id AND sri.sale_id=si.sale_id AND sri.product_id=si.product_id),0) FROM sale_items si WHERE si.tenant_id=$1 AND si.sale_id=$2 ORDER BY si.product_id`, string(tenantID), id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		item := new(stockv1.SaleItem)
		var price string
		if err := rows.Scan(&item.ProductId, &item.Sku, &item.ProductName, &item.Quantity, &price, &item.LineTotalMinor, &item.QuantityReturned); err != nil {
			rows.Close()
			return nil, err
		}
		item.UnitPrice, err = saleDecimalToMoney(price, response.CurrencyCode, int(response.CurrencyScale))
		if err != nil {
			rows.Close()
			return nil, err
		}
		response.Items = append(response.Items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	rows, err = tx.Query(ctx, `SELECT method,amount_minor FROM sale_payments WHERE tenant_id=$1 AND sale_id=$2 ORDER BY payment_index`, string(tenantID), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		payment := new(stockv1.SalePayment)
		if err := rows.Scan(&payment.Method, &payment.AmountMinor); err != nil {
			return nil, err
		}
		response.Payments = append(response.Payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND sale_id=$2 AND direction='refund'`, string(tenantID), id).Scan(&response.TotalRefundedMinor); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT id::STRING FROM sale_returns WHERE tenant_id=$1 AND sale_id=$2 ORDER BY created_at DESC,id DESC`, string(tenantID), id)
	if err != nil {
		return nil, err
	}
	returnIDs := make([]string, 0)
	for rows.Next() {
		var returnID string
		if err := rows.Scan(&returnID); err != nil {
			rows.Close()
			return nil, err
		}
		returnIDs = append(returnIDs, returnID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for _, returnID := range returnIDs {
		saleReturn, err := loadSaleReturn(ctx, tx, tenantID, returnID)
		if err != nil {
			return nil, err
		}
		response.Returns = append(response.Returns, saleReturn)
	}
	return response, nil
}

func saleCurrencyScale(code string) (int, error) {
	value, err := isocurrency.Identify(code)
	if err != nil || value.MinorUnits().String() == isocurrency.NotApplicable {
		return 0, ErrInvalidPrice
	}
	scale := value.MinorUnits().Int()
	if scale < 0 || scale > 9 {
		return 0, ErrInvalidPrice
	}
	return scale, nil
}

func mustPriceMinor(price string, scale int) *big.Int {
	minor, _ := parsePriceMinor(price, scale)
	return minor
}

func saleDecimalToMoney(price, code string, scale int) (*money.Money, error) {
	minor, err := parsePriceMinor(price, scale)
	if err != nil || !minor.IsInt64() {
		return nil, ErrInvalidPrice
	}
	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	whole, fraction := new(big.Int), new(big.Int)
	whole.QuoRem(minor, unit, fraction)
	if !whole.IsInt64() {
		return nil, ErrInvalidPrice
	}
	nanos := int64(0)
	if scale > 0 {
		factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(9-scale)), nil)
		fraction.Mul(fraction, factor)
		if !fraction.IsInt64() {
			return nil, ErrInvalidPrice
		}
		nanos = fraction.Int64()
	}
	return &money.Money{CurrencyCode: code, Units: whole.Int64(), Nanos: int32(nanos)}, nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func saleAPIError(err error) error {
	var ce *connect.Error
	if errors.As(err, &ce) {
		return ce
	}
	switch {
	case errors.Is(err, ErrEmptySale), errors.Is(err, ErrInvalidSaleItem), errors.Is(err, ErrInvalidQuantity), errors.Is(err, ErrInvalidPrice), errors.Is(err, ErrInvalidPayment), errors.Is(err, ErrPaymentTotalMismatch), errors.Is(err, ErrUnsupportedUnit):
		return connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, ErrInactiveProduct), errors.Is(err, ErrInsufficientStock), errors.Is(err, ErrPriceChanged), errors.Is(err, ErrCashSessionClosed):
		return connect.NewError(connect.CodeFailedPrecondition, err)
	case errors.Is(err, pgx.ErrNoRows):
		return connect.NewError(connect.CodeNotFound, errors.New("produto, sessão ou configuração da loja não encontrado"))
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return connect.NewError(connect.CodeAlreadyExists, errors.New("venda ou movimento duplicado"))
		}
		if pgErr.Code == "23503" || pgErr.Code == "23514" || pgErr.Code == "22P02" {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("referência ou valor de venda inválido"))
		}
	}
	return connect.NewError(connect.CodeInternal, errors.New("não foi possível concluir a venda"))
}
