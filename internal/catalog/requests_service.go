package catalog

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *Service) ListCatalogRequests(ctx context.Context, req *connect.Request[stockv1.ListCatalogRequestsRequest]) (*connect.Response[stockv1.ListCatalogRequestsResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	limit, offset := req.Msg.GetLimit(), req.Msg.GetOffset()
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 200 || offset < 0 || offset > 10000 {
		return nil, invalidArgument("paginação inválida")
	}
	status := requestStatusName(req.Msg.GetStatus())
	if status == "invalid" {
		return nil, invalidArgument("estado de solicitação inválido")
	}
	productQuery := strings.ToLower(strings.TrimSpace(req.Msg.GetProductQuery()))
	if utf8.RuneCountInString(productQuery) > 120 {
		return nil, invalidArgument("filtro de produto muito longo")
	}
	productQuery = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(productQuery)
	var startAt, endAt *time.Time
	if timestamp := req.Msg.GetCreatedAtStart(); timestamp != nil {
		if err := timestamp.CheckValid(); err != nil {
			return nil, invalidArgument("data inicial inválida")
		}
		value := timestamp.AsTime().UTC()
		startAt = &value
	}
	if timestamp := req.Msg.GetCreatedAtEnd(); timestamp != nil {
		if err := timestamp.CheckValid(); err != nil {
			return nil, invalidArgument("data final inválida")
		}
		value := timestamp.AsTime().UTC()
		endAt = &value
	}
	if startAt != nil && endAt != nil && !startAt.Before(*endAt) {
		return nil, invalidArgument("a data inicial deve ser anterior à data final")
	}
	response := &stockv1.ListCatalogRequestsResponse{Requests: make([]*stockv1.CatalogRequest, 0)}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		if err := expireRequestsForTenant(ctx, tx, principal.TenantID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT r.id::STRING,r.product_id::STRING,p.name,r.quantity,COALESCE(r.customer_name,''),COALESCE(r.contact,''),r.status,r.notice_version,r.created_at,r.retention_until,r.personal_data_expired_at,COALESCE(r.internal_note,'') FROM catalog_requests r JOIN products p ON p.tenant_id=r.tenant_id AND p.id=r.product_id WHERE r.tenant_id=$1 AND ($2='' OR r.status=$2) AND ($3='' OR lower(p.name) LIKE $3 ESCAPE E'\\' OR lower(p.sku) LIKE $3 ESCAPE E'\\') AND ($4::TIMESTAMPTZ IS NULL OR r.created_at >= $4) AND ($5::TIMESTAMPTZ IS NULL OR r.created_at < $5) ORDER BY (r.status IN ('new','in_progress')) DESC,r.created_at DESC,r.id LIMIT $6 OFFSET $7`, string(principal.TenantID), status, searchPattern(productQuery), startAt, endAt, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			item := &stockv1.CatalogRequest{}
			var created time.Time
			var retention *time.Time
			var expiredAt *time.Time
			if err := rows.Scan(&item.Id, &item.ProductId, &item.ProductName, &item.Quantity, &item.CustomerName, &item.Contact, &status, &item.NoticeVersion, &created, &retention, &expiredAt, &item.InternalNote); err != nil {
				return err
			}
			item.Status = requestStatusEnum(status)
			item.CreatedAt = timestamppb.New(created.UTC())
			if retention != nil {
				item.RetentionUntil = timestamppb.New(retention.UTC())
			}
			item.PersonalDataExpired = expiredAt != nil
			response.Requests = append(response.Requests, item)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *Service) UpdateCatalogRequest(ctx context.Context, req *connect.Request[stockv1.UpdateCatalogRequestRequest]) (*connect.Response[stockv1.UpdateCatalogRequestResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, invalidArgument("solicitação inválida")
	}
	next := requestStatusName(req.Msg.GetStatus())
	noteProvided := req.Msg.InternalNote != nil
	note := req.Msg.GetInternalNote()
	if noteProvided && utf8.RuneCountInString(note) > 1000 {
		return nil, invalidArgument("nota interna excede 1000 caracteres")
	}
	if next == "" && !noteProvided {
		return nil, invalidArgument("estado de solicitação inválido")
	}
	if next == "invalid" {
		return nil, invalidArgument("estado de solicitação inválido")
	}
	var result *stockv1.CatalogRequest
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		if err := expireRequestsForTenant(ctx, tx, principal.TenantID); err != nil {
			return err
		}
		var previous, previousNote string
		if err := tx.QueryRow(ctx, `SELECT status,COALESCE(internal_note,'') FROM catalog_requests WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(principal.TenantID), string(id)).Scan(&previous, &previousNote); err != nil {
			return err
		}
		if next != "" && !validRequestTransition(previous, next) {
			return errInvalidRequestTransition
		}
		if next == "" {
			next = previous
		}
		if _, err := tx.Exec(ctx, `UPDATE catalog_requests SET status=$3,closed_at=CASE WHEN $3 IN ('closed','canceled','no_forecast') THEN COALESCE(closed_at,now()) ELSE NULL END,retention_until=CASE WHEN $3 IN ('closed','canceled','no_forecast') THEN now()+(request_retention_days::INT8*INTERVAL '1 day') ELSE retention_until END,internal_note=CASE WHEN $4 THEN NULLIF($5,'') ELSE internal_note END,updated_at=now() WHERE tenant_id=$1 AND id=$2`, string(principal.TenantID), string(id), next, noteProvided, note); err != nil {
			return err
		}
		if previous != next {
			if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id) VALUES ($1,gen_random_uuid(),'user',$2,'catalog_request',$3,$4,gen_random_uuid()::STRING)`, string(principal.TenantID), principal.UserID, string(id), "catalog_request.status."+previous+"_to_"+next); err != nil {
				return err
			}
		}
		if noteProvided && previousNote != note {
			if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id) VALUES ($1,gen_random_uuid(),'user',$2,'catalog_request',$3,'catalog_request.note.updated',gen_random_uuid()::STRING)`, string(principal.TenantID), principal.UserID, string(id)); err != nil {
				return err
			}
		}
		row := tx.QueryRow(ctx, `SELECT r.id::STRING,r.product_id::STRING,p.name,r.quantity,COALESCE(r.customer_name,''),COALESCE(r.contact,''),r.status,r.notice_version,r.created_at,r.retention_until,r.personal_data_expired_at,COALESCE(r.internal_note,'') FROM catalog_requests r JOIN products p ON p.tenant_id=r.tenant_id AND p.id=r.product_id WHERE r.tenant_id=$1 AND r.id=$2`, string(principal.TenantID), string(id))
		result, err = scanCatalogRequest(row)
		return err
	})
	if err != nil {
		if errors.Is(err, errInvalidRequestTransition) {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("transição de estado inválida"))
		}
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.UpdateCatalogRequestResponse{Request: result}), nil
}

