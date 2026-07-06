-- name: CreateTenant :one
INSERT INTO tenants (name, code, status)
VALUES ($1, $2, 'active')
RETURNING id, name, code, status, created_at, updated_at, deleted_at;

-- name: TenantCodeExists :one
SELECT EXISTS (
  SELECT 1
  FROM tenants
  WHERE code = $1
    AND deleted_at IS NULL
)::boolean;

-- name: ListPharmacies :many
SELECT
  t.id,
  t.name,
  t.code,
  t.status,
  t.created_at,
  p.name AS plan_name,
  s.status AS subscription_status,
  s.payment_status,
  s.ends_at,
  COUNT(DISTINCT b.id)::int AS branch_count,
  COUNT(DISTINCT u.id)::int AS user_count
FROM tenants t
LEFT JOIN subscriptions s ON s.tenant_id = t.id AND s.deleted_at IS NULL
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN branches b ON b.tenant_id = t.id AND b.deleted_at IS NULL
LEFT JOIN users u ON u.tenant_id = t.id AND u.deleted_at IS NULL
WHERE t.code <> 'SYSTEM'
  AND t.deleted_at IS NULL
GROUP BY t.id, t.name, t.code, t.status, t.created_at, p.name, s.status, s.payment_status, s.ends_at
ORDER BY t.created_at DESC;

-- name: GetSystemDashboard :one
SELECT
  COUNT(*) FILTER (WHERE t.code <> 'SYSTEM' AND t.deleted_at IS NULL)::int AS tenant_count,
  COUNT(*) FILTER (WHERE t.code <> 'SYSTEM' AND t.status = 'active' AND t.deleted_at IS NULL)::int AS active_tenant_count,
  COUNT(*) FILTER (WHERE t.code <> 'SYSTEM' AND t.status <> 'active' AND t.deleted_at IS NULL)::int AS blocked_tenant_count,
  COUNT(*) FILTER (WHERE t.code <> 'SYSTEM' AND t.created_at >= date_trunc('month', now()) AND t.deleted_at IS NULL)::int AS new_tenant_count,
  (SELECT COUNT(*)::int FROM branches b JOIN tenants tb ON tb.id = b.tenant_id WHERE tb.code <> 'SYSTEM' AND b.deleted_at IS NULL) AS branch_count,
  (SELECT COUNT(*)::int FROM users u JOIN tenants tu ON tu.id = u.tenant_id WHERE tu.code <> 'SYSTEM' AND u.deleted_at IS NULL) AS user_count,
  (
    (SELECT COUNT(*)::int FROM sales_invoices si WHERE si.status <> 'canceled')
    + (SELECT COUNT(*)::int FROM sales_orders so WHERE so.status <> 'canceled')
  ) AS invoice_count,
  (
    (SELECT COALESCE(SUM(total_amount), 0)::numeric(18,2) FROM sales_invoices si WHERE si.status <> 'canceled')
    + (SELECT COALESCE(SUM(total_amount), 0)::numeric(18,2) FROM sales_orders so WHERE so.status <> 'canceled')
  )::numeric(18,2) AS gross_sales,
  (SELECT COUNT(*)::int FROM subscriptions sx WHERE sx.deleted_at IS NULL AND sx.ends_at BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '14 days') AS expiring_subscription_count,
  (SELECT COUNT(*)::int FROM support_tickets st WHERE st.status IN ('open', 'pending')) AS open_ticket_count
FROM tenants t;

-- name: GetPharmacyDetail :one
SELECT
  t.id,
  t.name,
  t.code,
  t.status,
  t.created_at,
  p.id AS plan_id,
  p.name AS plan_name,
  s.id AS subscription_id,
  s.status AS subscription_status,
  s.payment_status,
  s.starts_at,
  s.ends_at,
  COUNT(DISTINCT b.id)::int AS branch_count,
  COUNT(DISTINCT u.id)::int AS user_count,
  (
    (SELECT COUNT(*)::int FROM sales_invoices si WHERE si.tenant_id = t.id AND si.status <> 'canceled')
    + (SELECT COUNT(*)::int FROM sales_orders so WHERE so.tenant_id = t.id AND so.status <> 'canceled')
  ) AS invoice_count,
  (
    (SELECT COALESCE(SUM(total_amount), 0)::numeric(18,2) FROM sales_invoices si WHERE si.tenant_id = t.id AND si.status <> 'canceled')
    + (SELECT COALESCE(SUM(total_amount), 0)::numeric(18,2) FROM sales_orders so WHERE so.tenant_id = t.id AND so.status <> 'canceled')
  )::numeric(18,2) AS gross_sales
