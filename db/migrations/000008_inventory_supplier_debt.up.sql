ALTER TABLE suppliers
  ADD COLUMN IF NOT EXISTS code text,
  ADD COLUMN IF NOT EXISTS contact_name text,
  ADD COLUMN IF NOT EXISTS note text,
  ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'active',
  ADD COLUMN IF NOT EXISTS created_by uuid REFERENCES users(id),
  ADD COLUMN IF NOT EXISTS updated_by uuid REFERENCES users(id),
  ADD COLUMN IF NOT EXISTS deleted_by uuid REFERENCES users(id);

UPDATE suppliers
SET code = concat('NCC-', upper(substr(replace(id::text, '-', ''), 1, 8)))
WHERE code IS NULL OR btrim(code) = '';

ALTER TABLE suppliers
  ALTER COLUMN code SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_suppliers_tenant_code_active
  ON suppliers (tenant_id, lower(code))
  WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_suppliers_tenant_tax_code_active
  ON suppliers (tenant_id, lower(tax_code))
  WHERE tax_code IS NOT NULL AND deleted_at IS NULL;

ALTER TABLE suppliers
  ADD CONSTRAINT suppliers_tenant_id_id_unique UNIQUE (tenant_id, id);

CREATE INDEX IF NOT EXISTS idx_suppliers_tenant_name_trgm
  ON suppliers USING gin (name gin_trgm_ops);

CREATE TABLE IF NOT EXISTS purchase_orders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL,
  supplier_id uuid NOT NULL REFERENCES suppliers(id),
  order_no text NOT NULL,
  order_date date NOT NULL DEFAULT CURRENT_DATE,
  expected_date date,
  status text NOT NULL DEFAULT 'draft',
  note text,
  subtotal numeric(18, 2) NOT NULL DEFAULT 0,
  tax_amount numeric(18, 2) NOT NULL DEFAULT 0,
  discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  total_amount numeric(18, 2) NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  canceled_at timestamptz,
  created_by uuid REFERENCES users(id),
  updated_by uuid REFERENCES users(id),
  canceled_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  UNIQUE (tenant_id, order_no),
  CONSTRAINT purchase_orders_status_check CHECK (status IN ('draft', 'ordered', 'partially_received', 'completed', 'canceled')),
  CONSTRAINT purchase_orders_branch_tenant_fk FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id),
  CONSTRAINT purchase_orders_supplier_tenant_fk FOREIGN KEY (tenant_id, supplier_id) REFERENCES suppliers (tenant_id, id)
);

CREATE TABLE IF NOT EXISTS purchase_order_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  purchase_order_id uuid NOT NULL,
  product_id uuid NOT NULL,
  product_unit_id uuid NOT NULL,
  quantity numeric(18, 6) NOT NULL CHECK (quantity > 0),
  unit_price numeric(18, 2) NOT NULL DEFAULT 0,
  tax_rate numeric(8, 4) NOT NULL DEFAULT 0,
  tax_amount numeric(18, 2) NOT NULL DEFAULT 0,
  discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  line_total numeric(18, 2) NOT NULL DEFAULT 0,
  note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, id),
  CONSTRAINT purchase_order_items_order_tenant_fk FOREIGN KEY (tenant_id, purchase_order_id) REFERENCES purchase_orders (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT purchase_order_items_product_tenant_fk FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  CONSTRAINT purchase_order_items_unit_tenant_fk FOREIGN KEY (tenant_id, product_id, product_unit_id) REFERENCES product_units (tenant_id, product_id, id)
);

ALTER TABLE purchase_receipts
  ADD COLUMN IF NOT EXISTS purchase_order_id uuid,
  ADD COLUMN IF NOT EXISTS document_no text,
  ADD COLUMN IF NOT EXISTS invoice_no text,
  ADD COLUMN IF NOT EXISTS received_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN IF NOT EXISTS received_by uuid REFERENCES users(id),
  ADD COLUMN IF NOT EXISTS confirmed_at timestamptz,
  ADD COLUMN IF NOT EXISTS confirmed_by uuid REFERENCES users(id),
  ADD COLUMN IF NOT EXISTS canceled_by uuid REFERENCES users(id),
  ADD COLUMN IF NOT EXISTS cancel_reason text,
  ADD COLUMN IF NOT EXISTS note text,
  ADD COLUMN IF NOT EXISTS subtotal numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS tax_amount numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS paid_amount numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS payable_amount numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN IF NOT EXISTS updated_by uuid REFERENCES users(id);

