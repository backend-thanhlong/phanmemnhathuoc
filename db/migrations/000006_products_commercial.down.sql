DELETE FROM role_permissions
WHERE permission_id IN (
  SELECT id
  FROM permissions
  WHERE code IN (
    'products.view',
    'products.create',
    'products.update',
    'products.delete',
    'products.stop_selling',
    'products.import',
    'products.export',
    'products.manage_price',
    'products.manage_barcode',
    'products.manage_unit',
    'products.manage_location'
  )
);

DELETE FROM permissions
WHERE code IN (
  'products.view',
  'products.create',
  'products.update',
  'products.delete',
  'products.stop_selling',
  'products.import',
  'products.export',
  'products.manage_price',
  'products.manage_barcode',
  'products.manage_unit',
  'products.manage_location'
);

DROP TABLE IF EXISTS product_locations;
DROP TABLE IF EXISTS product_price_history;
DROP TABLE IF EXISTS product_prices;
DROP TABLE IF EXISTS unit_conversions;

DROP INDEX IF EXISTS idx_product_barcodes_code_trgm;
DROP INDEX IF EXISTS idx_product_barcodes_default_per_unit_active;
DROP INDEX IF EXISTS idx_product_barcodes_default_per_product_active;

ALTER TABLE product_barcodes
  DROP CONSTRAINT IF EXISTS product_barcodes_unit_tenant_fk,
  DROP CONSTRAINT IF EXISTS product_barcodes_product_tenant_fk,
  DROP CONSTRAINT IF EXISTS product_barcodes_tenant_id_id_unique,
  DROP COLUMN IF EXISTS deleted_by,
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS is_default;

ALTER TABLE product_barcodes RENAME TO barcodes;

DROP INDEX IF EXISTS idx_product_units_lookup;
DROP INDEX IF EXISTS idx_product_units_tenant_code_active;
DROP INDEX IF EXISTS idx_product_units_one_base_active;

ALTER TABLE product_units
  DROP CONSTRAINT IF EXISTS product_units_product_tenant_fk,
  DROP CONSTRAINT IF EXISTS product_units_tenant_product_id_id_unique,
  DROP CONSTRAINT IF EXISTS product_units_tenant_id_id_unique,
  DROP COLUMN IF EXISTS deleted_by,
  DROP COLUMN IF EXISTS updated_by,
  DROP COLUMN IF EXISTS created_by,
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS is_sale_unit,
  DROP COLUMN IF EXISTS is_purchase_unit,
  DROP COLUMN IF EXISTS code;

DROP TABLE IF EXISTS drug_details;

DROP INDEX IF EXISTS idx_products_tenant_registration_trgm;
DROP INDEX IF EXISTS idx_products_tenant_name_trgm;
DROP INDEX IF EXISTS idx_products_tenant_code_trgm;
DROP INDEX IF EXISTS idx_products_tenant_filters;
DROP INDEX IF EXISTS idx_products_tenant_code_active;

ALTER TABLE products
  DROP CONSTRAINT IF EXISTS products_category_tenant_fk,
  DROP CONSTRAINT IF EXISTS products_tenant_id_id_unique,
  DROP CONSTRAINT IF EXISTS products_status_check,
  DROP CONSTRAINT IF EXISTS products_non_drug_type_check,
  DROP CONSTRAINT IF EXISTS products_product_type_check,
  DROP COLUMN IF EXISTS deleted_by,
  DROP COLUMN IF EXISTS stopped_by,
  DROP COLUMN IF EXISTS stopped_at,
  DROP COLUMN IF EXISTS updated_by,
  DROP COLUMN IF EXISTS created_by,
  DROP COLUMN IF EXISTS storage_condition,
  DROP COLUMN IF EXISTS non_drug_type,
  DROP COLUMN IF EXISTS note,
  DROP COLUMN IF EXISTS weight,
  DROP COLUMN IF EXISTS package_spec,
  DROP COLUMN IF EXISTS category_id,
  DROP COLUMN IF EXISTS product_type,
  DROP COLUMN IF EXISTS code;

DROP INDEX IF EXISTS idx_manufacturers_tenant_name_trgm;

ALTER TABLE manufacturers
  DROP CONSTRAINT IF EXISTS manufacturers_tenant_id_id_unique,
  DROP COLUMN IF EXISTS deleted_by,
  DROP COLUMN IF EXISTS updated_by,
  DROP COLUMN IF EXISTS created_by,
  DROP COLUMN IF EXISTS note,
  DROP COLUMN IF EXISTS code;

DROP TABLE IF EXISTS drug_groups;
DROP TABLE IF EXISTS product_categories;

ALTER TABLE branches
  DROP CONSTRAINT IF EXISTS branches_tenant_id_id_unique;
