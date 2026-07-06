ALTER TABLE payments
  ADD COLUMN IF NOT EXISTS sales_order_id uuid,
  ADD COLUMN IF NOT EXISTS payment_no text,
  ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'confirmed',
  ADD COLUMN IF NOT EXISTS reference_no text,
  ADD COLUMN IF NOT EXISTS note text,
  ADD COLUMN IF NOT EXISTS canceled_at timestamptz,
  ADD COLUMN IF NOT EXISTS canceled_by uuid REFERENCES users(id);

ALTER TABLE customers
  ADD CONSTRAINT customers_tenant_id_id_unique UNIQUE (tenant_id, id);

ALTER TABLE prescriptions
  ADD CONSTRAINT prescriptions_tenant_id_id_unique UNIQUE (tenant_id, id);

ALTER TABLE inventory_lots
  ADD CONSTRAINT inventory_lots_tenant_id_id_unique UNIQUE (tenant_id, id);

CREATE TABLE IF NOT EXISTS sales_orders (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL,
  customer_id uuid,
  prescription_id uuid,
  order_no text NOT NULL,
  status text NOT NULL DEFAULT 'paid',
  subtotal numeric(18, 2) NOT NULL DEFAULT 0,
  line_discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  order_discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  total_amount numeric(18, 2) NOT NULL DEFAULT 0,
  paid_amount numeric(18, 2) NOT NULL DEFAULT 0,
  debt_amount numeric(18, 2) NOT NULL DEFAULT 0,
  note text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  canceled_at timestamptz,
  cancel_reason text,
  created_by uuid REFERENCES users(id),
  updated_by uuid REFERENCES users(id),
  canceled_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  UNIQUE (tenant_id, order_no),
  CONSTRAINT sales_orders_status_check CHECK (status IN ('paid', 'canceled', 'partially_returned', 'returned')),
  CONSTRAINT sales_orders_amount_check CHECK (subtotal >= 0 AND line_discount_amount >= 0 AND order_discount_amount >= 0 AND total_amount >= 0 AND paid_amount >= 0 AND debt_amount >= 0),
  CONSTRAINT sales_orders_branch_tenant_fk FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id),
  CONSTRAINT sales_orders_customer_tenant_fk FOREIGN KEY (tenant_id, customer_id) REFERENCES customers (tenant_id, id),
  CONSTRAINT sales_orders_prescription_tenant_fk FOREIGN KEY (tenant_id, prescription_id) REFERENCES prescriptions (tenant_id, id)
);

CREATE TABLE IF NOT EXISTS sales_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  sales_order_id uuid NOT NULL,
  request_line_key text NOT NULL,
  product_id uuid NOT NULL,
  product_unit_id uuid NOT NULL,
  inventory_lot_id uuid NOT NULL,
  lot_number text NOT NULL,
  expiry_date date NOT NULL,
  unit_name text NOT NULL,
  quantity numeric(18, 6) NOT NULL CHECK (quantity > 0),
  factor_to_base numeric(18, 6) NOT NULL CHECK (factor_to_base > 0),
  base_quantity numeric(18, 6) NOT NULL CHECK (base_quantity > 0),
  unit_price numeric(18, 2) NOT NULL DEFAULT 0,
  discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  line_total numeric(18, 2) NOT NULL DEFAULT 0,
  returned_quantity_base numeric(18, 6) NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, id),
  CONSTRAINT sales_items_order_tenant_fk FOREIGN KEY (tenant_id, sales_order_id) REFERENCES sales_orders (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT sales_items_product_tenant_fk FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  CONSTRAINT sales_items_unit_tenant_fk FOREIGN KEY (tenant_id, product_id, product_unit_id) REFERENCES product_units (tenant_id, product_id, id),
  CONSTRAINT sales_items_lot_tenant_fk FOREIGN KEY (tenant_id, inventory_lot_id) REFERENCES inventory_lots (tenant_id, id),
  CONSTRAINT sales_items_returned_check CHECK (returned_quantity_base >= 0 AND returned_quantity_base <= base_quantity)
);

CREATE TABLE IF NOT EXISTS sale_returns (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL,
  sales_order_id uuid NOT NULL,
  return_no text NOT NULL,
  status text NOT NULL DEFAULT 'completed',
  refund_amount numeric(18, 2) NOT NULL DEFAULT 0,
  reason text,
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  UNIQUE (tenant_id, return_no),
  CONSTRAINT sale_returns_status_check CHECK (status IN ('completed', 'canceled')),
  CONSTRAINT sale_returns_branch_tenant_fk FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id),
  CONSTRAINT sale_returns_order_tenant_fk FOREIGN KEY (tenant_id, sales_order_id) REFERENCES sales_orders (tenant_id, id)
);

