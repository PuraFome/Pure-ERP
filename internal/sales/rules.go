package sales

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	ErrInactiveProduct            = errors.New("produto inativo")
	ErrInvalidQuantity            = errors.New("quantidade deve ser positiva")
	ErrUnsupportedUnit            = errors.New("unidade de produto não suportada")
	ErrInsufficientStock          = errors.New("estoque insuficiente")
	ErrPaymentTotalMismatch       = errors.New("pagamentos devem corresponder ao total da venda")
	ErrInvalidPayment             = errors.New("pagamento inválido")
	ErrInvalidRefund              = errors.New("reembolso inválido")
	ErrRefundExceedsReceipts      = errors.New("reembolso excede recebimentos")
	ErrInvalidSaleReturn          = errors.New("devolução inválida")
	ErrSaleReturnQuantityExceeded = errors.New("quantidade devolvida excede a venda")
	ErrSaleReturnNotRefundable    = errors.New("devolução não aguarda reembolso")
	ErrCashWouldBeNegative        = errors.New("movimentação deixaria o numerário negativo")
	ErrCashAmountOverflow         = errors.New("valor de caixa excede o limite suportado")
	ErrInvalidCashCount           = errors.New("contagem de numerário inválida")
	ErrFiscalDocumentsPending     = errors.New("há documentos fiscais pendentes ou rejeitados")
	ErrInvalidFiscalResult        = errors.New("retorno fiscal inválido")
	ErrFiscalResultConflict       = errors.New("chave fiscal já usada com outro retorno")
	ErrFiscalTransition           = errors.New("transição fiscal inválida")
	ErrFiscalTotalMismatch        = errors.New("total do documento fiscal diverge da venda")
	ErrFiscalCounterInconsistent  = errors.New("contador fiscal da sessão inconsistente")
	ErrInvalidFiscalLease         = errors.New("lease fiscal inválido")
	ErrInvalidFiscalRetry         = errors.New("reagendamento fiscal inválido")
	ErrFiscalWorkNotLeased        = errors.New("venda fiscal não está reservada para processamento")
	ErrInvalidCashRegister        = errors.New("terminal de caixa inválido")
	ErrCashRegisterCodeInUse      = errors.New("código do terminal já está em uso")
	ErrCashRegisterInactive       = errors.New("terminal de caixa inativo")
	ErrCashSessionAlreadyOpen     = errors.New("já existe sessão aberta neste terminal")
	ErrCashRegisterHasOpenSession = errors.New("não é possível desativar terminal com sessão aberta")
	ErrInvalidOpeningFloat        = errors.New("fundo inicial inválido")
	ErrCashMovementAdminOnly      = errors.New("suprimentos e retiradas exigem administrador")
	ErrCashSessionClosed          = errors.New("sessão de caixa não está aberta")
	ErrInvalidCashMovement        = errors.New("movimento de numerário inválido")
	ErrCashSessionAlreadyClosed   = errors.New("sessão de caixa já foi encerrada")
	ErrInvalidSaleItem            = errors.New("item de venda inválido")
	ErrInvalidPrice               = errors.New("preço de venda inválido")
	ErrEmptySale                  = errors.New("venda precisa ter ao menos um item")
	ErrPriceChanged               = errors.New("preço ou estado do produto mudou; confirme o carrinho novamente")
)

type SaleItem struct {
	ProductID string
	Quantity  int64
}

type PricedSaleItem struct {
	ProductID string
	Quantity  int64
	UnitPrice string
}

type PriceConfirmation struct {
	ProductID string
	UnitPrice string
}

type CurrentProductPrice struct {
	ProductID string
	UnitPrice string
	Active    bool
}

