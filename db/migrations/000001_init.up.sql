CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE tenants (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  code text NOT NULL UNIQUE,
  status text NOT NULL DEFAULT 'active',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE TABLE branches (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  name text NOT NULL,
  code text NOT NULL,
  phone text,
  address text,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  UNIQUE (tenant_id, code)
);

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  full_name text NOT NULL,
  email text NOT NULL,
  password_hash text NOT NULL,
  status text NOT NULL DEFAULT 'active',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  UNIQUE (tenant_id, email)
);

CREATE TABLE roles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES tenants(id),
  name text NOT NULL,
  code text NOT NULL,
  description text,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, code)
);

CREATE TABLE permissions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE,
  description text NOT NULL
);

CREATE TABLE role_permissions (
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE user_roles (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, role_id)
);

CREATE TABLE user_branch_access (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  branch_id uuid NOT NULL REFERENCES branches(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, branch_id)
);

CREATE TABLE manufacturers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  name text NOT NULL,
  country text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE TABLE products (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  manufacturer_id uuid REFERENCES manufacturers(id),
  name text NOT NULL,
  active_ingredient text,
  strength text,
  dosage_form text,
  registration_number text,
  country_of_origin text,
  prescription_required boolean NOT NULL DEFAULT false,
  base_unit_name text NOT NULL,
  status text NOT NULL DEFAULT 'active',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE TABLE product_units (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  product_id uuid NOT NULL REFERENCES products(id),
  unit_name text NOT NULL,
  factor_to_base numeric(18, 6) NOT NULL CHECK (factor_to_base > 0),
  is_base boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, product_id, unit_name)
);

CREATE TABLE barcodes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  product_id uuid NOT NULL REFERENCES products(id),
  product_unit_id uuid REFERENCES product_units(id),
  code text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  UNIQUE (tenant_id, code)
);

CREATE TABLE suppliers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  name text NOT NULL,
  phone text,
  email text,
  address text,
  tax_code text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE TABLE customers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  full_name text NOT NULL,
  phone text,
  date_of_birth date,
  gender text,
  address text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE TABLE purchase_receipts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  supplier_id uuid REFERENCES suppliers(id),
  receipt_no text NOT NULL,
  status text NOT NULL DEFAULT 'posted',
  total_amount numeric(18, 2) NOT NULL DEFAULT 0,
  created_by uuid REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  canceled_at timestamptz,
  UNIQUE (tenant_id, receipt_no)
);

CREATE TABLE inventory_lots (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  product_id uuid NOT NULL REFERENCES products(id),
  lot_number text NOT NULL,
  expiry_date date NOT NULL,
  purchase_price numeric(18, 2) NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, branch_id, product_id, lot_number, expiry_date)
);

CREATE TABLE purchase_receipt_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  purchase_receipt_id uuid NOT NULL REFERENCES purchase_receipts(id),
  product_id uuid NOT NULL REFERENCES products(id),
  product_unit_id uuid NOT NULL REFERENCES product_units(id),
  inventory_lot_id uuid NOT NULL REFERENCES inventory_lots(id),
  quantity numeric(18, 6) NOT NULL CHECK (quantity > 0),
  factor_to_base numeric(18, 6) NOT NULL CHECK (factor_to_base > 0),
  base_quantity numeric(18, 6) NOT NULL CHECK (base_quantity > 0),
  unit_price numeric(18, 2) NOT NULL DEFAULT 0,
  line_total numeric(18, 2) NOT NULL DEFAULT 0
);

CREATE TABLE inventory_balances (
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  product_id uuid NOT NULL REFERENCES products(id),
  inventory_lot_id uuid NOT NULL REFERENCES inventory_lots(id),
  quantity_base numeric(18, 6) NOT NULL DEFAULT 0,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, branch_id, product_id, inventory_lot_id)
);

