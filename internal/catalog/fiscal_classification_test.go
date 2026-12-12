package catalog

import "testing"

func TestValidateFiscalProductClassification(t *testing.T) {
	origin := int32(0)
	got, err := validateFiscalProductClassification(" 01234567 ", "0102", "060", "01", "49", &origin)
	if err != nil {
		t.Fatal(err)
	}
	if got.ncm != "01234567" || got.cfop != "0102" || got.taxCode != "060" || got.pisTaxCode != "01" || got.cofinsTaxCode != "49" || got.taxOrigin == nil || *got.taxOrigin != 0 {
		t.Fatalf("classification=%#v", got)
	}
	if _, err := validateFiscalProductClassification("", "", "", "", "", nil); err != nil {
		t.Fatalf("empty optional classification: %v", err)
	}
	for name, test := range map[string]struct {
		ncm, cfop, taxCode, pisTaxCode, cofinsTaxCode string
		origin                                        *int32
	}{
		"short NCM":          {ncm: "1234567"},
		"nondigit NCM":       {ncm: "1234567A"},
		"short CFOP":         {cfop: "102"},
		"nondigit CFOP":      {cfop: "10A2"},
		"invalid tax code":   {taxCode: "6A"},
		"tax code too long":  {taxCode: "1234"},
		"invalid PIS code":   {pisTaxCode: "0A"},
		"short COFINS code":  {cofinsTaxCode: "1"},
		"negative origin":    {origin: int32Pointer(-1)},
		"origin above range": {origin: int32Pointer(9)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := validateFiscalProductClassification(test.ncm, test.cfop, test.taxCode, test.pisTaxCode, test.cofinsTaxCode, test.origin); err == nil {
				t.Fatal("expected invalid classification")
			}
		})
	}
}

func int32Pointer(value int32) *int32 { return &value }
