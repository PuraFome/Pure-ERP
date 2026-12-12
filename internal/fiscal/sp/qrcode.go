package sp

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const onlineQRCodeVersion = "3"

var accessKeyPattern = regexp.MustCompile(`^[0-9A-Z]{44}$`)

func validAccessKey(accessKey string) bool {
	return accessKeyPattern.MatchString(accessKey) && digitsOnly(accessKey[:6]) && digitsOnly(accessKey[18:])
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
	if !validAccessKey(accessKey) || (environment != 1 && environment != 2) {
		return "", ErrInvalidQRCodeInput
	}
	parsed.RawQuery = "p=" + accessKey + "|" + onlineQRCodeVersion + "|" + fmt.Sprint(environment)
	return parsed.String(), nil
}
