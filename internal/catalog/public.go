package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var publicSlugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

type PublicService struct {
	pool              *pgxpool.Pool
	tenantDB          *tenant.DB
	imageDir          string
	trustedProxyCIDRs []netip.Prefix
}

// SetTrustedProxyCIDRs enables client address resolution for explicitly
// trusted edge proxies. Configure it before the service starts serving.
func (s *PublicService) SetTrustedProxyCIDRs(prefixes []netip.Prefix) {
	s.trustedProxyCIDRs = append([]netip.Prefix(nil), prefixes...)
}

func NewPublicService(pool *pgxpool.Pool, tenantDB *tenant.DB) *PublicService {
	imageDir := os.Getenv("PRODUCT_IMAGE_DIR")
	if imageDir == "" {
		imageDir = filepath.Join("data", "product-images")
	}
	return &PublicService{pool: pool, tenantDB: tenantDB, imageDir: imageDir}
}

func publicCatalogImageURL(slug, imageURL string) string {
	if !validProductImageURL(imageURL) {
		return ""
	}
	name := strings.TrimPrefix(imageURL, "/api/uploads/product-images/")
	return "/api/public/catalog/" + url.PathEscape(slug) + "/images/" + url.PathEscape(name)
}

type PublicCatalog struct {
	Slug          string              `json:"slug"`
	Currency      string              `json:"currency"`
	Products      []PublicProduct     `json:"products"`
	PrivacyNotice PublicPrivacyNotice `json:"privacyNotice"`
}

type PublicPrivacyNotice struct {
	ControllerName string     `json:"controllerName,omitempty"`
	PrivacyContact string     `json:"privacyContact,omitempty"`
	NoticeURL      string     `json:"noticeUrl,omitempty"`
	NoticeVersion  string     `json:"noticeVersion,omitempty"`
	EffectiveAt    *time.Time `json:"effectiveAt,omitempty"`
	RequestEnabled bool       `json:"requestEnabled"`
}

type PublicProduct struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
	Price       string `json:"price"`
	Available   bool   `json:"available"`
}

func (s *PublicService) ServeCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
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
		http.Error(w, "catalog unavailable", http.StatusInternalServerError)
		return
	}
	parsedTenantID, err := tenant.ParseID(tenantID)
	if err != nil {
		http.Error(w, "catalog unavailable", http.StatusInternalServerError)
		return
	}
	catalog := PublicCatalog{Slug: slug, Products: make([]PublicProduct, 0)}
	err = s.tenantDB.WithTenant(r.Context(), parsedTenantID, func(tx pgx.Tx) error {
		var retention *int64
		if err := tx.QueryRow(r.Context(), `SELECT currency_code,COALESCE(privacy_controller_name,''),COALESCE(privacy_contact,''),COALESCE(privacy_notice_url,''),COALESCE(privacy_notice_version,''),privacy_policy_effective_at,request_retention_days FROM company_settings WHERE tenant_id=$1`, tenantID).Scan(&catalog.Currency, &catalog.PrivacyNotice.ControllerName, &catalog.PrivacyNotice.PrivacyContact, &catalog.PrivacyNotice.NoticeURL, &catalog.PrivacyNotice.NoticeVersion, &catalog.PrivacyNotice.EffectiveAt, &retention); err != nil {
			return err
		}
		if catalog.PrivacyNotice.EffectiveAt != nil {
			value := catalog.PrivacyNotice.EffectiveAt.UTC()
			catalog.PrivacyNotice.EffectiveAt = &value
		}
		catalog.PrivacyNotice.RequestEnabled = privacyRequestEnabled(catalog.PrivacyNotice.ControllerName, catalog.PrivacyNotice.PrivacyContact, catalog.PrivacyNotice.NoticeURL, catalog.PrivacyNotice.NoticeVersion, catalog.PrivacyNotice.EffectiveAt, retention)
		rows, err := tx.Query(r.Context(), `SELECT p.id::STRING,p.name,p.description,COALESCE(c.name,''),COALESCE(p.image_url,''),p.sale_price::STRING,COALESCE(sb.quantity,0)>0
			FROM products p
			LEFT JOIN categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.active
			LEFT JOIN stock_balances sb ON sb.tenant_id=p.tenant_id AND sb.product_id=p.id
			WHERE p.tenant_id=$1 AND p.active AND p.public_visible
			ORDER BY lower(p.name),p.id LIMIT 200`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var product PublicProduct
			if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Category, &product.ImageURL, &product.Price, &product.Available); err != nil {
				return err
			}
			product.ImageURL = publicCatalogImageURL(slug, product.ImageURL)
			catalog.Products = append(catalog.Products, product)
		}
		return rows.Err()
	})
	if err != nil {
		http.Error(w, "catalog unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_ = json.NewEncoder(w).Encode(catalog)
}

func (s *PublicService) ServeCatalogImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	slug, name := r.PathValue("slug"), r.PathValue("filename")
	if !publicSlugPattern.MatchString(slug) || !productImageNamePattern.MatchString(name) {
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
		http.Error(w, "image unavailable", http.StatusInternalServerError)
		return
	}
	parsedTenantID, err := tenant.ParseID(tenantID)
	if err != nil {
		http.Error(w, "image unavailable", http.StatusInternalServerError)
		return
	}
	imageURL := "/api/uploads/product-images/" + name
	var published bool
	err = s.tenantDB.WithTenant(r.Context(), parsedTenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM products WHERE tenant_id=$1 AND active AND public_visible AND image_url=$2)`, tenantID, imageURL).Scan(&published)
	})
	if err != nil {
		http.Error(w, "image unavailable", http.StatusInternalServerError)
		return
	}
	if !published {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(filepath.Join(s.imageDir, tenantID, name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > productImageMaxBytes {
		http.NotFound(w, r)
		return
	}
	contentType := map[string]string{".jpg": "image/jpeg", ".png": "image/png", ".webp": "image/webp"}[filepath.Ext(name)]
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, name, info.ModTime(), file)
}
