package security

import (
	"net/http/httptest"
	"net/netip"
	"reflect"
	"testing"
)

func TestParseTrustedProxyCIDRs(t *testing.T) {
	prefixes, err := ParseTrustedProxyCIDRs(" 10.0.0.0/8, 2001:db8::/32 ")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"10.0.0.0/8", "2001:db8::/32"}
	got := make([]string, len(prefixes))
	for i, prefix := range prefixes {
		got[i] = prefix.String()
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("prefixes = %v, want %v", got, want)
	}
}

func TestParseTrustedProxyCIDRsRejectsInvalidEntries(t *testing.T) {
	for _, value := range []string{"not-a-cidr", "10.0.0.0/8,", ",10.0.0.0/8", "10.0.0.0/8,,192.0.2.0/24"} {
		t.Run(value, func(t *testing.T) {
			if _, err := ParseTrustedProxyCIDRs(value); err == nil {
				t.Fatalf("ParseTrustedProxyCIDRs(%q) error = nil, want error", value)
			}
		})
	}
}

func TestClientIP(t *testing.T) {
	trusted, err := ParseTrustedProxyCIDRs("10.0.0.0/8,2001:db8:ffff::/48")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		remote    string
		forwarded string
		trusted   []netip.Prefix
		want      string
	}{
		{
			name:      "direct connection ignores forwarded header",
			remote:    "198.51.100.9:4321",
			forwarded: "203.0.113.7",
			trusted:   trusted,
			want:      "198.51.100.9",
		},
		{
			name:      "trusted proxy uses client address",
			remote:    "10.0.0.8:8080",
			forwarded: "198.51.100.9",
			trusted:   trusted,
			want:      "198.51.100.9",
		},
		{
			name:      "trusted proxy chain skips trusted intermediate hop",
			remote:    "10.0.0.8:8080",
			forwarded: "198.51.100.9, 10.0.0.7",
			trusted:   trusted,
			want:      "198.51.100.9",
		},
		{
			name:      "trusted proxy ignores spoofed leftmost client value",
			remote:    "10.0.0.8:8080",
			forwarded: "203.0.113.77, 198.51.100.9",
			trusted:   trusted,
			want:      "198.51.100.9",
		},
		{
			name:      "malformed forwarded chain falls back to peer",
			remote:    "10.0.0.8:8080",
			forwarded: "198.51.100.9, invalid",
			trusted:   trusted,
			want:      "10.0.0.8",
		},
		{
			name:      "all trusted forwarded hops falls back to peer",
			remote:    "10.0.0.8:8080",
			forwarded: "10.0.0.7",
			trusted:   trusted,
			want:      "10.0.0.8",
		},
		{
			name:      "invalid remote address returns unknown",
			remote:    "not-an-ip",
			forwarded: "198.51.100.9",
			trusted:   trusted,
			want:      "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", nil)
			r.RemoteAddr = tt.remote
			r.Header.Set("X-Forwarded-For", tt.forwarded)
			if got := ClientIP(r, tt.trusted); got != tt.want {
				t.Fatalf("ClientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}
