CREATE TABLE cash_registers (
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  code STRING NOT NULL CHECK (code = upper(code) AND length(code) BETWEEN 1 AND 24),
  name STRING NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
  active BOOL NOT NULL DEFAULT true,
  created_by UUID NOT NULL,
  updated_by UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, code),
  FOREIGN KEY (tenant_id, created_by) REFERENCES tenant_memberships (tenant_id, user_id),
  FOREIGN KEY (tenant_id, updated_by) REFERENCES tenant_memberships (tenant_id, user_id)
);

CREATE INDEX cash_registers_active_idx ON cash_registers (tenant_id, active, lower(name));

CREATE TABLE cash_sessions (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  register_id UUID NOT NULL,
  opened_by UUID NOT NULL,
  closed_by UUID NULL,
  opening_float INT8 NOT NULL CHECK (opening_float >= 0),
  counted_cash INT8 NULL CHECK (counted_cash >= 0),
  expected_cash INT8 NULL CHECK (expected_cash >= 0),
  cash_difference INT8 NULL,
  opened_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  closed_at TIMESTAMPTZ NULL,
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, register_id) REFERENCES cash_registers (tenant_id, id),
  FOREIGN KEY (tenant_id, opened_by) REFERENCES tenant_memberships (tenant_id, user_id),
  FOREIGN KEY (tenant_id, closed_by) REFERENCES tenant_memberships (tenant_id, user_id),
  CHECK ((closed_at IS NULL AND closed_by IS NULL AND counted_cash IS NULL AND expected_cash IS NULL AND cash_difference IS NULL) OR (closed_at IS NOT NULL AND closed_by IS NOT NULL AND counted_cash IS NOT NULL AND expected_cash IS NOT NULL AND cash_difference = counted_cash - expected_cash))
);

CREATE UNIQUE INDEX cash_sessions_one_open_per_register_idx ON cash_sessions (tenant_id, register_id) WHERE closed_at IS NULL;
CREATE INDEX cash_sessions_register_history_idx ON cash_sessions (tenant_id, register_id, opened_at DESC, id);

ALTER TABLE cash_registers ENABLE ROW LEVEL SECURITY;
ALTER TABLE cash_registers FORCE ROW LEVEL SECURITY;
CREATE POLICY cash_registers_isolation ON cash_registers
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT, UPDATE ON TABLE cash_registers TO runtime;
ALTER TABLE cash_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE cash_sessions FORCE ROW LEVEL SECURITY;
CREATE POLICY cash_sessions_isolation ON cash_sessions
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
GRANT SELECT, INSERT, UPDATE ON TABLE cash_sessions TO runtime;
