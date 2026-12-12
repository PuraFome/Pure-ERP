package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/gen/go/stock/v1/stockv1connect"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	isocurrency "github.com/gromey/currency"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/genproto/googleapis/type/money"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var contentLocalePattern = regexp.MustCompile(`^[a-z]{2}-[A-Z]{2}$`)

var supportedContentLocales = map[string]bool{
	"bg-BG": true, "hr-HR": true, "cs-CZ": true, "da-DK": true, "nl-NL": true,
	"en-GB": true, "et-EE": true, "fi-FI": true, "fr-FR": true, "de-DE": true,
	"el-GR": true, "hu-HU": true, "ga-IE": true, "it-IT": true, "lv-LV": true,
	"lt-LT": true, "mt-MT": true, "pl-PL": true, "pt-PT": true, "pt-BR": true,
	"ro-RO": true, "sk-SK": true, "sl-SI": true, "es-ES": true, "sv-SE": true,
}

type Service struct {
	identity *auth.IdentityService
	tenantDB *tenant.DB
	imageDir string
}

var _ stockv1connect.CatalogServiceHandler = (*Service)(nil)

func NewService(identity *auth.IdentityService, tenantDB *tenant.DB) *Service {
	imageDir := os.Getenv("PRODUCT_IMAGE_DIR")
	if imageDir == "" {
		imageDir = filepath.Join("data", "product-images")
	}
	return &Service{identity: identity, tenantDB: tenantDB, imageDir: imageDir}
}

func (s *Service) ListCategories(ctx context.Context, req *connect.Request[stockv1.ListCategoriesRequest]) (*connect.Response[stockv1.ListCategoriesResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock", "sales")
	if err != nil {
		return nil, err
	}
	includeInactive := req.Msg.GetIncludeInactive() && (principal.HasRole("admin") || principal.HasRole("stock"))
	response := &stockv1.ListCategoriesResponse{Categories: make([]*stockv1.Category, 0)}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		query := `SELECT id::STRING, name, active, created_at, updated_at FROM categories WHERE tenant_id = $1`
		if !includeInactive {
			query += ` AND active`
		}
		query += ` ORDER BY lower(name), id`
		rows, err := tx.Query(ctx, query, string(principal.TenantID))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			category, err := scanCategory(rows)
			if err != nil {
				return err
			}
			response.Categories = append(response.Categories, category)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *Service) CreateCategory(ctx context.Context, req *connect.Request[stockv1.CreateCategoryRequest]) (*connect.Response[stockv1.CreateCategoryResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	name, err := validateCategoryName(req.Msg.GetName())
	if err != nil {
		return nil, err
	}
	var result *stockv1.Category
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `INSERT INTO categories (tenant_id, id, name) VALUES ($1, gen_random_uuid(), $2) RETURNING id::STRING, name, active, created_at, updated_at`, string(principal.TenantID), name)
		category, err := scanCategory(row)
		if err != nil {
			return err
		}
		if err := writeAudit(ctx, tx, principal, "category", category.Id, "category.create"); err != nil {
			return err
		}
		result = category
		return nil
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.CreateCategoryResponse{Category: result}), nil
}

func (s *Service) UpdateCategory(ctx context.Context, req *connect.Request[stockv1.UpdateCategoryRequest]) (*connect.Response[stockv1.UpdateCategoryResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, invalidArgument("categoria inválida")
	}
	name, err := validateCategoryName(req.Msg.GetName())
	if err != nil {
		return nil, err
	}
	var result *stockv1.Category
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `UPDATE categories SET name = $3, active = $4, updated_at = now() WHERE tenant_id = $1 AND id = $2 RETURNING id::STRING, name, active, created_at, updated_at`, string(principal.TenantID), string(id), name, req.Msg.GetActive())
		category, err := scanCategory(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return connect.NewError(connect.CodeNotFound, errors.New("categoria não encontrada"))
		}
		if err != nil {
			return err
		}
		if err := writeAudit(ctx, tx, principal, "category", category.Id, "category.update"); err != nil {
			return err
		}
		result = category
		return nil
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.UpdateCategoryResponse{Category: result}), nil
}

