-- name: CreateProduct :one
INSERT INTO products (
  tenant_id,
  code,
  name,
  product_type,
  category_id,
  manufacturer_id,
  package_spec,
  country_of_origin,
  weight,
  note,
  non_drug_type,
  storage_condition,
  base_unit_name,
  status,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(code),
  sqlc.arg(name),
  sqlc.arg(product_type),
  sqlc.narg(category_id),
  sqlc.narg(manufacturer_id),
  sqlc.narg(package_spec),
  sqlc.narg(country_of_origin),
  sqlc.narg(weight),
  sqlc.narg(note),
  sqlc.narg(non_drug_type),
  sqlc.narg(storage_condition),
  sqlc.arg(base_unit_name),
  'active',
  sqlc.narg(created_by),
  sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET
  code = sqlc.arg(code),
  name = sqlc.arg(name),
  product_type = sqlc.arg(product_type),
  category_id = sqlc.narg(category_id),
  manufacturer_id = sqlc.narg(manufacturer_id),
  package_spec = sqlc.narg(package_spec),
  country_of_origin = sqlc.narg(country_of_origin),
  weight = sqlc.narg(weight),
  note = sqlc.narg(note),
  non_drug_type = sqlc.narg(non_drug_type),
  storage_condition = sqlc.narg(storage_condition),
  base_unit_name = sqlc.arg(base_unit_name),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: GetProduct :one
SELECT *
FROM products
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: GetProductDetail :one
SELECT
  p.id,
  p.tenant_id,
  p.code,
  p.name,
  p.product_type,
  p.category_id,
  pc.name AS category_name,
  p.manufacturer_id,
  m.name AS manufacturer_name,
  p.package_spec,
  p.country_of_origin,
  p.weight,
  p.note,
  p.non_drug_type,
  p.storage_condition,
  p.base_unit_name,
  p.status,
  p.created_at,
  p.created_by,
  p.updated_at,
  p.updated_by,
  p.stopped_at,
  p.stopped_by,
  dd.active_ingredient,
  dd.strength,
  dd.dosage_form,
  dd.route_of_administration,
  dd.registration_number,
  dd.drug_group_id,
  dg.name AS drug_group_name,
  dd.prescription_required,
  dd.special_controlled
FROM products p
LEFT JOIN product_categories pc
  ON pc.tenant_id = p.tenant_id
 AND pc.id = p.category_id
 AND pc.deleted_at IS NULL
LEFT JOIN manufacturers m
  ON m.tenant_id = p.tenant_id
 AND m.id = p.manufacturer_id
 AND m.deleted_at IS NULL
LEFT JOIN drug_details dd
  ON dd.tenant_id = p.tenant_id
 AND dd.product_id = p.id
LEFT JOIN drug_groups dg
  ON dg.tenant_id = dd.tenant_id
 AND dg.id = dd.drug_group_id
 AND dg.deleted_at IS NULL
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND p.id = sqlc.arg(id)
  AND p.deleted_at IS NULL;

-- name: ListProducts :many
SELECT
  p.id,
  p.tenant_id,
  p.code,
  p.name,
  p.product_type,
  p.status,
  p.category_id,
  pc.name AS category_name,
  p.manufacturer_id,
  m.name AS manufacturer_name,
  p.base_unit_name,
  dd.active_ingredient,
  dd.strength,
  dd.dosage_form,
  dd.registration_number,
  dd.prescription_required,
  p.created_at,
  p.updated_at,
  count(*) OVER() AS total_count
FROM products p
LEFT JOIN product_categories pc
  ON pc.tenant_id = p.tenant_id
 AND pc.id = p.category_id
 AND pc.deleted_at IS NULL
LEFT JOIN manufacturers m
  ON m.tenant_id = p.tenant_id
 AND m.id = p.manufacturer_id
 AND m.deleted_at IS NULL
LEFT JOIN drug_details dd
  ON dd.tenant_id = p.tenant_id
 AND dd.product_id = p.id
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND p.deleted_at IS NULL
  AND (sqlc.narg(search)::text IS NULL OR sqlc.narg(search)::text = ''
    OR p.code ILIKE '%' || sqlc.narg(search)::text || '%'
    OR p.name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR dd.active_ingredient ILIKE '%' || sqlc.narg(search)::text || '%'
    OR dd.registration_number ILIKE '%' || sqlc.narg(search)::text || '%'
    OR m.name ILIKE '%' || sqlc.narg(search)::text || '%')
  AND (sqlc.narg(product_type)::text IS NULL OR p.product_type = sqlc.narg(product_type)::text)
  AND (sqlc.narg(status)::text IS NULL OR p.status = sqlc.narg(status)::text)
  AND (sqlc.narg(category_id)::uuid IS NULL OR p.category_id = sqlc.narg(category_id)::uuid)
ORDER BY p.updated_at DESC, p.name
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: QuickSearchProducts :many
SELECT
  p.id AS product_id,
  p.code AS product_code,
  p.name AS product_name,
  p.product_type,
  p.status,
  pu.id AS unit_id,
  pu.unit_name,
  pu.factor_to_base,
  pb.code AS matched_barcode,
  price_row.price AS sale_price,
  dd.active_ingredient,
  dd.prescription_required
FROM products p
JOIN product_units pu
  ON pu.tenant_id = p.tenant_id
 AND pu.product_id = p.id
 AND pu.deleted_at IS NULL
 AND pu.is_sale_unit
LEFT JOIN product_barcodes pb
  ON pb.tenant_id = p.tenant_id
 AND pb.product_id = p.id
 AND pb.product_unit_id = pu.id
 AND pb.deleted_at IS NULL
LEFT JOIN manufacturers m
  ON m.tenant_id = p.tenant_id
 AND m.id = p.manufacturer_id
 AND m.deleted_at IS NULL
LEFT JOIN product_categories pc
  ON pc.tenant_id = p.tenant_id
 AND pc.id = p.category_id
 AND pc.deleted_at IS NULL
LEFT JOIN drug_details dd
  ON dd.tenant_id = p.tenant_id
 AND dd.product_id = p.id
LEFT JOIN LATERAL (
  SELECT pp.price
  FROM product_prices pp
  WHERE pp.tenant_id = p.tenant_id
    AND pp.product_id = p.id
    AND pp.product_unit_id = pu.id
    AND pp.price_type = 'retail'
    AND pp.deleted_at IS NULL
    AND pp.starts_at <= now()
    AND (pp.ends_at IS NULL OR pp.ends_at > now())
    AND (pp.branch_id IS NULL OR pp.branch_id = sqlc.narg(branch_id)::uuid)
  ORDER BY CASE WHEN pp.branch_id = sqlc.narg(branch_id)::uuid THEN 0 ELSE 1 END, pp.starts_at DESC
  LIMIT 1
) price_row ON true
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND p.deleted_at IS NULL
  AND p.status = 'active'
  AND (
    p.code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR p.name ILIKE '%' || sqlc.arg(search)::text || '%'
    OR pb.code = sqlc.arg(search)::text
    OR dd.active_ingredient ILIKE '%' || sqlc.arg(search)::text || '%'
    OR dd.registration_number ILIKE '%' || sqlc.arg(search)::text || '%'
    OR m.name ILIKE '%' || sqlc.arg(search)::text || '%'
    OR pc.name ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY
  CASE
    WHEN pb.code = sqlc.arg(search)::text THEN 0
    WHEN p.code = sqlc.arg(search)::text THEN 1
    WHEN p.name ILIKE sqlc.arg(search)::text || '%' THEN 2
    ELSE 3
  END,
  p.name,
  pu.is_base DESC,
  pu.factor_to_base
LIMIT sqlc.arg(limit_count);

-- name: FindProductByBarcode :one
SELECT
  p.id AS product_id,
  p.tenant_id,
  p.code AS product_code,
  p.name AS product_name,
  p.product_type,
  p.status,
  pb.id AS barcode_id,
  pb.code AS barcode,
  pu.id AS unit_id,
  pu.unit_name,
  pu.factor_to_base,
  dd.active_ingredient,
  dd.prescription_required
FROM product_barcodes pb
JOIN products p
  ON p.tenant_id = pb.tenant_id
 AND p.id = pb.product_id
JOIN product_units pu
  ON pu.tenant_id = pb.tenant_id
 AND pu.product_id = pb.product_id
 AND pu.id = pb.product_unit_id
LEFT JOIN drug_details dd
  ON dd.tenant_id = p.tenant_id
 AND dd.product_id = p.id
WHERE pb.tenant_id = sqlc.arg(tenant_id)
  AND pb.code = sqlc.arg(code)
  AND pb.deleted_at IS NULL
  AND p.deleted_at IS NULL
  AND pu.deleted_at IS NULL;

-- name: GetProductBarcode :one
SELECT *
FROM product_barcodes
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: CreateDrugDetails :one
INSERT INTO drug_details (
  tenant_id,
  product_id,
  active_ingredient,
  strength,
  dosage_form,
  route_of_administration,
  registration_number,
  drug_group_id,
  prescription_required,
  storage_condition,
  special_controlled,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(product_id),
  sqlc.arg(active_ingredient),
  sqlc.narg(strength),
  sqlc.narg(dosage_form),
  sqlc.narg(route_of_administration),
  sqlc.narg(registration_number),
  sqlc.narg(drug_group_id),
  sqlc.arg(prescription_required),
  sqlc.narg(storage_condition),
  sqlc.arg(special_controlled),
  sqlc.narg(created_by),
  sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpsertDrugDetails :one
INSERT INTO drug_details (
  tenant_id,
  product_id,
  active_ingredient,
  strength,
  dosage_form,
  route_of_administration,
  registration_number,
  drug_group_id,
  prescription_required,
  storage_condition,
  special_controlled,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(product_id),
  sqlc.arg(active_ingredient),
  sqlc.narg(strength),
  sqlc.narg(dosage_form),
  sqlc.narg(route_of_administration),
  sqlc.narg(registration_number),
  sqlc.narg(drug_group_id),
  sqlc.arg(prescription_required),
  sqlc.narg(storage_condition),
  sqlc.arg(special_controlled),
  sqlc.narg(updated_by),
  sqlc.narg(updated_by)
)
ON CONFLICT (product_id)
DO UPDATE SET
  active_ingredient = EXCLUDED.active_ingredient,
  strength = EXCLUDED.strength,
  dosage_form = EXCLUDED.dosage_form,
  route_of_administration = EXCLUDED.route_of_administration,
  registration_number = EXCLUDED.registration_number,
  drug_group_id = EXCLUDED.drug_group_id,
  prescription_required = EXCLUDED.prescription_required,
  storage_condition = EXCLUDED.storage_condition,
  special_controlled = EXCLUDED.special_controlled,
  updated_by = EXCLUDED.updated_by,
  updated_at = now()
RETURNING *;

-- name: DeleteDrugDetails :exec
DELETE FROM drug_details
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id);

-- name: CreateProductUnit :one
INSERT INTO product_units (
  tenant_id,
  product_id,
  code,
  unit_name,
  factor_to_base,
  is_base,
  is_purchase_unit,
  is_sale_unit,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(product_id),
  sqlc.arg(code),
  sqlc.arg(unit_name),
  sqlc.arg(factor_to_base),
  sqlc.arg(is_base),
  sqlc.arg(is_purchase_unit),
  sqlc.arg(is_sale_unit),
  sqlc.narg(created_by),
  sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpdateProductUnit :one
UPDATE product_units
SET
  code = sqlc.arg(code),
  unit_name = sqlc.arg(unit_name),
  factor_to_base = sqlc.arg(factor_to_base),
  is_base = sqlc.arg(is_base),
  is_purchase_unit = sqlc.arg(is_purchase_unit),
  is_sale_unit = sqlc.arg(is_sale_unit),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: ListProductUnits :many
SELECT *
FROM product_units
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND deleted_at IS NULL
ORDER BY is_base DESC, factor_to_base, unit_name;

-- name: GetProductUnit :one
SELECT *
FROM product_units
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: GetBaseUnitByProduct :one
SELECT *
FROM product_units
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND is_base
  AND deleted_at IS NULL;

-- name: ProductUnitNameExists :one
SELECT EXISTS (
  SELECT 1
  FROM product_units
  WHERE tenant_id = sqlc.arg(tenant_id)
    AND product_id = sqlc.arg(product_id)
    AND lower(unit_name) = lower(sqlc.arg(unit_name))
    AND deleted_at IS NULL
    AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid)
) AS exists;

-- name: GetProductUnitByName :one
SELECT *
FROM product_units
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND lower(unit_name) = lower(sqlc.arg(unit_name))
  AND deleted_at IS NULL
ORDER BY is_base DESC, created_at
LIMIT 1;

-- name: CountOtherActiveProductUnits :one
SELECT count(*)::bigint
FROM product_units
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id <> sqlc.arg(exclude_id)
  AND deleted_at IS NULL;

-- name: ProductUnitHasTransactions :one
SELECT EXISTS (
  SELECT 1 FROM purchase_receipt_items pri
  WHERE pri.tenant_id = sqlc.arg(tenant_id)
    AND pri.product_id = sqlc.arg(product_id)
    AND pri.product_unit_id = sqlc.arg(product_unit_id)
  UNION ALL
  SELECT 1 FROM sales_invoice_items sii
  WHERE sii.tenant_id = sqlc.arg(tenant_id)
    AND sii.product_id = sqlc.arg(product_id)
    AND sii.product_unit_id = sqlc.arg(product_unit_id)
) AS has_transactions;

-- name: ClearProductBaseUnits :exec
UPDATE product_units
SET is_base = false,
    updated_by = sqlc.narg(updated_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND deleted_at IS NULL;

-- name: SetProductBaseUnit :one
UPDATE product_units
SET is_base = true,
    factor_to_base = 1,
    updated_by = sqlc.narg(updated_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteProductUnit :exec
UPDATE product_units
SET deleted_at = now(),
    deleted_by = sqlc.narg(deleted_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: CreateUnitConversion :one
INSERT INTO unit_conversions (
  tenant_id,
  product_id,
  from_unit_id,
  to_unit_id,
  factor,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(product_id),
  sqlc.arg(from_unit_id),
  sqlc.arg(to_unit_id),
  sqlc.arg(factor),
  sqlc.narg(created_by),
  sqlc.narg(updated_by)
)
RETURNING *;

-- name: ListUnitConversions :many
SELECT *
FROM unit_conversions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND deleted_at IS NULL
ORDER BY created_at;

-- name: GetUnitConversion :one
SELECT *
FROM unit_conversions
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: UpdateUnitConversion :one
UPDATE unit_conversions
SET
  from_unit_id = sqlc.arg(from_unit_id),
  to_unit_id = sqlc.arg(to_unit_id),
  factor = sqlc.arg(factor),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteUnitConversion :exec
UPDATE unit_conversions
SET deleted_at = now(),
    deleted_by = sqlc.narg(deleted_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: CreateProductBarcode :one
INSERT INTO product_barcodes (
  tenant_id,
  product_id,
  product_unit_id,
  code,
  is_default
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(product_id),
  sqlc.arg(product_unit_id),
  sqlc.arg(code),
  sqlc.arg(is_default)
)
RETURNING *;

-- name: UpdateProductBarcode :one
UPDATE product_barcodes
SET
  product_unit_id = sqlc.arg(product_unit_id),
  code = sqlc.arg(code),
  is_default = sqlc.arg(is_default),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: ListProductBarcodes :many
SELECT *
FROM product_barcodes
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND deleted_at IS NULL
ORDER BY is_default DESC, code;

-- name: SoftDeleteProductBarcode :exec
UPDATE product_barcodes
SET deleted_at = now(),
    deleted_by = sqlc.narg(deleted_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: CreateProductPrice :one
INSERT INTO product_prices (
  tenant_id,
  branch_id,
  product_id,
  product_unit_id,
  price_type,
  price,
  currency,
  starts_at,
  ends_at,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.narg(branch_id),
  sqlc.arg(product_id),
  sqlc.arg(product_unit_id),
  sqlc.arg(price_type),
  sqlc.arg(price),
  sqlc.arg(currency),
  sqlc.arg(starts_at),
  sqlc.narg(ends_at),
  sqlc.narg(created_by),
  sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpdateProductPrice :one
UPDATE product_prices
SET
  branch_id = sqlc.narg(branch_id),
  product_unit_id = sqlc.arg(product_unit_id),
  price_type = sqlc.arg(price_type),
  price = sqlc.arg(price),
  currency = sqlc.arg(currency),
  starts_at = sqlc.arg(starts_at),
  ends_at = sqlc.narg(ends_at),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: ListProductPrices :many
SELECT *
FROM product_prices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND deleted_at IS NULL
ORDER BY branch_id NULLS FIRST, price_type, starts_at DESC;

-- name: GetProductPrice :one
SELECT *
FROM product_prices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: GetCurrentProductPrice :one
SELECT *
FROM product_prices
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND product_unit_id = sqlc.arg(product_unit_id)
  AND price_type = sqlc.arg(price_type)
  AND deleted_at IS NULL
  AND starts_at <= sqlc.arg(at_time)
  AND (ends_at IS NULL OR ends_at > sqlc.arg(at_time))
  AND (
    (sqlc.narg(branch_id)::uuid IS NULL AND branch_id IS NULL)
    OR branch_id = sqlc.narg(branch_id)::uuid
  )
ORDER BY starts_at DESC
LIMIT 1;

-- name: CheckOverlappingEffectivePrice :one
SELECT EXISTS (
  SELECT 1
  FROM product_prices
  WHERE tenant_id = sqlc.arg(tenant_id)
    AND product_id = sqlc.arg(product_id)
    AND product_unit_id = sqlc.arg(product_unit_id)
    AND price_type = sqlc.arg(price_type)
    AND deleted_at IS NULL
    AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid)
    AND (
      (sqlc.narg(branch_id)::uuid IS NULL AND branch_id IS NULL)
      OR branch_id = sqlc.narg(branch_id)::uuid
    )
    AND starts_at < COALESCE(sqlc.narg(ends_at)::timestamptz, 'infinity'::timestamptz)
    AND COALESCE(ends_at, 'infinity'::timestamptz) > sqlc.arg(starts_at)
) AS exists;

-- name: SoftDeleteProductPrice :exec
UPDATE product_prices
SET deleted_at = now(),
    deleted_by = sqlc.narg(deleted_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: CreateProductPriceHistory :one
INSERT INTO product_price_history (
  tenant_id,
  product_price_id,
  product_id,
  product_unit_id,
  branch_id,
  price_type,
  old_price,
  new_price,
  changed_by,
  reason
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(product_price_id),
  sqlc.arg(product_id),
  sqlc.arg(product_unit_id),
  sqlc.narg(branch_id),
  sqlc.arg(price_type),
  sqlc.narg(old_price),
  sqlc.arg(new_price),
  sqlc.narg(changed_by),
  sqlc.narg(reason)
)
RETURNING *;

-- name: ListProductPriceHistory :many
SELECT *
FROM product_price_history
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
ORDER BY changed_at DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: CreateProductLocation :one
INSERT INTO product_locations (
  tenant_id,
  branch_id,
  product_id,
  location_name,
  note,
  is_default,
  created_by,
  updated_by
) VALUES (
  sqlc.arg(tenant_id),
  sqlc.arg(branch_id),
  sqlc.arg(product_id),
  sqlc.arg(location_name),
  sqlc.narg(note),
  sqlc.arg(is_default),
  sqlc.narg(created_by),
  sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpdateProductLocation :one
UPDATE product_locations
SET
  location_name = sqlc.arg(location_name),
  note = sqlc.narg(note),
  is_default = sqlc.arg(is_default),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND branch_id = sqlc.arg(branch_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: ListProductLocations :many
SELECT *
FROM product_locations
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND deleted_at IS NULL
ORDER BY branch_id, is_default DESC, location_name;

-- name: GetProductLocation :one
SELECT *
FROM product_locations
WHERE tenant_id = sqlc.arg(tenant_id)
  AND branch_id = sqlc.arg(branch_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: GetProductLocationByID :one
SELECT *
FROM product_locations
WHERE tenant_id = sqlc.arg(tenant_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: SoftDeleteProductLocation :exec
UPDATE product_locations
SET deleted_at = now(),
    deleted_by = sqlc.narg(deleted_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND branch_id = sqlc.arg(branch_id)
  AND product_id = sqlc.arg(product_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: StopSellingProduct :one
UPDATE products
SET status = 'stopped',
    stopped_at = now(),
    stopped_by = sqlc.narg(stopped_by),
    updated_by = sqlc.narg(stopped_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteProduct :one
UPDATE products
SET deleted_at = now(),
    deleted_by = sqlc.narg(deleted_by),
    updated_by = sqlc.narg(deleted_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: ProductHasTransactions :one
SELECT EXISTS (
  SELECT 1 FROM purchase_receipt_items pri
  WHERE pri.tenant_id = sqlc.arg(tenant_id)
    AND pri.product_id = sqlc.arg(product_id)
  UNION ALL
  SELECT 1 FROM sales_invoice_items sii
  WHERE sii.tenant_id = sqlc.arg(tenant_id)
    AND sii.product_id = sqlc.arg(product_id)
  UNION ALL
  SELECT 1 FROM inventory_movements im
  WHERE im.tenant_id = sqlc.arg(tenant_id)
    AND im.product_id = sqlc.arg(product_id)
) AS has_transactions;

-- name: ProductCodeExists :one
SELECT EXISTS (
  SELECT 1
  FROM products
  WHERE tenant_id = sqlc.arg(tenant_id)
    AND lower(code) = lower(sqlc.arg(code))
    AND deleted_at IS NULL
    AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid)
) AS exists;

-- name: GetProductByCode :one
SELECT *
FROM products
WHERE tenant_id = sqlc.arg(tenant_id)
  AND lower(code) = lower(sqlc.arg(code))
  AND deleted_at IS NULL;

-- name: ProductBarcodeExists :one
SELECT EXISTS (
  SELECT 1
  FROM product_barcodes
  WHERE tenant_id = sqlc.arg(tenant_id)
    AND code = sqlc.arg(code)
    AND deleted_at IS NULL
    AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid)
) AS exists;

-- name: ProductUnitCodeExists :one
SELECT EXISTS (
  SELECT 1
  FROM product_units
  WHERE tenant_id = sqlc.arg(tenant_id)
    AND product_id = sqlc.arg(product_id)
    AND lower(code) = lower(sqlc.arg(code))
    AND deleted_at IS NULL
    AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid)
) AS exists;

-- name: GetManufacturerByName :one
SELECT *
FROM manufacturers
WHERE tenant_id = sqlc.arg(tenant_id)
  AND lower(name) = lower(sqlc.arg(name))
  AND deleted_at IS NULL
ORDER BY created_at
LIMIT 1;

-- name: ListManufacturersForProductForm :many
SELECT id, code, name, country
FROM manufacturers
WHERE tenant_id = sqlc.arg(tenant_id)
  AND deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR name ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY name
LIMIT sqlc.arg(limit_count);

-- name: CreateManufacturer :one
INSERT INTO manufacturers (tenant_id, code, name, country, created_by, updated_by)
VALUES (sqlc.arg(tenant_id), sqlc.arg(code), sqlc.arg(name), sqlc.narg(country), sqlc.narg(created_by), sqlc.narg(updated_by))
RETURNING *;

-- name: GetProductCategoryByName :one
SELECT *
FROM product_categories
WHERE tenant_id = sqlc.arg(tenant_id)
  AND lower(name) = lower(sqlc.arg(name))
  AND deleted_at IS NULL
ORDER BY created_at
LIMIT 1;

-- name: ListProductCategoriesForProductForm :many
SELECT id, code, name
FROM product_categories
WHERE tenant_id = sqlc.arg(tenant_id)
  AND deleted_at IS NULL
  AND is_active = true
  AND (
    sqlc.arg(search)::text = ''
    OR code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR name ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY name
LIMIT sqlc.arg(limit_count);

-- name: CreateProductCategory :one
INSERT INTO product_categories (tenant_id, code, name, created_at, updated_at)
VALUES (sqlc.arg(tenant_id), sqlc.arg(code), sqlc.arg(name), now(), now())
RETURNING *;

-- name: GetDrugGroupByName :one
SELECT *
FROM drug_groups
WHERE tenant_id = sqlc.arg(tenant_id)
  AND lower(name) = lower(sqlc.arg(name))
  AND deleted_at IS NULL
ORDER BY created_at
LIMIT 1;

-- name: CreateDrugGroup :one
INSERT INTO drug_groups (tenant_id, code, name, created_at, updated_at)
VALUES (sqlc.arg(tenant_id), sqlc.arg(code), sqlc.arg(name), now(), now())
RETURNING *;

-- name: GetBranchByCode :one
SELECT *
FROM branches
WHERE tenant_id = sqlc.arg(tenant_id)
  AND code = sqlc.arg(code)
  AND deleted_at IS NULL;

-- name: CreateProductImportLog :one
INSERT INTO product_import_logs (
  id,
  tenant_id,
  user_id,
  file_name,
  status,
  success_count,
  failed_count,
  created_count,
  updated_count,
  error_summary,
  started_at,
  finished_at
) VALUES (
  sqlc.arg(id),
  sqlc.arg(tenant_id),
  sqlc.narg(user_id),
  sqlc.arg(file_name),
  sqlc.arg(status),
  sqlc.arg(success_count),
  sqlc.arg(failed_count),
  sqlc.arg(created_count),
  sqlc.arg(updated_count),
  sqlc.arg(error_summary),
  sqlc.arg(started_at),
  sqlc.narg(finished_at)
)
RETURNING *;

-- name: ListProductImportLogs :many
SELECT *
FROM product_import_logs
WHERE tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count) OFFSET sqlc.arg(offset_count);

-- name: GetProductImportLog :one
SELECT *
FROM product_import_logs
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id);

-- name: ExportProducts :many
SELECT
  p.id,
  p.code,
  p.name,
  p.product_type,
  p.non_drug_type,
  pc.name AS category_name,
  p.package_spec,
  m.name AS manufacturer_name,
  p.country_of_origin,
  p.weight,
  p.note,
  p.status,
  dd.prescription_required
FROM products p
LEFT JOIN product_categories pc ON pc.tenant_id = p.tenant_id AND pc.id = p.category_id
LEFT JOIN manufacturers m ON m.tenant_id = p.tenant_id AND m.id = p.manufacturer_id
LEFT JOIN drug_details dd ON dd.tenant_id = p.tenant_id AND dd.product_id = p.id
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND p.deleted_at IS NULL
  AND (sqlc.narg(keyword)::text IS NULL OR sqlc.narg(keyword)::text = ''
    OR p.code ILIKE '%' || sqlc.narg(keyword)::text || '%'
    OR p.name ILIKE '%' || sqlc.narg(keyword)::text || '%')
  AND (sqlc.narg(product_type)::text IS NULL OR p.product_type = sqlc.narg(product_type)::text)
  AND (sqlc.narg(category_id)::uuid IS NULL OR p.category_id = sqlc.narg(category_id)::uuid)
  AND (sqlc.narg(status)::text IS NULL OR p.status = sqlc.narg(status)::text)
  AND (sqlc.narg(manufacturer_id)::uuid IS NULL OR p.manufacturer_id = sqlc.narg(manufacturer_id)::uuid)
  AND (sqlc.narg(is_prescription)::boolean IS NULL OR COALESCE(dd.prescription_required, false) = sqlc.narg(is_prescription)::boolean)
ORDER BY p.code;

-- name: ExportDrugDetails :many
SELECT
  p.code AS product_code,
  dd.active_ingredient,
  dd.strength,
  dd.dosage_form,
  dd.route_of_administration,
  dd.registration_number,
  dg.name AS drug_group_name,
  dd.prescription_required,
  dd.storage_condition,
  dd.special_controlled
FROM drug_details dd
JOIN products p ON p.tenant_id = dd.tenant_id AND p.id = dd.product_id
LEFT JOIN drug_groups dg ON dg.tenant_id = dd.tenant_id AND dg.id = dd.drug_group_id
WHERE dd.tenant_id = sqlc.arg(tenant_id)
  AND p.deleted_at IS NULL
ORDER BY p.code;

-- name: ExportProductUnits :many
SELECT p.code AS product_code, pu.unit_name, pu.is_base, pu.factor_to_base, pu.is_sale_unit, pu.is_purchase_unit
FROM product_units pu
JOIN products p ON p.tenant_id = pu.tenant_id AND p.id = pu.product_id
WHERE pu.tenant_id = sqlc.arg(tenant_id)
  AND pu.deleted_at IS NULL
  AND p.deleted_at IS NULL
ORDER BY p.code, pu.is_base DESC, pu.factor_to_base;

-- name: ExportProductBarcodes :many
SELECT p.code AS product_code, pu.unit_name, pb.code AS barcode, pb.is_default
FROM product_barcodes pb
JOIN products p ON p.tenant_id = pb.tenant_id AND p.id = pb.product_id
LEFT JOIN product_units pu ON pu.tenant_id = pb.tenant_id AND pu.product_id = pb.product_id AND pu.id = pb.product_unit_id
WHERE pb.tenant_id = sqlc.arg(tenant_id)
  AND pb.deleted_at IS NULL
  AND p.deleted_at IS NULL
ORDER BY p.code, pb.code;

-- name: ExportProductPrices :many
SELECT p.code AS product_code, pu.unit_name, b.code AS branch_code, pp.price_type, pp.price, pp.starts_at, pp.ends_at
FROM product_prices pp
JOIN products p ON p.tenant_id = pp.tenant_id AND p.id = pp.product_id
JOIN product_units pu ON pu.tenant_id = pp.tenant_id AND pu.product_id = pp.product_id AND pu.id = pp.product_unit_id
LEFT JOIN branches b ON b.tenant_id = pp.tenant_id AND b.id = pp.branch_id
WHERE pp.tenant_id = sqlc.arg(tenant_id)
  AND pp.deleted_at IS NULL
  AND p.deleted_at IS NULL
ORDER BY p.code, pp.price_type, b.code NULLS FIRST;

-- name: ExportProductLocations :many
SELECT p.code AS product_code, b.code AS branch_code, pl.location_name, pl.note
FROM product_locations pl
JOIN products p ON p.tenant_id = pl.tenant_id AND p.id = pl.product_id
JOIN branches b ON b.tenant_id = pl.tenant_id AND b.id = pl.branch_id
WHERE pl.tenant_id = sqlc.arg(tenant_id)
  AND pl.deleted_at IS NULL
  AND p.deleted_at IS NULL
ORDER BY p.code, b.code, pl.location_name;