CREATE TABLE IF NOT EXISTS sale_return_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  sale_return_id uuid NOT NULL,
  sales_order_id uuid NOT NULL,
  sales_item_id uuid NOT NULL,
  product_id uuid NOT NULL,
  product_unit_id uuid NOT NULL,
  inventory_lot_id uuid NOT NULL,
  quantity numeric(18, 6) NOT NULL CHECK (quantity > 0),
  factor_to_base numeric(18, 6) NOT NULL CHECK (factor_to_base > 0),
  base_quantity numeric(18, 6) NOT NULL CHECK (base_quantity > 0),
  unit_price numeric(18, 2) NOT NULL DEFAULT 0,
  refund_amount numeric(18, 2) NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, id),
  CONSTRAINT sale_return_items_return_tenant_fk FOREIGN KEY (tenant_id, sale_return_id) REFERENCES sale_returns (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT sale_return_items_order_tenant_fk FOREIGN KEY (tenant_id, sales_order_id) REFERENCES sales_orders (tenant_id, id),
  CONSTRAINT sale_return_items_item_tenant_fk FOREIGN KEY (tenant_id, sales_item_id) REFERENCES sales_items (tenant_id, id),
  CONSTRAINT sale_return_items_lot_tenant_fk FOREIGN KEY (tenant_id, inventory_lot_id) REFERENCES inventory_lots (tenant_id, id)
);

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'payments_sales_order_tenant_fk'
  ) THEN
    ALTER TABLE payments
      ADD CONSTRAINT payments_sales_order_tenant_fk
      FOREIGN KEY (tenant_id, sales_order_id) REFERENCES sales_orders (tenant_id, id);
  END IF;
END $$;

ALTER TABLE payments
  DROP CONSTRAINT IF EXISTS payments_method_check,
  ADD CONSTRAINT payments_method_check CHECK (method IN ('cash', 'bank_transfer', 'vietqr', 'debt'));

ALTER TABLE payments
  DROP CONSTRAINT IF EXISTS payments_status_check,
  ADD CONSTRAINT payments_status_check CHECK (status IN ('pending', 'confirmed', 'canceled', 'failed'));

CREATE UNIQUE INDEX IF NOT EXISTS idx_payments_tenant_payment_no
  ON payments (tenant_id, payment_no)
  WHERE payment_no IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_sales_orders_tenant_branch_time
  ON sales_orders (tenant_id, branch_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_sales_orders_tenant_status_time
  ON sales_orders (tenant_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_sales_items_order
  ON sales_items (tenant_id, sales_order_id, request_line_key);

CREATE INDEX IF NOT EXISTS idx_sales_items_lot
  ON sales_items (tenant_id, inventory_lot_id);

CREATE INDEX IF NOT EXISTS idx_payments_sales_order
  ON payments (tenant_id, sales_order_id, paid_at DESC)
  WHERE sales_order_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_sale_returns_order
  ON sale_returns (tenant_id, sales_order_id, created_at DESC);

INSERT INTO permissions (code, description) VALUES
  ('sales.view', 'View sales orders'),
  ('sales.create', 'Create sales orders'),
  ('sales.cancel', 'Cancel sales orders'),
  ('sales.return', 'Create sale returns')
ON CONFLICT (code) DO NOTHING;

WITH role_permission_defs(role_code, permission_code) AS (
  VALUES
    ('ADMIN', 'sales.view'), ('ADMIN', 'sales.create'), ('ADMIN', 'sales.cancel'), ('ADMIN', 'sales.return'),
    ('OWNER', 'sales.view'), ('OWNER', 'sales.create'), ('OWNER', 'sales.cancel'), ('OWNER', 'sales.return'),
    ('MANAGER', 'sales.view'), ('MANAGER', 'sales.create'), ('MANAGER', 'sales.cancel'), ('MANAGER', 'sales.return'),
    ('SALES', 'sales.view'), ('SALES', 'sales.create'), ('SALES', 'sales.return'),
    ('CASHIER', 'sales.view'), ('CASHIER', 'sales.create'), ('CASHIER', 'sales.return')
)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN role_permission_defs rpd ON rpd.role_code = r.code
JOIN permissions p ON p.code = rpd.permission_code
ON CONFLICT DO NOTHING;