func (s *Service) ListProducts(ctx context.Context, req *connect.Request[stockv1.ListProductsRequest]) (*connect.Response[stockv1.ListProductsResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock", "sales")
	if err != nil {
		return nil, err
	}
	limit := req.Msg.GetLimit()
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || req.Msg.GetOffset() < 0 {
		return nil, invalidArgument("limite ou deslocamento inválido")
	}
	canManageCatalog := principal.HasRole("admin") || principal.HasRole("stock")
	includeInactive := req.Msg.GetIncludeInactive() && canManageCatalog
	searchQuery := strings.TrimSpace(req.Msg.GetSearchQuery())
	if utf8.RuneCountInString(searchQuery) > 120 {
		return nil, invalidArgument("termo de busca muito longo")
	}
	searchQuery = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.ToLower(searchQuery))
	categoryID := ""
	if req.Msg.GetCategoryId() != "" {
		id, err := tenant.ParseID(req.Msg.GetCategoryId())
		if err != nil {
			return nil, invalidArgument("categoria inválida")
		}
		categoryID = string(id)
	}
	response := &stockv1.ListProductsResponse{Products: make([]*stockv1.Product, 0)}
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		currency, err := companyCurrency(ctx, tx, principal.TenantID)
		if err != nil {
			return err
		}
		where := `tenant_id = $1`
		if !includeInactive {
			where += ` AND active`
		}
		where += ` AND ($2 = '' OR lower(name) LIKE $2 || '%' ESCAPE E'\\' OR lower(sku) LIKE $2 || '%' ESCAPE E'\\' OR lower(COALESCE(barcode, '')) LIKE $2 || '%' ESCAPE E'\\') AND ($3 = '' OR category_id = $3::UUID)`
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM products WHERE `+where, string(principal.TenantID), searchQuery, categoryID).Scan(&response.TotalCount); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::STRING, sku, COALESCE(barcode, ''), name, description, content_locale, COALESCE(category_id::STRING, ''), sale_price::STRING, unit, low_stock_threshold, COALESCE(image_url, ''), active, created_at, updated_at, public_visible, COALESCE(ncm_code,''), COALESCE(cfop_code,''), COALESCE(tax_situation_code,''), tax_origin, COALESCE(pis_tax_situation_code,''), COALESCE(cofins_tax_situation_code,'') FROM products WHERE `+where+` ORDER BY lower(name), id LIMIT $4 OFFSET $5`, string(principal.TenantID), searchQuery, categoryID, limit, req.Msg.GetOffset())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			product, err := scanProduct(rows, currency)
			if err != nil {
				return err
			}
			response.Products = append(response.Products, product)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(response), nil
}

func (s *Service) GetProduct(ctx context.Context, req *connect.Request[stockv1.GetProductRequest]) (*connect.Response[stockv1.GetProductResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock", "sales")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, invalidArgument("produto inválido")
	}
	var result *stockv1.Product
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		currency, err := companyCurrency(ctx, tx, principal.TenantID)
		if err != nil {
			return err
		}
		query := `SELECT id::STRING, sku, COALESCE(barcode, ''), name, description, content_locale, COALESCE(category_id::STRING, ''), sale_price::STRING, unit, low_stock_threshold, COALESCE(image_url, ''), active, created_at, updated_at, public_visible, COALESCE(ncm_code,''), COALESCE(cfop_code,''), COALESCE(tax_situation_code,''), tax_origin, COALESCE(pis_tax_situation_code,''), COALESCE(cofins_tax_situation_code,'') FROM products WHERE tenant_id = $1 AND id = $2`
		if !principal.HasRole("admin") && !principal.HasRole("stock") {
			query += ` AND active`
		}
		product, err := scanProduct(tx.QueryRow(ctx, query, string(principal.TenantID), string(id)), currency)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return connect.NewError(connect.CodeNotFound, errors.New("produto não encontrado"))
			}
			return err
		}
		result = product
		return nil
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.GetProductResponse{Product: result}), nil
}

