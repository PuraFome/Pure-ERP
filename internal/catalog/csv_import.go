package catalog

import (
	"encoding/csv"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"google.golang.org/genproto/googleapis/type/money"
)

const (
	maxCatalogCSVBytes = 2 * 1024 * 1024
	maxCatalogCSVRows  = 1000
)

var catalogCSVHeader = []string{"sku", "name", "description", "category", "price", "initial_quantity", "low_stock_threshold", "barcode", "content_locale"}
var catalogCSVFiscalHeader = append(append([]string(nil), catalogCSVHeader...), "ncm", "cfop", "tax_code", "tax_origin", "pis_tax_situation_code", "cofins_tax_situation_code")

type csvImportIssue struct {
	line   int32
	column string
	code   string
}

type csvImportProduct struct {
	fields          productFields
	price           string
	initialQuantity int64
}

type csvImportPlan struct {
	rowCount int32
	products []csvImportProduct
	issues   []csvImportIssue
}

func parseCatalogCSV(content, currency, defaultLocale string, categories map[string]string, existingSKUs, existingBarcodes map[string]bool) csvImportPlan {
	plan := csvImportPlan{products: make([]csvImportProduct, 0), issues: make([]csvImportIssue, 0)}
	if len(content) == 0 || len(content) > maxCatalogCSVBytes || !utf8.ValidString(content) {
		plan.issues = append(plan.issues, csvImportIssue{line: 1, column: "", code: "file"})
		return plan
	}
	content = strings.TrimPrefix(content, "\uFEFF")
	reader := csv.NewReader(strings.NewReader(content))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	reader.ReuseRecord = false

	header, err := reader.Read()
	if err != nil {
		plan.issues = append(plan.issues, csvImportIssue{line: 1, code: "header"})
		return plan
	}
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\uFEFF")
	}
	withFiscalColumns := equalCSVHeader(header, catalogCSVFiscalHeader)
	if !withFiscalColumns && !equalCSVHeader(header, catalogCSVHeader) {
		plan.issues = append(plan.issues, csvImportIssue{line: 1, code: "header"})
		return plan
	}

	seenSKUs := make(map[string]bool)
	seenBarcodes := make(map[string]bool)
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		line := int32(0)
		if err == nil && len(record) > 0 {
			lineNumber, _ := reader.FieldPos(0)
			line = int32(lineNumber)
		} else if parseErr, ok := err.(*csv.ParseError); ok {
			line = int32(parseErr.Line)
		}
		if err != nil {
			if line == 0 {
				line = plan.rowCount + 2
			}
			plan.rowCount++
			plan.issues = append(plan.issues, csvImportIssue{line: line, code: "row"})
			if parseErr, ok := err.(*csv.ParseError); ok && parseErr.Err != csv.ErrFieldCount {
				break
			}
			continue
		}
		plan.rowCount++
		if plan.rowCount > maxCatalogCSVRows {
			plan.issues = append(plan.issues, csvImportIssue{line: line, code: "file"})
			break
		}
		expectedColumns := len(catalogCSVHeader)
		if withFiscalColumns {
			expectedColumns = len(catalogCSVFiscalHeader)
		}
		if len(record) != expectedColumns {
			plan.issues = append(plan.issues, csvImportIssue{line: line, code: "row"})
			continue
		}

		rowIssues := make([]csvImportIssue, 0)
		value := func(index int) string { return strings.TrimSpace(record[index]) }
		sku, name, description := value(0), value(1), value(2)
		categoryName, priceText := value(3), value(4)
		quantityText, thresholdText := value(5), value(6)
		barcode, locale := value(7), value(8)
		var ncm, cfop, taxCode, taxOriginText, pisTaxCode, cofinsTaxCode string
		var taxOrigin *int32
		if withFiscalColumns {
			ncm, cfop, taxCode, taxOriginText, pisTaxCode, cofinsTaxCode = value(9), value(10), value(11), value(12), value(13), value(14)
			if taxOriginText != "" {
				parsed, parseErr := strconv.ParseInt(taxOriginText, 10, 32)
				if parseErr != nil || parsed < 0 || parsed > 8 {
					rowIssues = append(rowIssues, csvImportIssue{line: line, column: "tax_origin", code: "tax_classification"})
				} else {
					origin := int32(parsed)
					taxOrigin = &origin
				}
			}
		}
		if locale == "" {
			locale = defaultLocale
		}
		categoryID := ""
		if categoryName != "" {
			var ok bool
			categoryID, ok = categories[strings.ToLower(categoryName)]
			if !ok {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "category", code: "category"})
			}
		}
		fields, fieldsErr := productInput(sku, name, barcode, description, locale, categoryID, nil, "")
		if fieldsErr != nil {
			if sku == "" || utf8.RuneCountInString(sku) > 80 {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "sku", code: "sku"})
			}
			if name == "" || utf8.RuneCountInString(name) > 160 || utf8.RuneCountInString(description) > 5000 {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "name", code: "product"})
			}
			if utf8.RuneCountInString(barcode) > 120 || hasControlCharacters(barcode) {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "barcode", code: "barcode"})
			}
			if !validContentLocale(locale) {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "content_locale", code: "locale"})
			}
		}
		classification, classificationErr := validateFiscalProductClassification(ncm, cfop, taxCode, pisTaxCode, cofinsTaxCode, taxOrigin)
		if classificationErr != nil {
			for _, field := range []struct {
				column, value string
				pattern       *regexp.Regexp
			}{
				{"ncm", ncm, ncmCodePattern}, {"cfop", cfop, cfopCodePattern}, {"tax_code", taxCode, taxSituationCodePattern},
				{"pis_tax_situation_code", pisTaxCode, taxCodePattern}, {"cofins_tax_situation_code", cofinsTaxCode, taxCodePattern},
			} {
				if field.value != "" && !field.pattern.MatchString(field.value) {
					rowIssues = append(rowIssues, csvImportIssue{line: line, column: field.column, code: "tax_classification"})
				}
			}
		}
		if !validContentLocale(locale) {
			rowIssues = append(rowIssues, csvImportIssue{line: line, column: "content_locale", code: "locale"})
		}
		price, priceErr := csvMoneyToDecimal(priceText, currency)
		if priceErr != nil {
			rowIssues = append(rowIssues, csvImportIssue{line: line, column: "price", code: "price"})
		}
		quantity, quantityErr := parseCSVNonNegativeInt(quantityText)
		if quantityErr != nil {
			rowIssues = append(rowIssues, csvImportIssue{line: line, column: "initial_quantity", code: "quantity"})
		}
		var threshold *int64
		if thresholdText != "" {
			parsed, err := parseCSVNonNegativeInt(thresholdText)
			if err != nil {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "low_stock_threshold", code: "threshold"})
			} else {
				threshold = &parsed
			}
		}
		if fieldsErr == nil {
			if fields.sku == "" {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "sku", code: "sku"})
			}
			if seenSKUs[strings.ToLower(fields.sku)] {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "sku", code: "duplicate_sku"})
			} else if existingSKUs[strings.ToLower(fields.sku)] {
				rowIssues = append(rowIssues, csvImportIssue{line: line, column: "sku", code: "existing_sku"})
			}
			seenSKUs[strings.ToLower(fields.sku)] = true
			if fields.barcode != "" {
				if seenBarcodes[fields.barcode] {
					rowIssues = append(rowIssues, csvImportIssue{line: line, column: "barcode", code: "duplicate_barcode"})
				} else if existingBarcodes[fields.barcode] {
					rowIssues = append(rowIssues, csvImportIssue{line: line, column: "barcode", code: "existing_barcode"})
				}
				seenBarcodes[fields.barcode] = true
			}
			fields.lowStockThreshold = threshold
			if classificationErr == nil {
				fields.ncm = classification.ncm
				fields.cfop = classification.cfop
				fields.taxCode = classification.taxCode
				fields.taxOrigin = classification.taxOrigin
				fields.pisTaxCode = classification.pisTaxCode
				fields.cofinsTaxCode = classification.cofinsTaxCode
			}
		}
		if len(rowIssues) > 0 {
			plan.issues = append(plan.issues, rowIssues...)
			continue
		}
		plan.products = append(plan.products, csvImportProduct{fields: fields, price: price, initialQuantity: quantity})
	}
	if plan.rowCount == 0 && len(plan.issues) == 0 {
		plan.issues = append(plan.issues, csvImportIssue{line: 2, code: "file"})
	}
	return plan
}

