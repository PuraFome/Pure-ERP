package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRFMiddlewareProtectsPublicCatalogPost(t *testing.T) {
	called := false
	mux := http.NewServeMux()
	mux.HandleFunc("POST /public/catalog/{slug}/requests", func(w http.ResponseWriter, _ *http.Request) { called = true; w.WriteHeader(http.StatusCreated) })
	handler, err := CSRFMiddleware(mux, "https://erp.example.test")
	if err != nil {
		t.Fatal(err)
	}
	missing := httptest.NewRequest(http.MethodPost, "https://erp.example.test/public/catalog/shop/requests", nil)
	missing.Header.Set("Origin", "https://erp.example.test")
	missingResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingResponse, missing)
	if missingResponse.Code != http.StatusForbidden || called {
		t.Fatalf("POST without CSRF: status=%d called=%v", missingResponse.Code, called)
	}
	wrongOrigin := httptest.NewRequest(http.MethodPost, "https://erp.example.test/public/catalog/shop/requests", nil)
	wrongOrigin.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "01234567890123456789012345678901"})
	wrongOrigin.Header.Set(csrfHeaderName, "01234567890123456789012345678901")
	wrongOrigin.Header.Set("Origin", "https://attacker.example")
	wrongResponse := httptest.NewRecorder()
	handler.ServeHTTP(wrongResponse, wrongOrigin)
	if wrongResponse.Code != http.StatusForbidden || called {
		t.Fatalf("POST from foreign origin: status=%d called=%v", wrongResponse.Code, called)
	}
	valid := httptest.NewRequest(http.MethodPost, "https://erp.example.test/public/catalog/shop/requests", nil)
	valid.AddCookie(&http.Cookie{Name: csrfCookieName, Value: "01234567890123456789012345678901"})
	valid.Header.Set(csrfHeaderName, "01234567890123456789012345678901")
	valid.Header.Set("Origin", "https://erp.example.test")
	validResponse := httptest.NewRecorder()
	handler.ServeHTTP(validResponse, valid)
	if validResponse.Code != http.StatusCreated || !called {
		t.Fatalf("valid same-origin POST: status=%d called=%v", validResponse.Code, called)
	}
}
