ALTER TABLE sales DROP CONSTRAINT check_fiscal_status;
ALTER TABLE sales ADD CONSTRAINT check_fiscal_status
  CHECK (fiscal_status IN ('not_required', 'pending', 'issued', 'rejected', 'voided'));
ALTER TABLE sales ADD COLUMN external_fiscal_reference STRING NULL;
ALTER TABLE sales ADD COLUMN external_fiscal_protocol STRING NULL;
ALTER TABLE sales ADD COLUMN external_fiscal_total_minor INT8 NULL CHECK (external_fiscal_total_minor >= 0);
ALTER TABLE sales ADD COLUMN fiscal_response_code STRING NULL;

CREATE TABLE sale_fiscal_events (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  sale_id UUID NOT NULL,
  idempotency_key UUID NOT NULL,
  request_fingerprint BYTES NOT NULL,
  result_status STRING NOT NULL CHECK (result_status IN ('issued', 'rejected', 'voided')),
  external_reference STRING NULL,
  protocol STRING NULL,
  total_minor INT8 NULL CHECK (total_minor >= 0),
  response_code STRING NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  FOREIGN KEY (tenant_id, sale_id) REFERENCES sales (tenant_id, id)
);

ALTER TABLE sale_fiscal_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE sale_fiscal_events FORCE ROW LEVEL SECURITY;
CREATE POLICY sale_fiscal_events_isolation ON sale_fiscal_events
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT ON TABLE sale_fiscal_events TO runtime;
