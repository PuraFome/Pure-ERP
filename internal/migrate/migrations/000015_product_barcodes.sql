ALTER TABLE products ADD COLUMN barcode STRING NULL;
ALTER TABLE products ADD CONSTRAINT products_barcode_length CHECK (barcode IS NULL OR length(barcode) BETWEEN 1 AND 120);
CREATE UNIQUE INDEX products_barcode_unique ON products (tenant_id, lower(barcode)) WHERE barcode IS NOT NULL;
