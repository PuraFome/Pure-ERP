package sales

import (
	"context"
	"log"
	"time"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/fiscal"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	fiscalWorkerPollInterval       = 15 * time.Second
	fiscalWorkerLease              = 2 * time.Minute
	fiscalWorkerMaxClaimsPerTenant = 20
	maxFiscalRetryDelay            = time.Hour
)

type fiscalProfileReadiness struct {
	TaxID             string
	StateRegistration string
	TaxRegime         string
	Street            string
	Number            string
	District          string
	City              string
	MunicipalityCode  string
	PostalCode        string
	State             string
	Series            string
	EnvironmentSet    bool
}

func (p fiscalProfileReadiness) ready() bool {
	return fiscal.IsValidCNPJ(p.TaxID) && p.StateRegistration != "" && p.TaxRegime != "" && p.Street != "" && p.Number != "" &&
		p.District != "" && p.City != "" && p.MunicipalityCode != "" && p.PostalCode != "" && p.State != "" &&
		p.Series != "" && p.EnvironmentSet
}

func fiscalReadinessErrorCode(profile fiscalProfileReadiness, productsClassified bool) string {
	if !profile.ready() {
		return "fiscal_profile_incomplete"
	}
	if !productsClassified {
		return "fiscal_item_classification_incomplete"
	}
	return "fiscal_emitter_unconfigured"
}

func fiscalRetryDelay(attempt int64) time.Duration {
	delay := 30 * time.Second
	for retry := int64(1); retry < attempt && delay < maxFiscalRetryDelay; retry++ {
		delay *= 2
	}
	if delay > maxFiscalRetryDelay {
		return maxFiscalRetryDelay
	}
	return delay
}

type fiscalWorkerStore interface {
	ListActiveFiscalTenants(context.Context) ([]tenant.ID, error)
	ClaimNextFiscalSale(context.Context, tenant.ID, time.Duration) (*fiscalWorkItem, error)
	FiscalReadinessError(context.Context, tenant.ID, string) (string, error)
	MarkFiscalIssueStarted(context.Context, tenant.ID, string, string) error
	RescheduleFiscalSale(context.Context, tenant.ID, string, string, string, time.Duration) error
}

type fiscalProvider interface {
	Issue(context.Context, fiscalIssueRequest) (fiscalProviderOutcome, error)
	Lookup(context.Context, string) (fiscalProviderOutcome, error)
}

type fiscalIssueRequest struct {
	IdempotencyKey string
	TotalMinor     int64
}

type fiscalProviderOutcome struct {
	Kind         string
	Reference    string
	Protocol     string
	TotalMinor   int64
	ResponseCode string
}

type fiscalResultApplier interface {
	Apply(context.Context, tenant.ID, string, fiscalResponse) (*stockv1.Sale, bool, error)
}

// FiscalWorker makes the durable pending-sale queue recoverable on process
// restart. Until a verified issuer is configured, it validates readiness and
// safely reschedules work rather than reporting a sale as issued.
type FiscalWorker struct {
	store    fiscalWorkerStore
	provider fiscalProvider
	results  fiscalResultApplier
	logger   *log.Logger
}

func NewFiscalWorker(pool *pgxpool.Pool, db *tenant.DB, logger *log.Logger) *FiscalWorker {
	if logger == nil {
		logger = log.Default()
	}
	return &FiscalWorker{store: fiscalWorkerDB{pool: pool, sales: saleDB{db: db}}, results: fiscalResultDB{db: db}, logger: logger}
}

func (w *FiscalWorker) Run(ctx context.Context) {
	if w == nil || w.store == nil {
		return
	}
	if err := w.ProcessOnce(ctx); err != nil && ctx.Err() == nil {
		w.logger.Printf("event=fiscal_worker_cycle_failed error=%q", err.Error())
	}
	ticker := time.NewTicker(fiscalWorkerPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := w.ProcessOnce(ctx); err != nil && ctx.Err() == nil {
				w.logger.Printf("event=fiscal_worker_cycle_failed error=%q", err.Error())
			}
		}
	}
}

