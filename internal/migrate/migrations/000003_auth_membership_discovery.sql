-- Minimal global projection for tenant selection after password verification.
-- It is discovery data only; authorization is rechecked through RLS-backed membership.
CREATE TABLE auth_user_tenant_index (
  user_id UUID NOT NULL REFERENCES users (id),
  tenant_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, tenant_id),
  CONSTRAINT auth_user_tenant_membership_fkey
    FOREIGN KEY (tenant_id, user_id)
    REFERENCES tenant_memberships (tenant_id, user_id)
    ON DELETE CASCADE
);

ALTER TABLE tenant_memberships NO FORCE ROW LEVEL SECURITY;
INSERT INTO auth_user_tenant_index (user_id, tenant_id)
SELECT user_id, tenant_id FROM tenant_memberships
ON CONFLICT (user_id, tenant_id) DO NOTHING;
ALTER TABLE tenant_memberships FORCE ROW LEVEL SECURITY;

GRANT SELECT, INSERT, DELETE ON TABLE auth_user_tenant_index TO runtime;
