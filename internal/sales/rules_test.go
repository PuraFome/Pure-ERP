package sales

import (
	"errors"
	"testing"
)

func TestValidateSaleLinesRequiresActiveUnitProductsAndPositiveIntegerQuantities(t *testing.T) {
	tests := []struct {
		name  string
		lines []SaleLine
		want  error
	}{
		{name: "valid line", lines: []SaleLine{{ProductID: "p1", Active: true, Unit: "un", Quantity: 2, Available: 2}}},
		{name: "inactive product", lines: []SaleLine{{ProductID: "p1", Active: false, Unit: "un", Quantity: 1}}, want: ErrInactiveProduct},
		{name: "fractional quantity", lines: []SaleLine{{ProductID: "p1", Active: true, Unit: "un", Quantity: 0}}, want: ErrInvalidQuantity},
		{name: "non unit product", lines: []SaleLine{{ProductID: "p1", Active: true, Unit: "kg", Quantity: 1}}, want: ErrUnsupportedUnit},
		{name: "repeated product within stock", lines: []SaleLine{{ProductID: "p1", Active: true, Unit: "un", Quantity: 2, Available: 5}, {ProductID: "p1", Active: true, Unit: "un", Quantity: 3, Available: 5}}},
		{name: "repeated product sums before stock validation", lines: []SaleLine{{ProductID: "p1", Active: true, Unit: "un", Quantity: 2, Available: 4}, {ProductID: "p1", Active: true, Unit: "un", Quantity: 3, Available: 4}}, want: ErrInsufficientStock},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSaleLines(tt.lines)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ValidateSaleLines() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestValidatePaymentsMustExactlyMatchSaleTotal(t *testing.T) {
	tests := []struct {
		name     string
		total    int64
		payments []Payment
		want     error
	}{
		{name: "split payment", total: 10000, payments: []Payment{{Method: PaymentCash, Amount: 2500}, {Method: PaymentPIX, Amount: 7500}}},
		{name: "short payment", total: 10000, payments: []Payment{{Method: PaymentCash, Amount: 9999}}, want: ErrPaymentTotalMismatch},
		{name: "overpayment", total: 10000, payments: []Payment{{Method: PaymentCash, Amount: 10001}}, want: ErrPaymentTotalMismatch},
		{name: "negative amount", total: 10000, payments: []Payment{{Method: PaymentCash, Amount: -1}}, want: ErrInvalidPayment},
		{name: "unknown method", total: 10000, payments: []Payment{{Method: "bank", Amount: 10000}}, want: ErrInvalidPayment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePayments(tt.total, tt.payments)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ValidatePayments() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestValidateRefundDoesNotExceedRecordedReceipts(t *testing.T) {
	if err := ValidateRefund(10000, 4000, 6000); err != nil {
		t.Fatalf("exact remaining refund rejected: %v", err)
	}
	if err := ValidateRefund(10000, 4001, 6000); !errors.Is(err, ErrRefundExceedsReceipts) {
		t.Fatalf("refund above remaining receipts error = %v", err)
	}
	if err := ValidateRefund(10000, -1, 0); !errors.Is(err, ErrInvalidRefund) {
		t.Fatalf("negative refund error = %v", err)
	}
}

func TestValidateReturnQuantity(t *testing.T) {
	tests := []struct {
		name                                string
		sold, prior, requested, restockable int64
		want                                error
	}{
		{name: "partial restock", sold: 5, prior: 1, requested: 2, restockable: 1},
		{name: "fully discarded", sold: 2, requested: 2, restockable: 0},
		{name: "over returned", sold: 3, prior: 2, requested: 2, restockable: 1, want: ErrSaleReturnQuantityExceeded},
		{name: "restock exceeds returned", sold: 2, requested: 1, restockable: 2, want: ErrInvalidSaleReturn},
		{name: "zero return", sold: 1, requested: 0, want: ErrInvalidSaleReturn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateReturnQuantity(tt.sold, tt.prior, tt.requested, tt.restockable); !errors.Is(err, tt.want) {
				t.Fatalf("ValidateReturnQuantity() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestExpectedCashExcludesNonCashPayments(t *testing.T) {
	got, err := ExpectedCash(CashSession{OpeningFloat: 10000, CashSales: 4000, CashRefunds: 1000, Supplies: 500, Withdrawals: 250})
	if err != nil {
		t.Fatal(err)
	}
	if got != 13250 {
		t.Fatalf("ExpectedCash() = %d, want 13250", got)
	}
}

func TestExpectedCashRejectsNegativeResult(t *testing.T) {
	if _, err := ExpectedCash(CashSession{OpeningFloat: 0, Withdrawals: 1}); !errors.Is(err, ErrCashWouldBeNegative) {
		t.Fatalf("ExpectedCash() error = %v, want %v", err, ErrCashWouldBeNegative)
	}
}

func TestCashDifferenceIsCountedMinusExpected(t *testing.T) {
	got := CashDifference(12500, 12300)
	if got != -200 {
		t.Fatalf("CashDifference() = %d, want -200", got)
	}
}

func TestAggregateItemsSumsRepeatedProductsBeforeValidation(t *testing.T) {
	got, err := AggregateItems([]SaleItem{{ProductID: "b", Quantity: 1}, {ProductID: "a", Quantity: 2}, {ProductID: "b", Quantity: 3}})
	if err != nil {
		t.Fatal(err)
	}
	want := []SaleItem{{ProductID: "a", Quantity: 2}, {ProductID: "b", Quantity: 4}}
	if len(got) != len(want) {
		t.Fatalf("AggregateItems() = %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("AggregateItems() = %#v, want %#v", got, want)
		}
	}
}

func TestAggregateItemsRejectsInvalidAndOverflowingQuantities(t *testing.T) {
	for _, items := range [][]SaleItem{
		{{ProductID: "p", Quantity: 0}},
		{{ProductID: "", Quantity: 1}},
		{{ProductID: "p", Quantity: int64(^uint64(0) >> 1)}, {ProductID: "p", Quantity: 1}},
	} {
		if _, err := AggregateItems(items); err == nil {
			t.Fatalf("AggregateItems(%#v) unexpectedly succeeded", items)
		}
	}
}

func TestCalculateTotalUsesExactCurrencyScale(t *testing.T) {
	got, err := CalculateTotal([]PricedSaleItem{{ProductID: "p1", Quantity: 2, UnitPrice: "1.25"}, {ProductID: "p2", Quantity: 1, UnitPrice: "2.40"}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != "4.90" {
		t.Fatalf("CalculateTotal() = %q, want 4.90", got)
	}
}

func TestCalculateTotalSupportsZeroDecimalAndZeroPriceCurrencies(t *testing.T) {
	got, err := CalculateTotal([]PricedSaleItem{{ProductID: "p1", Quantity: 2, UnitPrice: "200"}, {ProductID: "p2", Quantity: 4, UnitPrice: "0"}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got != "400" {
		t.Fatalf("CalculateTotal() = %q, want 400", got)
	}
}

func TestCalculateTotalPadsFractionToCurrencyScale(t *testing.T) {
	got, err := CalculateTotal([]PricedSaleItem{{ProductID: "p1", Quantity: 1, UnitPrice: "1.2"}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != "1.20" {
		t.Fatalf("CalculateTotal() = %q, want 1.20", got)
	}
}

func TestCalculateTotalRejectsScaleAndQuantityErrors(t *testing.T) {
	for _, tc := range []struct {
		items []PricedSaleItem
		scale int
	}{
		{items: []PricedSaleItem{{ProductID: "p", Quantity: 1, UnitPrice: "1.001"}}, scale: 2},
		{items: []PricedSaleItem{{ProductID: "p", Quantity: 1, UnitPrice: "-1.00"}}, scale: 2},
		{items: []PricedSaleItem{{ProductID: "p", Quantity: 0, UnitPrice: "1.00"}}, scale: 2},
		{items: []PricedSaleItem{{ProductID: "p", Quantity: 1, UnitPrice: "1.00"}}, scale: 10},
	} {
		if _, err := CalculateTotal(tc.items, tc.scale); err == nil {
			t.Fatalf("CalculateTotal(%#v, %d) unexpectedly succeeded", tc.items, tc.scale)
		}
	}
}

func TestValidatePriceConfirmationAcceptsUnchangedProducts(t *testing.T) {
	err := ValidatePriceConfirmation(
		[]PriceConfirmation{{ProductID: "p1", UnitPrice: "1.2"}},
		[]CurrentProductPrice{{ProductID: "p1", UnitPrice: "1.20", Active: true}},
		2,
	)
	if err != nil {
		t.Fatalf("unchanged price was rejected: %v", err)
	}
}

func TestValidatePriceConfirmationRequiresReconfirmationAfterPriceChange(t *testing.T) {
	err := ValidatePriceConfirmation(
		[]PriceConfirmation{{ProductID: "p1", UnitPrice: "1.20"}},
		[]CurrentProductPrice{{ProductID: "p1", UnitPrice: "1.21", Active: true}},
		2,
	)
	if !errors.Is(err, ErrPriceChanged) {
		t.Fatalf("price change error = %v, want %v", err, ErrPriceChanged)
	}
}

func TestValidatePriceConfirmationRequiresEveryCurrentProduct(t *testing.T) {
	err := ValidatePriceConfirmation(
		[]PriceConfirmation{{ProductID: "p1", UnitPrice: "1.20"}},
		[]CurrentProductPrice{{ProductID: "p1", UnitPrice: "1.20", Active: true}, {ProductID: "p2", UnitPrice: "2.00", Active: true}},
		2,
	)
	if !errors.Is(err, ErrInvalidSaleItem) {
		t.Fatalf("incomplete confirmation error = %v, want %v", err, ErrInvalidSaleItem)
	}
}

func TestValidatePriceConfirmationRejectsInactiveOrMissingProducts(t *testing.T) {
	for _, current := range [][]CurrentProductPrice{
		{{ProductID: "p1", UnitPrice: "1.20", Active: false}},
		{},
	} {
		err := ValidatePriceConfirmation([]PriceConfirmation{{ProductID: "p1", UnitPrice: "1.20"}}, current, 2)
		if !errors.Is(err, ErrInactiveProduct) {
			t.Fatalf("inactive or missing product error = %v, want %v", err, ErrInactiveProduct)
		}
	}
}

func TestCloseSessionReturnsCountedMinusExpected(t *testing.T) {
	difference, err := CloseCashSession(CashSession{OpeningFloat: 10000, CashSales: 4000, CashRefunds: 1000, Supplies: 500, Withdrawals: 250}, 13050, false)
	if err != nil {
		t.Fatal(err)
	}
	if difference != -200 {
		t.Fatalf("CloseCashSession() difference = %d, want -200", difference)
	}
}

func TestCloseSessionRejectsNegativeCountAndPendingFiscalDocuments(t *testing.T) {
	if _, err := CloseCashSession(CashSession{}, -1, false); !errors.Is(err, ErrInvalidCashCount) {
		t.Fatalf("negative count error = %v, want %v", err, ErrInvalidCashCount)
	}
	if _, err := CloseCashSession(CashSession{}, 0, true); !errors.Is(err, ErrFiscalDocumentsPending) {
		t.Fatalf("pending document error = %v, want %v", err, ErrFiscalDocumentsPending)
	}
}
