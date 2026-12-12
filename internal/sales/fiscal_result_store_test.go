package sales

import (
	"errors"
	"testing"
)

func TestValidateFiscalResponse(t *testing.T) {
	total := int64(1250)
	key := "35260712ABC34501DE35650010000000011000000017"
	valid := fiscalResponse{
		IdempotencyKey: "11111111-1111-4111-8111-111111111111",
		LeaseToken:     "22222222-2222-4222-8222-222222222222",
		Status:         "issued",
		Reference:      key,
		Protocol:       "12345678901234567",
		TotalMinor:     &total,
	}
	if err := validateFiscalResponse(&valid); err != nil {
		t.Fatalf("valid issued response: %v", err)
	}
	for _, response := range []fiscalResponse{
		{IdempotencyKey: valid.IdempotencyKey, LeaseToken: valid.LeaseToken, Status: "rejected", Reference: key, ResponseCode: "204"},
		{IdempotencyKey: valid.IdempotencyKey, Status: "voided", Reference: key, Protocol: valid.Protocol},
	} {
		if err := validateFiscalResponse(&response); err != nil {
			t.Errorf("valid %s response with alphanumeric CNPJ key: %v", response.Status, err)
		}
	}
	if err := validateFiscalResponse(&fiscalResponse{
		IdempotencyKey: valid.IdempotencyKey,
		LeaseToken:     valid.LeaseToken,
		Status:         "issued",
		Reference:      "35260712ABC34501DE3565001000000001100000001X",
		Protocol:       valid.Protocol,
		TotalMinor:     &total,
	}); !errors.Is(err, ErrInvalidFiscalResult) {
		t.Fatalf("invalid access key error=%v, want ErrInvalidFiscalResult", err)
	}
	badKeyDigit := key[:43] + "8"
	if err := validateFiscalResponse(&fiscalResponse{
		IdempotencyKey: valid.IdempotencyKey,
		LeaseToken:     valid.LeaseToken,
		Status:         "issued",
		Reference:      badKeyDigit,
		Protocol:       valid.Protocol,
		TotalMinor:     &total,
	}); !errors.Is(err, ErrInvalidFiscalResult) {
		t.Fatalf("invalid access-key check digit error=%v, want ErrInvalidFiscalResult", err)
	}
	if valid.IdempotencyKey != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("idempotency key not normalized: %q", valid.IdempotencyKey)
	}

	for name, response := range map[string]fiscalResponse{
		"invalid idempotency key": {Status: "issued", Reference: valid.Reference, Protocol: valid.Protocol, TotalMinor: &total},
		"short reference":         {IdempotencyKey: valid.IdempotencyKey, Status: "issued", Reference: "123", Protocol: valid.Protocol, TotalMinor: &total},
		"missing protocol":        {IdempotencyKey: valid.IdempotencyKey, Status: "issued", Reference: valid.Reference, TotalMinor: &total},
		"rejection without code":  {IdempotencyKey: valid.IdempotencyKey, Status: "rejected"},
		"rejection with bad code": {IdempotencyKey: valid.IdempotencyKey, Status: "rejected", ResponseCode: "abc"},
		"negative total":          {IdempotencyKey: valid.IdempotencyKey, Status: "issued", Reference: valid.Reference, Protocol: valid.Protocol, TotalMinor: int64Pointer(-1)},
		"unknown status":          {IdempotencyKey: valid.IdempotencyKey, Status: "pending"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateFiscalResponse(&response); !errors.Is(err, ErrInvalidFiscalResult) {
				t.Fatalf("error=%v, want ErrInvalidFiscalResult", err)
			}
		})
	}
}

func TestValidFiscalTransitions(t *testing.T) {
	for _, test := range []struct {
		from, to string
		valid    bool
	}{
		{"pending", "issued", true},
		{"pending", "rejected", true},
		{"rejected", "rejected", true},
		{"rejected", "issued", true},
		{"issued", "voided", true},
		{"not_required", "issued", false},
		{"pending", "voided", false},
		{"issued", "rejected", false},
		{"voided", "issued", false},
	} {
		t.Run(test.from+" to "+test.to, func(t *testing.T) {
			if valid := validFiscalTransition(test.from, test.to); valid != test.valid {
				t.Fatalf("validFiscalTransition(%q, %q)=%v, want %v", test.from, test.to, valid, test.valid)
			}
		})
	}
}

func int64Pointer(value int64) *int64 { return &value }
