CREATE EXTENSION IF NOT EXISTS pg_trgm;

ALTER TABLE branches
  ADD CONSTRAINT branches_tenant_id_id_unique UNIQUE (tenant_id, id);

CREATE TABLE product_categories (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  code text NOT NULL,
  name text NOT NULL,
  description text,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  deleted_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX idx_product_categories_tenant_code_active
  ON product_categories (tenant_id, lower(code))
  WHERE deleted_at IS NULL;

CREATE INDEX idx_product_categories_tenant_name_trgm
  ON product_categories USING gin (name gin_trgm_ops);

CREATE TABLE drug_groups (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES tenants(id),
  code text NOT NULL,
  name text NOT NULL,
  description text,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  deleted_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id)
);

CREATE UNIQUE INDEX idx_drug_groups_tenant_code_active
  ON drug_groups (tenant_id, lower(code))
  WHERE deleted_at IS NULL;

CREATE INDEX idx_drug_groups_tenant_name_trgm
  ON drug_groups USING gin (name gin_trgm_ops);

ALTER TABLE manufacturers
  ADD COLUMN code text,
  ADD COLUMN note text,
  ADD COLUMN created_by uuid REFERENCES users(id),
  ADD COLUMN updated_by uuid REFERENCES users(id),
  ADD COLUMN deleted_by uuid REFERENCES users(id),
  ADD CONSTRAINT manufacturers_tenant_id_id_unique UNIQUE (tenant_id, id);

UPDATE manufacturers
SET code = upper(substr(replace(id::text, '-', ''), 1, 12))
WHERE code IS NULL OR btrim(code) = '';

ALTER TABLE manufacturers
  ALTER COLUMN code SET NOT NULL;

CREATE INDEX idx_manufacturers_tenant_name_trgm
  ON manufacturers USING gin (name gin_trgm_ops);

ALTER TABLE products
  ADD COLUMN code text,
  ADD COLUMN product_type text NOT NULL DEFAULT 'drug',
  ADD COLUMN category_id uuid,
  ADD COLUMN package_spec text,
  ADD COLUMN weight numeric(18, 6),
  ADD COLUMN note text,
  ADD COLUMN non_drug_type text,
  ADD COLUMN storage_condition text,
  ADD COLUMN created_by uuid REFERENCES users(id),
  ADD COLUMN updated_by uuid REFERENCES users(id),
  ADD COLUMN stopped_at timestamptz,
  ADD COLUMN stopped_by uuid REFERENCES users(id),
  ADD COLUMN deleted_by uuid REFERENCES users(id);

UPDATE products
SET code = concat('PRD-', upper(substr(replace(id::text, '-', ''), 1, 10)))
WHERE code IS NULL OR btrim(code) = '';

ALTER TABLE products
  ALTER COLUMN code SET NOT NULL,
  ADD CONSTRAINT products_product_type_check
    CHECK (product_type IN ('drug', 'non_drug')),
  ADD CONSTRAINT products_non_drug_type_check
    CHECK (
      non_drug_type IS NULL OR non_drug_type IN (
        'cosmetic',
        'health_supplement',
        'medical_device',
        'medical_supply',
        'consumer_good'
      )
    ),
  ADD CONSTRAINT products_status_check
    CHECK (status IN ('active', 'stopped')),
  ADD CONSTRAINT products_tenant_id_id_unique UNIQUE (tenant_id, id),
  ADD CONSTRAINT products_category_tenant_fk
    FOREIGN KEY (tenant_id, category_id) REFERENCES product_categories (tenant_id, id);

CREATE UNIQUE INDEX idx_products_tenant_code_active
  ON products (tenant_id, lower(code))
  WHERE deleted_at IS NULL;

CREATE INDEX idx_products_tenant_filters
  ON products (tenant_id, product_type, status, category_id)
  WHERE deleted_at IS NULL;

CREATE INDEX idx_products_tenant_code_trgm
  ON products USING gin (code gin_trgm_ops);

CREATE INDEX idx_products_tenant_name_trgm
  ON products USING gin (name gin_trgm_ops);

CREATE INDEX idx_products_tenant_registration_trgm
  ON products USING gin (registration_number gin_trgm_ops);