func (s *Service) CreateProduct(ctx context.Context, req *connect.Request[stockv1.CreateProductRequest]) (*connect.Response[stockv1.CreateProductResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	input, err := productInput(req.Msg.GetSku(), req.Msg.GetName(), req.Msg.GetBarcode(), req.Msg.GetDescription(), req.Msg.GetContentLocale(), req.Msg.GetCategoryId(), req.Msg.LowStockThreshold, req.Msg.GetImageUrl())
	if err != nil {
		return nil, err
	}
	fiscal, err := validateFiscalProductClassification(req.Msg.GetNcm(), req.Msg.GetCfop(), req.Msg.GetTaxCode(), req.Msg.GetPisTaxSituationCode(), req.Msg.GetCofinsTaxSituationCode(), req.Msg.TaxOrigin)
	if err != nil {
		return nil, err
	}
	if err := validateUploadedProductImage(s.imageDir, string(principal.TenantID), input.imageURL); err != nil {
		return nil, invalidArgument("imagem de produto inválida ou não enviada para esta loja")
	}
	var result *stockv1.Product
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		currency, defaultLocale, err := companySettings(ctx, tx, principal.TenantID)
		if err != nil {
			return err
		}
		if input.locale == "" {
			input.locale = defaultLocale
		}
		if !validContentLocale(input.locale) {
			return invalidArgument("idioma de conteúdo inválido")
		}
		price, err := requiredProductPrice(req.Msg.GetSalePrice(), currency)
		if err != nil {
			return err
		}
		if err := validateCategory(ctx, tx, principal.TenantID, input.categoryID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id, id, sku, barcode, name, description, content_locale, category_id, sale_price, low_stock_threshold, image_url, public_visible, ncm_code, cfop_code, tax_situation_code, tax_origin, pis_tax_situation_code, cofins_tax_situation_code) VALUES ($1, gen_random_uuid(), $2, NULLIF($3, ''), $4, $5, $6, NULLIF($7, '')::UUID, $8::DECIMAL, $9, NULLIF($10, ''), $11, NULLIF($12, ''), NULLIF($13, ''), NULLIF($14, ''), $15, NULLIF($16, ''), NULLIF($17, '')) RETURNING id::STRING`, string(principal.TenantID), input.sku, input.barcode, input.name, input.description, input.locale, input.categoryID, price, input.lowStockThreshold, input.imageURL, req.Msg.GetPublicVisible(), fiscal.ncm, fiscal.cfop, fiscal.taxCode, fiscal.taxOrigin, fiscal.pisTaxCode, fiscal.cofinsTaxCode).Scan(&id); err != nil {
			return err
		}
		if err := writeAudit(ctx, tx, principal, "product", id, "product.create"); err != nil {
			return err
		}
		result, err = loadProduct(ctx, tx, principal.TenantID, id, currency)
		return err
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.CreateProductResponse{Product: result}), nil
}

func (s *Service) UpdateProduct(ctx context.Context, req *connect.Request[stockv1.UpdateProductRequest]) (*connect.Response[stockv1.UpdateProductResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, invalidArgument("produto inválido")
	}
	input, err := productInput(req.Msg.GetSku(), req.Msg.GetName(), req.Msg.GetBarcode(), req.Msg.GetDescription(), req.Msg.GetContentLocale(), req.Msg.GetCategoryId(), req.Msg.LowStockThreshold, req.Msg.GetImageUrl())
	if err != nil {
		return nil, err
	}
	fiscal, err := validateFiscalProductClassification(req.Msg.GetNcm(), req.Msg.GetCfop(), req.Msg.GetTaxCode(), req.Msg.GetPisTaxSituationCode(), req.Msg.GetCofinsTaxSituationCode(), req.Msg.TaxOrigin)
	if err != nil {
		return nil, err
	}
	if err := validateUploadedProductImage(s.imageDir, string(principal.TenantID), input.imageURL); err != nil {
		return nil, invalidArgument("imagem de produto inválida ou não enviada para esta loja")
	}
	var result *stockv1.Product
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		currency, defaultLocale, err := companySettings(ctx, tx, principal.TenantID)
		if err != nil {
			return err
		}
		if input.locale == "" {
			input.locale = defaultLocale
		}
		if !validContentLocale(input.locale) {
			return invalidArgument("idioma de conteúdo inválido")
		}
		if err := validateCategory(ctx, tx, principal.TenantID, input.categoryID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE products SET sku = $3, barcode = NULLIF($4, ''), name = $5, description = $6, content_locale = $7, category_id = NULLIF($8, '')::UUID, low_stock_threshold = $9, image_url = NULLIF($10, ''), active = $11, public_visible = $12, ncm_code = CASE WHEN $13 THEN NULLIF($14, '') ELSE ncm_code END, cfop_code = CASE WHEN $15 THEN NULLIF($16, '') ELSE cfop_code END, tax_situation_code = CASE WHEN $17 THEN NULLIF($18, '') ELSE tax_situation_code END, tax_origin = CASE WHEN $19 THEN $20 ELSE tax_origin END, pis_tax_situation_code = CASE WHEN $21 THEN NULLIF($22, '') ELSE pis_tax_situation_code END, cofins_tax_situation_code = CASE WHEN $23 THEN NULLIF($24, '') ELSE cofins_tax_situation_code END, updated_at = now() WHERE tenant_id = $1 AND id = $2`, string(principal.TenantID), string(id), input.sku, input.barcode, input.name, input.description, input.locale, input.categoryID, input.lowStockThreshold, input.imageURL, req.Msg.GetActive(), req.Msg.GetPublicVisible(), req.Msg.Ncm != nil, fiscal.ncm, req.Msg.Cfop != nil, fiscal.cfop, req.Msg.TaxCode != nil, fiscal.taxCode, req.Msg.TaxOrigin != nil, fiscal.taxOrigin, req.Msg.PisTaxSituationCode != nil, fiscal.pisTaxCode, req.Msg.CofinsTaxSituationCode != nil, fiscal.cofinsTaxCode)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return connect.NewError(connect.CodeNotFound, errors.New("produto não encontrado"))
		}
		if err := writeAudit(ctx, tx, principal, "product", string(id), "product.update"); err != nil {
			return err
		}
		result, err = loadProduct(ctx, tx, principal.TenantID, string(id), currency)
		return err
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.UpdateProductResponse{Product: result}), nil
}

