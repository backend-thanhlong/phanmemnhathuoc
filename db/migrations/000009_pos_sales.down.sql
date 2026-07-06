DELETE FROM role_permissions
WHERE permission_id IN (
  SELECT id FROM permissions WHERE code IN ('sales.view', 'sales.create', 'sales.cancel', 'sales.return')
);

DELETE FROM permissions
WHERE code IN ('sales.view', 'sales.create', 'sales.cancel', 'sales.return');

DROP INDEX IF EXISTS idx_sale_returns_order;
DROP INDEX IF EXISTS idx_payments_sales_order;
DROP INDEX IF EXISTS idx_sales_items_lot;
DROP INDEX IF EXISTS idx_sales_items_order;
DROP INDEX IF EXISTS idx_sales_orders_tenant_status_time;
DROP INDEX IF EXISTS idx_sales_orders_tenant_branch_time;
DROP INDEX IF EXISTS idx_payments_tenant_payment_no;

ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_sales_order_tenant_fk;
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_status_check;
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;

DROP TABLE IF EXISTS sale_return_items;
DROP TABLE IF EXISTS sale_returns;
DROP TABLE IF EXISTS sales_items;
DROP TABLE IF EXISTS sales_orders;

ALTER TABLE payments
  DROP COLUMN IF EXISTS sales_order_id,
  DROP COLUMN IF EXISTS payment_no,
  DROP COLUMN IF EXISTS status,
  DROP COLUMN IF EXISTS reference_no,
  DROP COLUMN IF EXISTS note,
  DROP COLUMN IF EXISTS canceled_at,
  DROP COLUMN IF EXISTS canceled_by;
