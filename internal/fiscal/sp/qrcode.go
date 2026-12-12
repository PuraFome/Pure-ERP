package sp

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuraFome/Pure-ERP/internal/fiscal"
)

const onlineQRCodeVersion = "3"

var accessKeyPattern = regexp.MustCompile(`^[0-9A-Z]{44}$`)

// IsValidAccessKey validates the NFC-e access-key layout, embedded CNPJ and
// modulo-11 check digit according to the current alphanumeric CNPJ rules.
func IsValidAccessKey(accessKey string) bool {
	if !accessKeyPattern.MatchString(accessKey) || !digitsOnly(accessKey[:6]) || !digitsOnly(accessKey[18:]) || !fiscal.IsValidCNPJ(accessKey[6:20]) {
		return false
	}
	return accessKey[43] == accessKeyCheckDigit(accessKey[:43])
}

func accessKeyCheckDigit(value string) byte {
	sum, weight := 0, 2
	for i := len(value) - 1; i >= 0; i-- {
		sum += (int(value[i]) - 48) * weight
		weight++
		if weight > 9 {
			weight = 2
		}
	}
	remainder := sum % 11
	if remainder < 2 {
		return '0'
	}
	return byte('0' + 11 - remainder)
}

func digitsOnly(value string) bool {
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

var ErrInvalidQRCodeInput = errors.New("invalid NFC-e QR Code input")

// OnlineQRCodeURL builds the v3 online consultation URL described by NT 2025.001.
// The base URL must come from trusted SEFAZ-SP configuration, never public input.
func OnlineQRCodeURL(baseURL, accessKey string, environment int) (string, error) {
	baseURL = strings.TrimSpace(baseURL)
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed == nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("%w: invalid trusted SEFAZ consultation URL", ErrInvalidQRCodeInput)
	}
	if !IsValidAccessKey(accessKey) || (environment != 1 && environment != 2) {
		return "", ErrInvalidQRCodeInput
	}
	parsed.RawQuery = "p=" + accessKey + "|" + onlineQRCodeVersion + "|" + fmt.Sprint(environment)
	return parsed.String(), nil
}
