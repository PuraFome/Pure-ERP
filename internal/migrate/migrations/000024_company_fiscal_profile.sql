ALTER TABLE company_settings
  ADD COLUMN tax_id STRING NULL,
  ADD COLUMN state_registration STRING NULL,
  ADD COLUMN tax_regime STRING NULL,
  ADD COLUMN address_street STRING NULL,
  ADD COLUMN address_number STRING NULL,
  ADD COLUMN address_complement STRING NULL,
  ADD COLUMN address_district STRING NULL,
  ADD COLUMN address_city STRING NULL,
  ADD COLUMN municipality_code STRING NULL,
  ADD COLUMN postal_code STRING NULL,
  ADD COLUMN fiscal_state STRING NULL,
  ADD COLUMN nfce_series STRING NULL,
  ADD COLUMN nfce_environment INT4 NULL;

ALTER TABLE company_settings
  ADD CONSTRAINT company_settings_tax_regime_check CHECK (tax_regime IS NULL OR tax_regime IN ('1', '2', '3')),
  ADD CONSTRAINT company_settings_nfce_series_check CHECK (nfce_series IS NULL OR nfce_series ~ '^[0-9]{1,3}$'),
  ADD CONSTRAINT company_settings_nfce_environment_check CHECK (nfce_environment IS NULL OR nfce_environment IN (1, 2));