CREATE TABLE drug_details (
  product_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  active_ingredient text NOT NULL,
  strength text,
  dosage_form text,
  route_of_administration text,
  registration_number text,
  drug_group_id uuid,
  prescription_required boolean NOT NULL DEFAULT false,
  storage_condition text,
  special_controlled boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid REFERENCES users(id),
  updated_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, product_id),
  CONSTRAINT drug_details_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id) ON DELETE CASCADE,
  CONSTRAINT drug_details_group_tenant_fk
    FOREIGN KEY (tenant_id, drug_group_id) REFERENCES drug_groups (tenant_id, id)
);

INSERT INTO drug_details (
  product_id,
  tenant_id,
  active_ingredient,
  strength,
  dosage_form,
  registration_number,
  prescription_required,
  storage_condition
)
SELECT
  id,
  tenant_id,
  COALESCE(NULLIF(btrim(active_ingredient), ''), name),
  strength,
  dosage_form,
  registration_number,
  prescription_required,
  storage_condition
FROM products
WHERE product_type = 'drug'
ON CONFLICT (product_id) DO NOTHING;

CREATE INDEX idx_drug_details_active_ingredient_trgm
  ON drug_details USING gin (active_ingredient gin_trgm_ops);

CREATE INDEX idx_drug_details_registration_trgm
  ON drug_details USING gin (registration_number gin_trgm_ops);

ALTER TABLE product_units
  ADD COLUMN code text,
  ADD COLUMN is_purchase_unit boolean NOT NULL DEFAULT false,
  ADD COLUMN is_sale_unit boolean NOT NULL DEFAULT true,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_at timestamptz,
  ADD COLUMN created_by uuid REFERENCES users(id),
  ADD COLUMN updated_by uuid REFERENCES users(id),
  ADD COLUMN deleted_by uuid REFERENCES users(id),
  ADD CONSTRAINT product_units_tenant_id_id_unique UNIQUE (tenant_id, id),
  ADD CONSTRAINT product_units_tenant_product_id_id_unique UNIQUE (tenant_id, product_id, id),
  ADD CONSTRAINT product_units_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id);

UPDATE product_units
SET code = upper(substr(replace(id::text, '-', ''), 1, 12))
WHERE code IS NULL OR btrim(code) = '';

INSERT INTO product_units (tenant_id, product_id, unit_name, factor_to_base, is_base, code)
SELECT p.tenant_id, p.id, p.base_unit_name, 1, true, concat('BASE-', upper(substr(replace(p.id::text, '-', ''), 1, 8)))
FROM products p
WHERE p.deleted_at IS NULL
  AND NOT EXISTS (
    SELECT 1
    FROM product_units pu
    WHERE pu.tenant_id = p.tenant_id
      AND pu.product_id = p.id
      AND pu.deleted_at IS NULL
  );

WITH ranked_units AS (
  SELECT
    pu.id,
    row_number() OVER (
      PARTITION BY pu.tenant_id, pu.product_id
      ORDER BY
        CASE WHEN pu.is_base THEN 0 ELSE 1 END,
        CASE WHEN lower(pu.unit_name) = lower(p.base_unit_name) THEN 0 ELSE 1 END,
        CASE WHEN pu.factor_to_base = 1 THEN 0 ELSE 1 END,
        pu.created_at,
        pu.id
    ) AS rn
  FROM product_units pu
  JOIN products p ON p.tenant_id = pu.tenant_id AND p.id = pu.product_id
  WHERE pu.deleted_at IS NULL
)
UPDATE product_units pu
SET
  is_base = ranked_units.rn = 1,
  factor_to_base = CASE WHEN ranked_units.rn = 1 THEN 1 ELSE pu.factor_to_base END
FROM ranked_units
WHERE ranked_units.id = pu.id;

ALTER TABLE product_units
  ALTER COLUMN code SET NOT NULL;

CREATE UNIQUE INDEX idx_product_units_one_base_active
  ON product_units (tenant_id, product_id)
  WHERE is_base AND deleted_at IS NULL;

CREATE UNIQUE INDEX idx_product_units_tenant_code_active
  ON product_units (tenant_id, product_id, lower(code))
  WHERE deleted_at IS NULL;

CREATE INDEX idx_product_units_lookup
  ON product_units (tenant_id, product_id)
  WHERE deleted_at IS NULL;

ALTER TABLE barcodes RENAME TO product_barcodes;

ALTER TABLE product_barcodes
  ADD COLUMN is_default boolean NOT NULL DEFAULT false,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_by uuid REFERENCES users(id),
  ADD CONSTRAINT product_barcodes_tenant_id_id_unique UNIQUE (tenant_id, id),
  ADD CONSTRAINT product_barcodes_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  ADD CONSTRAINT product_barcodes_unit_tenant_fk
    FOREIGN KEY (tenant_id, product_id, product_unit_id) REFERENCES product_units (tenant_id, product_id, id);

