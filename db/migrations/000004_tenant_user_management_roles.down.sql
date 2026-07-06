DELETE FROM role_permissions
WHERE role_id IN (
  SELECT id FROM roles WHERE code IN ('ADMIN', 'MANAGER', 'SALES', 'WAREHOUSE')
);

DELETE FROM roles
WHERE code IN ('ADMIN', 'MANAGER', 'SALES', 'WAREHOUSE');
