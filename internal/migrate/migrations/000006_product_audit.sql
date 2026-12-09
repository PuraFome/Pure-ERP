CREATE TABLE audit_events (
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  id UUID NOT NULL,
  actor_type STRING NOT NULL CHECK (actor_type IN ('user', 'system')),
  actor_user_id UUID NULL,
  entity_type STRING NOT NULL,
  entity_id UUID NOT NULL,
  action STRING NOT NULL,
  correlation_id STRING NOT NULL,
  metadata_minimal JSONB NOT NULL DEFAULT '{}'::JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, actor_user_id) REFERENCES tenant_memberships (tenant_id, user_id)
);
CREATE INDEX audit_events_entity_idx ON audit_events (tenant_id, entity_type, entity_id, created_at DESC);

ALTER TABLE audit_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_events FORCE ROW LEVEL SECURITY;
CREATE POLICY audit_events_isolation ON audit_events
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

CREATE UNIQUE INDEX categories_name_casefold_unique ON categories (tenant_id, lower(name));

GRANT SELECT, INSERT ON TABLE audit_events TO runtime;
