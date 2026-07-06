-- name: SearchPOSProducts :many
SELECT
  p.id AS product_id,
  p.code AS product_code,
  p.name AS product_name,
  pu.id AS unit_id,
  pu.unit_name,
  pu.factor_to_base,
  COALESCE(price_row.price, 0)::numeric(18,2) AS sale_price,
  pb.code AS matched_barcode,
  dd.active_ingredient,
  dd.registration_number,
  COALESCE(dd.prescription_required, false)::boolean AS prescription_required,
  COALESCE(stock.quantity_base, 0)::numeric(18,6) AS available_quantity_base,
  next_lot.lot_number AS next_lot_number,
  next_lot.expiry_date AS next_expiry_date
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
    AND (pp.branch_id IS NULL OR pp.branch_id = sqlc.arg(branch_id))
  ORDER BY CASE WHEN pp.branch_id = sqlc.arg(branch_id) THEN 0 ELSE 1 END, pp.starts_at DESC
  LIMIT 1
) price_row ON true
LEFT JOIN LATERAL (
  SELECT sum(ib.quantity_base)::numeric(18,6) AS quantity_base
  FROM inventory_balances ib
  JOIN inventory_lots il
    ON il.tenant_id = ib.tenant_id
   AND il.id = ib.inventory_lot_id
  WHERE ib.tenant_id = p.tenant_id
    AND ib.branch_id = sqlc.arg(branch_id)
    AND ib.product_id = p.id
    AND ib.quantity_base > 0
    AND il.expiry_date >= CURRENT_DATE
) stock ON true
LEFT JOIN LATERAL (
  SELECT il.lot_number, il.expiry_date
  FROM inventory_balances ib
  JOIN inventory_lots il
    ON il.tenant_id = ib.tenant_id
   AND il.id = ib.inventory_lot_id
  WHERE ib.tenant_id = p.tenant_id
    AND ib.branch_id = sqlc.arg(branch_id)
    AND ib.product_id = p.id
    AND ib.quantity_base > 0
    AND il.expiry_date >= CURRENT_DATE
  ORDER BY il.expiry_date, il.created_at, il.id
  LIMIT 1
) next_lot ON true
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND p.deleted_at IS NULL
  AND p.status = 'active'
  AND (
    p.code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR p.name ILIKE '%' || sqlc.arg(search)::text || '%'
    OR pb.code = sqlc.arg(search)::text
    OR dd.active_ingredient ILIKE '%' || sqlc.arg(search)::text || '%'
    OR dd.registration_number ILIKE '%' || sqlc.arg(search)::text || '%'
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

-- name: ListProductLotsFEFOForUpdate :many
SELECT
  ib.inventory_lot_id,
  ib.quantity_base,
  il.lot_number,
  il.expiry_date
FROM inventory_balances ib
JOIN inventory_lots il
  ON il.tenant_id = ib.tenant_id
 AND il.id = ib.inventory_lot_id
WHERE ib.tenant_id = sqlc.arg(tenant_id)
  AND ib.branch_id = sqlc.arg(branch_id)
  AND ib.product_id = sqlc.arg(product_id)
  AND ib.quantity_base > 0
  AND il.expiry_date >= CURRENT_DATE
ORDER BY il.expiry_date, il.created_at, il.id
FOR UPDATE OF ib;

-- name: GetSalesOrderForUpdate :one
SELECT *
FROM sales_orders
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
FOR UPDATE;
