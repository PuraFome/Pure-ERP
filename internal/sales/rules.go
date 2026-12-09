package sales

import (
	"errors"
)

var (
	ErrInactiveProduct       = errors.New("produto inativo")
	ErrInvalidQuantity       = errors.New("quantidade deve ser positiva")
	ErrUnsupportedUnit       = errors.New("unidade de produto não suportada")
	ErrInsufficientStock     = errors.New("estoque insuficiente")
	ErrPaymentTotalMismatch  = errors.New("pagamentos devem corresponder ao total da venda")
	ErrInvalidPayment        = errors.New("pagamento inválido")
	ErrInvalidRefund         = errors.New("reembolso inválido")
	ErrRefundExceedsReceipts = errors.New("reembolso excede recebimentos")
	ErrCashWouldBeNegative   = errors.New("movimentação deixaria o numerário negativo")
	ErrCashAmountOverflow    = errors.New("valor de caixa excede o limite suportado")
)

type SaleLine struct {
	ProductID string
	Active    bool
	Unit      string
	Quantity  int64
	Available int64
}

type PaymentMethod string

const (
	PaymentCash  PaymentMethod = "cash"
	PaymentCard  PaymentMethod = "card"
	PaymentPIX   PaymentMethod = "pix"
	PaymentOther PaymentMethod = "other"
)

type Payment struct {
	Method PaymentMethod
	Amount int64
}

type CashSession struct {
	OpeningFloat int64
	CashSales    int64
	CashRefunds  int64
	Supplies     int64
	Withdrawals  int64
}

func ValidateSaleLines(lines []SaleLine) error {
	type productQuantity struct {
		quantity  int64
		available int64
	}
	quantities := make(map[string]productQuantity, len(lines))
	for _, line := range lines {
		if !line.Active {
			return ErrInactiveProduct
		}
		if line.Unit != "un" {
			return ErrUnsupportedUnit
		}
		if line.ProductID == "" || line.Quantity <= 0 || line.Available < 0 {
			return ErrInvalidQuantity
		}
		item := quantities[line.ProductID]
		if item.quantity > int64(^uint64(0)>>1)-line.Quantity {
			return ErrInvalidQuantity
		}
		item.quantity += line.Quantity
		item.available = line.Available
		quantities[line.ProductID] = item
	}
	for _, item := range quantities {
		if item.quantity > item.available {
			return ErrInsufficientStock
		}
	}
	return nil
}

func ValidatePayments(total int64, payments []Payment) error {
	if total < 0 {
		return ErrInvalidPayment
	}
	var sum int64
	for _, payment := range payments {
		if !validPaymentMethod(payment.Method) || payment.Amount < 0 {
			return ErrInvalidPayment
		}
		if sum > int64(^uint64(0)>>1)-payment.Amount {
			return ErrInvalidPayment
		}
		sum += payment.Amount
	}
	if sum != total {
		return ErrPaymentTotalMismatch
	}
	return nil
}

func validPaymentMethod(method PaymentMethod) bool {
	switch method {
	case PaymentCash, PaymentCard, PaymentPIX, PaymentOther:
		return true
	default:
		return false
	}
}

func ValidateRefund(received, alreadyRefunded, requested int64) error {
	if received < 0 || alreadyRefunded < 0 || requested < 0 || alreadyRefunded > received {
		return ErrInvalidRefund
	}
	if requested > received-alreadyRefunded {
		return ErrRefundExceedsReceipts
	}
	return nil
}

func ExpectedCash(session CashSession) (int64, error) {
	amounts := []int64{session.OpeningFloat, session.CashSales, session.Supplies}
	var positive int64
	for _, amount := range amounts {
		if amount < 0 || positive > int64(^uint64(0)>>1)-amount {
			return 0, ErrCashAmountOverflow
		}
		positive += amount
	}
	amounts = []int64{session.CashRefunds, session.Withdrawals}
	var negative int64
	for _, amount := range amounts {
		if amount < 0 || negative > int64(^uint64(0)>>1)-amount {
			return 0, ErrCashAmountOverflow
		}
		negative += amount
	}
	if negative > positive {
		return 0, ErrCashWouldBeNegative
	}
	return positive - negative, nil
}

func CashDifference(expected, counted int64) int64 {
	return counted - expected
}