func (w *FiscalWorker) ProcessOnce(ctx context.Context) error {
	tenants, err := w.store.ListActiveFiscalTenants(ctx)
	if err != nil {
		return err
	}
	for _, tenantID := range tenants {
		for count := 0; count < fiscalWorkerMaxClaimsPerTenant; count++ {
			item, err := w.store.ClaimNextFiscalSale(ctx, tenantID, fiscalWorkerLease)
			if err != nil {
				w.logger.Printf("event=fiscal_worker_claim_failed tenant_id=%s error=%q", tenantID, err.Error())
				break
			}
			if item == nil {
				break
			}
			errorCode := ""
			if !item.IssueStarted {
				errorCode, err = w.store.FiscalReadinessError(ctx, tenantID, item.SaleID)
				if err != nil {
					errorCode = "fiscal_state_unavailable"
					w.logger.Printf("event=fiscal_worker_validation_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
				}
			}
			if errorCode != "" && !(errorCode == "fiscal_emitter_unconfigured" && w.provider != nil) {
				if err := w.reschedule(ctx, tenantID, item, errorCode); err != nil {
					w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
					break
				}
				continue
			}
			if w.provider == nil || w.results == nil {
				if err := w.reschedule(ctx, tenantID, item, "fiscal_emitter_unconfigured"); err != nil {
					w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
					break
				}
				continue
			}
			outcome, callErr := w.callProvider(ctx, tenantID, item)
			if callErr != nil {
				if err := w.reschedule(ctx, tenantID, item, "fiscal_provider_ambiguous"); err != nil {
					w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
					break
				}
				continue
			}
			if outcome.Kind == "processing" || outcome.Kind == "unknown" || outcome.Kind == "not_found" {
				if err := w.reschedule(ctx, tenantID, item, "fiscal_provider_ambiguous"); err != nil {
					w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
					break
				}
				continue
			}
			response, ok := fiscalResponseFromProvider(item, outcome)
			if !ok {
				if err := w.reschedule(ctx, tenantID, item, "fiscal_provider_invalid_result"); err != nil {
					w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
					break
				}
				continue
			}
			if _, _, err := w.results.Apply(ctx, tenantID, item.SaleID, response); err != nil {
				w.logger.Printf("event=fiscal_worker_apply_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
				if err := w.reschedule(ctx, tenantID, item, "fiscal_result_persistence_failed"); err != nil {
					w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
					break
				}
			}
		}
	}
	return nil
}

func (w *FiscalWorker) callProvider(ctx context.Context, tenantID tenant.ID, item *fiscalWorkItem) (fiscalProviderOutcome, error) {
	if !item.IssueStarted {
		if err := w.store.MarkFiscalIssueStarted(ctx, tenantID, item.SaleID, item.LeaseToken); err != nil {
			return fiscalProviderOutcome{}, err
		}
		return w.provider.Issue(ctx, fiscalIssueRequest{IdempotencyKey: item.IdempotencyKey, TotalMinor: item.TotalMinor})
	}
	return w.provider.Lookup(ctx, item.IdempotencyKey)
}

func (w *FiscalWorker) reschedule(ctx context.Context, tenantID tenant.ID, item *fiscalWorkItem, errorCode string) error {
	if err := w.store.RescheduleFiscalSale(ctx, tenantID, item.SaleID, item.LeaseToken, errorCode, fiscalRetryDelay(item.Attempt)); err != nil {
		return err
	}
	return nil
}

func fiscalResponseFromProvider(item *fiscalWorkItem, outcome fiscalProviderOutcome) (fiscalResponse, bool) {
	response := fiscalResponse{IdempotencyKey: item.IdempotencyKey, LeaseToken: item.LeaseToken}
	switch outcome.Kind {
	case "authorized":
		response.Status = "issued"
		response.Reference = outcome.Reference
		response.Protocol = outcome.Protocol
		total := outcome.TotalMinor
		response.TotalMinor = &total
	case "rejected":
		response.Status = "rejected"
		response.Reference = outcome.Reference
		response.Protocol = outcome.Protocol
		response.ResponseCode = outcome.ResponseCode
	default:
		return fiscalResponse{}, false
	}
	return response, true
}

type fiscalWorkerDB struct {
	pool  *pgxpool.Pool
	sales saleDB
}

func (s fiscalWorkerDB) ListActiveFiscalTenants(ctx context.Context) ([]tenant.ID, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::STRING FROM tenants WHERE status='active' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tenants []tenant.ID
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		tenants = append(tenants, tenant.ID(id))
	}
	return tenants, rows.Err()
}

func (s fiscalWorkerDB) ClaimNextFiscalSale(ctx context.Context, tenantID tenant.ID, lease time.Duration) (*fiscalWorkItem, error) {
	return s.sales.ClaimNextFiscalSale(ctx, tenantID, lease)
}

func (s fiscalWorkerDB) MarkFiscalIssueStarted(ctx context.Context, tenantID tenant.ID, saleID, leaseToken string) error {
	return s.sales.MarkFiscalIssueStarted(ctx, tenantID, saleID, leaseToken)
}

func (s fiscalWorkerDB) FiscalReadinessError(ctx context.Context, tenantID tenant.ID, saleID string) (string, error) {
	var errorCode string
	err := s.sales.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var profile fiscalProfileReadiness
		if err := tx.QueryRow(ctx, `SELECT COALESCE(tax_id,''),COALESCE(state_registration,''),COALESCE(tax_regime,''),COALESCE(address_street,''),COALESCE(address_number,''),COALESCE(address_district,''),COALESCE(address_city,''),COALESCE(municipality_code,''),COALESCE(postal_code,''),COALESCE(fiscal_state,''),COALESCE(nfce_series,''),nfce_environment IS NOT NULL FROM company_settings WHERE tenant_id=$1`, string(tenantID)).Scan(&profile.TaxID, &profile.StateRegistration, &profile.TaxRegime, &profile.Street, &profile.Number, &profile.District, &profile.City, &profile.MunicipalityCode, &profile.PostalCode, &profile.State, &profile.Series, &profile.EnvironmentSet); err != nil {
			return err
		}
		var productsClassified bool
		if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM sale_items si WHERE si.tenant_id=$1 AND si.sale_id=$2 AND (si.ncm_code IS NULL OR si.cfop_code IS NULL OR si.tax_situation_code IS NULL OR si.pis_tax_situation_code IS NULL OR si.cofins_tax_situation_code IS NULL))`, string(tenantID), saleID).Scan(&productsClassified); err != nil {
			return err
		}
		errorCode = fiscalReadinessErrorCode(profile, productsClassified)
		return nil
	})
	return errorCode, err
}

func (s fiscalWorkerDB) RescheduleFiscalSale(ctx context.Context, tenantID tenant.ID, saleID, leaseToken, errorCode string, delay time.Duration) error {
	return s.sales.RescheduleFiscalSale(ctx, tenantID, saleID, leaseToken, errorCode, delay)
}
