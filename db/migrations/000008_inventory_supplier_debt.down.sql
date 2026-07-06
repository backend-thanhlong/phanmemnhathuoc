DELETE FROM role_permissions
WHERE permission_id IN (
  SELECT id FROM permissions
  WHERE code IN (
    'suppliers.view',
    'suppliers.create',
    'suppliers.update',
    'suppliers.delete',
    'purchase_orders.view',
    'purchase_orders.create',
    'purchase_orders.update',
    'purchase_orders.cancel',
    'purchases.view',
    'purchases.create',
    'purchases.update',
    'purchases.confirm',
    'purchases.cancel',
    'supplier_debt.view',
    'supplier_debt.pay',
    'reports.inventory'
  )
);

DELETE FROM permissions
WHERE code IN (
  'suppliers.view',
  'suppliers.create',
  'suppliers.update',
  'suppliers.delete',
  'purchase_orders.view',
  'purchase_orders.create',
  'purchase_orders.update',
  'purchase_orders.cancel',
  'purchases.view',
  'purchases.create',
  'purchases.update',
  'purchases.confirm',
  'purchases.cancel',
  'supplier_debt.view',
  'supplier_debt.pay',
  'reports.inventory'
);

DROP TABLE IF EXISTS supplier_payments;
DROP TABLE IF EXISTS purchase_order_items;
DROP TABLE IF EXISTS purchase_orders;

DROP INDEX IF EXISTS idx_debt_entries_supplier;
DROP INDEX IF EXISTS idx_inventory_movements_source;
DROP INDEX IF EXISTS idx_inventory_lots_near_expiry;
DROP INDEX IF EXISTS idx_purchase_receipts_tenant_supplier_time;
DROP INDEX IF EXISTS idx_purchase_receipts_tenant_branch_status_time;
DROP INDEX IF EXISTS idx_suppliers_tenant_name_trgm;
DROP INDEX IF EXISTS idx_suppliers_tenant_tax_code_active;
DROP INDEX IF EXISTS idx_suppliers_tenant_code_active;
