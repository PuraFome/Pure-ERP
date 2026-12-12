ALTER TABLE products
  ADD COLUMN pis_tax_situation_code STRING NULL,
  ADD COLUMN cofins_tax_situation_code STRING NULL;

ALTER TABLE products
  ADD CONSTRAINT products_pis_tax_situation_code_format CHECK (pis_tax_situation_code IS NULL OR pis_tax_situation_code ~ '^[0-9]{2}$'),
  ADD CONSTRAINT products_cofins_tax_situation_code_format CHECK (cofins_tax_situation_code IS NULL OR cofins_tax_situation_code ~ '^[0-9]{2}$');