var errInvalidRequestTransition = errors.New("invalid catalog request status transition")

func validRequestTransition(from, to string) bool {
	switch from {
	case "new":
		return to == "in_progress" || to == "canceled"
	case "in_progress":
		return to == "closed" || to == "canceled" || to == "no_forecast"
	default:
		return false
	}
}

func requestStatusName(status stockv1.CatalogRequestStatus) string {
	switch status {
	case stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NEW:
		return "new"
	case stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_IN_PROGRESS:
		return "in_progress"
	case stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CLOSED:
		return "closed"
	case stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CANCELED:
		return "canceled"
	case stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NO_FORECAST:
		return "no_forecast"
	case stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_UNSPECIFIED:
		return ""
	default:
		return "invalid"
	}
}
func requestStatusEnum(status string) stockv1.CatalogRequestStatus {
	switch status {
	case "new":
		return stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NEW
	case "in_progress":
		return stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_IN_PROGRESS
	case "closed":
		return stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CLOSED
	case "canceled":
		return stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CANCELED
	case "no_forecast":
		return stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NO_FORECAST
	default:
		return stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_UNSPECIFIED
	}
}

func scanCatalogRequest(row interface{ Scan(...any) error }) (*stockv1.CatalogRequest, error) {
	item := &stockv1.CatalogRequest{}
	var status string
	var created time.Time
	var retention, expiredAt *time.Time
	if err := row.Scan(&item.Id, &item.ProductId, &item.ProductName, &item.Quantity, &item.CustomerName, &item.Contact, &status, &item.NoticeVersion, &created, &retention, &expiredAt, &item.InternalNote); err != nil {
		return nil, err
	}
	item.Status = requestStatusEnum(status)
	item.CreatedAt = timestamppb.New(created.UTC())
	if retention != nil {
		item.RetentionUntil = timestamppb.New(retention.UTC())
	}
	item.PersonalDataExpired = expiredAt != nil
	return item, nil
}

func searchPattern(query string) string {
	if query == "" {
		return ""
	}
	return "%" + query + "%"
}

func expireRequestsForTenant(ctx context.Context, tx pgx.Tx, id tenant.ID) error {
	_, err := tx.Exec(ctx, `UPDATE catalog_requests SET customer_name=NULL,contact=NULL,request_fingerprint=NULL,personal_data_expired_at=now(),updated_at=now() WHERE tenant_id=$1 AND retention_until<=now() AND customer_name IS NOT NULL`, string(id))
	return err
}

// RunRetentionWorker purges contact details for every tenant; each update still
// executes under that tenant's forced RLS context.
func (s *PublicService) RunRetentionWorker(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if err := s.PurgeExpiredRequestData(ctx); err != nil {
			log.Printf("event=catalog_request_retention_purge_failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *PublicService) PurgeExpiredRequestData(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT id::STRING FROM tenants ORDER BY id`)
	if err != nil {
		return fmt.Errorf("list tenants for privacy retention: %w", err)
	}
	ids := make([]tenant.ID, 0)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			rows.Close()
			return err
		}
		id, err := tenant.ParseID(raw)
		if err != nil {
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
		if err := s.tenantDB.WithTenant(ctx, id, func(tx pgx.Tx) error { return expireRequestsForTenant(ctx, tx, id) }); err != nil {
			return fmt.Errorf("purge expired request data: %w", err)
		}
	}
	return nil
}