CREATE UNIQUE INDEX idx_product_barcodes_default_per_product_active
  ON product_barcodes (tenant_id, product_id)
  WHERE is_default AND deleted_at IS NULL;

CREATE UNIQUE INDEX idx_product_barcodes_default_per_unit_active
  ON product_barcodes (tenant_id, product_id, product_unit_id)
  WHERE is_default AND product_unit_id IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX idx_product_barcodes_code_trgm
  ON product_barcodes USING gin (code gin_trgm_ops);

CREATE TABLE unit_conversions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  product_id uuid NOT NULL,
  from_unit_id uuid NOT NULL,
  to_unit_id uuid NOT NULL,
  factor numeric(18, 6) NOT NULL CHECK (factor > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  created_by uuid REFERENCES users(id),
  updated_by uuid REFERENCES users(id),
  deleted_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  CONSTRAINT unit_conversions_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  CONSTRAINT unit_conversions_from_unit_tenant_fk
    FOREIGN KEY (tenant_id, product_id, from_unit_id) REFERENCES product_units (tenant_id, product_id, id),
  CONSTRAINT unit_conversions_to_unit_tenant_fk
    FOREIGN KEY (tenant_id, product_id, to_unit_id) REFERENCES product_units (tenant_id, product_id, id),
  CONSTRAINT unit_conversions_distinct_units_check CHECK (from_unit_id <> to_unit_id)
);

CREATE UNIQUE INDEX idx_unit_conversions_active_pair
  ON unit_conversions (tenant_id, product_id, from_unit_id, to_unit_id)
  WHERE deleted_at IS NULL;

CREATE TABLE product_prices (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  branch_id uuid,
  product_id uuid NOT NULL,
  product_unit_id uuid NOT NULL,
  price_type text NOT NULL DEFAULT 'retail',
  price numeric(18, 2) NOT NULL CHECK (price >= 0),
  currency text NOT NULL DEFAULT 'VND',
  starts_at timestamptz NOT NULL DEFAULT now(),
  ends_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  created_by uuid REFERENCES users(id),
  updated_by uuid REFERENCES users(id),
  deleted_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  CONSTRAINT product_prices_type_check CHECK (price_type IN ('retail', 'wholesale', 'promotion')),
  CONSTRAINT product_prices_time_check CHECK (ends_at IS NULL OR ends_at > starts_at),
  CONSTRAINT product_prices_branch_tenant_fk
    FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id),
  CONSTRAINT product_prices_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  CONSTRAINT product_prices_unit_tenant_fk
    FOREIGN KEY (tenant_id, product_id, product_unit_id) REFERENCES product_units (tenant_id, product_id, id)
);

CREATE UNIQUE INDEX idx_product_prices_global_active
  ON product_prices (tenant_id, product_id, product_unit_id, price_type)
  WHERE branch_id IS NULL AND deleted_at IS NULL AND ends_at IS NULL;

CREATE UNIQUE INDEX idx_product_prices_branch_active
  ON product_prices (tenant_id, branch_id, product_id, product_unit_id, price_type)
  WHERE branch_id IS NOT NULL AND deleted_at IS NULL AND ends_at IS NULL;

CREATE INDEX idx_product_prices_lookup
  ON product_prices (tenant_id, product_id, product_unit_id, price_type, starts_at DESC)
  WHERE deleted_at IS NULL;

CREATE TABLE product_price_history (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  product_price_id uuid NOT NULL,
  product_id uuid NOT NULL,
  product_unit_id uuid NOT NULL,
  branch_id uuid,
  price_type text NOT NULL,
  old_price numeric(18, 2),
  new_price numeric(18, 2) NOT NULL,
  changed_by uuid REFERENCES users(id),
  changed_at timestamptz NOT NULL DEFAULT now(),
  reason text,
  CONSTRAINT product_price_history_price_tenant_fk
    FOREIGN KEY (tenant_id, product_price_id) REFERENCES product_prices (tenant_id, id),
  CONSTRAINT product_price_history_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id),
  CONSTRAINT product_price_history_unit_tenant_fk
    FOREIGN KEY (tenant_id, product_id, product_unit_id) REFERENCES product_units (tenant_id, product_id, id),
  CONSTRAINT product_price_history_branch_tenant_fk
    FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id)
);

