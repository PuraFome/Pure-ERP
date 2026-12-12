package sp

import (
	"errors"
	"fmt"
	"testing"
)

func TestOnlineQRCodeURL(t *testing.T) {
	key := "35260712345678000195650010000000011000000017"
	got, err := OnlineQRCodeURL("https://homologacao.sefaz.sp.gov.br/nfce/qrcode", key, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://homologacao.sefaz.sp.gov.br/nfce/qrcode?p=" + key + "|3|2"
	if got != want {
		t.Fatalf("OnlineQRCodeURL()=%q, want %q", got, want)
	}
}

func TestOnlineQRCodeURLSupportsAlphanumericCNPJInAccessKey(t *testing.T) {
	key := "35260712ABC34501DE35650010000000011000000017"
	got, err := OnlineQRCodeURL("https://sefaz.sp.gov.br/nfce/qrcode", key, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://sefaz.sp.gov.br/nfce/qrcode?p=" + key + "|3|2"
	if got != want {
		t.Fatalf("OnlineQRCodeURL()=%q, want %q", got, want)
	}
}

func TestIsValidAccessKeyChecksCNPJAndCheckDigit(t *testing.T) {
	for _, key := range []string{
		"43150108287693000157651010000000971000001251", // official numeric key vector
		"35261212ABC34501DE35650010000000011000000011", // alphanumeric key, DV 1
		"35261212ABC34501DE35650010000000011000000020", // alphanumeric key, DV 0
		"35260712ABC34501DE35650010000000011000000017",
		"35260712345678000195650010000000011000000017",
	} {
		if !IsValidAccessKey(key) {
			t.Errorf("IsValidAccessKey(%q) = false, want true", key)
		}
	}
	for _, key := range []string{
		"35260712ABC34501DE35650010000000011000000018", // wrong access-key DV
		testAccessKey("12ABC34501DE34", 1),             // valid key DV but invalid embedded CNPJ DV
	} {
		if IsValidAccessKey(key) {
			t.Errorf("IsValidAccessKey(%q) = true, want false", key)
		}
	}
}

func TestOnlineQRCodeURLRejectsInvalidInputs(t *testing.T) {
	for _, test := range []struct {
		name, base, key string
		environment     int
	}{
		{name: "http endpoint", base: "http://sefaz.sp.gov.br/qrcode", key: "35260712345678000195650010000000011000000017", environment: 2},
		{name: "url query injection", base: "https://sefaz.sp.gov.br/qrcode?tenant=other", key: "35260712345678000195650010000000011000000017", environment: 2},
		{name: "wrong key length", base: "https://sefaz.sp.gov.br/qrcode", key: "123", environment: 2},
		{name: "lowercase CNPJ", base: "https://sefaz.sp.gov.br/qrcode", key: "35260712abc34501DE35650010000000011000000017", environment: 2},
		{name: "letter outside CNPJ", base: "https://sefaz.sp.gov.br/qrcode", key: "3A260712ABC34501DE35650010000000011000000017", environment: 2},
		{name: "invalid environment", base: "https://sefaz.sp.gov.br/qrcode", key: "35260712345678000195650010000000011000000017", environment: 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := OnlineQRCodeURL(test.base, test.key, test.environment); !errors.Is(err, ErrInvalidQRCodeInput) {
				t.Fatalf("error=%v, want ErrInvalidQRCodeInput", err)
			}
		})
	}
}

func testAccessKey(cnpj string, number int) string {
	base := "352607" + cnpj + "65" + "001" + fmt.Sprintf("%09d", number) + "1" + "00000001"
	return base + string(accessKeyCheckDigit(base))
}
