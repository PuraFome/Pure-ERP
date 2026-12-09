CREATE TABLE tenant_membership_roles (
  tenant_id UUID NOT NULL,
  user_id UUID NOT NULL,
  role_code STRING NOT NULL REFERENCES roles (code),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id, role_code),
  CONSTRAINT tenant_membership_roles_membership_fkey
    FOREIGN KEY (tenant_id, user_id)
    REFERENCES tenant_memberships (tenant_id, user_id)
    ON DELETE CASCADE
);

ALTER TABLE tenant_memberships NO FORCE ROW LEVEL SECURITY;
INSERT INTO tenant_membership_roles (tenant_id, user_id, role_code, created_at)
SELECT tenant_id, user_id, role_code, created_at FROM tenant_memberships
ON CONFLICT (tenant_id, user_id, role_code) DO NOTHING;
ALTER TABLE tenant_memberships FORCE ROW LEVEL SECURITY;

ALTER TABLE tenant_memberships DROP CONSTRAINT tenant_memberships_tenant_id_user_id_role_code_key;
ALTER TABLE tenant_memberships DROP CONSTRAINT tenant_memberships_role_code_fkey;
ALTER TABLE tenant_memberships DROP COLUMN role_code;

ALTER TABLE tenant_membership_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_membership_roles FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_membership_roles_isolation ON tenant_membership_roles
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE tenant_membership_roles TO runtime;
