package catalog

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"

	"connectrpc.com/connect"
	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
	"github.com/PuraFome/Pure-ERP/internal/auth"
	"github.com/PuraFome/Pure-ERP/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Service) PreviewCatalogCsvImport(ctx context.Context, req *connect.Request[stockv1.PreviewCatalogCsvImportRequest]) (*connect.Response[stockv1.PreviewCatalogCsvImportResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	var plan csvImportPlan
	err = s.tenantDB.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		plan = csvImportPlan{}
		var err error
		plan, err = prepareCatalogCSVImport(ctx, tx, principal.TenantID, req.Msg.GetCsvContent())
		return err
	})
	if err != nil {
		return nil, apiError(err)
	}
	response := &stockv1.PreviewCatalogCsvImportResponse{
		RowCount: plan.rowCount, ValidRowCount: int32(len(plan.products)),
		Issues: make([]*stockv1.CsvImportIssue, 0, len(plan.issues)),
	}
	for _, issue := range plan.issues {
		response.Issues = append(response.Issues, &stockv1.CsvImportIssue{LineNumber: issue.line, ColumnName: issue.column, IssueCode: issue.code})
	}
	return connect.NewResponse(response), nil
}

func (s *Service) CommitCatalogCsvImport(ctx context.Context, req *connect.Request[stockv1.CommitCatalogCsvImportRequest]) (*connect.Response[stockv1.CommitCatalogCsvImportResponse], error) {
	principal, err := s.authenticate(ctx, req.Header(), "admin")
	if err != nil {
		return nil, err
	}
	key, err := tenant.ParseID(req.Msg.GetIdempotencyKey())
	if err != nil {
		return nil, invalidArgument("chave de idempotência inválida")
	}
	response, err := commitCatalogCSVImport(ctx, s.tenantDB, principal, key, req.Msg.GetCsvContent())
	if err != nil {
		return nil, apiError(err)
	}
	return response, nil
}

