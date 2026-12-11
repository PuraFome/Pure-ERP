package reports

import (
	"net/url"
	"testing"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/auth"
)

func TestParseExportFilter(t *testing.T) {
	query := url.Values{
		"start":  {"2026-12-01T03:00:00Z"},
		"end":    {"2026-12-02T03:00:00Z"},
		"status": {"completed"},
		"method": {"pix"},
	}
	filter, err := parseExportFilter(query, "sales")
	if err != nil || filter.start == nil || filter.end == nil || filter.status != "completed" || filter.method != "pix" {
		t.Fatalf("filter=%#v err=%v", filter, err)
	}
	if want := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC); !filter.start.Equal(want) {
		t.Fatalf("start=%s want=%s", filter.start, want)
	}

	bad := url.Values{"start": {"not-a-date"}}
	if _, err := parseExportFilter(bad, "sales"); err == nil {
		t.Fatal("expected invalid date error")
	}
	backwards := url.Values{"start": {"2026-12-03T00:00:00Z"}, "end": {"2026-12-02T00:00:00Z"}}
	if _, err := parseExportFilter(backwards, "sales"); err == nil {
		t.Fatal("expected reversed range error")
	}
	wrongDataset := url.Values{"method": {"cash"}}
	if _, err := parseExportFilter(wrongDataset, "products"); err == nil {
		t.Fatal("expected a dataset filter error")
	}
	invalidMethod := url.Values{"method": {"wire"}}
	if _, err := parseExportFilter(invalidMethod, "sales"); err == nil {
		t.Fatal("expected invalid method error")
	}
}

func TestAllowedDatasetRole(t *testing.T) {
	cases := []struct {
		name    string
		dataset string
		roles   []string
		allowed bool
	}{
		{"admin sales", "sales", []string{"admin"}, true},
		{"seller sales", "sales", []string{"sales"}, true},
		{"stock cannot export sales", "sales", []string{"stock"}, false},
		{"stock movements", "movements", []string{"stock"}, true},
		{"seller stock balances", "balances", []string{"sales"}, true},
		{"seller cannot export products", "products", []string{"sales"}, false},
		{"unknown dataset", "users", []string{"admin"}, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			principal := auth.Principal{Roles: test.roles}
			if got := allowedDatasetRole(test.dataset, principal); got != test.allowed {
				t.Fatalf("allowedDatasetRole(%q, %v)=%t want %t", test.dataset, test.roles, got, test.allowed)
			}
		})
	}
}

func TestSafeCSVTextPreventsFormulaInjection(t *testing.T) {
	for _, value := range []string{"=1+1", " +cmd|' /C calc'!A0", "@SUM(A1:A2)", "\t=2+2", "-2"} {
		if got := safeCSVText(value); got != "'"+value {
			t.Errorf("safeCSVText(%q)=%q", value, got)
		}
	}
	for _, value := range []string{"Café", "00123", "", "normal,comma"} {
		if got := safeCSVText(value); got != value {
			t.Errorf("safeCSVText(%q) unexpectedly changed to %q", value, got)
		}
	}
}
