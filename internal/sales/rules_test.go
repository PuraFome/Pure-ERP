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
