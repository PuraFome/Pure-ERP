package sp

import (
	"errors"
	"testing"
)

func TestOnlineQRCodeURL(t *testing.T) {
	got, err := OnlineQRCodeURL("https://homologacao.sefaz.sp.gov.br/nfce/qrcode", "35261212345678000199650010000000011000000010", 2)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://homologacao.sefaz.sp.gov.br/nfce/qrcode?p=35261212345678000199650010000000011000000010|3|2"
	if got != want {
		t.Fatalf("OnlineQRCodeURL()=%q, want %q", got, want)
	}
}

func TestOnlineQRCodeURLSupportsAlphanumericCNPJInAccessKey(t *testing.T) {
	key := "35261212ABCDEF000199650010000000011000000010"
	got, err := OnlineQRCodeURL("https://sefaz.sp.gov.br/nfce/qrcode", key, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://sefaz.sp.gov.br/nfce/qrcode?p=" + key + "|3|2"
	if got != want {
		t.Fatalf("OnlineQRCodeURL()=%q, want %q", got, want)
	}
}

func TestOnlineQRCodeURLRejectsInvalidInputs(t *testing.T) {
	for _, test := range []struct {
		name, base, key string
		environment     int
	}{
		{name: "http endpoint", base: "http://sefaz.sp.gov.br/qrcode", key: "35261212345678000199650010000000011000000010", environment: 2},
		{name: "url query injection", base: "https://sefaz.sp.gov.br/qrcode?tenant=other", key: "35261212345678000199650010000000011000000010", environment: 2},
		{name: "wrong key length", base: "https://sefaz.sp.gov.br/qrcode", key: "123", environment: 2},
		{name: "lowercase CNPJ", base: "https://sefaz.sp.gov.br/qrcode", key: "35261212abcdef000199650010000000011000000010", environment: 2},
		{name: "letter outside CNPJ", base: "https://sefaz.sp.gov.br/qrcode", key: "352A121212345678000199650010000000011000000010", environment: 2},
		{name: "invalid environment", base: "https://sefaz.sp.gov.br/qrcode", key: "35261212345678000199650010000000011000000010", environment: 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := OnlineQRCodeURL(test.base, test.key, test.environment); !errors.Is(err, ErrInvalidQRCodeInput) {
				t.Fatalf("error=%v, want ErrInvalidQRCodeInput", err)
			}
		})
	}
}
