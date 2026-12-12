CREATE TABLE terms_acceptances (
  tenant_id UUID NOT NULL,
  user_id UUID NOT NULL,
  terms_version STRING NOT NULL CHECK (length(terms_version) BETWEEN 1 AND 64),
  locale STRING NOT NULL CHECK (length(locale) BETWEEN 2 AND 16),
  accepted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  channel STRING NOT NULL CHECK (channel = 'web'),
  document_sha256 BYTES NOT NULL CHECK (length(document_sha256) = 32),
  PRIMARY KEY (tenant_id, user_id, terms_version, locale, document_sha256),
  FOREIGN KEY (tenant_id, user_id) REFERENCES tenant_memberships (tenant_id, user_id)
);

CREATE INDEX terms_acceptances_current_idx
  ON terms_acceptances (tenant_id, user_id, terms_version, accepted_at DESC);

ALTER TABLE terms_acceptances ENABLE ROW LEVEL SECURITY;
ALTER TABLE terms_acceptances FORCE ROW LEVEL SECURITY;
CREATE POLICY terms_acceptances_isolation ON terms_acceptances
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);
GRANT SELECT, INSERT ON TABLE terms_acceptances TO runtime;
