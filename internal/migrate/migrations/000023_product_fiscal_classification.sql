ALTER TABLE products
  ADD COLUMN ncm_code STRING NULL,
  ADD COLUMN cfop_code STRING NULL,
  ADD COLUMN tax_situation_code STRING NULL,
  ADD COLUMN tax_origin INT4 NULL;

ALTER TABLE products
  ADD CONSTRAINT products_ncm_code_format CHECK (ncm_code IS NULL OR ncm_code ~ '^[0-9]{8}$'),
  ADD CONSTRAINT products_cfop_code_format CHECK (cfop_code IS NULL OR cfop_code ~ '^[0-9]{4}$'),
  ADD CONSTRAINT products_tax_situation_code_format CHECK (tax_situation_code IS NULL OR tax_situation_code ~ '^[0-9]{2,3}$'),
  ADD CONSTRAINT products_tax_origin_range CHECK (tax_origin IS NULL OR tax_origin BETWEEN 0 AND 8);
