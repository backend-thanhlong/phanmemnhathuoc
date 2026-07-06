# Authentication, Authorization, Multi-tenant API

## Login

Request:

```json
{
  "identifier": "admin@system.local",
  "password": "ChangeMe123!"
}
```

Response:

```json
{
  "access_token": "jwt...",
  "refresh_token": "opaque-refresh-token",
  "expires_in": 900,
  "user": {
    "id": "f8a1df36-6c16-4428-8d42-afbc98a2176e",
    "full_name": "System Administrator",
    "email": "admin@system.local"
  },
  "tenant": {
    "id": "00000000-0000-0000-0000-000000000001",
    "code": "SYSTEM",
    "name": "System Administration"
  },
  "branches": [],
  "roles": ["SUPER_ADMIN"],
  "permissions": ["tenant.manage", "user.manage", "role.manage"]
}
```

## Refresh Token

Request:

```json
{
  "refresh_token": "opaque-refresh-token"
}
```

Response:

```json
{
  "access_token": "new-jwt...",
  "refresh_token": "new-opaque-refresh-token",
  "expires_in": 900
}
```

## Protected Request

```http
GET /api/v1/auth/me
Authorization: Bearer jwt...
```

Branch-scoped APIs require a branch header:

```http
GET /api/v1/inventory/balances
Authorization: Bearer jwt...
X-Branch-ID: 00000000-0000-0000-0000-000000000020
```

The server always takes `tenant_id` from the verified JWT/auth context. Client-sent tenant headers are ignored for tenant isolation.

## Error Example

```json
{
  "error": "permission_denied",
  "message": "missing permission: inventory.adjust"
}
```

## Seed Account

Local Docker seed defaults:

- Email: `admin@system.local`
- Password: `ChangeMe123!`
- Tenant: `SYSTEM`
- Role: `SUPER_ADMIN`

Override with:

- `SEED_SUPER_ADMIN_EMAIL`
- `SEED_SUPER_ADMIN_PASSWORD`
- `SEED_TENANT_ID`

## Test Scenarios

- Password hash verifies correct password and rejects wrong password.
- JWT access token signs and verifies user, tenant, role, permission, branch claims.
- Refresh token hash is stable and raw token is never stored.
- Tenant middleware uses server auth context, not client-supplied tenant headers.
- Permission middleware returns `403` when the user lacks the required permission.

