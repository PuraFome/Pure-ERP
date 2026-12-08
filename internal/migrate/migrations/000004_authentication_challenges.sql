ALTER TABLE mfa_credentials ADD COLUMN IF NOT EXISTS confirmed_at TIMESTAMPTZ NULL;
ALTER TABLE mfa_credentials ADD COLUMN IF NOT EXISTS last_used_step INT8 NULL;

CREATE TABLE auth_login_challenges (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users (id),
  token_hash BYTES NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  consumed_at TIMESTAMPTZ NULL,
  selected_tenant_id UUID NULL REFERENCES tenants (id),
  attempts INT8 NOT NULL DEFAULT 0 CHECK (attempts >= 0)
);
CREATE INDEX auth_login_challenges_user_idx ON auth_login_challenges (user_id, expires_at);

CREATE TABLE auth_rate_limits (
  key_hash BYTES PRIMARY KEY,
  window_started_at TIMESTAMPTZ NOT NULL,
  attempt_count INT8 NOT NULL CHECK (attempt_count >= 0),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE auth_login_challenges, auth_rate_limits TO runtime;
