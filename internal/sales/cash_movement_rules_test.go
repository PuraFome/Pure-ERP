package sales

import (
	"errors"
	"testing"
)

func TestApplyCashMovementRequiresAdminAndOpenSession(t *testing.T) {
	tests := []struct {
		name    string
		session CashSession
		kind    CashMovementKind
		amount  int64
		reason  string
		open    bool
		admin   bool
		want    error
	}{
		{name: "supply adds cash", session: CashSession{OpeningFloat: 10000}, kind: CashSupply, amount: 2500, reason: "Fundo adicional", open: true, admin: true},
		{name: "withdrawal removes cash", session: CashSession{OpeningFloat: 10000}, kind: CashWithdrawal, amount: 2500, reason: "Retirada autorizada", open: true, admin: true},
		{name: "seller cannot authorize supply", session: CashSession{OpeningFloat: 10000}, kind: CashSupply, amount: 1, reason: "Fundo adicional", open: true, want: ErrCashMovementAdminOnly},
		{name: "closed session cannot change", session: CashSession{OpeningFloat: 10000}, kind: CashSupply, amount: 1, reason: "Fundo adicional", admin: true, want: ErrCashSessionClosed},
		{name: "withdrawal cannot make cash negative", session: CashSession{OpeningFloat: 10000}, kind: CashWithdrawal, amount: 10001, reason: "Retirada autorizada", open: true, admin: true, want: ErrCashWouldBeNegative},
		{name: "zero amount is invalid", session: CashSession{OpeningFloat: 10000}, kind: CashSupply, amount: 0, reason: "Fundo adicional", open: true, admin: true, want: ErrInvalidCashMovement},
		{name: "unknown movement is invalid", session: CashSession{OpeningFloat: 10000}, kind: "deposit", amount: 1, reason: "Fundo adicional", open: true, admin: true, want: ErrInvalidCashMovement},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ApplyCashMovement(tt.session, tt.kind, tt.amount, tt.reason, tt.open, tt.admin)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ApplyCashMovement() error = %v, want %v", err, tt.want)
			}
			if err == nil {
				if tt.kind == CashSupply && got.Supplies != tt.amount {
					t.Fatalf("supplies = %d, want %d", got.Supplies, tt.amount)
				}
				if tt.kind == CashWithdrawal && got.Withdrawals != tt.amount {
					t.Fatalf("withdrawals = %d, want %d", got.Withdrawals, tt.amount)
				}
			}
		})
	}
}