ALTER TABLE purchase_receipts
  ALTER COLUMN status SET DEFAULT 'draft';

ALTER TABLE purchase_receipts
  ADD CONSTRAINT purchase_receipts_tenant_id_id_unique UNIQUE (tenant_id, id);

ALTER TABLE purchase_receipts
  DROP CONSTRAINT IF EXISTS purchase_receipts_status_check,
  ADD CONSTRAINT purchase_receipts_status_check CHECK (status IN ('draft', 'confirmed', 'canceled', 'posted'));

ALTER TABLE purchase_receipts
  DROP CONSTRAINT IF EXISTS purchase_receipts_purchase_order_tenant_fk,
  ADD CONSTRAINT purchase_receipts_purchase_order_tenant_fk
    FOREIGN KEY (tenant_id, purchase_order_id) REFERENCES purchase_orders (tenant_id, id);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_tenant_branch_status_time
  ON purchase_receipts (tenant_id, branch_id, status, received_at DESC);

CREATE INDEX IF NOT EXISTS idx_purchase_receipts_tenant_supplier_time
  ON purchase_receipts (tenant_id, supplier_id, received_at DESC);

ALTER TABLE purchase_receipt_items
  ADD COLUMN IF NOT EXISTS lot_number text,
  ADD COLUMN IF NOT EXISTS expiry_date date,
  ADD COLUMN IF NOT EXISTS unit_name text,
  ADD COLUMN IF NOT EXISTS tax_rate numeric(8, 4) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS tax_amount numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS note text,
  ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();

ALTER TABLE inventory_lots
  ADD COLUMN IF NOT EXISTS purchase_receipt_id uuid,
  ADD COLUMN IF NOT EXISTS purchase_receipt_item_id uuid,
  ADD COLUMN IF NOT EXISTS received_quantity_base numeric(18, 6) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS remaining_quantity_base numeric(18, 6) NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'active',
  ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE INDEX IF NOT EXISTS idx_inventory_lots_near_expiry
  ON inventory_lots (tenant_id, branch_id, expiry_date, product_id)
  WHERE status = 'active';

ALTER TABLE inventory_movements
  ADD COLUMN IF NOT EXISTS product_unit_id uuid,
  ADD COLUMN IF NOT EXISTS movement_no text,
  ADD COLUMN IF NOT EXISTS before_quantity_base numeric(18, 6),
  ADD COLUMN IF NOT EXISTS after_quantity_base numeric(18, 6),
  ADD COLUMN IF NOT EXISTS unit_price numeric(18, 2),
  ADD COLUMN IF NOT EXISTS note text;

CREATE INDEX IF NOT EXISTS idx_inventory_movements_source
  ON inventory_movements (tenant_id, source_type, source_id);

