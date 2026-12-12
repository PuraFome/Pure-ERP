ALTER TABLE company_settings
  ADD COLUMN request_retention_days INT8 NULL CHECK (request_retention_days BETWEEN 1 AND 3650);

CREATE TABLE catalog_requests (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  product_id UUID NOT NULL,
  quantity INT8 NOT NULL CHECK (quantity > 0),
  customer_name STRING NULL,
  contact STRING NULL,
  notice_version STRING NOT NULL,
  request_retention_days INT8 NOT NULL CHECK (request_retention_days BETWEEN 1 AND 3650),
  closed_at TIMESTAMPTZ NULL,
  retention_until TIMESTAMPTZ NULL,
  personal_data_expired_at TIMESTAMPTZ NULL,
  idempotency_key_hash BYTES NOT NULL,
  request_fingerprint BYTES NULL,
  status STRING NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_progress', 'closed', 'canceled')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key_hash),
  FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  CHECK ((customer_name IS NULL) = (contact IS NULL)),
  CHECK (personal_data_expired_at IS NULL OR (customer_name IS NULL AND contact IS NULL)),
  CHECK ((status IN ('closed','canceled')) = (closed_at IS NOT NULL)),
  CHECK ((status IN ('closed','canceled')) = (retention_until IS NOT NULL))
);

CREATE INDEX catalog_requests_queue_idx ON catalog_requests (tenant_id, status, created_at DESC, id);
CREATE INDEX catalog_requests_retention_idx ON catalog_requests (retention_until) STORING (tenant_id, id);

ALTER TABLE catalog_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE catalog_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY catalog_requests_isolation ON catalog_requests
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
GRANT SELECT, INSERT, UPDATE ON TABLE catalog_requests TO runtime;
