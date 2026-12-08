CREATE TABLE IF NOT EXISTS roles (
  code STRING PRIMARY KEY,
  description STRING NOT NULL
);

INSERT INTO roles (code, description) VALUES
  ('admin', 'Administrador da loja'),
  ('stock', 'Operação de estoque'),
  ('sales', 'Operação de vendas')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE IF NOT EXISTS tenants (
  id UUID PRIMARY KEY,
  slug STRING NOT NULL UNIQUE,
  status STRING NOT NULL CHECK (status IN ('provisioning', 'active', 'suspended', 'closing')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  suspended_at TIMESTAMPTZ NULL
);

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY,
  name STRING NOT NULL,
  email STRING NOT NULL,
  password_hash STRING NOT NULL,
  active BOOL NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT users_email_normalized CHECK (email = lower(trim(email)))
);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_unique ON users (lower(email));

CREATE TABLE IF NOT EXISTS tenant_memberships (
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  user_id UUID NOT NULL REFERENCES users (id),
  role_code STRING NOT NULL REFERENCES roles (code),
  active BOOL NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id),
  UNIQUE (tenant_id, user_id, role_code)
);

CREATE TABLE IF NOT EXISTS auth_sessions (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users (id),
  token_hash BYTES NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ NULL,
  mfa_level STRING NOT NULL CHECK (mfa_level IN ('password', 'totp')),
  tenant_id UUID NULL REFERENCES tenants (id)
);
CREATE INDEX IF NOT EXISTS auth_sessions_user_idx ON auth_sessions (user_id, expires_at);

CREATE TABLE IF NOT EXISTS invitations (
  id UUID NOT NULL,
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  email STRING NOT NULL,
  role_code STRING NOT NULL REFERENCES roles (code),
  token_hash BYTES NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  accepted_at TIMESTAMPTZ NULL,
  invited_by UUID NOT NULL REFERENCES users (id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CHECK (email = lower(trim(email)))
);

CREATE TABLE IF NOT EXISTS password_reset_tokens (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users (id),
  token_hash BYTES NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  consumed_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS password_reset_user_idx ON password_reset_tokens (user_id, expires_at);

CREATE TABLE IF NOT EXISTS mfa_credentials (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users (id),
  type STRING NOT NULL CHECK (type IN ('totp', 'webauthn')),
  credential_public_data JSONB NULL,
  secret_encrypted BYTES NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at TIMESTAMPTZ NULL,
  CHECK ((type = 'totp' AND secret_encrypted IS NOT NULL) OR type = 'webauthn')
);
CREATE INDEX IF NOT EXISTS mfa_credentials_user_idx ON mfa_credentials (user_id, revoked_at);

CREATE TABLE IF NOT EXISTS company_settings (
  tenant_id UUID PRIMARY KEY REFERENCES tenants (id),
  company_name STRING NOT NULL,
  country_code STRING NOT NULL CHECK (length(country_code) = 2),
  region_code STRING NOT NULL,
  default_locale STRING NOT NULL,
  currency_code STRING NOT NULL CHECK (length(currency_code) = 3),
  timezone STRING NOT NULL,
  fiscal_document_required BOOL NOT NULL,
  external_fiscal_system STRING NULL,
  privacy_controller_name STRING NULL,
  privacy_contact STRING NULL,
  privacy_notice_url STRING NULL,
  privacy_notice_version STRING NULL,
  privacy_policy_effective_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS categories (
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  id UUID NOT NULL,
  name STRING NOT NULL,
  active BOOL NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, name)
);

CREATE TABLE IF NOT EXISTS products (
  tenant_id UUID NOT NULL REFERENCES tenants (id),
  id UUID NOT NULL,
  sku STRING NOT NULL,
  name STRING NOT NULL,
  description STRING NOT NULL DEFAULT '',
  content_locale STRING NOT NULL,
  category_id UUID NULL,
  sale_price DECIMAL NOT NULL CHECK (sale_price >= 0),
  unit STRING NOT NULL DEFAULT 'un' CHECK (unit = 'un'),
  low_stock_threshold INT8 NOT NULL DEFAULT 0 CHECK (low_stock_threshold >= 0),
  image_url STRING NULL,
  active BOOL NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, sku),
  FOREIGN KEY (tenant_id, category_id) REFERENCES categories (tenant_id, id)
);
CREATE INDEX IF NOT EXISTS products_name_idx ON products (tenant_id, lower(name));
CREATE INDEX IF NOT EXISTS products_category_idx ON products (tenant_id, category_id, active);

ALTER TABLE tenant_memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_memberships FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_memberships_isolation ON tenant_memberships
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE invitations FORCE ROW LEVEL SECURITY;
CREATE POLICY invitations_isolation ON invitations
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE company_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE company_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY company_settings_isolation ON company_settings
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE categories FORCE ROW LEVEL SECURITY;
CREATE POLICY categories_isolation ON categories
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

ALTER TABLE products ENABLE ROW LEVEL SECURITY;
ALTER TABLE products FORCE ROW LEVEL SECURITY;
CREATE POLICY products_isolation ON products
  USING (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(split_part(current_setting('application_name', true), '.', 2), '')::UUID);

GRANT SELECT ON TABLE roles, tenants TO runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE users TO runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE auth_sessions, password_reset_tokens, mfa_credentials TO runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE tenant_memberships, invitations, company_settings, categories, products TO runtime;
