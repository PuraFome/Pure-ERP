package catalog

import (
	"testing"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
)

func TestPrivacyRightTypeRoundTrip(t *testing.T) {
	for _, value := range []stockv1.PrivacyRightType{
		stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_ACCESS,
		stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_CORRECTION,
		stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_DELETION,
		stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_OBJECTION,
		stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_PORTABILITY,
		stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_OTHER,
	} {
		name := privacyRightTypeName(value)
		if name == "" || privacyRightTypeEnum(name) != value {
			t.Fatalf("right type %s did not round-trip: %q", value, name)
		}
	}
	if got := privacyRightTypeName(stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_UNSPECIFIED); got != "" {
		t.Fatalf("unspecified right type accepted: %q", got)
	}
}

func TestPrivacyCaseStatusRoundTrip(t *testing.T) {
	for _, value := range []stockv1.PrivacyCaseStatus{
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_RECEIVED,
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFICATION_PENDING,
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFIED,
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_FORWARDED,
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_IN_PROGRESS,
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_COMPLETED,
		stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_REJECTED,
	} {
		name := privacyCaseStatusName(value)
		if name == "" || privacyCaseStatusEnum(name) != value {
			t.Fatalf("case status %s did not round-trip: %q", value, name)
		}
	}
	if got := privacyCaseStatusName(stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_UNSPECIFIED); got != "" {
		t.Fatalf("unspecified case status accepted: %q", got)
	}
}

func TestPrivacyCaseTransitionsRequireVerification(t *testing.T) {
	cases := []struct {
		from, to string
		verified bool
		want     bool
	}{
		{"received", "verification_pending", false, true},
		{"received", "verified", false, false},
		{"received", "verified", true, true},
		{"verification_pending", "forwarded", true, false},
		{"verified", "forwarded", true, true},
		{"forwarded", "in_progress", true, true},
		{"in_progress", "completed", true, true},
		{"completed", "in_progress", true, false},
		{"rejected", "completed", false, false},
		{"received", "rejected", false, true},
	}
	for _, test := range cases {
		if got := privacyCaseCanTransition(test.from, test.to, test.verified); got != test.want {
			t.Errorf("privacyCaseCanTransition(%q, %q, %t)=%t, want %t", test.from, test.to, test.verified, got, test.want)
		}
	}
}

func TestPrivacyRequestInputValidation(t *testing.T) {
	for _, input := range []struct {
		name, contact string
		valid         bool
	}{
		{"Cliente", "cliente@example.test", true},
		{"", "cliente@example.test", false},
		{"Cliente", "", false},
		{"Nome\nInválido", "cliente@example.test", false},
		{"Cliente", "cliente@example.test\x00", false},
	} {
		_, _, err := validatePrivacyCorrection(input.name, input.contact)
		if (err == nil) != input.valid {
			t.Errorf("validatePrivacyCorrection(%q, %q) err=%v; valid=%t", input.name, input.contact, err, input.valid)
		}
	}
	for _, input := range []struct {
		contact string
		valid   bool
	}{
		{"cliente@example.test", true},
		{"", false},
		{"cliente@example.test\n", false},
	} {
		err := validatePrivacyContactSearch(input.contact)
		if (err == nil) != input.valid {
			t.Errorf("validatePrivacyContactSearch(%q) err=%v; valid=%t", input.contact, err, input.valid)
		}
	}
}
