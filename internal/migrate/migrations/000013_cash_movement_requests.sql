CREATE TABLE cash_movement_requests (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  session_id UUID NOT NULL,
  movement_type STRING NOT NULL CHECK (movement_type IN ('supply', 'withdrawal')),
  amount INT8 NOT NULL CHECK (amount > 0),
  reason STRING NOT NULL CHECK (length(reason) BETWEEN 3 AND 300),
  idempotency_key UUID NOT NULL,
  requested_by UUID NOT NULL,
  status STRING NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
  decided_by UUID NULL,
  decision_key UUID NULL,
  decided_at TIMESTAMPTZ NULL,
  movement_id UUID NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, idempotency_key),
  UNIQUE (tenant_id, decision_key),
  FOREIGN KEY (tenant_id, session_id) REFERENCES cash_sessions (tenant_id, id),
  FOREIGN KEY (tenant_id, requested_by) REFERENCES tenant_memberships (tenant_id, user_id),
  FOREIGN KEY (tenant_id, decided_by) REFERENCES tenant_memberships (tenant_id, user_id),
  FOREIGN KEY (tenant_id, movement_id) REFERENCES cash_movements (tenant_id, id)
);

CREATE INDEX cash_movement_requests_session_idx ON cash_movement_requests (tenant_id, session_id, status, created_at, id);
ALTER TABLE cash_movement_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE cash_movement_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY cash_movement_requests_isolation ON cash_movement_requests
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
GRANT SELECT, INSERT, UPDATE ON TABLE cash_movement_requests TO runtime;
