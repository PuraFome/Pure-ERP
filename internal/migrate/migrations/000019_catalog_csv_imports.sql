CREATE TABLE catalog_csv_imports (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  idempotency_key UUID NOT NULL,
  request_fingerprint BYTES NOT NULL,
  product_count INT4 NOT NULL CHECK (product_count >= 0),
  opening_movement_count INT4 NOT NULL CHECK (opening_movement_count >= 0),
  actor_user_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  FOREIGN KEY (tenant_id, actor_user_id) REFERENCES tenant_memberships (tenant_id, user_id)
);

ALTER TABLE catalog_csv_imports ENABLE ROW LEVEL SECURITY;
ALTER TABLE catalog_csv_imports FORCE ROW LEVEL SECURITY;
CREATE POLICY catalog_csv_imports_isolation ON catalog_csv_imports
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT ON TABLE catalog_csv_imports TO runtime;
