-- name: ListLegacyProducts :many
SELECT id, tenant_id, name, active_ingredient, strength, dosage_form,
       registration_number, prescription_required, base_unit_name, status,
       created_at, updated_at
FROM products
WHERE tenant_id = $1
  AND deleted_at IS NULL
  AND ($2::text = '' OR name ILIKE '%' || $2 || '%' OR active_ingredient ILIKE '%' || $2 || '%')
ORDER BY name
LIMIT $3 OFFSET $4;

-- name: GetProductByBarcode :one
SELECT p.id, p.tenant_id, p.name, p.active_ingredient, p.strength,
       p.dosage_form, p.prescription_required, pu.id AS unit_id,
       pu.unit_name, pu.factor_to_base
FROM product_barcodes b
JOIN products p ON p.id = b.product_id AND p.tenant_id = b.tenant_id
LEFT JOIN product_units pu ON pu.id = b.product_unit_id
WHERE b.tenant_id = $1
  AND b.code = $2
  AND b.deleted_at IS NULL
  AND p.deleted_at IS NULL;