// ValidatePriceConfirmation prevents completion with a stale cart price.
func ValidatePriceConfirmation(confirmed []PriceConfirmation, current []CurrentProductPrice, scale int) error {
	if len(confirmed) == 0 {
		return ErrEmptySale
	}
	if len(current) == 0 {
		return ErrInactiveProduct
	}
	if len(confirmed) != len(current) {
		return ErrInvalidSaleItem
	}
	if scale < 0 || scale > 9 {
		return ErrPriceChanged
	}
	currentByID := make(map[string]CurrentProductPrice, len(current))
	for _, product := range current {
		id := strings.TrimSpace(product.ProductID)
		if id == "" {
			return ErrInvalidSaleItem
		}
		if _, exists := currentByID[id]; exists {
			return ErrInvalidSaleItem
		}
		currentByID[id] = product
	}
	seen := make(map[string]struct{}, len(confirmed))
	for _, confirmation := range confirmed {
		id := strings.TrimSpace(confirmation.ProductID)
		if id == "" {
			return ErrInvalidSaleItem
		}
		if _, exists := seen[id]; exists {
			return ErrInvalidSaleItem
		}
		seen[id] = struct{}{}
		product, exists := currentByID[id]
		if !exists || !product.Active {
			return ErrInactiveProduct
		}
		confirmedMinor, err := parsePriceMinor(confirmation.UnitPrice, scale)
		if err != nil {
			return err
		}
		currentMinor, err := parsePriceMinor(product.UnitPrice, scale)
		if err != nil {
			return err
		}
		if confirmedMinor.Cmp(currentMinor) != 0 {
			return ErrPriceChanged
		}
	}
	return nil
}

// AggregateItems combines repeated products before stock is checked.
func AggregateItems(items []SaleItem) ([]SaleItem, error) {
	if len(items) == 0 {
		return nil, ErrEmptySale
	}
	quantities := make(map[string]int64, len(items))
	for _, item := range items {
		id := strings.TrimSpace(item.ProductID)
		if id == "" || item.Quantity <= 0 {
			return nil, ErrInvalidSaleItem
		}
		if quantities[id] > math.MaxInt64-item.Quantity {
			return nil, ErrInvalidQuantity
		}
		quantities[id] += item.Quantity
	}
	result := make([]SaleItem, 0, len(quantities))
	for id, quantity := range quantities {
		result = append(result, SaleItem{ProductID: id, Quantity: quantity})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ProductID < result[j].ProductID })
	return result, nil
}

// CalculateTotal performs exact arithmetic in the tenant currency's minor units.
func CalculateTotal(items []PricedSaleItem, scale int) (string, error) {
	if len(items) == 0 {
		return "", ErrEmptySale
	}
	if scale < 0 || scale > 9 {
		return "", ErrInvalidPrice
	}
	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	total := new(big.Int)
	for _, item := range items {
		if strings.TrimSpace(item.ProductID) == "" || item.Quantity <= 0 {
			return "", ErrInvalidSaleItem
		}
		minor, err := parsePriceMinor(item.UnitPrice, scale)
		if err != nil {
			return "", err
		}
		lineTotal := new(big.Int).Mul(minor, big.NewInt(item.Quantity))
		total.Add(total, lineTotal)
	}
	return formatMinor(total, unit, scale), nil
}

