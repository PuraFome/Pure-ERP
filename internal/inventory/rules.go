package inventory

import "errors"

type MovementKind string

const (
	MovementOpeningBalance MovementKind = "opening_balance"
	MovementManualReceipt  MovementKind = "manual_receipt"
	MovementAdjustment     MovementKind = "adjustment"
)

var ErrInvalidMovement = errors.New("movimento de estoque inválido")
var ErrNegativeBalance = errors.New("o movimento deixaria o saldo negativo")
var ErrOpeningBalanceExists = errors.New("o saldo de abertura só pode ser registrado uma vez")

// ApplyMovement calculates a new balance without mutating any stored ledger data.
func ApplyMovement(balance int64, kind MovementKind, quantityDelta int64) (int64, error) {
	if balance < 0 || quantityDelta == 0 {
		return 0, ErrInvalidMovement
	}
	switch kind {
	case MovementOpeningBalance:
		if balance != 0 {
			return 0, ErrOpeningBalanceExists
		}
		if quantityDelta < 0 {
			return 0, ErrInvalidMovement
		}
	case MovementManualReceipt:
		if quantityDelta < 0 {
			return 0, ErrInvalidMovement
		}
	case MovementAdjustment:
	default:
		return 0, ErrInvalidMovement
	}
	if quantityDelta < 0 && quantityDelta < -balance {
		return 0, ErrNegativeBalance
	}
	if quantityDelta > 0 && balance > int64(^uint64(0)>>1)-quantityDelta {
		return 0, ErrInvalidMovement
	}
	return balance + quantityDelta, nil
}

func RequiresAdministratorApproval(kind MovementKind, quantityDelta int64) bool {
	return kind == MovementAdjustment && quantityDelta < 0
}

func IsLowStock(balance int64, threshold *int64) bool {
	return threshold != nil && balance <= *threshold
}
