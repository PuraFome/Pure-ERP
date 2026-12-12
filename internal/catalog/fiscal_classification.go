package catalog

import (
	"regexp"
	"strings"
)

var (
	ncmCodePattern          = regexp.MustCompile(`^[0-9]{8}$`)
	cfopCodePattern         = regexp.MustCompile(`^[0-9]{4}$`)
	taxSituationCodePattern = regexp.MustCompile(`^[0-9]{2,3}$`)
	taxCodePattern          = regexp.MustCompile(`^[0-9]{2}$`)
)

type fiscalProductClassification struct {
	ncm, cfop, taxCode, pisTaxCode, cofinsTaxCode string
	taxOrigin                                     *int32
}

func validateFiscalProductClassification(ncm, cfop, taxCode, pisTaxCode, cofinsTaxCode string, taxOrigin *int32) (fiscalProductClassification, error) {
	classification := fiscalProductClassification{
		ncm: strings.TrimSpace(ncm), cfop: strings.TrimSpace(cfop), taxCode: strings.TrimSpace(taxCode),
		pisTaxCode: strings.TrimSpace(pisTaxCode), cofinsTaxCode: strings.TrimSpace(cofinsTaxCode), taxOrigin: taxOrigin,
	}
	if classification.ncm != "" && !ncmCodePattern.MatchString(classification.ncm) {
		return fiscalProductClassification{}, invalidArgument("NCM deve ter 8 dígitos")
	}
	if classification.cfop != "" && !cfopCodePattern.MatchString(classification.cfop) {
		return fiscalProductClassification{}, invalidArgument("CFOP deve ter 4 dígitos")
	}
	if classification.taxCode != "" && !taxSituationCodePattern.MatchString(classification.taxCode) {
		return fiscalProductClassification{}, invalidArgument("CST/CSOSN deve ter 2 ou 3 dígitos")
	}
	if classification.pisTaxCode != "" && !taxCodePattern.MatchString(classification.pisTaxCode) {
		return fiscalProductClassification{}, invalidArgument("CST do PIS deve ter 2 dígitos")
	}
	if classification.cofinsTaxCode != "" && !taxCodePattern.MatchString(classification.cofinsTaxCode) {
		return fiscalProductClassification{}, invalidArgument("CST do COFINS deve ter 2 dígitos")
	}
	if taxOrigin != nil && (*taxOrigin < 0 || *taxOrigin > 8) {
		return fiscalProductClassification{}, invalidArgument("origem tributária deve estar entre 0 e 8")
	}
	return classification, nil
}
