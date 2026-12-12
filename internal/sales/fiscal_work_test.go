package sales

import (
	"errors"
	"testing"
	"time"
)

func TestFiscalWorkInputLimits(t *testing.T) {
	service := saleDB{}
	for _, lease := range []time.Duration{0, -time.Second, maxFiscalLease + time.Nanosecond} {
		if _, err := service.ClaimNextFiscalSale(t.Context(), "11111111-1111-4111-8111-111111111111", lease); !errors.Is(err, ErrInvalidFiscalLease) {
			t.Errorf("lease %s error=%v, want ErrInvalidFiscalLease", lease, err)
		}
	}
	for _, test := range []struct {
		code  string
		delay time.Duration
	}{
		{code: "", delay: time.Second},
		{code: "UPPER_CASE", delay: time.Second},
		{code: "provider timeout", delay: time.Second},
		{code: "timeout", delay: -time.Second},
		{code: "timeout", delay: 24*time.Hour + time.Second},
	} {
		if err := service.RescheduleFiscalSale(t.Context(), "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333", test.code, test.delay); !errors.Is(err, ErrInvalidFiscalRetry) {
			t.Errorf("code=%q delay=%s error=%v, want ErrInvalidFiscalRetry", test.code, test.delay, err)
		}
	}
}
