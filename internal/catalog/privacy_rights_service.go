package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *PrivacyService) CreatePrivacyCase(ctx context.Context, req *connect.Request[stockv1.CreatePrivacyCaseRequest]) (*connect.Response[stockv1.CreatePrivacyCaseResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	rightType := privacyRightTypeName(req.Msg.GetRightType())
	if rightType == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("tipo de pedido inválido"))
	}
	var result *stockv1.PrivacyCase
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO privacy_cases (tenant_id,right_type,status,created_by) VALUES ($1,$2,'received',$3) RETURNING id::STRING`, string(principal.TenantID), rightType, principal.UserID).Scan(&id); err != nil {
			return err
		}
		if err := privacyCaseAudit(ctx, tx, principal, id, "privacy.case.created."+rightType, nil); err != nil {
			return err
		}
		result, err = loadPrivacyCase(ctx, tx, principal.TenantID, id)
		return err
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.CreatePrivacyCaseResponse{PrivacyCase: result}), nil
}

func (s *PrivacyService) ListPrivacyCases(ctx context.Context, req *connect.Request[stockv1.ListPrivacyCasesRequest]) (*connect.Response[stockv1.ListPrivacyCasesResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	limit, offset := req.Msg.GetLimit(), req.Msg.GetOffset()
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 10000 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("paginação inválida"))
	}
	response := &stockv1.ListPrivacyCasesResponse{PrivacyCases: make([]*stockv1.PrivacyCase, 0)}
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id::STRING,right_type,status,received_at,identity_verified_at,COALESCE(identity_verified_by::STRING,''),forwarded_at,completed_at,controller_due_at,created_by::STRING,updated_at FROM privacy_cases WHERE tenant_id=$1 ORDER BY received_at DESC,id LIMIT $2 OFFSET $3`, string(principal.TenantID), limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			item, err := scanPrivacyCase(rows)
			if err != nil {
				return err
			}
			response.PrivacyCases = append(response.PrivacyCases, item)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *PrivacyService) UpdatePrivacyCase(ctx context.Context, req *connect.Request[stockv1.UpdatePrivacyCaseRequest]) (*connect.Response[stockv1.UpdatePrivacyCaseResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("protocolo inválido"))
	}
	next := privacyCaseStatusName(req.Msg.GetStatus())
	if next == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("estado do protocolo inválido"))
	}
	verifiedRequested := req.Msg.IdentityVerified != nil && req.Msg.GetIdentityVerified()
	if req.Msg.ControllerDueAt != nil && req.Msg.ControllerDueAt.CheckValid() != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("prazo interno inválido"))
	}
	var result *stockv1.PrivacyCase
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		current, err := scanPrivacyCase(tx.QueryRow(ctx, privacyCaseSelect+` FOR UPDATE`, string(principal.TenantID), string(id)))
		if err != nil {
			return err
		}
		currentStatus := privacyCaseStatusName(current.Status)
		verifiedAfter := current.IdentityVerifiedAt != nil || verifiedRequested
		if req.Msg.IdentityVerified != nil && !req.Msg.GetIdentityVerified() {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("a verificação registrada não pode ser removida"))
		}
		if !privacyCaseCanTransition(currentStatus, next, verifiedAfter) {
			return connect.NewError(connect.CodeFailedPrecondition, errors.New("transição de protocolo inválida"))
		}
		if (next == "verified" || next == "forwarded" || next == "in_progress" || next == "completed") && !verifiedAfter {
			return connect.NewError(connect.CodeFailedPrecondition, errors.New("verifique a identidade antes de prosseguir"))
		}
		var dueAt any
		if req.Msg.ControllerDueAt != nil {
			dueAt = req.Msg.ControllerDueAt.AsTime().UTC()
		}
		_, err = tx.Exec(ctx, `UPDATE privacy_cases SET status=$3,identity_verified_at=CASE WHEN $4 THEN COALESCE(identity_verified_at,now()) ELSE identity_verified_at END,identity_verified_by=CASE WHEN $4 THEN COALESCE(identity_verified_by,$5) ELSE identity_verified_by END,forwarded_at=CASE WHEN $3='forwarded' THEN COALESCE(forwarded_at,now()) ELSE forwarded_at END,completed_at=CASE WHEN $3 IN ('completed','rejected') THEN COALESCE(completed_at,now()) ELSE NULL END,controller_due_at=COALESCE($6,controller_due_at),updated_at=now() WHERE tenant_id=$1 AND id=$2`, string(principal.TenantID), string(id), next, verifiedRequested, principal.UserID, dueAt)
		if err != nil {
			return err
		}
		if currentStatus != next {
			if err := privacyCaseAudit(ctx, tx, principal, string(id), "privacy.case.status."+currentStatus+"_to_"+next, nil); err != nil {
				return err
			}
		}
		if verifiedRequested && current.IdentityVerifiedAt == nil {
			if err := privacyCaseAudit(ctx, tx, principal, string(id), "privacy.case.identity_verified", nil); err != nil {
				return err
			}
		}
		if req.Msg.ControllerDueAt != nil {
			if err := privacyCaseAudit(ctx, tx, principal, string(id), "privacy.case.controller_due_set", nil); err != nil {
				return err
			}
		}
		result, err = loadPrivacyCase(ctx, tx, principal.TenantID, string(id))
		return err
	})
	if err != nil {
		return nil, privacyRightsError(err)
	}
	return connect.NewResponse(&stockv1.UpdatePrivacyCaseResponse{PrivacyCase: result}), nil
}

