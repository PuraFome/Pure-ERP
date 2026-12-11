package catalog

import (
	"strings"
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

func TestProductInputOptionalLowStockThreshold(t *testing.T) {
	threshold := int64(0)
	tests := []struct {
		name      string
		threshold *int64
		wantErr   bool
	}{
		{name: "omitted threshold disables alert"},
		{name: "zero threshold is explicit", threshold: &threshold},
		{name: "negative threshold is invalid", threshold: int64Pointer(-1), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := productInput("SKU-1", "Produto", "", "", "pt-BR", "", tt.threshold, "")
			if (err != nil) != tt.wantErr {
				t.Fatalf("productInput() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && (got.lowStockThreshold == nil) != (tt.threshold == nil) {
				t.Fatalf("productInput() threshold = %v, want %v", got.lowStockThreshold, tt.threshold)
			}
		})
	}
}

func TestProductInputNormalizesAndValidatesBarcode(t *testing.T) {
	got, err := productInput("SKU-1", "Produto", "  ab-001  ", "", "pt-BR", "", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.barcode != "AB-001" {
		t.Fatalf("barcode = %q, want AB-001", got.barcode)
	}

	for _, barcode := range []string{strings.Repeat("1", 121), "bad\ncode"} {
		if _, err := productInput("SKU-1", "Produto", barcode, "", "pt-BR", "", nil, ""); err == nil {
			t.Errorf("productInput(%q) error = nil, want invalid barcode", barcode)
		}
	}
}

func int64Pointer(value int64) *int64 { return &value }
