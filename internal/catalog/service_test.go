package catalog

import (
	"testing"

	"google.golang.org/genproto/googleapis/type/money"
)

func TestRequiredProductPrice(t *testing.T) {
	tests := []struct {
		name     string
		value    *money.Money
		currency string
		want     string
		wantErr  bool
	}{
		{name: "requires a price", currency: "BRL", wantErr: true},
		{name: "formats BRL price", value: &money.Money{CurrencyCode: "BRL", Units: 12, Nanos: 340000000}, currency: "BRL", want: "12.34"},
		{name: "accepts a zero price", value: &money.Money{CurrencyCode: "BRL"}, currency: "BRL", want: "0.00"},
		{name: "rejects mismatched currency", value: &money.Money{CurrencyCode: "USD", Units: 12}, currency: "BRL", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := requiredProductPrice(tt.value, tt.currency)
			if (err != nil) != tt.wantErr {
				t.Fatalf("requiredProductPrice() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("requiredProductPrice() = %q, want %q", got, tt.want)
			}
		})
	}
}
