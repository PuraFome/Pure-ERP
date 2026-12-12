ALTER TABLE company_settings
  ALTER COLUMN request_retention_days SET DEFAULT 90;

ALTER TABLE company_settings NO FORCE ROW LEVEL SECURITY;

UPDATE company_settings
SET request_retention_days = 90
WHERE request_retention_days IS NULL;

ALTER TABLE company_settings FORCE ROW LEVEL SECURITY;

ALTER TABLE catalog_requests NO FORCE ROW LEVEL SECURITY;

UPDATE catalog_requests
SET retention_until = created_at + (request_retention_days::INT8 * INTERVAL '1 day')
WHERE retention_until IS NULL;

ALTER TABLE catalog_requests
  DROP CONSTRAINT IF EXISTS check_status_retention_until;

ALTER TABLE catalog_requests
  ADD CONSTRAINT check_status_retention_until
  CHECK (status NOT IN ('closed', 'canceled') OR retention_until IS NOT NULL);

ALTER TABLE catalog_requests FORCE ROW LEVEL SECURITY;
