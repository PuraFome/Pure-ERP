ALTER TABLE stock_locations NO FORCE ROW LEVEL SECURITY;
INSERT INTO stock_locations (tenant_id)
SELECT id FROM tenants
ON CONFLICT (tenant_id) DO NOTHING;
ALTER TABLE stock_locations FORCE ROW LEVEL SECURITY;