func (s *PrivacyService) SearchCatalogRequestsForPrivacy(ctx context.Context, req *connect.Request[stockv1.SearchCatalogRequestsForPrivacyRequest]) (*connect.Response[stockv1.SearchCatalogRequestsForPrivacyResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	caseID, err := tenant.ParseID(req.Msg.GetCaseId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("protocolo inválido"))
	}
	contact := req.Msg.GetContact()
	if err := validatePrivacyContactSearch(contact); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	limit := req.Msg.GetLimit()
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 50 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("limite de busca inválido"))
	}
	response := &stockv1.SearchCatalogRequestsForPrivacyResponse{Requests: make([]*stockv1.CatalogRequest, 0)}
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		if err := requireVerifiedPrivacyCase(ctx, tx, principal.TenantID, string(caseID), false); err != nil {
			return err
		}
		if err := expireRequestsForTenant(ctx, tx, principal.TenantID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT r.id::STRING,r.product_id::STRING,p.name,r.quantity,COALESCE(r.customer_name,''),COALESCE(r.contact,''),r.status,r.notice_version,r.created_at,r.retention_until,r.personal_data_expired_at,''::STRING FROM catalog_requests r JOIN products p ON p.tenant_id=r.tenant_id AND p.id=r.product_id WHERE r.tenant_id=$1 AND r.contact=$2 AND r.customer_name IS NOT NULL AND r.retention_until>now() ORDER BY r.created_at DESC,r.id LIMIT $3`, string(principal.TenantID), contact, limit)
		if err != nil {
			return err
		}
		var matched []*stockv1.CatalogRequest
		for rows.Next() {
			item, err := scanCatalogRequest(rows)
			if err != nil {
				rows.Close()
				return err
			}
			matched = append(matched, item)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		for _, item := range matched {
			if _, err := tx.Exec(ctx, `INSERT INTO privacy_case_catalog_requests (tenant_id,privacy_case_id,catalog_request_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, string(principal.TenantID), string(caseID), item.Id); err != nil {
				return err
			}
		}
		if err := privacyCaseAudit(ctx, tx, principal, string(caseID), "privacy.case.catalog_search", map[string]any{"match_count": len(matched)}); err != nil {
			return err
		}
		response.Requests = matched
		return nil
	})
	if err != nil {
		return nil, privacyRightsError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *PrivacyService) ExportCatalogRequestsForPrivacy(ctx context.Context, req *connect.Request[stockv1.ExportCatalogRequestsForPrivacyRequest]) (*connect.Response[stockv1.ExportCatalogRequestsForPrivacyResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	caseID, err := tenant.ParseID(req.Msg.GetCaseId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("protocolo inválido"))
	}
	requestIDs, err := privacyRequestIDs(req.Msg.GetRequestIds())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	var content []byte
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		if err := requireVerifiedPrivacyCase(ctx, tx, principal.TenantID, string(caseID), false); err != nil {
			return err
		}
		if err := expireRequestsForTenant(ctx, tx, principal.TenantID); err != nil {
			return err
		}
		records, err := loadLinkedPrivacyRequests(ctx, tx, principal.TenantID, string(caseID), requestIDs)
		if err != nil {
			return err
		}
		content, err = json.Marshal(struct {
			Protocol string                    `json:"protocol"`
			Requests []*stockv1.CatalogRequest `json:"requests"`
		}{Protocol: string(caseID), Requests: records})
		if err != nil {
			return err
		}
		return privacyCaseAudit(ctx, tx, principal, string(caseID), "privacy.case.catalog_export", map[string]any{"record_count": len(records)})
	})
	if err != nil {
		return nil, privacyRightsError(err)
	}
	return connect.NewResponse(&stockv1.ExportCatalogRequestsForPrivacyResponse{JsonContent: content, Filename: "solicitacoes-" + string(caseID) + ".json"}), nil
}

