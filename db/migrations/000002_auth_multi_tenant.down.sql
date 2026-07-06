DROP INDEX IF EXISTS idx_refresh_tokens_family;
DROP INDEX IF EXISTS idx_refresh_tokens_user_active;
DROP INDEX IF EXISTS idx_refresh_tokens_jti;
DROP INDEX IF EXISTS idx_refresh_tokens_hash;
DROP INDEX IF EXISTS idx_users_phone_global_active;
DROP INDEX IF EXISTS idx_users_email_global_active;

ALTER TABLE refresh_tokens
  DROP COLUMN IF EXISTS last_used_at,
  DROP COLUMN IF EXISTS rotated_from_id,
  DROP COLUMN IF EXISTS ip_address,
  DROP COLUMN IF EXISTS user_agent,
  DROP COLUMN IF EXISTS family_id,
  DROP COLUMN IF EXISTS jti;

ALTER TABLE users
  DROP COLUMN IF EXISTS password_changed_at,
  DROP COLUMN IF EXISTS last_login_at,
  DROP COLUMN IF EXISTS phone;

DELETE FROM permissions
WHERE code IN ('tenant.manage', 'branch.manage', 'role.manage', 'audit.read', 'inventory.adjust', 'auth.change_password');

DELETE FROM tenants WHERE code = 'SYSTEM';
