ALTER TABLE sale_items
  ADD COLUMN ncm_code STRING NULL,
  ADD COLUMN cfop_code STRING NULL,
  ADD COLUMN tax_situation_code STRING NULL,
  ADD COLUMN tax_origin INT4 NULL,
  ADD COLUMN pis_tax_situation_code STRING NULL,
  ADD COLUMN cofins_tax_situation_code STRING NULL;