CREATE INDEX idx_product_price_history_product_time
  ON product_price_history (tenant_id, product_id, changed_at DESC);

CREATE TABLE product_locations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL,
  branch_id uuid NOT NULL,
  product_id uuid NOT NULL,
  location_name text NOT NULL,
  note text,
  is_default boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  created_by uuid REFERENCES users(id),
  updated_by uuid REFERENCES users(id),
  deleted_by uuid REFERENCES users(id),
  UNIQUE (tenant_id, id),
  CONSTRAINT product_locations_branch_tenant_fk
    FOREIGN KEY (tenant_id, branch_id) REFERENCES branches (tenant_id, id),
  CONSTRAINT product_locations_product_tenant_fk
    FOREIGN KEY (tenant_id, product_id) REFERENCES products (tenant_id, id)
);

CREATE UNIQUE INDEX idx_product_locations_unique_active
  ON product_locations (tenant_id, branch_id, product_id, lower(location_name))
  WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX idx_product_locations_default_active
  ON product_locations (tenant_id, branch_id, product_id)
  WHERE is_default AND deleted_at IS NULL;

CREATE INDEX idx_product_locations_lookup
  ON product_locations (tenant_id, branch_id, product_id)
  WHERE deleted_at IS NULL;

INSERT INTO permissions (code, description) VALUES
  ('products.view', 'View products'),
  ('products.create', 'Create products'),
  ('products.update', 'Update products'),
  ('products.delete', 'Soft delete products'),
  ('products.stop_selling', 'Stop selling products'),
  ('products.import', 'Import products from Excel'),
  ('products.export', 'Export products to Excel'),
  ('products.manage_price', 'Manage product sale prices'),
  ('products.manage_barcode', 'Manage product barcodes'),
  ('products.manage_unit', 'Manage product units'),
  ('products.manage_location', 'Manage product locations')
ON CONFLICT (code) DO NOTHING;

WITH role_permission_defs(role_code, permission_code) AS (
  VALUES
    ('ADMIN', 'products.view'),
    ('ADMIN', 'products.create'),
    ('ADMIN', 'products.update'),
    ('ADMIN', 'products.delete'),
    ('ADMIN', 'products.stop_selling'),
    ('ADMIN', 'products.import'),
    ('ADMIN', 'products.export'),
    ('ADMIN', 'products.manage_price'),
    ('ADMIN', 'products.manage_barcode'),
    ('ADMIN', 'products.manage_unit'),
    ('ADMIN', 'products.manage_location'),
    ('OWNER', 'products.view'),
    ('OWNER', 'products.create'),
    ('OWNER', 'products.update'),
    ('OWNER', 'products.delete'),
    ('OWNER', 'products.stop_selling'),
    ('OWNER', 'products.import'),
    ('OWNER', 'products.export'),
    ('OWNER', 'products.manage_price'),
    ('OWNER', 'products.manage_barcode'),
    ('OWNER', 'products.manage_unit'),
    ('OWNER', 'products.manage_location'),
    ('MANAGER', 'products.view'),
    ('MANAGER', 'products.create'),
    ('MANAGER', 'products.update'),
    ('MANAGER', 'products.stop_selling'),
    ('MANAGER', 'products.import'),
    ('MANAGER', 'products.export'),
    ('MANAGER', 'products.manage_price'),
    ('MANAGER', 'products.manage_barcode'),
    ('MANAGER', 'products.manage_unit'),
    ('MANAGER', 'products.manage_location'),
    ('BRANCH_MANAGER', 'products.view'),
    ('BRANCH_MANAGER', 'products.update'),
    ('BRANCH_MANAGER', 'products.export'),
    ('BRANCH_MANAGER', 'products.manage_location'),
    ('PHARMACIST_IN_CHARGE', 'products.view'),
    ('PHARMACIST_IN_CHARGE', 'products.export'),
    ('CASHIER', 'products.view'),
    ('SALES', 'products.view'),
    ('WAREHOUSE', 'products.view'),
    ('WAREHOUSE', 'products.manage_unit'),
    ('WAREHOUSE', 'products.manage_barcode'),
    ('WAREHOUSE', 'products.manage_location')
)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN role_permission_defs rpd ON rpd.role_code = r.code
JOIN permissions p ON p.code = rpd.permission_code
ON CONFLICT DO NOTHING;
