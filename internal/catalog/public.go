package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var publicSlugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

type PublicService struct {
	pool     *pgxpool.Pool
	tenantDB *tenant.DB
}

func NewPublicService(pool *pgxpool.Pool, tenantDB *tenant.DB) *PublicService {
	return &PublicService{pool: pool, tenantDB: tenantDB}
}

type PublicCatalog struct {
	Slug     string          `json:"slug"`
	Currency string          `json:"currency"`
	Products []PublicProduct `json:"products"`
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
		if err := tx.QueryRow(r.Context(), `SELECT currency_code FROM company_settings WHERE tenant_id=$1`, tenantID).Scan(&catalog.Currency); err != nil {
			return err
		}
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
