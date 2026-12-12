package sales

import (
	"context"
	"log"
	"time"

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
	RescheduleFiscalSale(context.Context, tenant.ID, string, string, string, time.Duration) error
}

// FiscalWorker makes the durable pending-sale queue recoverable on process
// restart. Until a verified issuer is configured, it validates readiness and
// safely reschedules work rather than reporting a sale as issued.
type FiscalWorker struct {
	store  fiscalWorkerStore
	logger *log.Logger
}

func NewFiscalWorker(pool *pgxpool.Pool, db *tenant.DB, logger *log.Logger) *FiscalWorker {
	if logger == nil {
		logger = log.Default()
	}
	return &FiscalWorker{store: fiscalWorkerDB{pool: pool, sales: saleDB{db: db}}, logger: logger}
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
			errorCode, err := w.store.FiscalReadinessError(ctx, tenantID, item.SaleID)
			if err != nil {
				errorCode = "fiscal_state_unavailable"
				w.logger.Printf("event=fiscal_worker_validation_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
			}
			if err := w.store.RescheduleFiscalSale(ctx, tenantID, item.SaleID, item.LeaseToken, errorCode, fiscalRetryDelay(item.Attempt)); err != nil {
				w.logger.Printf("event=fiscal_worker_reschedule_failed tenant_id=%s sale_id=%s error=%q", tenantID, item.SaleID, err.Error())
				break
			}
		}
	}
	return nil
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