func (s *PrivacyService) CorrectCatalogRequestPersonalData(ctx context.Context, req *connect.Request[stockv1.CorrectCatalogRequestPersonalDataRequest]) (*connect.Response[stockv1.CorrectCatalogRequestPersonalDataResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	caseID, requestID, err := parsePrivacyActionIDs(req.Msg.GetCaseId(), req.Msg.GetRequestId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("protocolo ou solicitação inválidos"))
	}
	name, contact, err := validatePrivacyCorrection(req.Msg.GetCustomerName(), req.Msg.GetContact())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	var result *stockv1.CatalogRequest
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		if err := requireVerifiedPrivacyCase(ctx, tx, principal.TenantID, string(caseID), true); err != nil {
			return err
		}
		if err := linkPrivacyRequest(ctx, tx, principal.TenantID, string(caseID), string(requestID)); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE catalog_requests SET customer_name=$3,contact=$4,request_fingerprint=NULL,updated_at=now() WHERE tenant_id=$1 AND id=$2 AND personal_data_expired_at IS NULL AND retention_until>now()`, string(principal.TenantID), string(requestID), name, contact)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return pgx.ErrNoRows
		}
		if err := privacyCaseAudit(ctx, tx, principal, string(caseID), "privacy.case.catalog_correct", nil); err != nil {
			return err
		}
		result, err = loadCatalogRequest(ctx, tx, principal.TenantID, string(requestID))
		return err
	})
	if err != nil {
		return nil, privacyRightsError(err)
	}
	return connect.NewResponse(&stockv1.CorrectCatalogRequestPersonalDataResponse{Request: result}), nil
}

func (s *PrivacyService) AnonymizeCatalogRequestPersonalData(ctx context.Context, req *connect.Request[stockv1.AnonymizeCatalogRequestPersonalDataRequest]) (*connect.Response[stockv1.AnonymizeCatalogRequestPersonalDataResponse], error) {
	principal, err := s.authenticate(ctx, req.Header())
	if err != nil {
		return nil, err
	}
	caseID, requestID, err := parsePrivacyActionIDs(req.Msg.GetCaseId(), req.Msg.GetRequestId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("protocolo ou solicitação inválidos"))
	}
	var result *stockv1.CatalogRequest
	err = s.db.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		if err := requireVerifiedPrivacyCase(ctx, tx, principal.TenantID, string(caseID), true); err != nil {
			return err
		}
		if err := linkPrivacyRequest(ctx, tx, principal.TenantID, string(caseID), string(requestID)); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE catalog_requests SET customer_name=NULL,contact=NULL,request_fingerprint=NULL,personal_data_expired_at=now(),updated_at=now() WHERE tenant_id=$1 AND id=$2 AND customer_name IS NOT NULL AND personal_data_expired_at IS NULL`, string(principal.TenantID), string(requestID))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			// The operation is idempotent for an already-anonymized request, but never for an unknown ID.
			if err := tx.QueryRow(ctx, `SELECT id::STRING FROM catalog_requests WHERE tenant_id=$1 AND id=$2 AND personal_data_expired_at IS NOT NULL`, string(principal.TenantID), string(requestID)).Scan(new(string)); err != nil {
				return err
			}
		} else if err := privacyCaseAudit(ctx, tx, principal, string(caseID), "privacy.case.catalog_anonymize", nil); err != nil {
			return err
		}
		result, err = loadCatalogRequest(ctx, tx, principal.TenantID, string(requestID))
		return err
	})
	if err != nil {
		return nil, privacyRightsError(err)
	}
	return connect.NewResponse(&stockv1.AnonymizeCatalogRequestPersonalDataResponse{Request: result}), nil
}

type privacyCaseRow interface{ Scan(...any) error }

