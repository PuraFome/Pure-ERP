package sales

import (
	"errors"
	"testing"
)

func TestValidateCashRegisterInput(t *testing.T) {
	tests := []struct {
		name      string
		code      string
		label     string
		codeInUse bool
		want      error
	}{
		{name: "trims valid register", code: "  CX-01 ", label: "  Caixa da frente  "},
		{name: "requires code", label: "Caixa", want: ErrInvalidCashRegister},
		{name: "requires label", code: "CX-01", want: ErrInvalidCashRegister},
		{name: "rejects control characters", code: "CX-01", label: "Caixa\n1", want: ErrInvalidCashRegister},
		{name: "rejects duplicate active code", code: "CX-01", label: "Caixa", codeInUse: true, want: ErrCashRegisterCodeInUse},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := ValidateCashRegisterInput(tt.code, tt.label, tt.codeInUse)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ValidateCashRegisterInput() error = %v, want %v", err, tt.want)
			}
		})
	}
	code, label, err := ValidateCashRegisterInput(" cx_02 ", " Caixa lateral ", false)
	if err != nil {
		t.Fatal(err)
	}
	if code != "CX_02" || label != "Caixa lateral" {
		t.Fatalf("ValidateCashRegisterInput() = (%q, %q), want normalized values", code, label)
	}
}

func TestCanOpenCashSessionRequiresActiveRegisterAndNoExistingSession(t *testing.T) {
	tests := []struct {
		name           string
		registerActive bool
		hasOpenSession bool
		openingFloat   int64
		want           error
	}{
		{name: "valid session", registerActive: true},
		{name: "inactive register", want: ErrCashRegisterInactive},
		{name: "already open", registerActive: true, hasOpenSession: true, want: ErrCashSessionAlreadyOpen},
		{name: "negative opening float", registerActive: true, openingFloat: -1, want: ErrInvalidOpeningFloat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CanOpenCashSession(tt.registerActive, tt.hasOpenSession, tt.openingFloat)
			if !errors.Is(err, tt.want) {
				t.Fatalf("CanOpenCashSession() error = %v, want %v", err, tt.want)
			}
		})
	}
}
