ALTER TABLE sales
  ADD COLUMN fiscal_attempt_count INT8 NOT NULL DEFAULT 0 CHECK (fiscal_attempt_count >= 0),
  ADD COLUMN fiscal_next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  ADD COLUMN fiscal_lease_until TIMESTAMPTZ NULL,
  ADD COLUMN fiscal_lease_token UUID NULL,
  ADD COLUMN fiscal_last_error_code STRING NULL;

CREATE INDEX sales_fiscal_work_idx
  ON sales (tenant_id, fiscal_status, fiscal_next_attempt_at, created_at, id);