func (s *Service) SetProductPrice(ctx context.Context, req *connect.Request[stockv1.SetProductPriceRequest]) (*connect.Response[stockv1.SetProductPriceResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, invalidArgument("produto inválido")
	}
	var result *stockv1.Product
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		currency, _, err := companySettings(ctx, tx, principal.TenantID)
		if err != nil {
			return err
		}
		price, err := moneyToDecimal(req.Msg.GetSalePrice(), currency)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE products SET sale_price = $3::DECIMAL, updated_at = now() WHERE tenant_id = $1 AND id = $2`, string(principal.TenantID), string(id), price)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return connect.NewError(connect.CodeNotFound, errors.New("produto não encontrado"))
		}
		if err := writeAudit(ctx, tx, principal, "product", string(id), "product.price_change"); err != nil {
			return err
		}
		result, err = loadProduct(ctx, tx, principal.TenantID, string(id), currency)
		return err
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.SetProductPriceResponse{Product: result}), nil
}

func (s *Service) DeactivateProduct(ctx context.Context, req *connect.Request[stockv1.DeactivateProductRequest]) (*connect.Response[stockv1.DeactivateProductResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin", "stock")
	if err != nil {
		return nil, err
	}
	id, err := tenant.ParseID(req.Msg.GetId())
	if err != nil {
		return nil, invalidArgument("produto inválido")
	}
	var result *stockv1.Product
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		currency, _, err := companySettings(ctx, tx, principal.TenantID)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE products SET active = false, updated_at = now() WHERE tenant_id = $1 AND id = $2`, string(principal.TenantID), string(id))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return connect.NewError(connect.CodeNotFound, errors.New("produto não encontrado"))
		}
		if err := writeAudit(ctx, tx, principal, "product", string(id), "product.deactivate"); err != nil {
			return err
		}
		result, err = loadProduct(ctx, tx, principal.TenantID, string(id), currency)
		return err
	})
	if err != nil {
		return nil, apiError(err)
	}
	return connect.NewResponse(&stockv1.DeactivateProductResponse{Product: result}), nil
}

