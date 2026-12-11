package sales

import (
	"errors"
	"testing"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"google.golang.org/genproto/googleapis/type/money"
)

func TestSaleRequestItemsAggregateAndNormalizePrices(t *testing.T) {
	productID := "11111111-1111-4111-8111-111111111111"
	items, confirmed, currency, err := saleRequestItems([]*stockv1.SaleItemInput{
		{ProductId: productID, Quantity: 2, ConfirmedUnitPrice: &money.Money{CurrencyCode: "BRL", Units: 10, Nanos: 500_000_000}},
		{ProductId: productID, Quantity: 3, ConfirmedUnitPrice: &money.Money{CurrencyCode: "BRL", Units: 10, Nanos: 500_000_000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if currency != "BRL" || len(items) != 1 || items[0].Quantity != 5 || len(confirmed) != 1 || confirmed[0].UnitPrice != "10.5" {
		t.Fatalf("items=%#v confirmed=%#v currency=%q", items, confirmed, currency)
	}
}

func TestSaleRequestItemsRejectConflictingPricesAndCurrencies(t *testing.T) {
	productID := "11111111-1111-4111-8111-111111111111"
	for name, input := range map[string][]*stockv1.SaleItemInput{
		"different price": {
			{ProductId: productID, Quantity: 1, ConfirmedUnitPrice: &money.Money{CurrencyCode: "BRL", Units: 10}},
			{ProductId: productID, Quantity: 1, ConfirmedUnitPrice: &money.Money{CurrencyCode: "BRL", Units: 11}},
		},
		"different currency": {
			{ProductId: productID, Quantity: 1, ConfirmedUnitPrice: &money.Money{CurrencyCode: "BRL", Units: 10}},
			{ProductId: "22222222-2222-4222-8222-222222222222", Quantity: 1, ConfirmedUnitPrice: &money.Money{CurrencyCode: "USD", Units: 10}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, _, err := saleRequestItems(input); !errors.Is(err, ErrInvalidSaleItem) && !errors.Is(err, ErrInvalidPrice) {
				t.Fatalf("error=%v, want invalid item or price", err)
			}
		})
	}
}

func TestSaleDecimalToMoneyHonorsCurrencyScale(t *testing.T) {
	value, err := saleDecimalToMoney("10.50", "BRL", 2)
	if err != nil {
		t.Fatal(err)
	}
	if value.GetCurrencyCode() != "BRL" || value.GetUnits() != 10 || value.GetNanos() != 500_000_000 {
		t.Fatalf("money=%#v", value)
	}
	if _, err := saleDecimalToMoney("10.501", "BRL", 2); !errors.Is(err, ErrInvalidPrice) {
		t.Fatalf("scale error=%v", err)
	}
}
