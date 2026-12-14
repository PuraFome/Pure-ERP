package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestPublicCatalogRequestsDB(t *testing.T) {
	runtimeURL, migratorURL := os.Getenv("DATABASE_URL"), os.Getenv("MIGRATOR_DATABASE_URL")
	if runtimeURL == "" || migratorURL == "" {
		t.Skip("DATABASE_URL and MIGRATOR_DATABASE_URL required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	migrator, err := pgxpool.New(ctx, migratorURL)
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()
	runtimePool, err := pgxpool.New(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimePool.Close()
	runtimeDB, err := tenant.Open(ctx, runtimeURL)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimeDB.Close()
	slug := fmt.Sprintf("request-test-%d", time.Now().UnixNano())
	var tenantID, foreignTenantID, productID, foreignProductID, foreignRequestID, locationID, adminID, stockID, salesID string
	tokens := map[string]string{}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}
	if err := migrator.QueryRow(ctx, `INSERT INTO tenants (id,slug,status) VALUES (gen_random_uuid(),$1,'active') RETURNING id::STRING`, slug+"-foreign").Scan(&foreignTenantID); err != nil {
		t.Fatal(err)
	}
	defer cleanupCatalogRequestFixtures(t, migrator, ctx, []string{tenantID, foreignTenantID}, []string{adminID, stockID, salesID})
	for _, fixture := range []struct {
		id, sku, name string
		location      *string
	}{{tenantID, "REQ-1", "Produto indisponível", &locationID}, {foreignTenantID, "REQ-2", "Produto de outra loja", nil}} {
		if err := withMigratorTenant(ctx, migrator, fixture.id, func(tx pgx.Tx) error {
			if fixture.id == tenantID {
				if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required) VALUES ($1,$2,'BR','SP','pt-BR','BRL','America/Sao_Paulo',false)`, fixture.id, "Request fixture"); err != nil {
					return err
				}
			} else if _, err := tx.Exec(ctx, `INSERT INTO company_settings (tenant_id,company_name,country_code,region_code,default_locale,currency_code,timezone,fiscal_document_required,privacy_controller_name,privacy_contact,privacy_notice_url,privacy_notice_version,privacy_policy_effective_at,request_retention_days) VALUES ($1,'Foreign request fixture','BR','SP','pt-BR','BRL','America/Sao_Paulo',false,'Foreign controller','privacy@example.test','https://example.test/privacy','v1',now()-INTERVAL '1 day',1)`, fixture.id); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,name,content_locale,sale_price,public_visible) VALUES ($1,gen_random_uuid(),$2,$3,'pt-BR',10,true) RETURNING id::STRING`, fixture.id, fixture.sku, fixture.name).Scan(fixtureProductPtr(fixture.id, tenantID, &productID, &foreignProductID)); err != nil {
				return err
			}
			if fixture.id == foreignTenantID {
				return tx.QueryRow(ctx, `INSERT INTO catalog_requests (tenant_id,id,product_id,quantity,customer_name,contact,notice_version,request_retention_days,retention_until,idempotency_key_hash,request_fingerprint) VALUES ($1,gen_random_uuid(),$2,1,'Foreign customer','foreign@example.test','v1',1,now()+INTERVAL '1 day',$3,$4) RETURNING id::STRING`, fixture.id, foreignProductID, []byte("foreign-idempotency-hash"), []byte("foreign-fingerprint")).Scan(&foreignRequestID)
			}
			if fixture.location != nil {
				if err := tx.QueryRow(ctx, `INSERT INTO stock_locations (tenant_id,code,name) VALUES ($1,'MAIN','Principal') RETURNING id::STRING`, fixture.id).Scan(fixture.location); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,0)`, fixture.id, *fixture.location, productID)
				return err
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PUBLIC_ORIGIN", "https://erp.example.test")
	for _, actor := range []struct {
		name, role string
		id         *string
	}{{"Admin", "admin", &adminID}, {"Stock", "stock", &stockID}, {"Sales", "sales", &salesID}} {
		err := withMigratorTenant(ctx, migrator, tenantID, func(tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, `INSERT INTO users (id,name,email,password_hash) VALUES (gen_random_uuid(),$1,$2,'test-only') RETURNING id::STRING`, actor.name, strings.ToLower(actor.role)+"-"+slug+"@example.invalid").Scan(actor.id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO tenant_memberships (tenant_id,user_id) VALUES ($1,$2)`, tenantID, *actor.id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO tenant_membership_roles (tenant_id,user_id,role_code) VALUES ($1,$2,$3)`, tenantID, *actor.id, actor.role); err != nil {
				return err
			}
			token, hash, err := auth.NewOpaqueToken()
			if err != nil {
				return err
			}
			tokens[actor.role] = token
			_, err = tx.Exec(ctx, `INSERT INTO auth_sessions (id,user_id,token_hash,expires_at,mfa_level,tenant_id) VALUES (gen_random_uuid(),$1,$2,now()+INTERVAL '1 hour',$3,$4)`, *actor.id, hash[:], map[bool]string{true: "totp", false: "password"}[actor.role == "admin"], tenantID)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	identity, err := auth.NewIdentityService(runtimePool, make([]byte, 32), auth.SessionConfig{Idle: time.Hour, Absolute: 24 * time.Hour}, log.New(io.Discard, "", 0))
	if err != nil {
		t.Fatal(err)
	}
	public := NewPublicService(runtimePool, runtimeDB)
	privacy := NewPrivacyService(identity, runtimeDB)
	getSettings := connect.NewRequest(&stockv1.GetPrivacySettingsRequest{})
	getSettings.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	settingsResult, err := privacy.GetPrivacySettings(ctx, getSettings)
	if err != nil || settingsResult.Msg.Settings.RequestRetentionDays == nil || *settingsResult.Msg.Settings.RequestRetentionDays != 90 {
		t.Fatalf("privacy settings default retention=%v err=%v, want 90 days", settingsResult, err)
	}
	adminRequest := func(message *stockv1.UpdatePrivacySettingsRequest) *connect.Request[stockv1.UpdatePrivacySettingsRequest] {
		req := connect.NewRequest(message)
		req.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
		return req
	}
	validPrivacy := &stockv1.PrivacySettings{ControllerName: "Empresa Teste", PrivacyContact: "privacidade@example.test", NoticeUrl: "https://erp.example.test/privacy", NoticeVersion: "v1", EffectiveAt: timestamppb.New(time.Now().Add(-time.Hour))}
	if _, err := privacy.UpdatePrivacySettings(ctx, adminRequest(&stockv1.UpdatePrivacySettingsRequest{Settings: validPrivacy})); err != nil {
		t.Fatalf("save without retention: %v", err)
	}
	getSettings = connect.NewRequest(&stockv1.GetPrivacySettingsRequest{})
	getSettings.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	settingsResult, err = privacy.GetPrivacySettings(ctx, getSettings)
	if err != nil || settingsResult.Msg.Settings.RequestRetentionDays != nil {
		t.Fatalf("cleared privacy retention=%v err=%v, want disabled", settingsResult, err)
	}
	catalogResponse := servePublicCatalog(t, public, slug)
	if catalogResponse.PrivacyNotice.RequestEnabled {
		t.Fatal("catalog requests must remain disabled without an explicit retention period")
	}
	if got := postPublicCatalogRequest(public, slug, productID, "11111111-1111-4111-8111-111111111111", "198.51.100.40:4000", "v1"); got.Code != http.StatusNotFound {
		t.Fatalf("submission without retention status=%d body=%s", got.Code, got.Body.String())
	}
	if _, err := privacy.GetPrivacySettings(ctx, connect.NewRequest(&stockv1.GetPrivacySettingsRequest{})); err == nil {
		t.Fatal("privacy service without credentials unexpectedly succeeded")
	}
	stockReq := connect.NewRequest(&stockv1.UpdatePrivacySettingsRequest{Settings: validPrivacy})
	stockReq.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
	if _, err := privacy.UpdatePrivacySettings(ctx, stockReq); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("stock privacy update error=%v", err)
	}
	days := int32(1)
	validPrivacy.RequestRetentionDays = &days
	if _, err := privacy.UpdatePrivacySettings(ctx, adminRequest(&stockv1.UpdatePrivacySettingsRequest{Settings: validPrivacy})); err != nil {
		t.Fatalf("enable privacy settings: %v", err)
	}
	if got := servePublicCatalog(t, public, slug); !got.PrivacyNotice.RequestEnabled {
		t.Fatal("complete notice and explicit retention should enable requests")
	}
	if got := postPublicCatalogRequest(public, slug, foreignProductID, "11111111-1111-4111-8111-111111111112", "198.51.100.42:4001", "v1"); got.Code != http.StatusNotFound {
		t.Fatalf("foreign product submission status=%d", got.Code)
	}
	keys := []string{"22222222-2222-4222-8222-222222222221", "22222222-2222-4222-8222-222222222222", "22222222-2222-4222-8222-222222222223", "22222222-2222-4222-8222-222222222224", "22222222-2222-4222-8222-222222222225"}
	for i, key := range keys {
		response := postPublicCatalogRequest(public, slug, productID, key, "198.51.100.41:4000", "v1")
		if response.Code != http.StatusCreated {
			t.Fatalf("valid request %d status=%d body=%s", i, response.Code, response.Body.String())
		}
	}
	if got := postPublicCatalogRequest(public, slug, productID, keys[0], "198.51.100.41:4000", "v1"); got.Code != http.StatusOK {
		t.Fatalf("idempotent replay should bypass quota, status=%d", got.Code)
	}
	if got := postPublicCatalogRequest(public, slug, productID, "22222222-2222-4222-8222-222222222226", "198.51.100.41:4000", "v1"); got.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth new request status=%d body=%s", got.Code, got.Body.String())
	}
	if got := postPublicCatalogRequest(public, slug, productID, keys[0], "198.51.100.41:4000", "v1"); got.Code != http.StatusOK {
		t.Fatalf("replay after rate limit status=%d", got.Code)
	}
	var openID string
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id::STRING FROM catalog_requests WHERE tenant_id=$1 ORDER BY created_at,id LIMIT 1`, tenantID).Scan(&openID)
	}); err != nil {
		t.Fatal(err)
	}
	if err := public.PurgeExpiredRequestData(ctx); err != nil {
		t.Fatal(err)
	}
	var contact string
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT contact FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, openID).Scan(&contact)
	}); err != nil || contact != "cliente@example.test" {
		t.Fatalf("open request PII should not expire before closure, contact=%q err=%v", contact, err)
	}
	requestsService := NewService(identity, runtimeDB)
	listAsSales := connect.NewRequest(&stockv1.ListCatalogRequestsRequest{})
	listAsSales.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["sales"])
	if _, err := requestsService.ListCatalogRequests(ctx, listAsSales); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("sales queue access error=%v", err)
	}
	listAsStock := connect.NewRequest(&stockv1.ListCatalogRequestsRequest{})
	listAsStock.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
	listed, err := requestsService.ListCatalogRequests(ctx, listAsStock)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Msg.Requests) != 5 {
		t.Fatalf("stock list count=%d", len(listed.Msg.Requests))
	}
	for _, item := range listed.Msg.Requests {
		if item.ProductId == foreignProductID {
			t.Fatal("foreign tenant request leaked into queue")
		}
	}
	start := timestamppb.New(time.Now().Add(-time.Hour))
	end := timestamppb.New(time.Now().Add(time.Hour))
	filtered := connect.NewRequest(&stockv1.ListCatalogRequestsRequest{
		Status:       stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NEW,
		ProductQuery: "indisponível", CreatedAtStart: start, CreatedAtEnd: end,
	})
	filtered.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
	filteredResult, err := requestsService.ListCatalogRequests(ctx, filtered)
	if err != nil || len(filteredResult.Msg.Requests) != 5 {
		t.Fatalf("combined status/product/date filter results=%v err=%v", filteredResult, err)
	}
	invalidDates := connect.NewRequest(&stockv1.ListCatalogRequestsRequest{CreatedAtStart: end, CreatedAtEnd: start})
	invalidDates.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
	if _, err := requestsService.ListCatalogRequests(ctx, invalidDates); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid date range error=%v", err)
	}
	updateAsStock := func(id string, status stockv1.CatalogRequestStatus) error {
		req := connect.NewRequest(&stockv1.UpdateCatalogRequestRequest{Id: id, Status: status})
		req.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
		_, err := requestsService.UpdateCatalogRequest(ctx, req)
		return err
	}
	if err := updateAsStock(foreignRequestID, stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CANCELED); err == nil {
		t.Fatal("cross-tenant update unexpectedly succeeded")
	}
	salesUpdate := connect.NewRequest(&stockv1.UpdateCatalogRequestRequest{Id: openID, Status: stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CANCELED})
	salesUpdate.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["sales"])
	if _, err := requestsService.UpdateCatalogRequest(ctx, salesUpdate); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("sales queue mutation error=%v", err)
	}
	if err := runtimeDB.WithTenant(ctx, tenant.ID(foreignTenantID), func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `SELECT status FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, foreignTenantID, foreignRequestID).Scan(&status); err != nil {
			return err
		}
		if status != "new" {
			return fmt.Errorf("foreign request state changed to %s", status)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := updateAsStock(openID, stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_IN_PROGRESS); err != nil {
		t.Fatal(err)
	}
	internalNote := "Atender na próxima remessa"
	updateNote := connect.NewRequest(&stockv1.UpdateCatalogRequestRequest{Id: openID, InternalNote: &internalNote})
	updateNote.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
	noteResult, err := requestsService.UpdateCatalogRequest(ctx, updateNote)
	if err != nil || noteResult.Msg.Request.InternalNote != internalNote || noteResult.Msg.Request.Status != stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_IN_PROGRESS {
		t.Fatalf("internal note update=%v err=%v", noteResult, err)
	}
	updatedList, err := requestsService.ListCatalogRequests(ctx, listAsStock)
	if err != nil {
		t.Fatal(err)
	}
	var noteVisible bool
	for _, item := range updatedList.Msg.Requests {
		if item.Id == openID && item.InternalNote == internalNote {
			noteVisible = true
		}
	}
	if !noteVisible {
		t.Fatal("updated internal note was not returned in the authorized queue")
	}
	forecastID := ""
	for _, item := range listed.Msg.Requests {
		if item.Id != openID {
			forecastID = item.Id
			break
		}
	}
	if err := updateAsStock(forecastID, stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_IN_PROGRESS); err != nil {
		t.Fatal(err)
	}
	if err := updateAsStock(forecastID, stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_NO_FORECAST); err != nil {
		t.Fatalf("set no-forecast status: %v", err)
	}
	var retentionUntil, openRetentionUntil time.Time
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT retention_until FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, openID).Scan(&openRetentionUntil)
	}); err != nil || !openRetentionUntil.After(time.Now().Add(23*time.Hour)) {
		t.Fatalf("open request should expire one day after submission, value=%v err=%v", openRetentionUntil, err)
	}
	if err := withMigratorTenant(ctx, migrator, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE catalog_requests SET retention_until=now()-INTERVAL '1 day' WHERE tenant_id=$1 AND id=$2`, tenantID, openID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := updateAsStock(openID, stockv1.CatalogRequestStatus_CATALOG_REQUEST_STATUS_CLOSED); err != nil {
		t.Fatal(err)
	}
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT retention_until FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, openID).Scan(&retentionUntil)
	}); err != nil || !retentionUntil.After(time.Now().Add(23*time.Hour)) {
		t.Fatalf("closure should reset one-day retention, value=%v err=%v", retentionUntil, err)
	}
	var expiredOpenID string
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id::STRING FROM catalog_requests WHERE tenant_id=$1 AND id!=$2 ORDER BY created_at,id LIMIT 1`, tenantID, openID).Scan(&expiredOpenID)
	}); err != nil {
		t.Fatal(err)
	}
	if err := withMigratorTenant(ctx, migrator, tenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE catalog_requests SET closed_at=now()-INTERVAL '2 days',retention_until=now()-INTERVAL '1 day' WHERE tenant_id=$1 AND id=$2`, tenantID, openID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE catalog_requests SET retention_until=now()-INTERVAL '1 day' WHERE tenant_id=$1 AND id=$2`, tenantID, expiredOpenID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := public.PurgeExpiredRequestData(ctx); err != nil {
		t.Fatal(err)
	}
	var expiredAt, expiredOpenAt *time.Time
	var expiredName, expiredContact, expiredOpenName, expiredOpenContact *string
	var expiredOpenStatus string
	var expiredFingerprint []byte
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT customer_name,contact,personal_data_expired_at,request_fingerprint FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, openID).Scan(&expiredName, &expiredContact, &expiredAt, &expiredFingerprint); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT customer_name,contact,personal_data_expired_at,status FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, expiredOpenID).Scan(&expiredOpenName, &expiredOpenContact, &expiredOpenAt, &expiredOpenStatus)
	}); err != nil || expiredAt == nil {
		t.Fatalf("expired closed request should be anonymized, expiredAt=%v err=%v", expiredAt, err)
	}
	if expiredName != nil || expiredContact != nil {
		t.Fatalf("expired PII remains: name=%v contact=%v", expiredName, expiredContact)
	}
	if expiredFingerprint != nil {
		t.Fatal("expired request fingerprint must be NULL after its PII is removed")
	}
	if expiredOpenName != nil || expiredOpenContact != nil || expiredOpenAt == nil || expiredOpenStatus != "new" {
		t.Fatalf("expired open request data/state mismatch: name=%v contact=%v expiredAt=%v status=%s", expiredOpenName, expiredOpenContact, expiredOpenAt, expiredOpenStatus)
	}
	if got := postPublicCatalogRequest(public, slug, productID, keys[0], "198.51.100.41:4000", "v1"); got.Code != http.StatusOK {
		t.Fatalf("expired idempotent replay must return a generic success without preserving the fingerprint, status=%d", got.Code)
	}
	var quantity int64
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT quantity FROM stock_balances WHERE tenant_id=$1 AND product_id=$2`, tenantID, productID).Scan(&quantity)
	}); err != nil || quantity != 0 {
		t.Fatalf("catalog request changed stock: quantity=%d err=%v", quantity, err)
	}
	var eventCount int
	if err := runtimeDB.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE tenant_id=$1 AND entity_type='catalog_request' AND entity_id=$2`, tenantID, openID).Scan(&eventCount)
	}); err != nil || eventCount != 3 {
		t.Fatalf("audit transition/note event count=%d err=%v", eventCount, err)
	}
	testPrivacyRightsFlow(t, ctx, runtimeDB, privacy, tenantID, productID, foreignRequestID, tokens)
}

func testPrivacyRightsFlow(t *testing.T, ctx context.Context, db *tenant.DB, service *PrivacyService, tenantID, productID, foreignRequestID string, tokens map[string]string) {
	t.Helper()
	var requestID string
	if err := db.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO catalog_requests (tenant_id,product_id,quantity,customer_name,contact,notice_version,request_retention_days,retention_until,idempotency_key_hash,request_fingerprint,internal_note) VALUES ($1,$2,1,'Titular original','direitos@example.test','v1',90,now()+INTERVAL '90 days',$3,$4,'internal-only note') RETURNING id::STRING`, tenantID, productID, []byte("rights-test-key"), []byte("rights-test-fingerprint")).Scan(&requestID)
	}); err != nil {
		t.Fatal(err)
	}
	var expiredID string
	if err := db.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `INSERT INTO catalog_requests (tenant_id,product_id,quantity,customer_name,contact,notice_version,request_retention_days,retention_until,idempotency_key_hash,request_fingerprint) VALUES ($1,$2,1,'Expired person','expired-rights@example.test','v1',1,now()-INTERVAL '1 second',$3,$4) RETURNING id::STRING`, tenantID, productID, []byte("rights-expired-key"), []byte("rights-expired-fingerprint")).Scan(&expiredID)
	}); err != nil {
		t.Fatal(err)
	}
	adminCreate := connect.NewRequest(&stockv1.CreatePrivacyCaseRequest{RightType: stockv1.PrivacyRightType_PRIVACY_RIGHT_TYPE_ACCESS})
	adminCreate.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	created, err := service.CreatePrivacyCase(ctx, adminCreate)
	if err != nil || created.Msg.PrivacyCase == nil {
		t.Fatalf("create privacy case=%v err=%v", created, err)
	}
	caseID := created.Msg.PrivacyCase.Id
	if created.Msg.PrivacyCase.Status != stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_RECEIVED {
		t.Fatalf("initial case status=%s", created.Msg.PrivacyCase.Status)
	}
	stockList := connect.NewRequest(&stockv1.ListPrivacyCasesRequest{})
	stockList.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["stock"])
	if _, err := service.ListPrivacyCases(ctx, stockList); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("stock list privacy cases error=%v", err)
	}
	page := connect.NewRequest(&stockv1.ListPrivacyCasesRequest{Limit: 1})
	page.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	listed, err := service.ListPrivacyCases(ctx, page)
	if err != nil || len(listed.Msg.PrivacyCases) != 1 || listed.Msg.PrivacyCases[0].Id != caseID {
		t.Fatalf("admin case history=%v err=%v", listed, err)
	}
	search := connect.NewRequest(&stockv1.SearchCatalogRequestsForPrivacyRequest{CaseId: caseID, Contact: "direitos@example.test"})
	search.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	if _, err := service.SearchCatalogRequestsForPrivacy(ctx, search); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("search before verification error=%v", err)
	}
	updateCase := func(status stockv1.PrivacyCaseStatus, verify *bool) (*stockv1.PrivacyCase, error) {
		req := connect.NewRequest(&stockv1.UpdatePrivacyCaseRequest{Id: caseID, Status: status, IdentityVerified: verify})
		req.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
		result, err := service.UpdatePrivacyCase(ctx, req)
		if err != nil {
			return nil, err
		}
		return result.Msg.PrivacyCase, nil
	}
	if _, err := updateCase(stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFICATION_PENDING, nil); err != nil {
		t.Fatalf("mark verification pending: %v", err)
	}
	verified := true
	verifiedCase, err := updateCase(stockv1.PrivacyCaseStatus_PRIVACY_CASE_STATUS_VERIFIED, &verified)
	if err != nil || verifiedCase.IdentityVerifiedAt == nil || verifiedCase.IdentityVerifiedBy == "" {
		t.Fatalf("verify case=%v err=%v", verifiedCase, err)
	}
	results, err := service.SearchCatalogRequestsForPrivacy(ctx, search)
	if err != nil || len(results.Msg.Requests) != 1 || results.Msg.Requests[0].Id != requestID {
		t.Fatalf("exact contact search=%v err=%v", results, err)
	}
	search.Msg.Contact = "direitos@example.test "
	spacedResults, err := service.SearchCatalogRequestsForPrivacy(ctx, search)
	if err != nil || len(spacedResults.Msg.Requests) != 0 {
		t.Fatalf("contact search must be exact: results=%v err=%v", spacedResults, err)
	}
	search.Msg.Contact = "expired-rights@example.test"
	expiredResults, err := service.SearchCatalogRequestsForPrivacy(ctx, search)
	if err != nil || len(expiredResults.Msg.Requests) != 0 {
		t.Fatalf("expired contact search=%v err=%v", expiredResults, err)
	}
	var expiredName, expiredContact *string
	var expiredFingerprint []byte
	if err := db.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT customer_name,contact,request_fingerprint FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, expiredID).Scan(&expiredName, &expiredContact, &expiredFingerprint)
	}); err != nil || expiredName != nil || expiredContact != nil || expiredFingerprint != nil {
		t.Fatalf("expired contact data not removed: name=%v contact=%v fingerprint=%v err=%v", expiredName, expiredContact, expiredFingerprint, err)
	}
	foreignExport := connect.NewRequest(&stockv1.ExportCatalogRequestsForPrivacyRequest{CaseId: caseID, RequestIds: []string{foreignRequestID}})
	foreignExport.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	if _, err := service.ExportCatalogRequestsForPrivacy(ctx, foreignExport); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("foreign export error=%v", err)
	}
	correction := connect.NewRequest(&stockv1.CorrectCatalogRequestPersonalDataRequest{CaseId: caseID, RequestId: requestID, CustomerName: "Titular corrigido", Contact: "corrigido@example.test"})
	correction.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	corrected, err := service.CorrectCatalogRequestPersonalData(ctx, correction)
	if err != nil || corrected.Msg.Request.CustomerName != "Titular corrigido" || corrected.Msg.Request.Contact != "corrigido@example.test" {
		t.Fatalf("correction=%v err=%v", corrected, err)
	}
	var fingerprint []byte
	if err := db.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT request_fingerprint FROM catalog_requests WHERE tenant_id=$1 AND id=$2`, tenantID, requestID).Scan(&fingerprint)
	}); err != nil || fingerprint != nil {
		t.Fatalf("correction retained derived fingerprint=%x err=%v", fingerprint, err)
	}
	exportReq := connect.NewRequest(&stockv1.ExportCatalogRequestsForPrivacyRequest{CaseId: caseID, RequestIds: []string{requestID}})
	exportReq.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	exported, err := service.ExportCatalogRequestsForPrivacy(ctx, exportReq)
	if err != nil || len(exported.Msg.JsonContent) == 0 || !strings.Contains(string(exported.Msg.JsonContent), "corrigido@example.test") || strings.Contains(string(exported.Msg.JsonContent), "internal-only note") {
		t.Fatalf("export=%v err=%v", exported, err)
	}
	anonymize := connect.NewRequest(&stockv1.AnonymizeCatalogRequestPersonalDataRequest{CaseId: caseID, RequestId: requestID})
	anonymize.Header().Set("Cookie", "__Host-pure-erp-session="+tokens["admin"])
	redacted, err := service.AnonymizeCatalogRequestPersonalData(ctx, anonymize)
	if err != nil || redacted.Msg.Request.CustomerName != "" || redacted.Msg.Request.Contact != "" || !redacted.Msg.Request.PersonalDataExpired {
		t.Fatalf("anonymize=%v err=%v", redacted, err)
	}
	if _, err := service.AnonymizeCatalogRequestPersonalData(ctx, anonymize); err != nil {
		t.Fatalf("idempotent anonymize: %v", err)
	}
	if err := db.WithTenant(ctx, tenant.ID(tenantID), func(tx pgx.Tx) error {
		var audit string
		if err := tx.QueryRow(ctx, `SELECT string_agg(action||' '||metadata_minimal::STRING,' ') FROM audit_events WHERE tenant_id=$1 AND entity_type='privacy_case' AND entity_id=$2`, tenantID, caseID).Scan(&audit); err != nil {
			return err
		}
		if strings.Contains(audit, "direitos@example.test") || strings.Contains(audit, "corrigido@example.test") || strings.Contains(audit, "Titular corrigido") {
			return errors.New("privacy audit contains subject personal data")
		}
		var stillThere bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM catalog_requests WHERE tenant_id=$1 AND id=$2 AND customer_name IS NULL AND contact IS NULL AND request_fingerprint IS NULL AND personal_data_expired_at IS NOT NULL)`, tenantID, requestID).Scan(&stillThere); err != nil {
			return err
		}
		if !stillThere {
			return errors.New("anonymization did not remove personal fields")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func fixtureProductPtr(id, primary string, a, b *string) *string {
	if id == primary {
		return a
	}
	return b
}

func withMigratorTenant(ctx context.Context, pool *pgxpool.Pool, id string, fn func(pgx.Tx) error) error {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL application_name = 'estoque."+id+"'"); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func cleanupCatalogRequestFixtures(t *testing.T, pool *pgxpool.Pool, ctx context.Context, tenants, users []string) {
	t.Helper()
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, id := range tenants {
		if id == "" {
			continue
		}
		err := withMigratorTenant(cleanupCtx, pool, id, func(tx pgx.Tx) error {
			if _, err := tx.Exec(cleanupCtx, `DELETE FROM auth_sessions WHERE tenant_id=$1`, id); err != nil {
				return err
			}
			for _, table := range []string{"privacy_case_catalog_requests", "privacy_cases", "catalog_requests", "audit_events", "stock_balances", "products", "stock_locations", "company_settings", "tenant_membership_roles", "tenant_memberships"} {
				if _, err := tx.Exec(cleanupCtx, "DELETE FROM "+table+" WHERE tenant_id=$1", id); err != nil {
					return err
				}
			}
			_, err := tx.Exec(cleanupCtx, `DELETE FROM tenants WHERE id=$1`, id)
			return err
		})
		if err != nil {
			t.Errorf("cleanup tenant %s: %v", id, err)
		}
	}
	for _, id := range users {
		if id != "" {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM auth_sessions WHERE user_id=$1`, id); err != nil {
				t.Errorf("cleanup sessions: %v", err)
			}
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id=$1`, id); err != nil {
				t.Errorf("cleanup user: %v", err)
			}
		}
	}
}

func servePublicCatalog(t *testing.T, s *PublicService, slug string) PublicCatalog {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/public/catalog/"+slug, nil)
	req.SetPathValue("slug", slug)
	response := httptest.NewRecorder()
	s.ServeCatalog(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("catalog status=%d body=%s", response.Code, response.Body.String())
	}
	var catalog PublicCatalog
	if err := json.Unmarshal(response.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func postPublicCatalogRequest(s *PublicService, slug, productID, key, remote, version string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(publicCatalogRequestInput{ProductID: productID, Quantity: 1, CustomerName: "Cliente Teste", Contact: "cliente@example.test", NoticeVersion: version})
	req := httptest.NewRequest(http.MethodPost, "/public/catalog/"+slug+"/requests", strings.NewReader(string(body)))
	req.SetPathValue("slug", slug)
	req.RemoteAddr = remote
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	response := httptest.NewRecorder()
	s.SubmitCatalogRequest(response, req)
	return response
}