func scanCategory(row interface{ Scan(...any) error }) (*stockv1.Category, error) {
	var category stockv1.Category
	var createdAt, updatedAt time.Time
	if err := row.Scan(&category.Id, &category.Name, &category.Active, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	category.CreatedAt = timestamppb.New(createdAt.UTC())
	category.UpdatedAt = timestamppb.New(updatedAt.UTC())
	return &category, nil
}

type productFields struct {
	sku               string
	barcode           string
	name              string
	description       string
	locale            string
	categoryID        string
	lowStockThreshold *int64
	imageURL          string
	ncm               string
	cfop              string
	taxCode           string
	taxOrigin         *int32
	pisTaxCode        string
	cofinsTaxCode     string
}

func productInput(sku, name, barcode, description, locale, categoryID string, lowStockThreshold *int64, imageURL string) (productFields, error) {
	fields := productFields{
		sku: strings.TrimSpace(sku), barcode: strings.ToUpper(strings.TrimSpace(barcode)), name: strings.TrimSpace(name), description: strings.TrimSpace(description),
		locale: strings.TrimSpace(locale), categoryID: strings.TrimSpace(categoryID),
		lowStockThreshold: lowStockThreshold, imageURL: strings.TrimSpace(imageURL),
	}
	if fields.sku == "" || utf8.RuneCountInString(fields.sku) > 80 || utf8.RuneCountInString(fields.barcode) > 120 || hasControlCharacters(fields.barcode) || fields.name == "" || utf8.RuneCountInString(fields.name) > 160 || utf8.RuneCountInString(fields.description) > 5000 || lowStockThreshold != nil && *lowStockThreshold < 0 {
		return productFields{}, invalidArgument("dados do produto inválidos")
	}
	if fields.categoryID != "" {
		id, err := tenant.ParseID(fields.categoryID)
		if err != nil {
			return productFields{}, invalidArgument("categoria inválida")
		}
		fields.categoryID = string(id)
	}
	if fields.imageURL != "" {
		if !validProductImageURL(fields.imageURL) {
			return productFields{}, invalidArgument("imagem de produto inválida")
		}
	}
	return fields, nil
}

func hasControlCharacters(value string) bool {
	for _, char := range value {
		if char < ' ' || char == 0x7f {
			return true
		}
	}
	return false
}

func validateCategoryName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return "", invalidArgument("nome de categoria inválido")
	}
	return name, nil
}

func validContentLocale(locale string) bool {
	return contentLocalePattern.MatchString(locale) && supportedContentLocales[locale]
}

func companySettings(ctx context.Context, tx pgx.Tx, tenantID tenant.ID) (string, string, error) {
	var currency, locale string
	err := tx.QueryRow(ctx, `SELECT currency_code, default_locale FROM company_settings WHERE tenant_id = $1`, string(tenantID)).Scan(&currency, &locale)
	return currency, locale, err
}

func companyCurrency(ctx context.Context, tx pgx.Tx, tenantID tenant.ID) (string, error) {
	var currency string
	err := tx.QueryRow(ctx, `SELECT currency_code FROM company_settings WHERE tenant_id = $1`, string(tenantID)).Scan(&currency)
	return currency, err
}

func validateCategory(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, categoryID string) error {
	if categoryID == "" {
		return nil
	}
	var active bool
	err := tx.QueryRow(ctx, `SELECT active FROM categories WHERE tenant_id = $1 AND id = $2`, string(tenantID), categoryID).Scan(&active)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !active {
		return invalidArgument("categoria inexistente ou inativa")
	}
	return err
}

func loadProduct(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, productID, currency string) (*stockv1.Product, error) {
	row := tx.QueryRow(ctx, `SELECT id::STRING, sku, COALESCE(barcode, ''), name, description, content_locale, COALESCE(category_id::STRING, ''), sale_price::STRING, unit, low_stock_threshold, COALESCE(image_url, ''), active, created_at, updated_at, public_visible, COALESCE(ncm_code,''), COALESCE(cfop_code,''), COALESCE(tax_situation_code,''), tax_origin, COALESCE(pis_tax_situation_code,''), COALESCE(cofins_tax_situation_code,'') FROM products WHERE tenant_id = $1 AND id = $2`, string(tenantID), productID)
	return scanProduct(row, currency)
}

func scanProduct(row interface{ Scan(...any) error }, currency string) (*stockv1.Product, error) {
	var product stockv1.Product
	var price string
	var ncm, cfop, taxCode, pisTaxCode, cofinsTaxCode string
	var taxOrigin *int32
	var lowStockThreshold *int64
	var createdAt, updatedAt time.Time
	if err := row.Scan(&product.Id, &product.Sku, &product.Barcode, &product.Name, &product.Description, &product.ContentLocale, &product.CategoryId, &price, &product.Unit, &lowStockThreshold, &product.ImageUrl, &product.Active, &createdAt, &updatedAt, &product.PublicVisible, &ncm, &cfop, &taxCode, &taxOrigin, &pisTaxCode, &cofinsTaxCode); err != nil {
		return nil, err
	}
	product.LowStockThreshold = lowStockThreshold
	product.Ncm = ncm
	product.Cfop = cfop
	product.TaxCode = taxCode
	product.TaxOrigin = taxOrigin
	product.PisTaxSituationCode = pisTaxCode
	product.CofinsTaxSituationCode = cofinsTaxCode
	moneyValue, err := decimalToMoney(price, currency)
	if err != nil {
		return nil, err
	}
	product.SalePrice = moneyValue
	product.CreatedAt = timestamppb.New(createdAt.UTC())
	product.UpdatedAt = timestamppb.New(updatedAt.UTC())
	return &product, nil
}

