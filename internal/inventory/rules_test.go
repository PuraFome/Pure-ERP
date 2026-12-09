package inventory

import "testing"

func TestMovementBalance(t *testing.T) {
	tests := []struct {
		name    string
		kind    MovementKind
		balance int64
		qty     int64
		want    int64
		wantErr bool
	}{
		{name: "opening balance", kind: MovementOpeningBalance, balance: 0, qty: 10, want: 10},
		{name: "manual receipt", kind: MovementManualReceipt, balance: 10, qty: 5, want: 15},
		{name: "positive adjustment", kind: MovementAdjustment, balance: 10, qty: 3, want: 13},
		{name: "negative adjustment to zero", kind: MovementAdjustment, balance: 10, qty: -10, want: 0},
		{name: "prevents negative balance", kind: MovementAdjustment, balance: 10, qty: -11, wantErr: true},
		{name: "rejects negative receipt", kind: MovementManualReceipt, balance: 10, qty: -1, wantErr: true},
		{name: "rejects zero movement", kind: MovementManualReceipt, balance: 10, qty: 0, wantErr: true},
		{name: "opening only on empty balance", kind: MovementOpeningBalance, balance: 2, qty: 1, wantErr: true},
		{name: "prevents signed integer underflow", kind: MovementAdjustment, balance: 1, qty: -9223372036854775808, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ApplyMovement(tt.balance, tt.kind, tt.qty)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ApplyMovement() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("ApplyMovement() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNegativeAdjustmentRequiresAdministratorApproval(t *testing.T) {
	if !RequiresAdministratorApproval(MovementAdjustment, -1) {
		t.Fatal("negative adjustment must require administrator approval")
	}
	if RequiresAdministratorApproval(MovementAdjustment, 1) {
		t.Fatal("positive adjustment must not require administrator approval")
	}
	if RequiresAdministratorApproval(MovementManualReceipt, -1) {
		t.Fatal("manual receipt is not an adjustment")
	}
}

func TestIsLowStock(t *testing.T) {
	tests := []struct {
		name      string
		balance   int64
		threshold *int64
		want      bool
	}{
		{name: "nil threshold disables alert", balance: 0, threshold: nil, want: false},
		{name: "at threshold alerts", balance: 2, threshold: int64Pointer(2), want: true},
		{name: "below threshold alerts", balance: 1, threshold: int64Pointer(2), want: true},
		{name: "above threshold does not alert", balance: 3, threshold: int64Pointer(2), want: false},
		{name: "zero threshold alerts when empty", balance: 0, threshold: int64Pointer(0), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsLowStock(tt.balance, tt.threshold); got != tt.want {
				t.Fatalf("IsLowStock() = %t, want %t", got, tt.want)
			}
		})
	}
}

func int64Pointer(value int64) *int64 { return &value }
