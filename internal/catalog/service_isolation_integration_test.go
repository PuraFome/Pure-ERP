package catalog

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/genproto/googleapis/type/money"
)

func catalogAPIRequest[T any](message *T, token string) *connect.Request[T] {
	request := connect.NewRequest(message)
	request.Header().Set("Cookie", "__Host-pure-erp-session="+token)
	return request
}

func TestCatalogAPITenantIsolationDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	t.Setenv("TERMS_VERSION", "")
	t.Setenv("TERMS_DOCUMENT_DIR", "")

	runtimeConfig, err := pgxpool.ParseConfig(runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	runtimeConfig.MaxConns = 2
	runtimePool, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(runtimePool.Close)
	runtimeDB := tenant.Wrap(runtimePool)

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

	marker := fmt.Sprintf("catalog-api-isolation-%d", time.Now().UnixNano())
	var tenantID, foreignTenantID, userID, categoryID, ownProductID, foreignProductID string
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, marker).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, marker+"-foreign").Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		if userID != "" {
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM auth_sessions WHERE user_id=$1`, userID); err != nil {
				t.Errorf("cleanup session: %v", err)
			}
		}
		for _, id := range []string{tenantID, foreignTenantID} {
			if id == "" {
				continue
			}
			if err := tenant.Wrap(migrator).WithTenant(cleanupCtx, tenant.ID(id), func(tx pgx.Tx) error {
				for _, table := range []string{"products", "categories", "company_settings", "tenant_membership_roles", "audit_events", "tenant_memberships"} {
					if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", id); err != nil {
						return fmt.Errorf("cleanup %s: %w", table, err)
					}
				}
				if _, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, id); err != nil {
					return fmt.Errorf("cleanup tenant: %w", err)
				}
				return nil
			}); err != nil {
				t.Errorf("cleanup tenant %s: %v", id, err)
			}
		}
		if userID != "" {
			if _, err := migrator.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
				t.Errorf("cleanup user: %v", err)
			}
		}
	})

	seedTenant := func(id, company string, withAdmin bool) (string, string) {
		t.Helper()
		tx, err := migrator.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+id+"'"); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,$2,'BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, id, company); err != nil {
			t.Fatal(err)
		}
		var productCategoryID string
		if withAdmin {
			if err := tx.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),'Catalog admin',$1,'test-only') RETURNING id::STRING`, marker+"@example.invalid").Scan(&userID); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, id, userID); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,'admin')`, id, userID); err != nil {
				t.Fatal(err)
			}
		}
		if err := tx.QueryRow(ctx, `INSERT INTO categories (tenant_id,id,name) VALUES ($1,gen_random_uuid(),$2) RETURNING id::STRING`, id, company+" category").Scan(&productCategoryID); err != nil {
			t.Fatal(err)
		}
		var productID string
		if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,category_id,sale_price,public_visible) VALUES ($1,gen_random_uuid(),$2,$3,'pt-BR',$4,10.00,false) RETURNING id::STRING`, id, company+"-SKU", company+" product", productCategoryID).Scan(&productID); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		return productCategoryID, productID
	}
	categoryID, ownProductID = seedTenant(tenantID, "own", true)
	_, foreignProductID = seedTenant(foreignTenantID, "foreign", false)

	sessionToken, tokenHash, err := auth.NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour','totp',$3)`, userID, tokenHash[:], tenantID); err != nil {
		t.Fatal(err)
	}
	identity, err := auth.NewIdentityService(runtimePool, []byte("test-only-mfa-encryption-key"), auth.SessionConfig{Idle: time.Hour, Absolute: 2 * time.Hour}, nil)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(identity, runtimeDB)
	listResponse, err := service.ListProducts(ctx, catalogAPIRequest(&stockv1.ListProductsRequest{IncludeInactive: true}, sessionToken))
	if err != nil {
		t.Fatalf("list own products: %v", err)
	}
	if len(listResponse.Msg.GetProducts()) != 1 || listResponse.Msg.GetProducts()[0].GetId() != ownProductID {
		t.Fatalf("tenant product list = %#v; want only own product %s", listResponse.Msg.GetProducts(), ownProductID)
	}

	if _, err := service.GetProduct(ctx, catalogAPIRequest(&stockv1.GetProductRequest{Id: foreignProductID}, sessionToken)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("foreign product get error = %v; want NOT_FOUND", err)
	}
	if _, err := service.UpdateProduct(ctx, catalogAPIRequest(&stockv1.UpdateProductRequest{Id: foreignProductID, Sku: "foreign-SKU", Name: "overwritten", ContentLocale: "pt-BR"}, sessionToken)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("foreign product update error = %v; want NOT_FOUND", err)
	}
	if _, err := service.SetProductPrice(ctx, catalogAPIRequest(&stockv1.SetProductPriceRequest{Id: foreignProductID, SalePrice: &money.Money{CurrencyCode: "BRL", Units: 1}}, sessionToken)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("foreign product price update error = %v; want NOT_FOUND", err)
	}
	if _, err := service.DeactivateProduct(ctx, catalogAPIRequest(&stockv1.DeactivateProductRequest{Id: foreignProductID}, sessionToken)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("foreign product deactivation error = %v; want NOT_FOUND", err)
	}
	if _, err := service.UpdateCategory(ctx, catalogAPIRequest(&stockv1.UpdateCategoryRequest{Id: categoryID, Name: "own category changed", Active: true}, sessionToken)); err != nil {
		t.Fatalf("own category update: %v", err)
	}

	var foreignName, foreignPrice string
	if err := tenant.Wrap(migrator).WithTenant(ctx, tenant.ID(foreignTenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT name,sale_price::STRING FROM products WHERE tenant_id=$1 AND id=$2`, foreignTenantID, foreignProductID).Scan(&foreignName, &foreignPrice)
	}); err != nil {
		t.Fatal(err)
	}
	if foreignName != "foreign product" || foreignPrice != "10.00" {
		t.Fatalf("foreign product after cross-tenant API writes = name %q price %q; want unchanged", foreignName, foreignPrice)
	}

}
