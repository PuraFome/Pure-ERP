package main

import "testing"

func TestValidateMarketTupleAcceptsSupportedMarkets(t *testing.T) {
	if got, want := len(supportedMarkets), 28; got != want {
		t.Fatalf("supported market count = %d, want %d", got, want)
	}
	for country, market := range supportedMarkets {
		t.Run(country, func(t *testing.T) {
			if !validateMarketTuple(country, market.locale, market.currency) {
				t.Fatalf("market tuple %s/%s/%s was rejected", country, market.locale, market.currency)
			}
			if err := validate("sample-shop", "Administrator", "admin@example.test", "Sample Shop", country, "region", market.locale, market.currency, "UTC", false, "", "long-enough-password"); err != nil {
				t.Fatalf("provisioner rejected supported tuple %s/%s/%s: %v", country, market.locale, market.currency, err)
			}
		})
	}
}

func TestValidateMarketTupleRejectsIndividuallyValidButMismatchedValues(t *testing.T) {
	tests := []struct {
		name, country, locale, currency string
	}{
		{name: "Brazil with EU locale and currency", country: "BR", locale: "en-GB", currency: "EUR"},
		{name: "Portugal with Brazilian currency", country: "PT", locale: "pt-PT", currency: "BRL"},
		{name: "Ireland with Portuguese locale", country: "IE", locale: "pt-PT", currency: "EUR"},
		{name: "Bulgaria with legacy currency", country: "BG", locale: "bg-BG", currency: "BGN"},
		{name: "unknown country", country: "GB", locale: "en-GB", currency: "GBP"},
		{name: "unknown locale", country: "PT", locale: "xx-XX", currency: "EUR"},
		{name: "invalid currency", country: "PT", locale: "pt-PT", currency: "XXX"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if validateMarketTuple(test.country, test.locale, test.currency) {
				t.Fatalf("market tuple %s/%s/%s was accepted", test.country, test.locale, test.currency)
			}
		})
	}
}

func TestProvisionValidationRejectsMismatchedMarketTuple(t *testing.T) {
	err := validate(
		"sample-shop", "Administrator", "admin@example.test", "Sample Shop",
		"BR", "SP", "en-GB", "EUR", "America/Sao_Paulo", false, "", "ValidPassword-2026!",
	)
	if err == nil {
		t.Fatal("expected mismatched country/locale/currency tuple to be rejected")
	}
}
