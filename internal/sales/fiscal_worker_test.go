package sales

import (
	"context"
	"errors"
	"io"
	"log"
	"testing"
	"time"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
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
	if store.marked != 0 || store.marker {
		t.Fatalf("unconfigured issuer must not mark or invoke Issue: marked=%d marker=%t", store.marked, store.marker)
	}
}

func TestFiscalWorkerProcessOnceReturnsTenantEnumerationError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	worker := &FiscalWorker{store: &fakeFiscalWorkerStore{listErr: wantErr}, logger: log.New(io.Discard, "", 0)}
	if err := worker.ProcessOnce(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("ProcessOnce()=%v, want %v", err, wantErr)
	}
}

func TestFiscalWorkerTimeoutThenLookupNeverIssuesAgain(t *testing.T) {
	tenantID := tenant.ID("11111111-1111-4111-8111-111111111111")
	item := &fiscalWorkItem{SaleID: "22222222-2222-4222-8222-222222222222", IdempotencyKey: "22222222-2222-4222-8222-222222222222", LeaseToken: "33333333-3333-4333-8333-333333333333", TotalMinor: 1250, Attempt: 1}
	store := &fakeFiscalWorkerStore{tenants: []tenant.ID{tenantID}, item: item, errorCode: "fiscal_emitter_unconfigured"}
	provider := &fakeFiscalProvider{issueErr: errors.New("timeout"), lookupOutcomes: []fiscalProviderOutcome{{Kind: "processing"}, {Kind: "unknown"}, {Kind: "not_found"}, {Kind: "authorized", Reference: "35260712ABC34501DE35650010000000011000000017", Protocol: "12345678901234567", TotalMinor: 1250}}}
	results := &fakeFiscalResultApplier{}
	worker := &FiscalWorker{store: store, provider: provider, results: results, logger: log.New(io.Discard, "", 0)}

	if err := worker.ProcessOnce(context.Background()); err != nil {
		t.Fatalf("first ProcessOnce(): %v", err)
	}
	if provider.issueCalls != 1 || provider.lookupCalls != 0 || store.marked != 1 || !store.marker {
		t.Fatalf("after Issue timeout: issue=%d lookup=%d marked=%d marker=%t", provider.issueCalls, provider.lookupCalls, store.marked, store.marker)
	}

	leaseTokens := []string{"44444444-4444-4444-8444-444444444444", "55555555-5555-4555-8555-555555555555", "66666666-6666-4666-8666-666666666666"}
	for index, outcome := range []string{"Processing", "Unknown", "NotFound"} {
		store.item = &fiscalWorkItem{SaleID: item.SaleID, IdempotencyKey: item.IdempotencyKey, LeaseToken: leaseTokens[index], TotalMinor: item.TotalMinor, Attempt: int64(index + 2), IssueStarted: store.marker}
		if err := worker.ProcessOnce(context.Background()); err != nil {
			t.Fatalf("Lookup %s ProcessOnce(): %v", outcome, err)
		}
		if provider.issueCalls != 1 || provider.lookupCalls != index+1 || !store.marker || results.applied != 0 {
			t.Fatalf("after Lookup %s: issue=%d lookup=%d marker=%t applied=%d", outcome, provider.issueCalls, provider.lookupCalls, store.marker, results.applied)
		}
	}

	store.item = &fiscalWorkItem{SaleID: item.SaleID, IdempotencyKey: item.IdempotencyKey, LeaseToken: "77777777-7777-4777-8777-777777777777", TotalMinor: item.TotalMinor, Attempt: 5, IssueStarted: store.marker}
	if err := worker.ProcessOnce(context.Background()); err != nil {
		t.Fatalf("final Lookup ProcessOnce(): %v", err)
	}
	if provider.issueCalls != 1 || provider.lookupCalls != 4 || !store.marker || store.rescheduled != 4 || results.applied != 1 || results.last.Status != "issued" {
		t.Fatalf("after Lookup authorization: issue=%d lookup=%d marker=%t applied=%d response=%#v", provider.issueCalls, provider.lookupCalls, store.marker, results.applied, results.last)
	}
}

func TestFiscalWorkerLooksUpStartedIssueWhenReadinessChanges(t *testing.T) {
	tenantID := tenant.ID("11111111-1111-4111-8111-111111111111")
	item := &fiscalWorkItem{SaleID: "22222222-2222-4222-8222-222222222222", IdempotencyKey: "22222222-2222-4222-8222-222222222222", LeaseToken: "33333333-3333-4333-8333-333333333333", Attempt: 2, IssueStarted: true}
	store := &fakeFiscalWorkerStore{tenants: []tenant.ID{tenantID}, item: item, errorCode: "fiscal_profile_incomplete", marker: true}
	provider := &fakeFiscalProvider{lookupOutcomes: []fiscalProviderOutcome{{Kind: "unknown"}}}
	worker := &FiscalWorker{store: store, provider: provider, results: &fakeFiscalResultApplier{}, logger: log.New(io.Discard, "", 0)}

	if err := worker.ProcessOnce(context.Background()); err != nil {
		t.Fatalf("ProcessOnce(): %v", err)
	}
	if provider.issueCalls != 0 || provider.lookupCalls != 1 || store.marked != 0 || !store.marker || store.rescheduled != 1 {
		t.Fatalf("issue=%d lookup=%d marked=%d marker=%t rescheduled=%d", provider.issueCalls, provider.lookupCalls, store.marked, store.marker, store.rescheduled)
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
	marked        int
	marker        bool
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

func (s *fakeFiscalWorkerStore) MarkFiscalIssueStarted(context.Context, tenant.ID, string, string) error {
	s.marked++
	s.marker = true
	return nil
}

func (s *fakeFiscalWorkerStore) RescheduleFiscalSale(_ context.Context, _ tenant.ID, _ string, _ string, errorCode string, delay time.Duration) error {
	s.rescheduled++
	s.lastErrorCode = errorCode
	s.lastDelay = delay
	return nil
}

type fakeFiscalProvider struct {
	issueCalls     int
	lookupCalls    int
	issueErr       error
	issueOutcome   fiscalProviderOutcome
	lookupOutcomes []fiscalProviderOutcome
}

func (p *fakeFiscalProvider) Issue(context.Context, fiscalIssueRequest) (fiscalProviderOutcome, error) {
	p.issueCalls++
	return p.issueOutcome, p.issueErr
}

func (p *fakeFiscalProvider) Lookup(context.Context, string) (fiscalProviderOutcome, error) {
	p.lookupCalls++
	if len(p.lookupOutcomes) == 0 {
		return fiscalProviderOutcome{Kind: "unknown"}, nil
	}
	outcome := p.lookupOutcomes[0]
	p.lookupOutcomes = p.lookupOutcomes[1:]
	return outcome, nil
}

type fakeFiscalResultApplier struct {
	applied int
	last    fiscalResponse
}

func (a *fakeFiscalResultApplier) Apply(_ context.Context, _ tenant.ID, _ string, response fiscalResponse) (*stockv1.Sale, bool, error) {
	a.applied++
	a.last = response
	return nil, false, nil
}
