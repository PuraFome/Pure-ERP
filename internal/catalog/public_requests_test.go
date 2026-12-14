package catalog

import (
	"net/http/httptest"
	"testing"
	"time"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
)

func TestValidatePublicCatalogRequest(t *testing.T) {
	valid := publicCatalogRequestInput{ProductID: "11111111-1111-4111-8111-111111111111", Quantity: 2, CustomerName: " Pessoa ", Contact: " pessoa@example.test ", NoticeVersion: "2026-01"}
	got, err := validatePublicCatalogRequest(valid)
	if err != nil || got.CustomerName != "Pessoa" || got.Contact != "pessoa@example.test" {
		t.Fatalf("normalized request=%#v err=%v", got, err)
	}
	for _, test := range []struct {
		name string
		edit func(*publicCatalogRequestInput)
	}{
		{"invalid product", func(v *publicCatalogRequestInput) { v.ProductID = "bad" }},
		{"zero quantity", func(v *publicCatalogRequestInput) { v.Quantity = 0 }},
		{"excessive quantity", func(v *publicCatalogRequestInput) { v.Quantity = 10001 }},
		{"missing name", func(v *publicCatalogRequestInput) { v.CustomerName = " " }},
		{"control in contact", func(v *publicCatalogRequestInput) { v.Contact = "a\nb" }},
		{"missing notice version", func(v *publicCatalogRequestInput) { v.NoticeVersion = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := valid
			test.edit(&value)
			if _, err := validatePublicCatalogRequest(value); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestPrivacyRequestEnabledRequiresExplicitRetentionAndCurrentNotice(t *testing.T) {
	effective := time.Now().Add(-time.Hour)
	days := int64(30)
	if privacyRequestEnabled("Loja", "privacidade@example.test", "https://example.test/privacy", "v1", &effective, nil) {
		t.Fatal("missing retention must keep public requests disabled")
	}
	if !privacyRequestEnabled("Loja", "privacidade@example.test", "https://example.test/privacy", "v1", &effective, &days) {
		t.Fatal("complete privacy configuration should enable requests")
	}
	future := time.Now().Add(time.Hour)
	if privacyRequestEnabled("Loja", "privacidade@example.test", "https://example.test/privacy", "v1", &future, &days) {
		t.Fatal("future notice must not enable requests")
	}
	if privacyRequestEnabled("Loja", "privacidade@example.test", "http://example.test/privacy", "v1", &effective, &days) {
		t.Fatal("HTTP notice URL must not enable requests")
	}
}

func TestRequestStatusTransitions(t *testing.T) {
	for _, test := range []struct {
		from, to string
		ok       bool
	}{
		{"new", "in_progress", true}, {"new", "canceled", true}, {"in_progress", "closed", true}, {"in_progress", "canceled", true}, {"in_progress", "no_forecast", true},
		{"new", "closed", false}, {"closed", "in_progress", false}, {"canceled", "closed", false}, {"closed", "closed", false},
	} {
		t.Run(test.from+"_to_"+test.to, func(t *testing.T) {
			if got := validRequestTransition(test.from, test.to); got != test.ok {
				t.Fatalf("validRequestTransition(%q,%q)=%v", test.from, test.to, got)
			}
		})
	}
}

func TestRequestNoForecastStatusRoundTrip(t *testing.T) {
	status := stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NO_FORECAST
	if got := requestStatusName(status); got != "no_forecast" {
		t.Fatalf("status name=%q, want no_forecast", got)
	}
	if got := requestStatusEnum("no_forecast"); got != status {
		t.Fatalf("status enum=%v, want %v", got, status)
	}
}

func TestRequestNetworkOriginIgnoresForwardedHeaders(t *testing.T) {
	r := httptest.NewRequest("POST", "/", nil)
	r.RemoteAddr = "198.51.100.10:4231"
	r.Header.Set("X-Forwarded-For", "203.0.113.25")
	if got := requestNetworkOrigin(r.RemoteAddr); got != "198.51.100.10" {
		t.Fatalf("origin=%q", got)
	}
	if got := requestNetworkOrigin("not-an-ip"); got != "unknown" {
		t.Fatalf("invalid origin=%q", got)
	}
}