func equalCSVHeader(header, expected []string) bool {
	if len(header) != len(expected) {
		return false
	}
	for index, name := range expected {
		if strings.TrimSpace(header[index]) != name {
			return false
		}
	}
	return true
}

func parseCSVNonNegativeInt(value string) (int64, error) {
	if value == "" {
		return 0, strconv.ErrSyntax
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 {
		return 0, strconv.ErrSyntax
	}
	return parsed, nil
}

func csvMoneyToDecimal(value, currency string) (string, error) {
	if value == "" || strings.Contains(value, ",") || strings.HasPrefix(value, "-") || strings.HasPrefix(value, "+") {
		return "", strconv.ErrSyntax
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return "", strconv.ErrSyntax
	}
	for _, char := range parts[0] {
		if char < '0' || char > '9' {
			return "", strconv.ErrSyntax
		}
	}
	units, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || units < 0 || units == math.MaxInt64 && len(parts) == 2 && strings.Trim(parts[1], "0") != "" {
		return "", strconv.ErrRange
	}
	scale, err := currencyScale(currency)
	if err != nil {
		return "", err
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
		if fraction == "" || len(fraction) > scale {
			return "", strconv.ErrSyntax
		}
		for _, char := range fraction {
			if char < '0' || char > '9' {
				return "", strconv.ErrSyntax
			}
		}
	}
	for len(fraction) < scale {
		fraction += "0"
	}
	nanos := int32(0)
	if fraction != "" {
		minor, err := strconv.ParseInt(fraction, 10, 32)
		if err != nil || minor < 0 {
			return "", strconv.ErrRange
		}
		factor := int32(1)
		for range 9 - scale {
			factor *= 10
		}
		nanos = int32(minor) * factor
	}
	return moneyToDecimal(&money.Money{CurrencyCode: currency, Units: units, Nanos: nanos}, currency)
}
