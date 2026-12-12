package fiscal

import "testing"

func TestIsValidCNPJ(t *testing.T) {
	for _, value := range []string{"12ABC34501DE35", "11222333000181"} {
		if !IsValidCNPJ(value) {
			t.Errorf("IsValidCNPJ(%q) = false, want true", value)
		}
	}
	for _, value := range []string{
		"12ABC34501DE34", // wrong official example DV
		"12ABC34501DE3A", // check digits must stay numeric
		"12ABC34501DE3",  // wrong length
		"AAAAAAAAAAAA00", // repeated base
		"12abc34501de35", // normalize at the call site, not in the validator
	} {
		if IsValidCNPJ(value) {
			t.Errorf("IsValidCNPJ(%q) = true, want false", value)
		}
	}
}