func scanPrivacyCase(row privacyCaseRow) (*stockv1.PrivacyCase, error) {
	item := &stockv1.PrivacyCase{}
	var rightType, status string
	var received, verified, forwarded, completed, due, updated time.Time
	var verifiedAt, forwardedAt, completedAt, dueAt *time.Time
	if err := row.Scan(&item.Id, &rightType, &status, &received, &verifiedAt, &item.IdentityVerifiedBy, &forwardedAt, &completedAt, &dueAt, &item.CreatedBy, &updated); err != nil {
		return nil, err
	}
	item.RightType = privacyRightTypeEnum(rightType)
	item.Status = privacyCaseStatusEnum(status)
	item.ReceivedAt = timestamppb.New(received.UTC())
	item.UpdatedAt = timestamppb.New(updated.UTC())
	if verifiedAt != nil {
		verified = verifiedAt.UTC()
		item.IdentityVerifiedAt = timestamppb.New(verified)
	}
	if forwardedAt != nil {
		forwarded = forwardedAt.UTC()
		item.ForwardedAt = timestamppb.New(forwarded)
	}
	if completedAt != nil {
		completed = completedAt.UTC()
		item.CompletedAt = timestamppb.New(completed)
	}
	if dueAt != nil {
		due = dueAt.UTC()
		item.ControllerDueAt = timestamppb.New(due)
	}
	return item, nil
}

const privacyCaseSelect = `SELECT id::STRING,right_type,status,received_at,identity_verified_at,COALESCE(identity_verified_by::STRING,''),forwarded_at,completed_at,controller_due_at,created_by::STRING,updated_at FROM privacy_cases WHERE tenant_id=$1 AND id=$2`

func loadPrivacyCase(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, id string) (*stockv1.PrivacyCase, error) {
	return scanPrivacyCase(tx.QueryRow(ctx, privacyCaseSelect, string(tenantID), id))
}

func privacyCaseAudit(ctx context.Context, tx pgx.Tx, principal auth.Principal, caseID, action string, metadata map[string]any) error {
	if metadata == nil {
		_, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id) VALUES ($1,gen_random_uuid(),'user',$2,'privacy_case',$3,$4,gen_random_uuid()::STRING)`, string(principal.TenantID), principal.UserID, caseID, action)
		return err
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'privacy_case',$3,$4,gen_random_uuid()::STRING,$5::JSONB)`, string(principal.TenantID), principal.UserID, caseID, action, string(encoded))
	return err
}

func requireVerifiedPrivacyCase(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, id string, lock bool) error {
	query := `SELECT status,identity_verified_at FROM privacy_cases WHERE tenant_id=$1 AND id=$2`
	if lock {
		query += ` FOR UPDATE`
	}
	var status string
	var verifiedAt *time.Time
	err := tx.QueryRow(ctx, query, string(tenantID), id).Scan(&status, &verifiedAt)
	if err != nil {
		return err
	}
	if verifiedAt == nil || (status != "verified" && status != "forwarded" && status != "in_progress") {
		return errPrivacyCaseNotReady
	}
	return nil
}

func linkPrivacyRequest(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, caseID, requestID string) error {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM catalog_requests WHERE tenant_id=$1 AND id=$2)`, string(tenantID), requestID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return pgx.ErrNoRows
	}
	_, err := tx.Exec(ctx, `INSERT INTO privacy_case_catalog_requests (tenant_id,privacy_case_id,catalog_request_id) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, string(tenantID), caseID, requestID)
	return err
}

