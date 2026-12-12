package catalog

import (
	"strings"
	"testing"
)

const csvImportHeader = "sku,name,description,category,price,initial_quantity,low_stock_threshold,barcode,content_locale"
const csvImportFiscalHeader = "sku,name,description,category,price,initial_quantity,low_stock_threshold,barcode,content_locale,ncm,cfop,tax_code,tax_origin,pis_tax_situation_code,cofins_tax_situation_code"

func TestParseCatalogCSVValidRows(t *testing.T) {
	content := "\uFEFF" + csvImportHeader + "\r\nSKU-1, Café ,Torra média,Bebidas,18.9,7,2,001234,pt-BR\r\nSKU-2,Chá,,,0,0,,,\r\n"
	const categoryID = "550e8400-e29b-41d4-a716-446655440000"
	plan := parseCatalogCSV(content, "BRL", "pt-BR", map[string]string{"bebidas": categoryID}, nil, nil)
	if len(plan.issues) != 0 || plan.rowCount != 2 || len(plan.products) != 2 {
		t.Fatalf("plan = %#v", plan)
	}
	first := plan.products[0]
	if first.fields.sku != "SKU-1" || first.fields.name != "Café" || first.fields.categoryID != categoryID || first.price != "18.90" || first.initialQuantity != 7 || first.fields.lowStockThreshold == nil || *first.fields.lowStockThreshold != 2 || first.fields.barcode != "001234" {
		t.Fatalf("first product = %#v", first)
	}
	second := plan.products[1]
	if second.price != "0.00" || second.initialQuantity != 0 || second.fields.locale != "pt-BR" || second.fields.lowStockThreshold != nil {
		t.Fatalf("second product = %#v", second)
	}
}

func TestParseCatalogCSVRejectsWholeBatchForInvalidValuesAndDuplicates(t *testing.T) {
	content := csvImportHeader + "\nSKU-1,Produto A,,,1.00,1,,,pt-BR\nsku-1,Produto duplicado,,,1,2,,,pt-BR\nSKU-3,Produto C, ,Categoria ausente,1.001,-1,-1,ABC,xx-XX\n"
	plan := parseCatalogCSV(content, "BRL", "pt-BR", nil, map[string]bool{"sku-1": true}, map[string]bool{"OLD": true})
	if len(plan.products) != 0 || plan.rowCount != 3 {
		t.Fatalf("invalid batch must have no committable rows: %#v", plan)
	}
	codes := make(map[string]bool)
	for _, issue := range plan.issues {
		codes[issue.code] = true
	}
	for _, code := range []string{"existing_sku", "duplicate_sku", "category", "price", "quantity", "threshold", "locale"} {
		if !codes[code] {
			t.Errorf("missing issue %q in %#v", code, plan.issues)
		}
	}
}

func TestParseCatalogCSVAcceptsOptionalFiscalColumnsAndValidatesThem(t *testing.T) {
	content := csvImportFiscalHeader + "\nSKU-FISCAL,Café,,,18.90,1,,,,01234567,0102,060,0,01,49\n"
	plan := parseCatalogCSV(content, "BRL", "pt-BR", nil, nil, nil)
	if len(plan.issues) != 0 || len(plan.products) != 1 {
		t.Fatalf("valid fiscal import plan = %#v", plan)
	}
	product := plan.products[0]
	if product.fields.ncm != "01234567" || product.fields.cfop != "0102" || product.fields.taxCode != "060" || product.fields.taxOrigin == nil || *product.fields.taxOrigin != 0 || product.fields.pisTaxCode != "01" || product.fields.cofinsTaxCode != "49" {
		t.Fatalf("imported classification = %#v", product.fields)
	}

	invalid := csvImportFiscalHeader + "\nSKU-BAD,Produto,,,1,1,,,,1234,10A2,6A,9,1,ABC\n"
	invalidPlan := parseCatalogCSV(invalid, "BRL", "pt-BR", nil, nil, nil)
	if len(invalidPlan.products) != 0 {
		t.Fatalf("invalid classifications must not be importable: %#v", invalidPlan)
	}
	columns := make(map[string]bool)
	for _, issue := range invalidPlan.issues {
		columns[issue.column] = true
	}
	for _, column := range []string{"ncm", "cfop", "tax_code", "tax_origin", "pis_tax_situation_code", "cofins_tax_situation_code"} {
		if !columns[column] {
			t.Errorf("missing classification issue for column %q: %#v", column, invalidPlan.issues)
		}
	}
}

func TestParseCatalogCSVRejectsUnexpectedHeaderRowWidthAndEmptyFiles(t *testing.T) {
	cases := []struct {
		name    string
		content string
		code    string
	}{
		{name: "header", content: "sku,name\n", code: "header"},
		{name: "row width", content: csvImportHeader + "\nSKU-1,Produto\n", code: "row"},
		{name: "empty file", content: "", code: "file"},
		{name: "empty dataset", content: csvImportHeader + "\n", code: "file"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			plan := parseCatalogCSV(testCase.content, "BRL", "pt-BR", nil, nil, nil)
			if len(plan.products) != 0 || len(plan.issues) == 0 || plan.issues[0].code != testCase.code {
				t.Fatalf("plan = %#v", plan)
			}
		})
	}
}

func TestCSVPriceUsesExactCurrencyScale(t *testing.T) {
	for _, testCase := range []struct {
		value, currency, want string
		valid                 bool
	}{
		{value: "0", currency: "BRL", want: "0.00", valid: true},
		{value: "12.3", currency: "BRL", want: "12.30", valid: true},
		{value: "12.345", currency: "BRL", valid: false},
		{value: "12,34", currency: "BRL", valid: false},
		{value: "12.00", currency: "JPY", valid: false},
		{value: "12", currency: "JPY", want: "12", valid: true},
	} {
		got, err := csvMoneyToDecimal(testCase.value, testCase.currency)
		if (err == nil) != testCase.valid || err == nil && got != testCase.want {
			t.Errorf("csvMoneyToDecimal(%q, %q) = %q, %v", testCase.value, testCase.currency, got, err)
		}
	}
}

func TestParseCatalogCSVEnforcesSizeAndRowLimits(t *testing.T) {
	oversized := strings.Repeat("x", maxCatalogCSVBytes+1)
	if plan := parseCatalogCSV(oversized, "BRL", "pt-BR", nil, nil, nil); len(plan.products) != 0 || len(plan.issues) == 0 || plan.issues[0].code != "file" {
		t.Fatalf("oversized file plan = %#v", plan)
	}

	var content strings.Builder
	content.WriteString(csvImportHeader + "\n")
	for range maxCatalogCSVRows + 1 {
		content.WriteString("SKU,Produto,,,1.00,0,,,pt-BR\n")
	}
	plan := parseCatalogCSV(content.String(), "BRL", "pt-BR", nil, nil, nil)
	if len(plan.issues) == 0 || plan.issues[len(plan.issues)-1].code != "file" {
		t.Fatalf("row limit was not reported: %#v", plan)
	}
}
