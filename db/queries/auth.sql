-- name: GetUserForLogin :one
SELECT
  u.id,
  u.tenant_id,
  u.full_name,
  u.email,
  u.phone,
  u.password_hash,
  u.status,
  t.name AS tenant_name,
  t.code AS tenant_code,
  t.status AS tenant_status
FROM users u
JOIN tenants t ON t.id = u.tenant_id
WHERE (lower(u.email) = lower($1) OR u.phone = $1)
  AND u.deleted_at IS NULL
  AND t.deleted_at IS NULL;

-- name: GetUserAuthContext :one
SELECT
  u.id,
  u.tenant_id,
  u.full_name,
  u.email,
  u.phone,
  u.status,
  t.name AS tenant_name,
  t.code AS tenant_code,
  t.status AS tenant_status
FROM users u
JOIN tenants t ON t.id = u.tenant_id
WHERE u.id = $1
  AND u.deleted_at IS NULL
  AND t.deleted_at IS NULL;

-- name: GetUserPasswordByID :one
SELECT password_hash
FROM users
WHERE id = $1
  AND deleted_at IS NULL;

-- name: ListUserRoleCodes :many
SELECT r.code
FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = $1;

-- name: ListUserPermissionCodes :many
SELECT DISTINCT p.code
FROM user_roles ur
JOIN role_permissions rp ON rp.role_id = ur.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE ur.user_id = $1
ORDER BY p.code;

-- name: ListUserBranches :many
SELECT b.id, b.tenant_id, b.name, b.code, b.is_active
FROM user_branch_access uba
JOIN branches b ON b.id = uba.branch_id
WHERE uba.user_id = $1
  AND b.tenant_id = $2
  AND b.deleted_at IS NULL
  AND b.is_active = true
ORDER BY b.name;

-- name: UserHasBranchAccess :one
SELECT EXISTS (
  SELECT 1
  FROM user_branch_access uba
  JOIN branches b ON b.id = uba.branch_id
  WHERE uba.user_id = $1
    AND b.tenant_id = $2
    AND b.id = $3
    AND b.deleted_at IS NULL
    AND b.is_active = true
)::boolean;

-- name: UpdateUserLastLogin :exec
UPDATE users
SET last_login_at = now(), updated_at = now()
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = $2,
    password_changed_at = now(),
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetTenantOwner :one
SELECT u.id, u.tenant_id, u.full_name, u.email, u.phone, u.status, u.created_at, u.updated_at
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE u.tenant_id = $1
  AND r.code = 'OWNER'
  AND u.deleted_at IS NULL
ORDER BY u.created_at ASC
LIMIT 1;

-- name: UpdateOwnProfile :one
UPDATE users
SET full_name = $2,
    phone = $3,
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING id, tenant_id, full_name, email, phone, status, created_at, updated_at;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
  tenant_id,
  user_id,
  token_hash,
  expires_at,
  jti,
  family_id,
  user_agent,
  ip_address,
  rotated_from_id
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, tenant_id, user_id, token_hash, expires_at, revoked_at, created_at,
          jti, family_id, user_agent, ip_address, rotated_from_id, last_used_at;

-- name: GetRefreshTokenByHash :one
SELECT id, tenant_id, user_id, token_hash, expires_at, revoked_at, created_at,
       jti, family_id, user_agent, ip_address, rotated_from_id, last_used_at
FROM refresh_tokens
WHERE token_hash = $1;

-- name: MarkRefreshTokenUsed :exec
UPDATE refresh_tokens
SET last_used_at = now()
WHERE id = $1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = COALESCE(revoked_at, now())
WHERE id = $1;

-- name: RevokeRefreshTokenFamily :exec
UPDATE refresh_tokens
SET revoked_at = COALESCE(revoked_at, now())
WHERE family_id = $1;

-- name: RevokeUserRefreshTokens :exec
UPDATE refresh_tokens
SET revoked_at = COALESCE(revoked_at, now())
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: CreateAuditLog :exec
INSERT INTO audit_logs (
  tenant_id,
  branch_id,
  user_id,
  action,
  resource_type,
  resource_id,
  ip_address,
  user_agent,
  before_data,
  after_data
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
);

-- name: UpsertRole :one
INSERT INTO roles (tenant_id, name, code, description)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, code)
DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description
RETURNING id;

-- name: GetPermissionIDByCode :one
SELECT id FROM permissions WHERE code = $1;

-- name: GetRoleIDByCode :one
SELECT id
FROM roles
WHERE tenant_id = $1
  AND code = $2;

-- name: AssignPermissionToRole :exec
INSERT INTO role_permissions (role_id, permission_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: CreateUser :one
INSERT INTO users (tenant_id, full_name, email, phone, password_hash, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, tenant_id, full_name, email, phone, status, created_at, updated_at;

-- name: ListTenantUsers :many
SELECT id, tenant_id, full_name, email, phone, status, created_at, updated_at
FROM users
WHERE tenant_id = $1
  AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetTenantUserByID :one
SELECT id, tenant_id, full_name, email, phone, status, created_at, updated_at
FROM users
WHERE tenant_id = $1
  AND id = $2
  AND deleted_at IS NULL;

-- name: UpdateManagedUser :one
UPDATE users
SET full_name = $3,
    email = $4,
    phone = $5,
    updated_at = now()
WHERE tenant_id = $1
  AND id = $2
  AND deleted_at IS NULL
RETURNING id, tenant_id, full_name, email, phone, status, created_at, updated_at;

-- name: UpdateUserStatus :one
UPDATE users
SET status = $3,
    updated_at = now()
WHERE tenant_id = $1
  AND id = $2
  AND deleted_at IS NULL
RETURNING id, tenant_id, full_name, email, phone, status, created_at, updated_at;

-- name: CountActiveTenantUsersByRole :one
SELECT count(*)::int
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id
WHERE u.tenant_id = $1
  AND u.status = 'active'
  AND u.deleted_at IS NULL
  AND r.code = $2;

-- name: BranchBelongsToTenant :one
SELECT EXISTS (
  SELECT 1
  FROM branches
  WHERE tenant_id = $1
    AND id = $2
    AND deleted_at IS NULL
    AND is_active = true
)::boolean;

-- name: AssignRoleToUser :exec
INSERT INTO user_roles (user_id, role_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: DeleteUserRoles :exec
DELETE FROM user_roles
WHERE user_id = $1;

-- name: AssignBranchToUser :exec
INSERT INTO user_branch_access (user_id, branch_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: DeleteUserBranches :exec
DELETE FROM user_branch_access
WHERE user_id = $1;
