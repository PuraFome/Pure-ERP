package catalog

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PuraFome/Pure-ERP/internal/ratelimit"
	"github.com/PuraFome/Pure-ERP/internal/security"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	publicRequestLimit  = int64(5)
	publicRequestWindow = 15 * time.Minute
)

type publicCatalogRequestInput struct {
	ProductID     string `json:"productId"`
	Quantity      int64  `json:"quantity"`
	CustomerName  string `json:"customerName"`
	Contact       string `json:"contact"`
	NoticeVersion string `json:"noticeVersion"`
}

type publicCatalogRequestResult struct{ Replayed bool }

// SubmitCatalogRequest accepts a privacy-notice-bound, idempotent request without
// exposing the internal identifier or revealing product/tenant state.
func (s *PublicService) SubmitCatalogRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	slug := r.PathValue("slug")
	if !publicSlugPattern.MatchString(slug) {
		http.NotFound(w, r)
		return
	}
	var tenantID string
	err := s.pool.QueryRow(r.Context(), `SELECT id::STRING FROM tenants WHERE slug=$1 AND status='active'`, slug).Scan(&tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "request unavailable", http.StatusServiceUnavailable)
		return
	}
	remote := security.ClientIP(r, s.trustedProxyCIDRs)
	applyLimit := func() bool {
		allowed, limitErr := ratelimit.Allow(r.Context(), s.pool, "public-catalog-request:v1", tenantID+":"+remote, publicRequestLimit, publicRequestWindow)
		if limitErr != nil {
			http.Error(w, "request unavailable", http.StatusServiceUnavailable)
			return false
		}
		if !allowed {
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return false
		}
		return true
	}
	badRequest := func() {
		if applyLimit() {
			http.Error(w, "invalid request", http.StatusBadRequest)
		}
	}
	mediaType, _, mediaErr := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaErr != nil || mediaType != "application/json" {
		badRequest()
		return
	}
	key, err := tenant.ParseID(strings.TrimSpace(r.Header.Get("Idempotency-Key")))
	if err != nil {
		badRequest()
		return
	}
	var input publicCatalogRequestInput
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		badRequest()
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		badRequest()
		return
	}
	input, err = validatePublicCatalogRequest(input)
	if err != nil {
		badRequest()
		return
	}
	parsedTenantID, err := tenant.ParseID(tenantID)
	if err != nil {
		http.Error(w, "request unavailable", http.StatusServiceUnavailable)
		return
	}
	fingerprintBytes, err := json.Marshal(input)
	if err != nil {
		http.Error(w, "request unavailable", http.StatusInternalServerError)
		return
	}
	fingerprint := sha256.Sum256(fingerprintBytes)
	keyHash := sha256.Sum256([]byte("pure-erp:catalog-request-idempotency:v1:" + string(key)))
	result := publicCatalogRequestResult{}
	var previousFingerprint []byte
	existingErr := s.tenantDB.WithTenant(r.Context(), parsedTenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT request_fingerprint FROM catalog_requests WHERE tenant_id=$1 AND idempotency_key_hash=$2`, tenantID, keyHash[:]).Scan(&previousFingerprint)
	})
	if existingErr == nil {
		if previousFingerprint != nil && !bytes.Equal(previousFingerprint, fingerprint[:]) {
			http.Error(w, "idempotency key already used", http.StatusConflict)
			return
		}
		result.Replayed = true
	} else if !errors.Is(existingErr, pgx.ErrNoRows) {
		http.Error(w, "request unavailable", http.StatusServiceUnavailable)
		return
	}
	if !result.Replayed && !applyLimit() {
		return
	}
	err = s.tenantDB.WithTenant(r.Context(), parsedTenantID, func(tx pgx.Tx) error {
		var previousFingerprint []byte
		err := tx.QueryRow(r.Context(), `SELECT request_fingerprint FROM catalog_requests WHERE tenant_id=$1 AND idempotency_key_hash=$2`, tenantID, keyHash[:]).Scan(&previousFingerprint)
		if err == nil {
			if previousFingerprint != nil && !bytes.Equal(previousFingerprint, fingerprint[:]) {
				return errIdempotencyConflict
			}
			result.Replayed = true
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var controller, contact, noticeURL, noticeVersion string
		var effectiveAt *time.Time
		var retention *int64
		if err := tx.QueryRow(r.Context(), `SELECT COALESCE(privacy_controller_name,''),COALESCE(privacy_contact,''),COALESCE(privacy_notice_url,''),COALESCE(privacy_notice_version,''),privacy_policy_effective_at,request_retention_days FROM company_settings WHERE tenant_id=$1`, tenantID).Scan(&controller, &contact, &noticeURL, &noticeVersion, &effectiveAt, &retention); err != nil {
			return err
		}
		if !privacyRequestEnabled(controller, contact, noticeURL, noticeVersion, effectiveAt, retention) || input.NoticeVersion != noticeVersion {
			return errPublicRequestUnavailable
		}
		var available bool
		err = tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM products p LEFT JOIN stock_balances b ON b.tenant_id=p.tenant_id AND b.product_id=p.id WHERE p.tenant_id=$1 AND p.id=$2 AND p.active AND p.public_visible AND COALESCE(b.quantity,0)<=0)`, tenantID, input.ProductID).Scan(&available)
		if err != nil {
			return err
		}
		if !available {
			return errPublicRequestUnavailable
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO catalog_requests (tenant_id,id,product_id,quantity,customer_name,contact,notice_version,request_retention_days,retention_until,idempotency_key_hash,request_fingerprint) VALUES ($1,gen_random_uuid(),$2,$3,$4,$5,$6,$7,now()+($7::INT8*INTERVAL '1 day'),$8,$9)`, tenantID, input.ProductID, input.Quantity, input.CustomerName, input.Contact, input.NoticeVersion, *retention, keyHash[:], fingerprint[:])
		return err
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			var previousFingerprint []byte
			replayErr := s.tenantDB.WithTenant(r.Context(), parsedTenantID, func(tx pgx.Tx) error {
				return tx.QueryRow(r.Context(), `SELECT request_fingerprint FROM catalog_requests WHERE tenant_id=$1 AND idempotency_key_hash=$2`, tenantID, keyHash[:]).Scan(&previousFingerprint)
			})
			if replayErr == nil {
				if previousFingerprint != nil && !bytes.Equal(previousFingerprint, fingerprint[:]) {
					http.Error(w, "idempotency key already used", http.StatusConflict)
					return
				}
				result.Replayed = true
				err = nil
			}
		}
	}
	if errors.Is(err, errPublicRequestUnavailable) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, errIdempotencyConflict) {
		http.Error(w, "idempotency key already used", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "request unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if result.Replayed {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusCreated)
	}
	_ = json.NewEncoder(w).Encode(map[string]bool{"received": true})
}

var errPublicRequestUnavailable = errors.New("public request unavailable")
var errIdempotencyConflict = errors.New("idempotency key conflict")

func validatePublicCatalogRequest(input publicCatalogRequestInput) (publicCatalogRequestInput, error) {
	input.ProductID = strings.TrimSpace(input.ProductID)
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.Contact = strings.TrimSpace(input.Contact)
	input.NoticeVersion = strings.TrimSpace(input.NoticeVersion)
	if _, err := tenant.ParseID(input.ProductID); err != nil {
		return input, err
	}
	if input.Quantity < 1 || input.Quantity > 10000 || input.CustomerName == "" || utf8.RuneCountInString(input.CustomerName) > 120 || input.Contact == "" || utf8.RuneCountInString(input.Contact) > 254 || input.NoticeVersion == "" || utf8.RuneCountInString(input.NoticeVersion) > 120 {
		return input, errors.New("invalid fields")
	}
	for _, value := range []string{input.CustomerName, input.Contact, input.NoticeVersion} {
		if hasControlCharacters(value) {
			return input, errors.New("invalid control characters")
		}
	}
	return input, nil
}

func privacyRequestEnabled(controller, contact, noticeURL, noticeVersion string, effectiveAt *time.Time, retention *int64) bool {
	if controller == "" || contact == "" || noticeVersion == "" || effectiveAt == nil || retention == nil || *retention < 1 || *retention > 3650 || effectiveAt.After(time.Now()) {
		return false
	}
	u, err := url.ParseRequestURI(noticeURL)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}

func requestNetworkOrigin(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		remoteAddr = host
	}
	ip := net.ParseIP(strings.TrimSpace(remoteAddr))
	if ip == nil {
		return "unknown"
	}
	return ip.String()
}
