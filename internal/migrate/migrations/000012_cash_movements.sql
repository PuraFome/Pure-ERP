ALTER TABLE cash_sessions ADD COLUMN idempotency_key UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE cash_sessions ADD COLUMN cash_sales INT8 NOT NULL DEFAULT 0 CHECK (cash_sales >= 0);
ALTER TABLE cash_sessions ADD COLUMN cash_refunds INT8 NOT NULL DEFAULT 0 CHECK (cash_refunds >= 0);
ALTER TABLE cash_sessions ADD COLUMN unresolved_fiscal_documents INT8 NOT NULL DEFAULT 0 CHECK (unresolved_fiscal_documents >= 0);
CREATE UNIQUE INDEX cash_sessions_idempotency_idx ON cash_sessions (tenant_id, idempotency_key);

CREATE TABLE cash_movements (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  session_id UUID NOT NULL,
  movement_type STRING NOT NULL CHECK (movement_type IN ('supply', 'withdrawal')),
  amount INT8 NOT NULL CHECK (amount > 0),
  expected_cash_after INT8 NOT NULL CHECK (expected_cash_after >= 0),
  reason STRING NOT NULL CHECK (length(reason) BETWEEN 3 AND 300),
  idempotency_key UUID NOT NULL,
  actor_user_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  FOREIGN KEY (tenant_id, session_id) REFERENCES cash_sessions (tenant_id, id),
  FOREIGN KEY (tenant_id, actor_user_id) REFERENCES tenant_memberships (tenant_id, user_id)
);

CREATE INDEX cash_movements_session_time_idx ON cash_movements (tenant_id, session_id, created_at, id);

ALTER TABLE cash_movements ENABLE ROW LEVEL SECURITY;
ALTER TABLE cash_movements FORCE ROW LEVEL SECURITY;
CREATE POLICY cash_movements_isolation ON cash_movements
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
GRANT SELECT, INSERT ON TABLE cash_movements TO runtime;
