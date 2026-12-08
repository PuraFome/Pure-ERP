package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const csrfCookieName = "__Host-pure-erp-csrf"
const csrfHeaderName = "X-CSRF-Token"

func CSRFToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	token := ""
	if cookie, err := r.Cookie(csrfCookieName); err == nil && len(cookie.Value) >= 32 {
		token = cookie.Value
	}
	if token == "" {
		bytes := make([]byte, 32)
		if _, err := rand.Read(bytes); err != nil {
			http.Error(w, "não foi possível iniciar a proteção da sessão", http.StatusInternalServerError)
			return
		}
		token = base64.RawURLEncoding.EncodeToString(bytes)
		http.SetCookie(w, &http.Cookie{
			Name:     csrfCookieName,
			Value:    token,
			Path:     "/",
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   12 * 60 * 60,
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

func CSRFMiddleware(next http.Handler, publicOrigin string) (http.Handler, error) {
	expected, err := url.Parse(publicOrigin)
	if err != nil || expected.Host == "" || (expected.Scheme != "http" && expected.Scheme != "https") || expected.User != nil || (expected.Path != "" && expected.Path != "/") || expected.RawQuery != "" || expected.Fragment != "" {
		return nil, fmt.Errorf("PUBLIC_ORIGIN must be an absolute http(s) origin")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isMutation(r.Method) {
			next.ServeHTTP(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !sameOrigin(origin, expected) {
			http.Error(w, "origem não permitida", http.StatusForbidden)
			return
		}
		cookie, err := r.Cookie(csrfCookieName)
		provided := r.Header.Get(csrfHeaderName)
		if err != nil || cookie.Value == "" || provided == "" || len(cookie.Value) != len(provided) || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(provided)) != 1 {
			http.Error(w, "token CSRF ausente ou inválido", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func sameOrigin(origin string, expected *url.URL) bool {
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}
	return strings.EqualFold(parsed.Host, expected.Host) && strings.EqualFold(parsed.Scheme, expected.Scheme)
}
