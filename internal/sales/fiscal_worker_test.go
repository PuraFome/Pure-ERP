package sales

import (
	"context"
	"errors"
	"io"
	"log"
	"testing"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
)

func TestFiscalProfileReadinessErrorCode(t *testing.T) {
	profile := fiscalProfileReadiness{
		TaxID: "12ABC34501DE35", StateRegistration: "123", TaxRegime: "1", Street: "Rua A", Number: "1",
		District: "Centro", City: "São Paulo", MunicipalityCode: "3550308", PostalCode: "01001000", State: "SP", Series: "1", EnvironmentSet: true,
	}
	invalidTaxIDProfile := profile
	invalidTaxIDProfile.TaxID = "12ABC34501DE34"
	tests := []struct {
		name               string
		profile            fiscalProfileReadiness
		productsClassified bool
		want               string
	}{
		{name: "incomplete company profile", profile: fiscalProfileReadiness{}, productsClassified: true, want: "fiscal_profile_incomplete"},
		{name: "invalid CNPJ check digits", profile: invalidTaxIDProfile, productsClassified: true, want: "fiscal_profile_incomplete"},
		{name: "missing item classification", profile: profile, productsClassified: false, want: "fiscal_item_classification_incomplete"},
		{name: "ready for provider", profile: profile, productsClassified: true, want: "fiscal_emitter_unconfigured"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fiscalReadinessErrorCode(test.profile, test.productsClassified); got != test.want {
				t.Fatalf("fiscalReadinessErrorCode()=%q, want %q", got, test.want)
			}
		})
	}
}

func TestFiscalRetryDelayUsesBoundedExponentialBackoff(t *testing.T) {
	for _, test := range []struct {
		attempt int64
		want    time.Duration
	}{{1, 30 * time.Second}, {2, time.Minute}, {4, 4 * time.Minute}, {12, time.Hour}} {
		if got := fiscalRetryDelay(test.attempt); got != test.want {
			t.Fatalf("fiscalRetryDelay(%d)=%s, want %s", test.attempt, got, test.want)
		}
	}
}

func TestFiscalWorkerProcessOnceReschedulesWithoutIssuer(t *testing.T) {
	tenantID := tenant.ID("11111111-1111-4111-8111-111111111111")
	item := &fiscalWorkItem{SaleID: "22222222-2222-4222-8222-222222222222", LeaseToken: "33333333-3333-4333-8333-333333333333", Attempt: 1}
	store := &fakeFiscalWorkerStore{tenants: []tenant.ID{tenantID}, item: item, errorCode: "fiscal_emitter_unconfigured"}
	worker := &FiscalWorker{store: store, logger: log.New(io.Discard, "", 0)}
	if err := worker.ProcessOnce(context.Background()); err != nil {
		t.Fatalf("ProcessOnce(): %v", err)
	}
	if store.rescheduled != 1 || store.lastErrorCode != "fiscal_emitter_unconfigured" || store.lastDelay != 30*time.Second {
		t.Fatalf("reschedule count=%d code=%q delay=%s", store.rescheduled, store.lastErrorCode, store.lastDelay)
	}
}

func TestFiscalWorkerProcessOnceReturnsTenantEnumerationError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	worker := &FiscalWorker{store: &fakeFiscalWorkerStore{listErr: wantErr}, logger: log.New(io.Discard, "", 0)}
	if err := worker.ProcessOnce(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("ProcessOnce()=%v, want %v", err, wantErr)
	}
}

type fakeFiscalWorkerStore struct {
	tenants       []tenant.ID
	item          *fiscalWorkItem
	errorCode     string
	listErr       error
	rescheduled   int
	lastErrorCode string
	lastDelay     time.Duration
}

func (s *fakeFiscalWorkerStore) ListActiveFiscalTenants(context.Context) ([]tenant.ID, error) {
	return s.tenants, s.listErr
}

func (s *fakeFiscalWorkerStore) ClaimNextFiscalSale(context.Context, tenant.ID, time.Duration) (*fiscalWorkItem, error) {
	item := s.item
	s.item = nil
	return item, nil
}

func (s *fakeFiscalWorkerStore) FiscalReadinessError(context.Context, tenant.ID, string) (string, error) {
	return s.errorCode, nil
}

func (s *fakeFiscalWorkerStore) RescheduleFiscalSale(_ context.Context, _ tenant.ID, _ string, _ string, errorCode string, delay time.Duration) error {
	s.rescheduled++
	s.lastErrorCode = errorCode
	s.lastDelay = delay
	return nil
}
