ALTER TABLE users
  ADD COLUMN IF NOT EXISTS phone text,
  ADD COLUMN IF NOT EXISTS last_login_at timestamptz,
  ADD COLUMN IF NOT EXISTS password_changed_at timestamptz;

ALTER TABLE refresh_tokens
  ADD COLUMN IF NOT EXISTS jti text,
  ADD COLUMN IF NOT EXISTS family_id uuid,
  ADD COLUMN IF NOT EXISTS user_agent text,
  ADD COLUMN IF NOT EXISTS ip_address inet,
  ADD COLUMN IF NOT EXISTS rotated_from_id uuid REFERENCES refresh_tokens(id),
  ADD COLUMN IF NOT EXISTS last_used_at timestamptz;

UPDATE refresh_tokens
SET jti = id::text
WHERE jti IS NULL;

UPDATE refresh_tokens
SET family_id = id
WHERE family_id IS NULL;

ALTER TABLE refresh_tokens
  ALTER COLUMN jti SET NOT NULL,
  ALTER COLUMN family_id SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_global_active
  ON users (lower(email))
  WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone_global_active
  ON users (phone)
  WHERE phone IS NOT NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_hash
  ON refresh_tokens (token_hash);

CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_jti
  ON refresh_tokens (jti);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_active
  ON refresh_tokens (user_id, expires_at)
  WHERE revoked_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_family
  ON refresh_tokens (family_id);

INSERT INTO tenants (id, name, code, status)
VALUES ('00000000-0000-0000-0000-000000000001', 'System Administration', 'SYSTEM', 'active')
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (code, description) VALUES
  ('tenant.manage', 'Manage tenants'),
  ('branch.manage', 'Manage branches'),
  ('role.manage', 'Manage roles and permissions'),
  ('audit.read', 'View audit logs'),
  ('inventory.adjust', 'Adjust inventory'),
  ('auth.change_password', 'Change own password')
ON CONFLICT (code) DO NOTHING;
