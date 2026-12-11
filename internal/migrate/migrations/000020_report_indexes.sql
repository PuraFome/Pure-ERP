CREATE INDEX sales_tenant_created_idx ON sales (tenant_id, created_at DESC, id);
CREATE INDEX payment_records_tenant_created_idx ON payment_records (tenant_id, created_at DESC, direction, method);
