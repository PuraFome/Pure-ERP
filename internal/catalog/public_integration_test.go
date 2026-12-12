package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPublicCatalogDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	migratorConfig, err := pgxpool.ParseConfig(migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	migratorConfig.MaxConns = 1
	migrator, err := pgxpool.NewWithConfig(ctx, migratorConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(migrator.Close)
	runtime, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtime.Close)

	slug := fmt.Sprintf("public-test-%d", time.Now().UnixNano())
	foreignSlug := slug + "-foreign"
	var tenantID, foreignTenantID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, foreignSlug).Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	var publicProductID, privateProductID, foreignProductID, categoryID, locationID string
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		for _, fixtureTenantID := range []string{tenantID, foreignTenantID} {
			if fixtureTenantID == "" {
				continue
			}
			tx, err := migrator.Begin(cleanupCtx)
			if err != nil {
				t.Errorf("begin cleanup: %v", err)
				return
			}
			if _, err := tx.Exec(cleanupCtx, "SET LOCAL application_name = 'estoque."+fixtureTenantID+"'"); err != nil {
				_ = tx.Rollback(cleanupCtx)
				t.Errorf("set cleanup tenant: %v", err)
				return
			}
			for _, table := range []string{"stock_balances", "products", "categories", "stock_locations", "company_settings"} {
				if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", fixtureTenantID); err != nil {
					_ = tx.Rollback(cleanupCtx)
					t.Errorf("cleanup %s: %v", table, err)
					return
				}
			}
			if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, fixtureTenantID); err != nil {
				_ = tx.Rollback(cleanupCtx)
				t.Errorf("cleanup tenant: %v", err)
				return
			}
			if err := tx.Commit(cleanupCtx); err != nil {
				t.Errorf("commit cleanup: %v", err)
				return
			}
		}
	})

	tx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Public test','BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, tenantID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO categories (tenant_id,id,name) VALUES ($1,gen_random_uuid(),'Bebidas') RETURNING id::STRING`, tenantID).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Main') RETURNING id::STRING`, tenantID).Scan(&locationID); err != nil {
		t.Fatal(err)
	}
	imageName := "0123456789abcdef0123456789abcdef.png"
	productImageURL := "/api/uploads/product-images/" + imageName
	if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,description,content_locale,category_id,image_url,sale_price,public_visible) VALUES ($1,gen_random_uuid(),'PUB-1','Café','Torra média','pt-BR',$2,$3,18.90,true) RETURNING id::STRING`, tenantID, categoryID, productImageURL).Scan(&publicProductID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price,public_visible) VALUES ($1,gen_random_uuid(),'PRIV-1','Interno','pt-BR',99,false) RETURNING id::STRING`, tenantID).Scan(&privateProductID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,7)`, tenantID, locationID, publicProductID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	foreignTx, err := migrator.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer foreignTx.Rollback(ctx)
	if _, err := foreignTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+foreignTenantID+"'"); err != nil {
		t.Fatal(err)
	}
	if _, err := foreignTx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,'Foreign public test','PT','11','pt-PT','EUR','Europe/Lisbon',false)`, foreignTenantID); err != nil {
		t.Fatal(err)
	}
	if err := foreignTx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,description,content_locale,sale_price,public_visible) VALUES ($1,gen_random_uuid(),'FOREIGN-ONLY','Produto de outra loja','Não deve vazar','pt-PT',42.00,true) RETURNING id::STRING`, foreignTenantID).Scan(&foreignProductID); err != nil {
		t.Fatal(err)
	}
	if err := foreignTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	service := NewPublicService(migrator, runtime)
	service.imageDir = t.TempDir()
	imagePath := filepath.Join(service.imageDir, tenantID, imageName)
	if err := os.MkdirAll(filepath.Dir(imagePath), 0o700); err != nil {
		t.Fatal(err)
	}
	imageBytes := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	if err := os.WriteFile(imagePath, imageBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("GET", "/public/catalog/"+slug, nil)
	request.SetPathValue("slug", slug)
	response := httptest.NewRecorder()
	service.ServeCatalog(response, request)
	if response.Code != 200 {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var catalog PublicCatalog
	if err := json.Unmarshal(response.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if catalog.Currency != "BRL" || len(catalog.Products) != 1 {
		t.Fatalf("catalog = %#v", catalog)
	}
	product := catalog.Products[0]
	wantImageURL := "/api/public/catalog/" + slug + "/images/" + imageName
	if product.ID != publicProductID || product.Name != "Café" || product.Category != "Bebidas" || product.ImageURL != wantImageURL || product.Price != "18.90" || !product.Available {
		t.Fatalf("public product = %#v", product)
	}
	imageRequest := httptest.NewRequest("GET", wantImageURL, nil)
	imageRequest.SetPathValue("slug", slug)
	imageRequest.SetPathValue("filename", imageName)
	imageResponse := httptest.NewRecorder()
	service.ServeCatalogImage(imageResponse, imageRequest)
	if imageResponse.Code != 200 || imageResponse.Header().Get("Content-Type") != "image/png" || imageResponse.Header().Get("Cache-Control") != "no-store" || imageResponse.Body.String() != string(imageBytes) {
		t.Fatalf("anonymous published image response = status %d content-type %q cache-control %q body %v", imageResponse.Code, imageResponse.Header().Get("Content-Type"), imageResponse.Header().Get("Cache-Control"), imageResponse.Body.Bytes())
	}
	setPublicVisibility := func(visible bool) {
		t.Helper()
		visibilityTx, err := migrator.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := visibilityTx.Exec(ctx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
			_ = visibilityTx.Rollback(ctx)
			t.Fatal(err)
		}
		result, err := visibilityTx.Exec(ctx, `UPDATE products SET public_visible=$3 WHERE tenant_id=$1 AND id=$2`, tenantID, publicProductID, visible)
		if err != nil {
			_ = visibilityTx.Rollback(ctx)
			t.Fatal(err)
		}
		if result.RowsAffected() != 1 {
			_ = visibilityTx.Rollback(ctx)
			t.Fatalf("visibility update affected %d rows; want 1", result.RowsAffected())
		}
		if err := visibilityTx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	setPublicVisibility(false)
	hiddenImageResponse := httptest.NewRecorder()
	service.ServeCatalogImage(hiddenImageResponse, imageRequest)
	if hiddenImageResponse.Code != 404 {
		t.Fatalf("unpublished product image status = %d; want 404", hiddenImageResponse.Code)
	}
	setPublicVisibility(true)
	if catalog.Products[0].ID == foreignProductID || catalog.Products[0].Name == "Produto de outra loja" {
		t.Fatalf("foreign tenant product leaked into catalog: %#v", catalog.Products)
	}

	foreignRequest := httptest.NewRequest("GET", "/public/catalog/"+foreignSlug, nil)
	foreignRequest.SetPathValue("slug", foreignSlug)
	foreignResponse := httptest.NewRecorder()
	service.ServeCatalog(foreignResponse, foreignRequest)
	if foreignResponse.Code != 200 {
		t.Fatalf("foreign catalog status = %d, body = %s", foreignResponse.Code, foreignResponse.Body.String())
	}
	var foreignCatalog PublicCatalog
	if err := json.Unmarshal(foreignResponse.Body.Bytes(), &foreignCatalog); err != nil {
		t.Fatal(err)
	}
	if foreignCatalog.Slug != foreignSlug || foreignCatalog.Currency != "EUR" || len(foreignCatalog.Products) != 1 || foreignCatalog.Products[0].ID != foreignProductID || foreignCatalog.Products[0].Name != "Produto de outra loja" || foreignCatalog.Products[0].Price != "42.00" {
		t.Fatalf("foreign catalog = %#v", foreignCatalog)
	}
	foreignImageRequest := httptest.NewRequest("GET", "/api/public/catalog/"+foreignSlug+"/images/"+imageName, nil)
	foreignImageRequest.SetPathValue("slug", foreignSlug)
	foreignImageRequest.SetPathValue("filename", imageName)
	foreignImageResponse := httptest.NewRecorder()
	service.ServeCatalogImage(foreignImageResponse, foreignImageRequest)
	if foreignImageResponse.Code != 404 {
		t.Fatalf("image belonging to another tenant was served to active foreign tenant: status %d", foreignImageResponse.Code)
	}
	if _, err := migrator.Exec(ctx, `UPDATE tenants SET status='suspended' WHERE id=$1`, foreignTenantID); err != nil {
		t.Fatal(err)
	}
	suspendedRequest := httptest.NewRequest("GET", "/public/catalog/"+foreignSlug, nil)
	suspendedRequest.SetPathValue("slug", foreignSlug)
	suspendedResponse := httptest.NewRecorder()
	service.ServeCatalog(suspendedResponse, suspendedRequest)
	if suspendedResponse.Code != 404 {
		t.Fatalf("suspended tenant catalog status = %d, body = %s; want 404", suspendedResponse.Code, suspendedResponse.Body.String())
	}
	suspendedImageRequest := httptest.NewRequest("GET", wantImageURL, nil)
	suspendedImageRequest.SetPathValue("slug", foreignSlug)
	suspendedImageRequest.SetPathValue("filename", imageName)
	suspendedImageResponse := httptest.NewRecorder()
	service.ServeCatalogImage(suspendedImageResponse, suspendedImageRequest)
	if suspendedImageResponse.Code != 404 {
		t.Fatalf("suspended tenant image status = %d; want 404", suspendedImageResponse.Code)
	}
}
