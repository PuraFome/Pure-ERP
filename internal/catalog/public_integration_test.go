package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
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
	var tenantID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	var publicProductID, privateProductID, categoryID, locationID string
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		tx, err := migrator.Begin(cleanupCtx)
		if err != nil {
			t.Errorf("begin cleanup: %v", err)
			return
		}
		defer tx.Rollback(cleanupCtx)
		if _, err := tx.Exec(cleanupCtx, "SET LOCAL application_name = 'estoque."+tenantID+"'"); err != nil {
			t.Errorf("set cleanup tenant: %v", err)
			return
		}
		for _, table := range []string{"stock_balances", "products", "categories", "stock_locations", "company_settings"} {
			if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID); err != nil {
				t.Errorf("cleanup %s: %v", table, err)
				return
			}
		}
		if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
			t.Errorf("cleanup tenant: %v", err)
			return
		}
		if err := tx.Commit(cleanupCtx); err != nil {
			t.Errorf("commit cleanup: %v", err)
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
	if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,description,content_locale,category_id,sale_price,public_visible) VALUES ($1,gen_random_uuid(),'PUB-1','Café','Torra média','pt-BR',$2,18.90,true) RETURNING id::STRING`, tenantID, categoryID).Scan(&publicProductID); err != nil {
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

	service := NewPublicService(migrator, runtime)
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
	if product.ID != publicProductID || product.Name != "Café" || product.Category != "Bebidas" || product.Price != "18.90" || !product.Available {
		t.Fatalf("public product = %#v", product)
	}
}