func commitCatalogCSVImport(ctx context.Context, database *tenant.DB, principal auth.Principal, key tenant.ID, content string) (*connect.Response[stockv1.CommitCatalogCsvImportResponse], error) {
	fingerprint := sha256.Sum256([]byte(content))
	var response *stockv1.CommitCatalogCsvImportResponse
	err := database.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		response = nil
		var priorID string
		var priorFingerprint []byte
		var priorProducts, priorMovements int32
		priorErr := tx.QueryRow(ctx, `SELECT id::STRING, request_fingerprint, product_count, opening_movement_count FROM catalog_csv_imports WHERE tenant_id=$1 AND idempotency_key=$2`, string(principal.TenantID), string(key)).Scan(&priorID, &priorFingerprint, &priorProducts, &priorMovements)
		if priorErr == nil {
			if !equalFingerprint(priorFingerprint, fingerprint[:]) {
				return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada por outro arquivo"))
			}
			response = &stockv1.CommitCatalogCsvImportResponse{ImportId: priorID, ProductCount: priorProducts, OpeningMovementCount: priorMovements, Replayed: true}
			return nil
		}
		if !errors.Is(priorErr, pgx.ErrNoRows) {
			return priorErr
		}

		plan, err := prepareCatalogCSVImport(ctx, tx, principal.TenantID, content)
		if err != nil {
			return err
		}
		if len(plan.issues) != 0 || len(plan.products) == 0 {
			return connect.NewError(connect.CodeInvalidArgument, errors.New("arquivo CSV inválido; consulte a prévia antes de confirmar"))
		}

		openingMovements := int32(0)
		for _, product := range plan.products {
			if product.initialQuantity > 0 {
				openingMovements++
			}
		}
		var importID string
		if err := tx.QueryRow(ctx, `INSERT INTO catalog_csv_imports (tenant_id, idempotency_key, request_fingerprint, product_count, opening_movement_count, actor_user_id) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::STRING`, string(principal.TenantID), string(key), fingerprint[:], len(plan.products), openingMovements, principal.UserID).Scan(&importID); err != nil {
			return err
		}
		var locationID string
		if err := tx.QueryRow(ctx, `SELECT id::STRING FROM stock_locations WHERE tenant_id=$1`, string(principal.TenantID)).Scan(&locationID); err != nil {
			return err
		}
		for _, product := range plan.products {
			var productID string
			if err := tx.QueryRow(ctx, `INSERT INTO products (tenant_id,id,sku,barcode,name,description,content_locale,category_id,sale_price,low_stock_threshold,public_visible,ncm_code,cfop_code,tax_situation_code,tax_origin,pis_tax_situation_code,cofins_tax_situation_code) VALUES ($1,gen_random_uuid(),$2,NULLIF($3,''),$4,$5,$6,NULLIF($7,'')::UUID,$8::DECIMAL,$9,false,NULLIF($10,''),NULLIF($11,''),NULLIF($12,''),$13,NULLIF($14,''),NULLIF($15,'')) RETURNING id::STRING`, string(principal.TenantID), product.fields.sku, product.fields.barcode, product.fields.name, product.fields.description, product.fields.locale, product.fields.categoryID, product.price, product.fields.lowStockThreshold, product.fields.ncm, product.fields.cfop, product.fields.taxCode, product.fields.taxOrigin, product.fields.pisTaxCode, product.fields.cofinsTaxCode).Scan(&productID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO stock_balances (tenant_id,location_id,product_id,quantity) VALUES ($1,$2,$3,$4)`, string(principal.TenantID), locationID, productID, product.initialQuantity); err != nil {
				return err
			}
			if err := writeAudit(ctx, tx, principal, "product", productID, "product.create"); err != nil {
				return err
			}
			if product.initialQuantity > 0 {
				var movementID string
				if err := tx.QueryRow(ctx, `INSERT INTO stock_movements (tenant_id,location_id,product_id,movement_type,quantity_delta,reason,source_reference,idempotency_key,actor_user_id) VALUES ($1,$2,$3,'opening_balance',$4,'saldo de abertura por importação CSV',$5,gen_random_uuid(),$6) RETURNING id::STRING`, string(principal.TenantID), locationID, productID, product.initialQuantity, importID, principal.UserID).Scan(&movementID); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'stock_movement',$3,'stock.movement.record',gen_random_uuid()::STRING,jsonb_build_object('type','opening_balance','quantity_delta',$4::INT8,'source','csv_import'))`, string(principal.TenantID), principal.UserID, movementID, product.initialQuantity); err != nil {
					return err
				}
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO audit_events (tenant_id,id,actor_type,actor_user_id,entity_type,entity_id,action,correlation_id,metadata_minimal) VALUES ($1,gen_random_uuid(),'user',$2,'catalog_csv_import',$3,'catalog.csv_import',gen_random_uuid()::STRING,jsonb_build_object('product_count',$4::INT8,'opening_movement_count',$5::INT8))`, string(principal.TenantID), principal.UserID, importID, len(plan.products), openingMovements); err != nil {
			return err
		}
		response = &stockv1.CommitCatalogCsvImportResponse{ImportId: importID, ProductCount: int32(len(plan.products)), OpeningMovementCount: openingMovements}
		return nil
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "catalog_csv_imports") {
			return replayCatalogCSVImport(ctx, database, principal, key, fingerprint[:])
		}
		return nil, err
	}
	return connect.NewResponse(response), nil
}

func replayCatalogCSVImport(ctx context.Context, database *tenant.DB, principal auth.Principal, key tenant.ID, fingerprint []byte) (*connect.Response[stockv1.CommitCatalogCsvImportResponse], error) {
	var response *stockv1.CommitCatalogCsvImportResponse
	err := database.WithTenant(ctx, principal.TenantID, func(tx pgx.Tx) error {
		var id string
		var priorFingerprint []byte
		var products, movements int32
		if err := tx.QueryRow(ctx, `SELECT id::STRING,request_fingerprint,product_count,opening_movement_count FROM catalog_csv_imports WHERE tenant_id=$1 AND idempotency_key=$2`, string(principal.TenantID), string(key)).Scan(&id, &priorFingerprint, &products, &movements); err != nil {
			return err
		}
		if !equalFingerprint(priorFingerprint, fingerprint) {
			return connect.NewError(connect.CodeAlreadyExists, errors.New("chave de idempotência já usada por outro arquivo"))
		}
		response = &stockv1.CommitCatalogCsvImportResponse{ImportId: id, ProductCount: products, OpeningMovementCount: movements, Replayed: true}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(response), nil
}

func prepareCatalogCSVImport(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, content string) (csvImportPlan, error) {
	currency, locale, err := companySettings(ctx, tx, tenantID)
	if err != nil {
		return csvImportPlan{}, err
	}
	categories := make(map[string]string)
	ambiguousCategories := make(map[string]bool)
	rows, err := tx.Query(ctx, `SELECT id::STRING,lower(name) FROM categories WHERE tenant_id=$1 AND active`, string(tenantID))
	if err != nil {
		return csvImportPlan{}, err
	}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return csvImportPlan{}, err
		}
		if _, exists := categories[name]; exists {
			delete(categories, name)
			ambiguousCategories[name] = true
		} else if !ambiguousCategories[name] {
			categories[name] = id
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return csvImportPlan{}, err
	}
	rows.Close()

	existingSKUs, existingBarcodes := make(map[string]bool), make(map[string]bool)
	rows, err = tx.Query(ctx, `SELECT lower(sku),upper(COALESCE(barcode,'')) FROM products WHERE tenant_id=$1`, string(tenantID))
	if err != nil {
		return csvImportPlan{}, err
	}
	for rows.Next() {
		var sku, barcode string
		if err := rows.Scan(&sku, &barcode); err != nil {
			rows.Close()
			return csvImportPlan{}, err
		}
		existingSKUs[sku] = true
		if barcode != "" {
			existingBarcodes[barcode] = true
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return csvImportPlan{}, err
	}
	rows.Close()
	plan := parseCatalogCSV(content, currency, locale, categories, existingSKUs, existingBarcodes)
	return plan, nil
}

func equalFingerprint(left, right []byte) bool {
	if len(left) != len(right) {
		return false
	}
	var difference byte
	for index := range left {
		difference |= left[index] ^ right[index]
	}
	return difference == 0
}
