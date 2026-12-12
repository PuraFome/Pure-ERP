package sales

import (
	"context"
	"regexp"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
)

const maxFiscalLease = 5 * time.Minute

var fiscalRetryCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,49}$`)

type fiscalWorkItem struct {
	SaleID         string
	IdempotencyKey string
	LeaseToken     string
	TotalMinor     int64
	Attempt        int64
	IssueStarted   bool
}

// ClaimNextFiscalSale leases the oldest due sale for one tenant. The globally
// unique sale ID is the stable external idempotency key for provider requests.
func (s saleDB) ClaimNextFiscalSale(ctx context.Context, tenantID tenant.ID, lease time.Duration) (*fiscalWorkItem, error) {
	if lease <= 0 || lease > maxFiscalLease {
		return nil, ErrInvalidFiscalLease
	}
	var item *fiscalWorkItem
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		item = nil
		var saleID string
		err := tx.QueryRow(ctx, `SELECT id::STRING FROM sales WHERE tenant_id=$1 AND fiscal_status='pending' AND (fiscal_attempt_count=0 OR fiscal_next_attempt_at<=statement_timestamp()) AND (fiscal_lease_until IS NULL OR fiscal_lease_until<=statement_timestamp()) ORDER BY fiscal_next_attempt_at,created_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`, string(tenantID)).Scan(&saleID)
		if err == pgx.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		var candidate fiscalWorkItem
		err = tx.QueryRow(ctx, `UPDATE sales SET fiscal_lease_until=statement_timestamp()+$3::INTERVAL,fiscal_lease_token=gen_random_uuid(),fiscal_attempt_count=fiscal_attempt_count+1,fiscal_last_error_code=NULL WHERE tenant_id=$1 AND id=$2 AND fiscal_status='pending' RETURNING id::STRING,id::STRING,fiscal_lease_token::STRING,total_minor,fiscal_attempt_count,fiscal_issue_started_at IS NOT NULL`, string(tenantID), saleID, lease.String()).Scan(
			&candidate.SaleID, &candidate.IdempotencyKey, &candidate.LeaseToken, &candidate.TotalMinor, &candidate.Attempt, &candidate.IssueStarted,
		)
		if err != nil {
			return err
		}
		item = &candidate
		return nil
	})
	return item, err
}

// MarkFiscalIssueStarted durably fences a first issue attempt before any
// external call. Once set, recovery must use Lookup and never Issue again.
func (s saleDB) MarkFiscalIssueStarted(ctx context.Context, tenantID tenant.ID, saleID, leaseToken string) error {
	if _, err := tenant.ParseID(saleID); err != nil {
		return ErrInvalidFiscalRetry
	}
	if _, err := tenant.ParseID(leaseToken); err != nil {
		return ErrInvalidFiscalRetry
	}
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `UPDATE sales SET fiscal_issue_started_at=statement_timestamp() WHERE tenant_id=$1 AND id=$2 AND fiscal_status='pending' AND fiscal_lease_token=$3 AND fiscal_lease_until>statement_timestamp() AND fiscal_issue_started_at IS NULL`, string(tenantID), saleID, leaseToken)
		if err != nil {
			return err
		}
		if ct.RowsAffected() != 1 {
			return ErrFiscalWorkNotLeased
		}
		return nil
	})
}

// RescheduleFiscalSale releases a lease and schedules a retry after a transient
// provider failure. Error codes are deliberately opaque and must not contain PII.
func (s saleDB) RescheduleFiscalSale(ctx context.Context, tenantID tenant.ID, saleID, leaseToken, errorCode string, delay time.Duration) error {
	if _, err := tenant.ParseID(saleID); err != nil {
		return ErrInvalidFiscalRetry
	}
	if _, err := tenant.ParseID(leaseToken); err != nil {
		return ErrInvalidFiscalRetry
	}
	if delay < 0 || delay > 24*time.Hour || !fiscalRetryCodePattern.MatchString(errorCode) {
		return ErrInvalidFiscalRetry
	}
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		ct, err := tx.Exec(ctx, `UPDATE sales SET fiscal_lease_until=NULL,fiscal_lease_token=NULL,fiscal_next_attempt_at=statement_timestamp()+$4::INTERVAL,fiscal_last_error_code=$5 WHERE tenant_id=$1 AND id=$2 AND fiscal_lease_token=$3 AND fiscal_status='pending' AND fiscal_lease_until > statement_timestamp()`, string(tenantID), saleID, leaseToken, delay.String(), errorCode)
		if err != nil {
			return err
		}
		if ct.RowsAffected() != 1 {
			return ErrFiscalWorkNotLeased
		}
		return nil
	})
}
