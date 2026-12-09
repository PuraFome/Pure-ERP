CREATE UNIQUE INDEX products_sku_casefold_unique ON products (tenant_id, lower(sku));