func parsePriceMinor(price string, scale int) (*big.Int, error) {
	parts := strings.Split(price, ".")
	if len(parts) > 2 || parts[0] == "" || len(parts) == 2 && (parts[1] == "" || len(parts[1]) > scale) {
		return nil, ErrInvalidPrice
	}
	for _, part := range parts {
		for _, char := range part {
			if char < '0' || char > '9' {
				return nil, ErrInvalidPrice
			}
		}
	}
	whole, ok := new(big.Int).SetString(parts[0], 10)
	if !ok {
		return nil, ErrInvalidPrice
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	fraction += strings.Repeat("0", scale-len(fraction))
	fractional, ok := new(big.Int).SetString(fraction, 10)
	if scale == 0 && fraction == "" {
		fractional, ok = new(big.Int), true
	}
	if !ok {
		return nil, ErrInvalidPrice
	}
	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	minor := new(big.Int).Mul(whole, unit)
	return minor.Add(minor, fractional), nil
}

func formatMinor(minor, unit *big.Int, scale int) string {
	if scale == 0 {
		return minor.String()
	}
	whole, fraction := new(big.Int), new(big.Int)
	whole.QuoRem(minor, unit, fraction)
	return fmt.Sprintf("%s.%0*s", whole.String(), scale, fraction.String())
}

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

type CashMovementKind string

const (
	CashSupply     CashMovementKind = "supply"
	CashWithdrawal CashMovementKind = "withdrawal"
)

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

func ValidateReturnQuantity(sold, alreadyReturned, requested, restockable int64) error {
	if sold <= 0 || alreadyReturned < 0 || requested <= 0 || restockable < 0 || restockable > requested || alreadyReturned > sold {
		return ErrInvalidSaleReturn
	}
	if requested > sold-alreadyReturned {
		return ErrSaleReturnQuantityExceeded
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

func CloseCashSession(session CashSession, counted int64, hasUnresolvedFiscalDocuments bool) (int64, error) {
	if counted < 0 {
		return 0, ErrInvalidCashCount
	}
	if hasUnresolvedFiscalDocuments {
		return 0, ErrFiscalDocumentsPending
	}
	expected, err := ExpectedCash(session)
	if err != nil {
		return 0, err
	}
	return CashDifference(expected, counted), nil
}

func ValidateCashRegisterInput(code, label string, codeInUse bool) (string, string, error) {
	code = strings.TrimSpace(code)
	label = strings.TrimSpace(label)
	if !validCashRegisterCode(code) || !validCashRegisterLabel(label) {
		return "", "", ErrInvalidCashRegister
	}
	if codeInUse {
		return "", "", ErrCashRegisterCodeInUse
	}
	return strings.ToUpper(code), label, nil
}

func validCashRegisterCode(code string) bool {
	if len(code) < 1 || len(code) > 24 {
		return false
	}
	for i, char := range code {
		if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || i > 0 && (char == '-' || char == '_') {
			continue
		}
		return false
	}
	return true
}

func validCashRegisterLabel(label string) bool {
	if utf8.RuneCountInString(label) < 1 || utf8.RuneCountInString(label) > 80 {
		return false
	}
	for _, char := range label {
		if char < ' ' || char == 0x7f {
			return false
		}
	}
	return true
}

func CanOpenCashSession(registerActive, hasOpenSession bool, openingFloat int64) error {
	if !registerActive {
		return ErrCashRegisterInactive
	}
	if hasOpenSession {
		return ErrCashSessionAlreadyOpen
	}
	if openingFloat < 0 {
		return ErrInvalidOpeningFloat
	}
	return nil
}

func ApplyCashMovement(session CashSession, kind CashMovementKind, amount int64, reason string, sessionOpen, isAdmin bool) (CashSession, error) {
	if err := ValidateCashMovementInput(kind, amount, reason, sessionOpen, isAdmin); err != nil {
		return session, err
	}
	if kind == CashSupply {
		if session.Supplies > int64(^uint64(0)>>1)-amount {
			return session, ErrCashAmountOverflow
		}
		session.Supplies += amount
	} else {
		if session.Withdrawals > int64(^uint64(0)>>1)-amount {
			return session, ErrCashAmountOverflow
		}
		session.Withdrawals += amount
	}
	if _, err := ExpectedCash(session); err != nil {
		return session, err
	}
	return session, nil
}

func ValidateCashMovementInput(kind CashMovementKind, amount int64, reason string, sessionOpen, isAdmin bool) error {
	if !sessionOpen {
		return ErrCashSessionClosed
	}
	cleanReason := strings.TrimSpace(reason)
	if (kind != CashSupply && kind != CashWithdrawal) || amount <= 0 || utf8.RuneCountInString(cleanReason) < 3 || utf8.RuneCountInString(cleanReason) > 300 {
		return ErrInvalidCashMovement
	}
	if !isAdmin {
		return ErrCashMovementAdminOnly
	}
	return nil
}
