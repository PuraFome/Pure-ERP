package security

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ParseTrustedProxyCIDRs parses a comma-separated list of proxy networks.
// An empty value trusts no proxy.
func ParseTrustedProxyCIDRs(value string) ([]netip.Prefix, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parts := strings.Split(value, ",")
	prefixes := make([]netip.Prefix, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("trusted proxy CIDRs must not contain empty entries")
		}
		prefix, err := netip.ParsePrefix(part)
		if err != nil {
			return nil, errors.New("invalid trusted proxy CIDR")
		}
		prefixes = append(prefixes, prefix.Masked())
	}
	return prefixes, nil
}

// ClientIP returns the request's network origin. Forwarded headers are only
// considered when RemoteAddr is in a configured trusted proxy network.
func ClientIP(r *http.Request, trustedProxies []netip.Prefix) string {
	remoteIP, ok := parseRemoteIP(r.RemoteAddr)
	if !ok {
		return "unknown"
	}
	if len(trustedProxies) == 0 || !isTrustedProxy(remoteIP, trustedProxies) {
		return remoteIP.String()
	}

	forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
	if forwarded == "" {
		return remoteIP.String()
	}
	clientIP, ok := resolveForwardedFor(forwarded, trustedProxies)
	if !ok {
		return remoteIP.String()
	}
	return clientIP.String()
}

func resolveForwardedFor(forwarded string, trustedProxies []netip.Prefix) (netip.Addr, bool) {
	parts := strings.Split(forwarded, ",")
	addresses := make([]netip.Addr, len(parts))
	for i, part := range parts {
		address, err := netip.ParseAddr(strings.TrimSpace(part))
		if err != nil {
			return netip.Addr{}, false
		}
		addresses[i] = address.Unmap()
	}

	for i := len(addresses) - 1; i >= 0; i-- {
		address := addresses[i]
		if !isTrustedProxy(address, trustedProxies) {
			return address, true
		}
	}
	return netip.Addr{}, false
}

func parseRemoteIP(remoteAddr string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		remoteAddr = host
	}
	address, err := netip.ParseAddr(strings.TrimSpace(remoteAddr))
	if err != nil {
		return netip.Addr{}, false
	}
	return address.Unmap(), true
}

func isTrustedProxy(address netip.Addr, prefixes []netip.Prefix) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}
