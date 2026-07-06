-- name: ListInventoryBalances :many
SELECT ib.tenant_id, ib.branch_id, ib.product_id, p.name AS product_name,
       il.lot_number, il.expiry_date, ib.quantity_base, p.base_unit_name,
       ib.updated_at
FROM inventory_balances ib
JOIN products p ON p.id = ib.product_id
JOIN inventory_lots il ON il.id = ib.inventory_lot_id
WHERE ib.tenant_id = $1
  AND ib.branch_id = $2
  AND ($3::text = '' OR p.name ILIKE '%' || $3 || '%')
ORDER BY p.name, il.expiry_date;

-- name: ListAvailableLotsFEFO :many
SELECT ib.inventory_lot_id, il.lot_number, il.expiry_date, ib.quantity_base
FROM inventory_balances ib
JOIN inventory_lots il ON il.id = ib.inventory_lot_id
WHERE ib.tenant_id = $1
  AND ib.branch_id = $2
  AND ib.product_id = $3
  AND ib.quantity_base > 0
ORDER BY il.expiry_date, il.created_at;