func moneyToDecimal(value *money.Money, expectedCurrency string) (string, error) {
	scale, err := currencyScale(expectedCurrency)
	if err != nil || value == nil || value.GetCurrencyCode() != expectedCurrency || value.GetUnits() < 0 || value.GetNanos() < 0 || value.GetNanos() >= 1_000_000_000 {
		return "", invalidArgument("preço precisa usar uma moeda ISO da empresa e ser não negativo")
	}
	factor := int32(1)
	for range 9 - scale {
		factor *= 10
	}
	if value.GetNanos()%factor != 0 {
		return "", invalidArgument("preço excede a escala decimal da moeda")
	}
	if scale == 0 {
		return strconv.FormatInt(value.GetUnits(), 10), nil
	}
	return fmt.Sprintf("%d.%0*d", value.GetUnits(), scale, value.GetNanos()/factor), nil
}

func requiredProductPrice(value *money.Money, expectedCurrency string) (string, error) {
	if value == nil {
		return "", invalidArgument("preço de venda obrigatório")
	}
	return moneyToDecimal(value, expectedCurrency)
}

func decimalToMoney(value, currency string) (*money.Money, error) {
	scale, err := currencyScale(currency)
	if err != nil {
		return nil, fmt.Errorf("moeda configurada inválida")
	}
	if strings.HasPrefix(value, "-") {
		return nil, fmt.Errorf("preço armazenado negativo")
	}
	parts := strings.SplitN(value, ".", 2)
	units, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || units < 0 {
		return nil, fmt.Errorf("preço armazenado inválido")
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = strings.TrimRight(parts[1], "0")
	}
	if len(fraction) > scale {
		return nil, fmt.Errorf("preço armazenado excede a escala monetária configurada")
	}
	if scale == 0 {
		fraction = ""
	} else {
		fraction += strings.Repeat("0", scale-len(fraction))
	}
	minor, err := strconv.ParseInt(fraction, 10, 32)
	if scale == 0 && fraction == "" {
		minor = 0
	} else if err != nil || minor < 0 {
		return nil, fmt.Errorf("preço armazenado inválido")
	}
	factor := int32(1)
	for range 9 - scale {
		factor *= 10
	}
	return &money.Money{CurrencyCode: currency, Units: units, Nanos: int32(minor) * factor}, nil
}

func currencyScale(code string) (int, error) {
	value, err := isocurrency.Identify(code)
	if err != nil {
		return 0, err
	}
	if value.MinorUnits().String() == isocurrency.NotApplicable {
		return 0, fmt.Errorf("ISO currency has no minor-unit scale")
	}
	scale := value.MinorUnits().Int()
	if scale < 0 || scale > 9 {
		return 0, fmt.Errorf("unsupported ISO currency scale")
	}
	return scale, nil
}

func writeAudit(ctx context.Context, tx pgx.Tx, principal auth.Principal, entityType, entityID, action string) error {
	_, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id, id, actor_type, actor_user_id, entity_type, entity_id, action, correlation_id) VALUES ($1, gen_random_uuid(), 'user', $2, $3, $4, $5, gen_random_uuid()::STRING)`, string(principal.TenantID), principal.UserID, entityType, entityID, action)
	return err
}

func (s *Service) authenticate(ctx context.Context, header http.Header, roles ...string) (auth.Principal, error) {
	principal, err := s.identity.Authenticate(ctx, header)
	if err != nil {
		return auth.Principal{}, err
	}
	for _, role := range roles {
		if principal.HasRole(role) {
			return principal, nil
		}
	}
	return auth.Principal{}, permissionDenied()
}

func apiError(err error) error {
	var connectErr *connect.Error
	if errors.As(err, &connectErr) {
		return connectErr
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return connect.NewError(connect.CodeAlreadyExists, errors.New("já existe um registro com esses dados"))
		case "23503", "23514", "22P02":
			return invalidArgument("referência ou valor inválido")
		}
	}
	return connect.NewError(connect.CodeInternal, errors.New("não foi possível concluir a operação"))
}

func invalidArgument(message string) error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(message))
}

func permissionDenied() error {
	return connect.NewError(connect.CodePermissionDenied, errors.New("perfil sem permissão para esta operação"))
}