CREATE TABLE inventory_movements (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  product_id uuid NOT NULL REFERENCES products(id),
  inventory_lot_id uuid REFERENCES inventory_lots(id),
  movement_type text NOT NULL,
  source_type text NOT NULL,
  source_id uuid,
  quantity_base numeric(18, 6) NOT NULL,
  created_by uuid REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE prescriptions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  customer_id uuid REFERENCES customers(id),
  doctor_name text,
  clinic_name text,
  prescribed_at date,
  note text,
  created_by uuid REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE prescription_images (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  prescription_id uuid NOT NULL REFERENCES prescriptions(id),
  object_key text NOT NULL,
  mime_type text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sales_invoices (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  customer_id uuid REFERENCES customers(id),
  prescription_id uuid REFERENCES prescriptions(id),
  invoice_no text NOT NULL,
  status text NOT NULL DEFAULT 'posted',
  subtotal numeric(18, 2) NOT NULL DEFAULT 0,
  discount_amount numeric(18, 2) NOT NULL DEFAULT 0,
  total_amount numeric(18, 2) NOT NULL DEFAULT 0,
  paid_amount numeric(18, 2) NOT NULL DEFAULT 0,
  created_by uuid REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  canceled_at timestamptz,
  UNIQUE (tenant_id, invoice_no)
);

CREATE TABLE sales_invoice_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  sales_invoice_id uuid NOT NULL REFERENCES sales_invoices(id),
  product_id uuid NOT NULL REFERENCES products(id),
  product_unit_id uuid NOT NULL REFERENCES product_units(id),
  inventory_lot_id uuid REFERENCES inventory_lots(id),
  quantity numeric(18, 6) NOT NULL CHECK (quantity > 0),
  factor_to_base numeric(18, 6) NOT NULL CHECK (factor_to_base > 0),
  base_quantity numeric(18, 6) NOT NULL CHECK (base_quantity > 0),
  unit_price numeric(18, 2) NOT NULL DEFAULT 0,
  line_total numeric(18, 2) NOT NULL DEFAULT 0
);

CREATE TABLE payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  sales_invoice_id uuid REFERENCES sales_invoices(id),
  method text NOT NULL,
  amount numeric(18, 2) NOT NULL CHECK (amount > 0),
  paid_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid REFERENCES users(id)
);

CREATE TABLE debt_entries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid REFERENCES branches(id),
  party_type text NOT NULL,
  party_id uuid NOT NULL,
  source_type text NOT NULL,
  source_id uuid,
  direction text NOT NULL,
  amount numeric(18, 2) NOT NULL CHECK (amount > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid REFERENCES users(id)
);

CREATE TABLE cash_transactions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  branch_id uuid NOT NULL REFERENCES branches(id),
  transaction_no text NOT NULL,
  type text NOT NULL,
  category text NOT NULL,
  amount numeric(18, 2) NOT NULL CHECK (amount > 0),
  note text,
  source_type text,
  source_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid REFERENCES users(id),
  canceled_at timestamptz,
  UNIQUE (tenant_id, transaction_no)
);

CREATE TABLE refresh_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  user_id uuid NOT NULL REFERENCES users(id),
  token_hash text NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES tenants(id),
  branch_id uuid REFERENCES branches(id),
  user_id uuid REFERENCES users(id),
  action text NOT NULL,
  resource_type text NOT NULL,
  resource_id uuid,
  ip_address inet,
  user_agent text,
  before_data jsonb,
  after_data jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_tenant_name ON products (tenant_id, name) WHERE deleted_at IS NULL;
CREATE INDEX idx_barcodes_tenant_code ON barcodes (tenant_id, code) WHERE deleted_at IS NULL;
CREATE INDEX idx_inventory_balances_lookup ON inventory_balances (tenant_id, branch_id, product_id);
CREATE INDEX idx_inventory_lots_fefo ON inventory_lots (tenant_id, branch_id, product_id, expiry_date);
CREATE INDEX idx_inventory_movements_product ON inventory_movements (tenant_id, branch_id, product_id, created_at DESC);
CREATE INDEX idx_sales_invoices_day ON sales_invoices (tenant_id, branch_id, created_at DESC);
CREATE INDEX idx_audit_logs_tenant_time ON audit_logs (tenant_id, created_at DESC);

INSERT INTO permissions (code, description) VALUES
  ('product.read', 'View products'),
  ('product.write', 'Create and update products'),
  ('inventory.read', 'View inventory'),
  ('inventory.write', 'Create stock movements'),
  ('sale.create', 'Create sales invoices'),
  ('sale.cancel', 'Cancel sales invoices'),
  ('prescription.write', 'Manage prescriptions'),
  ('finance.read', 'View finance data'),
  ('finance.write', 'Create cash and debt entries'),
  ('report.view', 'View reports'),
  ('user.manage', 'Manage users and roles')
ON CONFLICT (code) DO NOTHING;

