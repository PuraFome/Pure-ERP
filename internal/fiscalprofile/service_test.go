package fiscalprofile

import (
	"testing"

	stockv1 "github.com/PuraFome/Pure-ERP/gen/go/stock/v1"
)

func TestValidateFiscalProfile(t *testing.T) {
	tests := []struct {
		name    string
		profile *stockv1.FiscalProfile
		wantErr bool
	}{
		{name: "empty profile stays incomplete", profile: &stockv1.FiscalProfile{}},
		{name: "normalizes and accepts official alphanumeric CNPJ vector", profile: &stockv1.FiscalProfile{TaxId: "12abc34501de35", State: " sp ", TaxRegime: "1", NfceSeries: "001", NfceEnvironment: int32ptr(2)}},
		{name: "rejects invalid alphanumeric CNPJ", profile: &stockv1.FiscalProfile{TaxId: "123"}, wantErr: true},
		{name: "rejects CNPJ with incorrect check digits", profile: &stockv1.FiscalProfile{TaxId: "12ABC34501DE34"}, wantErr: true},
		{name: "rejects unsupported CRT", profile: &stockv1.FiscalProfile{TaxRegime: "4"}, wantErr: true},
		{name: "rejects invalid CEP", profile: &stockv1.FiscalProfile{PostalCode: "123"}, wantErr: true},
		{name: "rejects invalid municipality code", profile: &stockv1.FiscalProfile{MunicipalityCode: "123"}, wantErr: true},
		{name: "rejects invalid series", profile: &stockv1.FiscalProfile{NfceSeries: "SERIE1"}, wantErr: true},
		{name: "rejects invalid environment", profile: &stockv1.FiscalProfile{NfceEnvironment: int32ptr(3)}, wantErr: true},
		{name: "rejects excessive field length", profile: &stockv1.FiscalProfile{AddressStreet: string(make([]byte, 121))}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := validate(test.profile)
			if (err != nil) != test.wantErr {
				t.Fatalf("validate() error = %v, wantErr %t", err, test.wantErr)
			}
			if err == nil && test.name == "normalizes and accepts official alphanumeric CNPJ vector" && (got.TaxId != "12ABC34501DE35" || got.State != "SP") {
				t.Fatalf("validate() did not normalize CNPJ/UF: %#v", got)
			}
		})
	}
}

func int32ptr(value int32) *int32 { return &value }
