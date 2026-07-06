INSERT INTO permissions (code, description) VALUES
  ('branch.manage', 'Manage branches'),
  ('role.manage', 'Manage roles and permissions'),
  ('audit.read', 'View audit logs'),
  ('inventory.adjust', 'Adjust inventory'),
  ('auth.change_password', 'Change own password')
ON CONFLICT (code) DO NOTHING;

WITH role_defs(code, name, description) AS (
  VALUES
    ('ADMIN', 'Admin', 'Full pharmacy administration'),
    ('MANAGER', 'Quản lý', 'Pharmacy operations management'),
    ('SALES', 'Bán hàng', 'Sales and prescription operations'),
    ('WAREHOUSE', 'Kho', 'Warehouse and inventory operations')
)
INSERT INTO roles (tenant_id, code, name, description)
SELECT t.id, rd.code, rd.name, rd.description
FROM tenants t
CROSS JOIN role_defs rd
WHERE t.deleted_at IS NULL
ON CONFLICT (tenant_id, code)
DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description;

WITH role_permission_defs(role_code, permission_code) AS (
  VALUES
    ('ADMIN', 'branch.manage'),
    ('ADMIN', 'user.manage'),
    ('ADMIN', 'role.manage'),
    ('ADMIN', 'audit.read'),
    ('ADMIN', 'product.read'),
    ('ADMIN', 'product.write'),
    ('ADMIN', 'inventory.read'),
    ('ADMIN', 'inventory.write'),
    ('ADMIN', 'inventory.adjust'),
    ('ADMIN', 'sale.create'),
    ('ADMIN', 'sale.cancel'),
    ('ADMIN', 'prescription.write'),
    ('ADMIN', 'finance.read'),
    ('ADMIN', 'finance.write'),
    ('ADMIN', 'report.view'),
    ('ADMIN', 'auth.change_password'),
    ('MANAGER', 'product.read'),
    ('MANAGER', 'product.write'),
    ('MANAGER', 'inventory.read'),
    ('MANAGER', 'inventory.write'),
    ('MANAGER', 'sale.create'),
    ('MANAGER', 'sale.cancel'),
    ('MANAGER', 'prescription.write'),
    ('MANAGER', 'finance.read'),
    ('MANAGER', 'finance.write'),
    ('MANAGER', 'report.view'),
    ('MANAGER', 'auth.change_password'),
    ('SALES', 'product.read'),
    ('SALES', 'inventory.read'),
    ('SALES', 'sale.create'),
    ('SALES', 'prescription.write'),
    ('SALES', 'auth.change_password'),
    ('WAREHOUSE', 'product.read'),
    ('WAREHOUSE', 'inventory.read'),
    ('WAREHOUSE', 'inventory.write'),
    ('WAREHOUSE', 'inventory.adjust'),
    ('WAREHOUSE', 'auth.change_password')
)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN role_permission_defs rpd ON rpd.role_code = r.code
JOIN permissions p ON p.code = rpd.permission_code
ON CONFLICT DO NOTHING;
