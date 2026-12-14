package reports

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	isocurrency "github.com/gromey/currency"
	"github.com/jackc/pgx/v5"
)

type authenticator interface {
	Authenticate(context.Context, http.Header) (auth.Principal, error)
}

type Service struct {
	identity authenticator
	db       *tenant.DB
}

var _ stockv1connect.ReportsServiceHandler = (*Service)(nil)

func NewService(identity *auth.IdentityService, db *tenant.DB) *Service {
	return &Service{identity: identity, db: db}
}

func (s *Service) GetDailySummary(ctx context.Context, req *connect.Request[stockv1.GetDailySummaryRequest]) (*connect.Response[stockv1.GetDailySummaryResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	var summary *stockv1.GetDailySummaryResponse
	if err := s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var err error
		summary, err = dailySummary(ctx, tx, principal.TenantID, time.Now().UTC())
		return err
	}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("não foi possível carregar os relatórios"))
	}
	return connect.NewResponse(summary), nil
}

func (s *Service) ExportCSV(w http.ResponseWriter, r *http.Request) {
	principal, err := s.identity.Authenticate(r.Context(), r.Header)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	dataset := r.PathValue("dataset")
	if !allowedDatasetRole(dataset, principal) {
		http.Error(w, "perfil sem permissão para esta exportação", http.StatusForbidden)
		return
	}
	filter, err := parseExportFilter(r.URL.Query(), dataset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	filename := "pure-erp-" + dataset + "-" + time.Now().UTC().Format("20060102") + ".csv"
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "no-store")
	err = s.db.WithTenant(r.Context(), principal.TenantID, func(tx pgx.Tx) error {
		return writeExportCSV(r.Context(), w, tx, principal.TenantID, dataset, filter)
	})
	if err != nil {
		// Headers/rows may already have been sent. Do not leak SQL or tenant data in the error body.
		return
	}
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

type exportFilter struct {
	start, end *time.Time
	status     string
	method     string
}

func parseExportFilter(query map[string][]string, dataset string) (exportFilter, error) {
	get := func(key string) string { return strings.TrimSpace(first(query[key])) }
	filter := exportFilter{status: get("status"), method: get("method")}
	for key, destination := range map[string]**time.Time{"start": &filter.start, "end": &filter.end} {
		if raw := get(key); raw != "" {
			value, err := time.Parse(time.RFC3339, raw)
			if err != nil {
				return exportFilter{}, fmt.Errorf("data %s inválida; use RFC3339", key)
			}
			utc := value.UTC()
			*destination = &utc
		}
	}
	if filter.start != nil && filter.end != nil && !filter.start.Before(*filter.end) {
		return exportFilter{}, errors.New("o início deve ser anterior ao fim")
	}
	if dataset != "sales" && (filter.status != "" || filter.method != "") {
		return exportFilter{}, errors.New("status e meio de pagamento só se aplicam à exportação de vendas")
	}
	if filter.status != "" && filter.status != "all" && filter.status != "completed" {
		return exportFilter{}, errors.New("estado de venda inválido")
	}
	if filter.method != "" && filter.method != "cash" && filter.method != "card" && filter.method != "pix" && filter.method != "other" {
		return exportFilter{}, errors.New("meio de pagamento inválido")
	}
	return filter, nil
}

func first(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func allowedDatasetRole(dataset string, principal auth.Principal) bool {
	switch dataset {
	case "products":
		return principal.HasRole("admin") || principal.HasRole("stock")
	case "balances", "movements":
		return principal.HasRole("admin") || principal.HasRole("stock") || principal.HasRole("sales")
	case "sales":
		return principal.HasRole("admin") || principal.HasRole("sales")
	default:
		return false
	}
}

func writeAuthError(w http.ResponseWriter, err error) {
	switch connect.CodeOf(err) {
	case connect.CodeUnauthenticated:
		http.Error(w, "autenticação necessária", http.StatusUnauthorized)
	case connect.CodePermissionDenied:
		http.Error(w, "perfil sem permissão", http.StatusForbidden)
	default:
		http.Error(w, "não foi possível autenticar", http.StatusInternalServerError)
	}
}

func dailySummary(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, now time.Time) (*stockv1.GetDailySummaryResponse, error) {
	var currency, zone string
	if err := tx.QueryRow(ctx, `SELECT currency_code,timezone FROM company_settings WHERE tenant_id=$1`, string(tenantID)).Scan(&currency, &zone); err != nil {
		return nil, err
	}
	unit, err := isocurrency.Identify(currency)
	if err != nil || unit.MinorUnits().String() == isocurrency.NotApplicable {
		return nil, errors.New("tenant currency has no minor scale")
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return nil, errors.New("tenant timezone is invalid")
	}
	localNow := now.In(location)
	start := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, location).UTC()
	end := time.Date(localNow.Year(), localNow.Month(), localNow.Day()+1, 0, 0, 0, 0, location).UTC()
	result := &stockv1.GetDailySummaryResponse{CurrencyCode: currency, CurrencyScale: int32(unit.MinorUnits().Int()), Payments: make([]*stockv1.ReportPaymentTotal, 0, 4), LowStockProducts: make([]*stockv1.LowStockProduct, 0, 20)}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(total_minor),0),count(*) FROM sales WHERE tenant_id=$1 AND status='completed' AND created_at >= $2 AND created_at < $3`, string(tenantID), start, end).Scan(&result.GrossMinor, &result.CompletedSaleCount); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT COALESCE(sum(amount_minor),0) FROM payment_records WHERE tenant_id=$1 AND direction='refund' AND created_at >= $2 AND created_at < $3`, string(tenantID), start, end).Scan(&result.RefundedMinor); err != nil {
		return nil, err
	}
	result.NetMinor = result.GrossMinor - result.RefundedMinor
	rows, err := tx.Query(ctx, `SELECT method,sum(amount_minor) FROM payment_records WHERE tenant_id=$1 AND direction='collection' AND created_at >= $2 AND created_at < $3 GROUP BY method ORDER BY method`, string(tenantID), start, end)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		payment := new(stockv1.ReportPaymentTotal)
		if err := rows.Scan(&payment.Method, &payment.AmountMinor); err != nil {
			rows.Close()
			return nil, err
		}
		result.Payments = append(result.Payments, payment)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM cash_sessions WHERE tenant_id=$1 AND closed_at IS NULL`, string(tenantID)).Scan(&result.OpenCashSessionCount); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM products p LEFT JOIN stock_balances b ON b.tenant_id=p.tenant_id AND b.product_id=p.id WHERE p.tenant_id=$1 AND p.active AND p.low_stock_threshold IS NOT NULL AND COALESCE(b.quantity,0) <= p.low_stock_threshold`, string(tenantID)).Scan(&result.LowStockCount); err != nil {
		return nil, err
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM catalog_requests WHERE tenant_id=$1 AND status='new'`, string(tenantID)).Scan(&result.NewCatalogRequestCount); err != nil {
		return nil, err
	}
	rows, err = tx.Query(ctx, `SELECT p.id::STRING,p.sku,p.name,COALESCE(b.quantity,0),p.low_stock_threshold FROM products p LEFT JOIN stock_balances b ON b.tenant_id=p.tenant_id AND b.product_id=p.id WHERE p.tenant_id=$1 AND p.active AND p.low_stock_threshold IS NOT NULL AND COALESCE(b.quantity,0) <= p.low_stock_threshold ORDER BY lower(p.name),p.id LIMIT 20`, string(tenantID))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		product := new(stockv1.LowStockProduct)
		if err := rows.Scan(&product.ProductId, &product.Sku, &product.Name, &product.Balance, &product.Threshold); err != nil {
			rows.Close()
			return nil, err
		}
		result.LowStockProducts = append(result.LowStockProducts, product)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	return result, nil
}

func writeExportCSV(ctx context.Context, response http.ResponseWriter, tx pgx.Tx, tenantID tenant.ID, dataset string, filter exportFilter) error {
	writer := csv.NewWriter(response)
	if _, err := response.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	write := func(values ...string) error { return writer.Write(values) }
	text := func(value string) string { return safeCSVText(value) }
	numeric := strconv.FormatInt
	var err error
	switch dataset {
	case "products":
		err = write("sku", "barcode", "name", "description", "category", "sale_price", "currency", "low_stock_threshold", "active", "public_visible")
		if err == nil {
			var rows pgx.Rows
			rows, err = tx.Query(ctx, `SELECT p.sku,COALESCE(p.barcode,''),p.name,p.description,COALESCE(c.name,''),p.sale_price::STRING,cs.currency_code,COALESCE(p.low_stock_threshold,0),p.active,p.public_visible FROM products p JOIN company_settings cs ON cs.tenant_id=p.tenant_id LEFT JOIN categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id WHERE p.tenant_id=$1 ORDER BY lower(p.name),p.id`, string(tenantID))
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var sku, barcode, name, description, category, price, currency string
					var threshold int64
					var active, public bool
					if err = rows.Scan(&sku, &barcode, &name, &description, &category, &price, &currency, &threshold, &active, &public); err != nil {
						break
					}
					err = write(text(sku), text(barcode), text(name), text(description), text(category), price, currency, numeric(threshold, 10), strconv.FormatBool(active), strconv.FormatBool(public))
					if err != nil {
						break
					}
				}
				if err == nil {
					err = rows.Err()
				}
			}
		}
	case "balances":
		err = write("sku", "name", "location", "quantity", "low_stock_threshold", "low_stock")
		if err == nil {
			var rows pgx.Rows
			rows, err = tx.Query(ctx, `SELECT p.sku,p.name,l.name,COALESCE(b.quantity,0),p.low_stock_threshold,(p.low_stock_threshold IS NOT NULL AND COALESCE(b.quantity,0)<=p.low_stock_threshold) FROM products p JOIN stock_locations l ON l.tenant_id=p.tenant_id LEFT JOIN stock_balances b ON b.tenant_id=p.tenant_id AND b.product_id=p.id AND b.location_id=l.id WHERE p.tenant_id=$1 ORDER BY lower(p.name),p.id`, string(tenantID))
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var sku, name, location string
					var quantity int64
					var threshold *int64
					var low bool
					if err = rows.Scan(&sku, &name, &location, &quantity, &threshold, &low); err != nil {
						break
					}
					thresholdValue := ""
					if threshold != nil {
						thresholdValue = numeric(*threshold, 10)
					}
					err = write(text(sku), text(name), text(location), numeric(quantity, 10), thresholdValue, strconv.FormatBool(low))
					if err != nil {
						break
					}
				}
				if err == nil {
					err = rows.Err()
				}
			}
		}
	case "movements":
		err = write("created_at_utc", "sku", "product_name", "type", "quantity_delta", "counted_quantity", "reason", "source_reference", "actor_user_id")
		if err == nil {
			var rows pgx.Rows
			rows, err = tx.Query(ctx, `SELECT m.created_at,p.sku,p.name,m.movement_type,m.quantity_delta,m.counted_quantity,m.reason,COALESCE(m.source_reference,''),m.actor_user_id::STRING FROM stock_movements m JOIN products p ON p.tenant_id=m.tenant_id AND p.id=m.product_id WHERE m.tenant_id=$1 AND m.created_at>=COALESCE($2::TIMESTAMPTZ,'-infinity'::TIMESTAMPTZ) AND m.created_at<COALESCE($3::TIMESTAMPTZ,'infinity'::TIMESTAMPTZ) ORDER BY m.created_at,m.id`, string(tenantID), filter.start, filter.end)
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var created time.Time
					var sku, name, kind, reason, reference, actor string
					var delta int64
					var counted *int64
					if err = rows.Scan(&created, &sku, &name, &kind, &delta, &counted, &reason, &reference, &actor); err != nil {
						break
					}
					countedValue := ""
					if counted != nil {
						countedValue = numeric(*counted, 10)
					}
					err = write(created.UTC().Format(time.RFC3339Nano), text(sku), text(name), kind, numeric(delta, 10), countedValue, text(reason), text(reference), actor)
					if err != nil {
						break
					}
				}
				if err == nil {
					err = rows.Err()
				}
			}
		}
	case "sales":
		err = write("sale_id", "created_at_utc", "status", "fiscal_status", "currency", "gross_minor", "refund_minor", "net_minor", "payment_methods", "items_json", "returns_json")
		if err == nil {
			var rows pgx.Rows
			rows, err = tx.Query(ctx, `SELECT s.id::STRING,s.created_at,s.status,s.fiscal_status,s.currency_code,s.total_minor,COALESCE((SELECT sum(pr.amount_minor) FROM payment_records pr WHERE pr.tenant_id=s.tenant_id AND pr.sale_id=s.id AND pr.direction='refund'),0),COALESCE((SELECT array_to_string(ARRAY(SELECT DISTINCT pr.method FROM payment_records pr WHERE pr.tenant_id=s.tenant_id AND pr.sale_id=s.id AND pr.direction='collection' ORDER BY pr.method), ';') FROM payment_records pr WHERE pr.tenant_id=s.tenant_id AND pr.sale_id=s.id AND pr.direction='collection'),''),COALESCE((SELECT json_agg(json_build_object('sku',si.sku,'name',si.product_name,'quantity',si.quantity,'unit_price',si.unit_price::STRING,'line_total_minor',si.line_total_minor))::STRING FROM sale_items si WHERE si.tenant_id=s.tenant_id AND si.sale_id=s.id),'[]'),COALESCE((SELECT json_agg(json_build_object('return_id',r.id::STRING,'status',r.status,'reason',r.reason,'refund_amount_minor',r.refund_amount_minor,'refund_method',r.refund_method,'items',COALESCE((SELECT json_agg(json_build_object('sku',ri.sku,'name',ri.product_name,'quantity_returned',ri.quantity_returned,'quantity_restockable',ri.quantity_restockable,'quantity_discarded',ri.quantity_discarded)) FROM sale_return_items ri WHERE ri.tenant_id=r.tenant_id AND ri.sale_return_id=r.id),'[]')))::STRING FROM sale_returns r WHERE r.tenant_id=s.tenant_id AND r.sale_id=s.id),'[]') FROM sales s WHERE s.tenant_id=$1 AND ($2='' OR s.status=$2) AND s.created_at>=COALESCE($3::TIMESTAMPTZ,'-infinity'::TIMESTAMPTZ) AND s.created_at<COALESCE($4::TIMESTAMPTZ,'infinity'::TIMESTAMPTZ) AND ($5='' OR EXISTS(SELECT 1 FROM payment_records f WHERE f.tenant_id=s.tenant_id AND f.sale_id=s.id AND f.direction='collection' AND f.method=$5)) ORDER BY s.created_at,s.id`, string(tenantID), filter.status, filter.start, filter.end, filter.method)
			if err == nil {
				defer rows.Close()
				for rows.Next() {
					var id, status, fiscal, currency, methods, items, returns string
					var created time.Time
					var gross, refunded int64
					if err = rows.Scan(&id, &created, &status, &fiscal, &currency, &gross, &refunded, &methods, &items, &returns); err != nil {
						break
					}
					err = write(id, created.UTC().Format(time.RFC3339Nano), status, fiscal, currency, numeric(gross, 10), numeric(refunded, 10), numeric(gross-refunded, 10), text(methods), text(items), text(returns))
					if err != nil {
						break
					}
				}
				if err == nil {
					err = rows.Err()
				}
			}
		}
	default:
		return errors.New("unsupported CSV dataset")
	}
	writer.Flush()
	if err != nil {
		return err
	}
	return writer.Error()
}

func safeCSVText(value string) string {
	trimmed := strings.TrimLeftFunc(value, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
	if trimmed == "" {
		return value
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}
