CREATE TABLE privacy_cases (
  tenant_id UUID NOT NULL,
  id UUID NOT NULL DEFAULT gen_random_uuid(),
  right_type STRING NOT NULL CHECK (right_type IN ('access','correction','deletion','objection','portability','other')),
  status STRING NOT NULL DEFAULT 'received' CHECK (status IN ('received','verification_pending','verified','forwarded','in_progress','completed','rejected')),
  received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  identity_verified_at TIMESTAMPTZ NULL,
  identity_verified_by UUID NULL,
  forwarded_at TIMESTAMPTZ NULL,
  completed_at TIMESTAMPTZ NULL,
  controller_due_at TIMESTAMPTZ NULL,
  created_by UUID NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  FOREIGN KEY (tenant_id, created_by) REFERENCES tenant_memberships (tenant_id, user_id),
  FOREIGN KEY (tenant_id, identity_verified_by) REFERENCES tenant_memberships (tenant_id, user_id),
  CHECK ((identity_verified_at IS NULL) = (identity_verified_by IS NULL)),
  CHECK (status NOT IN ('verified','forwarded','in_progress','completed') OR identity_verified_at IS NOT NULL),
  CHECK ((status IN ('completed','rejected')) = (completed_at IS NOT NULL)),
  CHECK (status != 'forwarded' OR forwarded_at IS NOT NULL)
);

CREATE INDEX privacy_cases_queue_idx ON privacy_cases (tenant_id, status, received_at DESC, id);

CREATE TABLE privacy_case_catalog_requests (
  tenant_id UUID NOT NULL,
  privacy_case_id UUID NOT NULL,
  catalog_request_id UUID NOT NULL,
  linked_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, privacy_case_id, catalog_request_id),
  FOREIGN KEY (tenant_id, privacy_case_id) REFERENCES privacy_cases (tenant_id, id),
  FOREIGN KEY (tenant_id, catalog_request_id) REFERENCES catalog_requests (tenant_id, id)
);

CREATE INDEX privacy_case_catalog_requests_request_idx ON privacy_case_catalog_requests (tenant_id, catalog_request_id);

ALTER TABLE privacy_cases ENABLE ROW LEVEL SECURITY;
ALTER TABLE privacy_cases FORCE ROW LEVEL SECURITY;
CREATE POLICY privacy_cases_isolation ON privacy_cases
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE privacy_case_catalog_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE privacy_case_catalog_requests FORCE ROW LEVEL SECURITY;
CREATE POLICY privacy_case_catalog_requests_isolation ON privacy_case_catalog_requests
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT, UPDATE ON TABLE privacy_cases TO runtime;
GRANT SELECT, INSERT ON TABLE privacy_case_catalog_requests TO runtime;