CREATE TABLE IF NOT EXISTS supplier_payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid REFERENCES branches(id),
  supplier_id uuid NOT NULL,
  purchase_receipt_id uuid,
  payment_no text NOT NULL,
  amount numeric(18, 2) NOT NULL CHECK (amount > 0),
  payment_method text NOT NULL DEFAULT 'cash',
  paid_at timestamptz NOT NULL DEFAULT now(),
  note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  canceled_at timestamptz,
  cancel_reason text,
  created_by uuid REFERENCES users(id),
  canceled_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  UNIQUE (tenant_id, payment_no),
  CONSTRAINT supplier_payments_supplier_tenant_fk FOREIGN KEY (tenant_id, supplier_id) REFERENCES suppliers (tenant_id, id),
  CONSTRAINT supplier_payments_branch_tenant_fk FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id),
  CONSTRAINT supplier_payments_receipt_tenant_fk FOREIGN KEY (tenant_id, purchase_receipt_id) REFERENCES purchase_receipts (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_supplier_payments_supplier_time
  ON supplier_payments (tenant_id, supplier_id, paid_at DESC)
  WHERE canceled_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_debt_entries_supplier
  ON debt_entries (tenant_id, party_type, party_id, created_at DESC);

INSERT INTO permissions (code, description) VALUES
  ('suppliers.view', 'View suppliers'),
  ('suppliers.create', 'Create suppliers'),
  ('suppliers.update', 'Update suppliers'),
  ('suppliers.delete', 'Delete suppliers'),
  ('purchase_orders.view', 'View purchase orders'),
  ('purchase_orders.create', 'Create purchase orders'),
  ('purchase_orders.update', 'Update purchase orders'),
  ('purchase_orders.cancel', 'Cancel purchase orders'),
  ('purchases.view', 'View purchase receipts'),
  ('purchases.create', 'Create purchase receipts'),
  ('purchases.update', 'Update purchase receipts'),
  ('purchases.confirm', 'Confirm purchase receipts'),
  ('purchases.cancel', 'Cancel purchase receipts'),
  ('supplier_debt.view', 'View supplier debt'),
  ('supplier_debt.pay', 'Record supplier payments'),
  ('reports.inventory', 'View inventory and supplier reports')
ON CONFLICT (code) DO NOTHING;

WITH role_permission_defs(role_code, permission_code) AS (
  VALUES
    ('ADMIN', 'suppliers.view'), ('ADMIN', 'suppliers.create'), ('ADMIN', 'suppliers.update'), ('ADMIN', 'suppliers.delete'),
    ('ADMIN', 'purchase_orders.view'), ('ADMIN', 'purchase_orders.create'), ('ADMIN', 'purchase_orders.update'), ('ADMIN', 'purchase_orders.cancel'),
    ('ADMIN', 'purchases.view'), ('ADMIN', 'purchases.create'), ('ADMIN', 'purchases.update'), ('ADMIN', 'purchases.confirm'), ('ADMIN', 'purchases.cancel'),
    ('ADMIN', 'supplier_debt.view'), ('ADMIN', 'supplier_debt.pay'), ('ADMIN', 'reports.inventory'),
    ('OWNER', 'suppliers.view'), ('OWNER', 'suppliers.create'), ('OWNER', 'suppliers.update'), ('OWNER', 'suppliers.delete'),
    ('OWNER', 'purchase_orders.view'), ('OWNER', 'purchase_orders.create'), ('OWNER', 'purchase_orders.update'), ('OWNER', 'purchase_orders.cancel'),
    ('OWNER', 'purchases.view'), ('OWNER', 'purchases.create'), ('OWNER', 'purchases.update'), ('OWNER', 'purchases.confirm'), ('OWNER', 'purchases.cancel'),
    ('OWNER', 'supplier_debt.view'), ('OWNER', 'supplier_debt.pay'), ('OWNER', 'reports.inventory'),
    ('MANAGER', 'suppliers.view'), ('MANAGER', 'suppliers.create'), ('MANAGER', 'suppliers.update'),
    ('MANAGER', 'purchase_orders.view'), ('MANAGER', 'purchase_orders.create'), ('MANAGER', 'purchase_orders.update'), ('MANAGER', 'purchase_orders.cancel'),
    ('MANAGER', 'purchases.view'), ('MANAGER', 'purchases.create'), ('MANAGER', 'purchases.update'), ('MANAGER', 'purchases.confirm'), ('MANAGER', 'purchases.cancel'),
    ('MANAGER', 'supplier_debt.view'), ('MANAGER', 'supplier_debt.pay'), ('MANAGER', 'reports.inventory'),
    ('WAREHOUSE', 'suppliers.view'), ('WAREHOUSE', 'purchase_orders.view'),
    ('WAREHOUSE', 'purchases.view'), ('WAREHOUSE', 'purchases.create'), ('WAREHOUSE', 'purchases.update'), ('WAREHOUSE', 'purchases.confirm'),
    ('WAREHOUSE', 'reports.inventory')
)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN role_permission_defs rpd ON rpd.role_code = r.code
JOIN permissions p ON p.code = rpd.permission_code
ON CONFLICT DO NOTHING;