func loadLinkedPrivacyRequests(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, caseID string, requestIDs []string) ([]*stockv1.CatalogRequest, error) {
	requests := make([]*stockv1.CatalogRequest, 0, len(requestIDs))
	for _, id := range requestIDs {
		if _, err := tenant.ParseID(id); err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("identificador de solicitação inválido"))
		}
		var linked bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM privacy_case_catalog_requests WHERE tenant_id=$1 AND privacy_case_id=$2 AND catalog_request_id=$3)`, string(tenantID), caseID, id).Scan(&linked); err != nil {
			return nil, err
		}
		if !linked {
			return nil, pgx.ErrNoRows
		}
		item, err := loadCatalogRequest(ctx, tx, tenantID, id)
		if err != nil {
			return nil, err
		}
		requests = append(requests, item)
	}
	return requests, nil
}

func loadCatalogRequest(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, id string) (*stockv1.CatalogRequest, error) {
	query := `SELECT r.id::STRING,r.product_id::STRING,p.name,r.quantity,COALESCE(r.customer_name,''),COALESCE(r.contact,''),r.status,r.notice_version,r.created_at,r.retention_until,r.personal_data_expired_at,''::STRING FROM catalog_requests r JOIN products p ON p.tenant_id=r.tenant_id AND p.id=r.product_id WHERE r.tenant_id=$1 AND r.id=$2`
	return scanCatalogRequest(tx.QueryRow(ctx, query, string(tenantID), id))
}

func privacyRequestIDs(ids []string) ([]string, error) {
	if len(ids) == 0 || len(ids) > 50 {
		return nil, errors.New("selecione de 1 a 50 solicitações")
	}
	seen := make(map[string]struct{}, len(ids))
	result := make([]string, 0, len(ids))
	for _, raw := range ids {
		id, err := tenant.ParseID(raw)
		if err != nil {
			return nil, errors.New("identificador de solicitação inválido")
		}
		if _, exists := seen[string(id)]; exists {
			return nil, errors.New("solicitações repetidas")
		}
		seen[string(id)] = struct{}{}
		result = append(result, string(id))
	}
	return result, nil
}

func parsePrivacyActionIDs(caseIDRaw, requestIDRaw string) (tenant.ID, tenant.ID, error) {
	caseID, err := tenant.ParseID(caseIDRaw)
	if err != nil {
		return "", "", err
	}
	requestID, err := tenant.ParseID(requestIDRaw)
	if err != nil {
		return "", "", err
	}
	return caseID, requestID, nil
}

func validatePrivacyContactSearch(contact string) error {
	if strings.TrimSpace(contact) == "" || len(contact) > 254 || !utf8.ValidString(contact) || hasControlCharacters(contact) {
		return errors.New("informe um contato válido para busca exata")
	}
	return nil
}

func validatePrivacyCorrection(name, contact string) (string, string, error) {
	name, contact = strings.TrimSpace(name), strings.TrimSpace(contact)
	if name == "" || contact == "" || utf8.RuneCountInString(name) > 120 || len(contact) > 254 || !utf8.ValidString(name) || !utf8.ValidString(contact) || hasControlCharacters(name) || hasControlCharacters(contact) {
		return "", "", errors.New("informe nome e contato válidos")
	}
	return name, contact, nil
}

var errPrivacyCaseNotReady = errors.New("protocolo requer identidade verificada e não pode estar encerrado")

func privacyRightsError(err error) error {
	if errors.Is(err, errPrivacyCaseNotReady) {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return connect.NewError(connect.CodeNotFound, errors.New("protocolo ou solicitação não encontrada"))
	}
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return err
	}
	return apiError(err)
}

func privacyRightTypeName(value stockv1.PrivacyRightType) string {
	switch value {
	case stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_ACCESS:
		return "access"
	case stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_CORRECTION:
		return "correction"
	case stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_DELETION:
		return "deletion"
	case stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_OBJECTION:
		return "objection"
	case stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_PORTABILITY:
		return "portability"
	case stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_OTHER:
		return "other"
	default:
		return ""
	}
}

func privacyRightTypeEnum(value string) stockv1.PrivacyRightType {
	switch value {
	case "access":
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_ACCESS
	case "correction":
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_CORRECTION
	case "deletion":
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_DELETION
	case "objection":
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_OBJECTION
	case "portability":
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_PORTABILITY
	case "other":
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_OTHER
	default:
		return stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_UNSPECIFIED
	}
}

func privacyCaseStatusName(value stockv1.PrivacyCaseStatus) string {
	switch value {
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_RECEIVED:
		return "received"
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFICATION_PENDING:
		return "verification_pending"
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFIED:
		return "verified"
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_FORWARDED:
		return "forwarded"
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_IN_PROGRESS:
		return "in_progress"
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_COMPLETED:
		return "completed"
	case stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_REJECTED:
		return "rejected"
	default:
		return ""
	}
}

func privacyCaseStatusEnum(value string) stockv1.PrivacyCaseStatus {
	switch value {
	case "received":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_RECEIVED
	case "verification_pending":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFICATION_PENDING
	case "verified":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFIED
	case "forwarded":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_FORWARDED
	case "in_progress":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_IN_PROGRESS
	case "completed":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_COMPLETED
	case "rejected":
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_REJECTED
	default:
		return stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_UNSPECIFIED
	}
}

func privacyCaseCanTransition(from, to string, verified bool) bool {
	if from == to {
		return true
	}
	switch from {
	case "received":
		return to == "verification_pending" || to == "verified" && verified || to == "rejected"
	case "verification_pending":
		return to == "verified" && verified || to == "rejected"
	case "verified":
		return (to == "forwarded" || to == "in_progress" || to == "completed") && verified || to == "rejected"
	case "forwarded":
		return (to == "in_progress" || to == "completed") && verified || to == "rejected"
	case "in_progress":
		return to == "completed" && verified || to == "rejected"
	default:
		return false
	}
}