FROM tenants t
LEFT JOIN subscriptions s ON s.tenant_id = t.id AND s.deleted_at IS NULL
LEFT JOIN plans p ON p.id = s.plan_id
LEFT JOIN branches b ON b.tenant_id = t.id AND b.deleted_at IS NULL
LEFT JOIN users u ON u.tenant_id = t.id AND u.deleted_at IS NULL
WHERE t.id = $1
  AND t.code <> 'SYSTEM'
  AND t.deleted_at IS NULL
GROUP BY t.id, t.name, t.code, t.status, t.created_at, p.id, p.name, s.id, s.status, s.payment_status, s.starts_at, s.ends_at;

-- name: UpdateTenantStatus :one
UPDATE tenants
SET status = $2,
    updated_at = now()
WHERE id = $1
  AND code <> 'SYSTEM'
  AND deleted_at IS NULL
RETURNING id, name, code, status, created_at, updated_at, deleted_at;

-- name: CreateBranch :one
INSERT INTO branches (tenant_id, name, code, phone, address, is_active)
VALUES ($1, $2, $3, $4, $5, true)
RETURNING id, tenant_id, name, code, phone, address, is_active, created_at, updated_at, deleted_at;

-- name: BranchCodeExists :one
SELECT EXISTS (
  SELECT 1
  FROM branches
  WHERE tenant_id = $1
    AND code = $2
    AND deleted_at IS NULL
)::boolean;

-- name: GetDefaultPlan :one
SELECT id, code, name, monthly_price, max_branches, max_users, status, created_at, updated_at, deleted_at
FROM plans
WHERE code = 'STARTER'
  AND deleted_at IS NULL;

-- name: ListPlans :many
SELECT id, code, name, monthly_price, max_branches, max_users, status, created_at, updated_at, deleted_at
FROM plans
WHERE deleted_at IS NULL
ORDER BY monthly_price ASC, code ASC;

-- name: CreatePlan :one
INSERT INTO plans (code, name, monthly_price, max_branches, max_users, status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, code, name, monthly_price, max_branches, max_users, status, created_at, updated_at, deleted_at;

-- name: UpdatePlan :one
UPDATE plans
SET name = $2,
    monthly_price = $3,
    max_branches = $4,
    max_users = $5,
    status = $6,
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING id, code, name, monthly_price, max_branches, max_users, status, created_at, updated_at, deleted_at;

-- name: CreateSubscription :one
INSERT INTO subscriptions (tenant_id, plan_id, starts_at, ends_at, status, payment_status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, tenant_id, plan_id, starts_at, ends_at, status, payment_status, created_at, updated_at, deleted_at;

-- name: ListSubscriptions :many
SELECT
  s.id,
  s.tenant_id,
  t.name AS tenant_name,
  p.name AS plan_name,
  s.starts_at,
  s.ends_at,
  s.status,
  s.payment_status,
  s.created_at
FROM subscriptions s
JOIN tenants t ON t.id = s.tenant_id
JOIN plans p ON p.id = s.plan_id
WHERE s.deleted_at IS NULL
ORDER BY s.ends_at ASC;

-- name: UpdateSubscription :one
UPDATE subscriptions
SET plan_id = $2,
    starts_at = $3,
    ends_at = $4,
    status = $5,
    payment_status = $6,
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING id, tenant_id, plan_id, starts_at, ends_at, status, payment_status, created_at, updated_at, deleted_at;

-- name: CreateTenantNote :one
INSERT INTO tenant_notes (tenant_id, user_id, note)
VALUES ($1, $2, $3)
RETURNING id, tenant_id, user_id, note, created_at;

-- name: ListTenantNotes :many
SELECT id, tenant_id, user_id, note, created_at
FROM tenant_notes
WHERE tenant_id = $1
ORDER BY created_at DESC;

-- name: CreateSupportTicket :one
INSERT INTO support_tickets (tenant_id, created_by, title, description, priority, status)
VALUES ($1, $2, $3, $4, $5, 'open')
RETURNING id, tenant_id, created_by, assigned_to, title, description, priority, status, created_at, updated_at, resolved_at;

-- name: ListSupportTickets :many
SELECT id, tenant_id, created_by, assigned_to, title, description, priority, status, created_at, updated_at, resolved_at
FROM support_tickets
ORDER BY created_at DESC;
