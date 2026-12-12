package sales

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	fiscalsp "github.com/PuraFome/Pure-ERP/internal/fiscal/sp"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
)

type fiscalResponse struct {
	IdempotencyKey string
	LeaseToken     string
	Status         string
	Reference      string
	Protocol       string
	TotalMinor     *int64
	ResponseCode   string
}

type fiscalResultDB struct{ db *tenant.DB }

var (
	fiscalProtocolPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,50}$`)
	fiscalResponsePattern = regexp.MustCompile(`^[0-9]{3}$`)
)

func validateFiscalResponse(response *fiscalResponse) error {
	if response == nil {
		return ErrInvalidFiscalResult
	}
	key, err := tenant.ParseID(strings.TrimSpace(response.IdempotencyKey))
	if err != nil {
		return ErrInvalidFiscalResult
	}
	response.IdempotencyKey = string(key)
	response.Status = strings.TrimSpace(response.Status)
	if response.Status == "issued" || response.Status == "rejected" {
		leaseToken, err := tenant.ParseID(strings.TrimSpace(response.LeaseToken))
		if err != nil {
			return ErrInvalidFiscalResult
		}
		response.LeaseToken = string(leaseToken)
	}
	response.Reference = strings.TrimSpace(response.Reference)
	response.Protocol = strings.TrimSpace(response.Protocol)
	response.ResponseCode = strings.TrimSpace(response.ResponseCode)
	switch response.Status {
	case "issued":
		if !fiscalsp.IsValidAccessKey(response.Reference) || !fiscalProtocolPattern.MatchString(response.Protocol) || response.TotalMinor == nil || *response.TotalMinor < 0 || response.ResponseCode != "" {
			return ErrInvalidFiscalResult
		}
	case "rejected":
		if response.ResponseCode == "" || !fiscalResponsePattern.MatchString(response.ResponseCode) || response.TotalMinor != nil || (response.Reference != "" && !fiscalsp.IsValidAccessKey(response.Reference)) {
			return ErrInvalidFiscalResult
		}
		if response.Protocol != "" && !fiscalProtocolPattern.MatchString(response.Protocol) {
			return ErrInvalidFiscalResult
		}
	case "voided":
		if !fiscalsp.IsValidAccessKey(response.Reference) || !fiscalProtocolPattern.MatchString(response.Protocol) || response.TotalMinor != nil || response.ResponseCode != "" {
			return ErrInvalidFiscalResult
		}
	default:
		return ErrInvalidFiscalResult
	}
	return nil
}

func validFiscalTransition(current, next string) bool {
	switch current {
	case "pending":
		return next == "issued" || next == "rejected"
	case "rejected":
		return next == "issued" || next == "rejected"
	case "issued":
		return next == "voided"
	default:
		return false
	}
}

func (s fiscalResultDB) Apply(ctx context.Context, tenantID tenant.ID, saleID string, response fiscalResponse) (*stockv1.Sale, bool, error) {
	if _, err := tenant.ParseID(saleID); err != nil {
		return nil, false, ErrInvalidFiscalResult
	}
	if err := validateFiscalResponse(&response); err != nil {
		return nil, false, err
	}
	requestData, err := json.Marshal(response)
	if err != nil {
		return nil, false, err
	}
	fingerprint := sha256.Sum256(requestData)
	var result *stockv1.Sale
	var replayed bool
	err = s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var currentStatus, sessionID, currentReference, currentLeaseToken string
		var currentLeaseActive bool
		var saleTotal int64
		if err := tx.QueryRow(ctx, `SELECT fiscal_status,session_id::STRING,total_minor,COALESCE(external_fiscal_reference,''),COALESCE(fiscal_lease_token::STRING,''),COALESCE(fiscal_lease_until>statement_timestamp(),false) FROM sales WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, string(tenantID), saleID).Scan(&currentStatus, &sessionID, &saleTotal, &currentReference, &currentLeaseToken, &currentLeaseActive); err != nil {
			return err
		}

		var priorFingerprint []byte
		err := tx.QueryRow(ctx, `SELECT request_fingerprint FROM sale_fiscal_events WHERE tenant_id=$1 AND idempotency_key=$2`, string(tenantID), response.IdempotencyKey).Scan(&priorFingerprint)
		if err == nil {
			if string(priorFingerprint) != string(fingerprint[:]) {
				return connect.NewError(connect.CodeAlreadyExists, ErrFiscalResultConflict)
			}
			var saleIDOnEvent string
			if err := tx.QueryRow(ctx, `SELECT sale_id::STRING FROM sale_fiscal_events WHERE tenant_id=$1 AND idempotency_key=$2`, string(tenantID), response.IdempotencyKey).Scan(&saleIDOnEvent); err != nil {
				return err
			}
			if saleIDOnEvent != saleID {
				return connect.NewError(connect.CodeAlreadyExists, ErrFiscalResultConflict)
			}
			result, err = loadSale(ctx, tx, tenantID, saleID)
			replayed = err == nil
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if !validFiscalTransition(currentStatus, response.Status) {
			return ErrFiscalTransition
		}
		if response.Status != "voided" && (response.LeaseToken != currentLeaseToken || !currentLeaseActive) {
			return ErrFiscalWorkNotLeased
		}
		if response.Status == "issued" && *response.TotalMinor != saleTotal {
			return ErrFiscalTotalMismatch
		}
		if response.Status == "voided" && currentReference != response.Reference {
			return ErrFiscalTransition
		}

		var totalArg *int64
		if response.TotalMinor != nil {
			totalArg = response.TotalMinor
		}
		if _, err := tx.Exec(ctx, `INSERT INTO sale_fiscal_events (tenant_id,sale_id,idempotency_key,request_fingerprint,result_status,external_reference,protocol,total_minor,response_code) VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),NULLIF($7,''),$8,NULLIF($9,''))`, string(tenantID), saleID, response.IdempotencyKey, fingerprint[:], response.Status, response.Reference, response.Protocol, totalArg, response.ResponseCode); err != nil {
			return err
		}

		switch {
		case response.Status == "issued" && (currentStatus == "pending" || currentStatus == "rejected"):
			ct, err := tx.Exec(ctx, `UPDATE cash_sessions SET unresolved_fiscal_documents=unresolved_fiscal_documents-1 WHERE tenant_id=$1 AND id=$2 AND unresolved_fiscal_documents>0`, string(tenantID), sessionID)
			if err != nil {
				return err
			}
			if ct.RowsAffected() != 1 {
				return ErrFiscalCounterInconsistent
			}
		case response.Status == "voided" && currentStatus == "issued":
			ct, err := tx.Exec(ctx, `UPDATE cash_sessions SET unresolved_fiscal_documents=unresolved_fiscal_documents+1 WHERE tenant_id=$1 AND id=$2`, string(tenantID), sessionID)
			if err != nil {
				return err
			}
			if ct.RowsAffected() != 1 {
				return ErrFiscalCounterInconsistent
			}
		}

		if _, err := tx.Exec(ctx, `UPDATE sales SET fiscal_status=$3,external_fiscal_reference=NULLIF($4,''),external_fiscal_protocol=NULLIF($5,''),external_fiscal_total_minor=$6,fiscal_response_code=NULLIF($7,''),fiscal_lease_until=NULL,fiscal_lease_token=NULL,fiscal_last_error_code=NULL WHERE tenant_id=$1 AND id=$2`, string(tenantID), saleID, response.Status, response.Reference, response.Protocol, totalArg, response.ResponseCode); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'system','sale',$2,$3,gen_random_uuid()::STRING,jsonb_build_object('previous_status',$4::STRING,'fiscal_status',$5::STRING,'response_code',$6::STRING))`, string(tenantID), saleID, "sale.fiscal."+response.Status, currentStatus, response.Status, response.ResponseCode); err != nil {
			return err
		}
		result, err = loadSale(ctx, tx, tenantID, saleID)
		return err
	})
	return result, replayed, err
}
