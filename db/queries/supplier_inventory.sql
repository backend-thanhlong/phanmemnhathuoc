-- name: ListSuppliers :many
SELECT
  s.*,
  COALESCE(receipts.total_payable, 0)::numeric(18,2) AS total_purchased,
  COALESCE(payments.total_paid, 0)::numeric(18,2) AS total_paid,
  (COALESCE(receipts.total_payable, 0) - COALESCE(payments.total_paid, 0))::numeric(18,2) AS debt_amount
FROM suppliers s
LEFT JOIN (
  SELECT tenant_id, supplier_id, sum(payable_amount) AS total_payable
  FROM purchase_receipts
  WHERE status = 'confirmed'
    AND canceled_at IS NULL
  GROUP BY tenant_id, supplier_id
) receipts ON receipts.tenant_id = s.tenant_id AND receipts.supplier_id = s.id
LEFT JOIN (
  SELECT tenant_id, supplier_id, sum(amount) AS total_paid
  FROM supplier_payments
  WHERE canceled_at IS NULL
  GROUP BY tenant_id, supplier_id
) payments ON payments.tenant_id = s.tenant_id AND payments.supplier_id = s.id
WHERE s.tenant_id = sqlc.arg(tenant_id)
  AND s.deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR s.name ILIKE '%' || sqlc.arg(search)::text || '%'
    OR s.code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(s.tax_code, '') ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(s.phone, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY s.name
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: CountSuppliers :one
SELECT count(*)::bigint
FROM suppliers s
WHERE s.tenant_id = sqlc.arg(tenant_id)
  AND s.deleted_at IS NULL
  AND (
    sqlc.arg(search)::text = ''
    OR s.name ILIKE '%' || sqlc.arg(search)::text || '%'
    OR s.code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(s.tax_code, '') ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(s.phone, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  );

-- name: GetSupplier :one
SELECT
  s.*,
  COALESCE(receipts.total_payable, 0)::numeric(18,2) AS total_purchased,
  COALESCE(payments.total_paid, 0)::numeric(18,2) AS total_paid,
  (COALESCE(receipts.total_payable, 0) - COALESCE(payments.total_paid, 0))::numeric(18,2) AS debt_amount
FROM suppliers s
LEFT JOIN (
  SELECT tenant_id, supplier_id, sum(payable_amount) AS total_payable
  FROM purchase_receipts
  WHERE status = 'confirmed'
    AND canceled_at IS NULL
  GROUP BY tenant_id, supplier_id
) receipts ON receipts.tenant_id = s.tenant_id AND receipts.supplier_id = s.id
LEFT JOIN (
  SELECT tenant_id, supplier_id, sum(amount) AS total_paid
  FROM supplier_payments
  WHERE canceled_at IS NULL
  GROUP BY tenant_id, supplier_id
) payments ON payments.tenant_id = s.tenant_id AND payments.supplier_id = s.id
WHERE s.tenant_id = sqlc.arg(tenant_id)
  AND s.id = sqlc.arg(id)
  AND s.deleted_at IS NULL;

-- name: SupplierCodeExists :one
SELECT EXISTS (
  SELECT 1
  FROM suppliers
  WHERE tenant_id = sqlc.arg(tenant_id)
    AND lower(code) = lower(sqlc.arg(code))
    AND deleted_at IS NULL
    AND (sqlc.narg(exclude_id)::uuid IS NULL OR id <> sqlc.narg(exclude_id)::uuid)
)::boolean;

-- name: CreateSupplier :one
INSERT INTO suppliers (
  tenant_id, code, name, tax_code, address, phone, email, contact_name, note, status, created_by, updated_by
) VALUES (
  sqlc.arg(tenant_id), sqlc.arg(code), sqlc.arg(name), sqlc.narg(tax_code), sqlc.narg(address),
  sqlc.narg(phone), sqlc.narg(email), sqlc.narg(contact_name), sqlc.narg(note), sqlc.arg(status),
  sqlc.narg(created_by), sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpdateSupplier :one
UPDATE suppliers
SET
  code = sqlc.arg(code),
  name = sqlc.arg(name),
  tax_code = sqlc.narg(tax_code),
  address = sqlc.narg(address),
  phone = sqlc.narg(phone),
  email = sqlc.narg(email),
  contact_name = sqlc.narg(contact_name),
  note = sqlc.narg(note),
  status = sqlc.arg(status),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteSupplier :one
UPDATE suppliers
SET deleted_at = now(), deleted_by = sqlc.narg(deleted_by), updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING *;

-- name: CreatePurchaseReceipt :one
INSERT INTO purchase_receipts (
  tenant_id, branch_id, supplier_id, purchase_order_id, receipt_no, document_no, invoice_no,
  received_at, received_by, note, status, subtotal, tax_amount, discount_amount, total_amount,
  paid_amount, payable_amount, created_by, updated_by
) VALUES (
  sqlc.arg(tenant_id), sqlc.arg(branch_id), sqlc.arg(supplier_id), sqlc.narg(purchase_order_id),
  sqlc.arg(receipt_no), sqlc.narg(document_no), sqlc.narg(invoice_no), sqlc.arg(received_at),
  sqlc.narg(received_by), sqlc.narg(note), 'draft', sqlc.arg(subtotal), sqlc.arg(tax_amount),
  sqlc.arg(discount_amount), sqlc.arg(total_amount), 0, sqlc.arg(total_amount),
  sqlc.narg(created_by), sqlc.narg(updated_by)
)
RETURNING *;

-- name: UpdatePurchaseReceiptDraft :one
UPDATE purchase_receipts
SET
  supplier_id = sqlc.arg(supplier_id),
  purchase_order_id = sqlc.narg(purchase_order_id),
  document_no = sqlc.narg(document_no),
  invoice_no = sqlc.narg(invoice_no),
  received_at = sqlc.arg(received_at),
  received_by = sqlc.narg(received_by),
  note = sqlc.narg(note),
  subtotal = sqlc.arg(subtotal),
  tax_amount = sqlc.arg(tax_amount),
  discount_amount = sqlc.arg(discount_amount),
  total_amount = sqlc.arg(total_amount),
  payable_amount = sqlc.arg(total_amount),
  updated_by = sqlc.narg(updated_by),
  updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND status = 'draft'
RETURNING *;

-- name: ListPurchaseReceipts :many
SELECT pr.*, s.name AS supplier_name, b.name AS branch_name
FROM purchase_receipts pr
JOIN suppliers s ON s.tenant_id = pr.tenant_id AND s.id = pr.supplier_id
JOIN branches b ON b.tenant_id = pr.tenant_id AND b.id = pr.branch_id
WHERE pr.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(branch_id)::uuid IS NULL OR pr.branch_id = sqlc.narg(branch_id)::uuid)
  AND (sqlc.arg(status)::text = '' OR pr.status = sqlc.arg(status)::text)
  AND (
    sqlc.arg(search)::text = ''
    OR pr.receipt_no ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(pr.invoice_no, '') ILIKE '%' || sqlc.arg(search)::text || '%'
    OR s.name ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY pr.received_at DESC, pr.created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: CountPurchaseReceipts :one
SELECT count(*)::bigint
FROM purchase_receipts pr
JOIN suppliers s ON s.tenant_id = pr.tenant_id AND s.id = pr.supplier_id
WHERE pr.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(branch_id)::uuid IS NULL OR pr.branch_id = sqlc.narg(branch_id)::uuid)
  AND (sqlc.arg(status)::text = '' OR pr.status = sqlc.arg(status)::text)
  AND (
    sqlc.arg(search)::text = ''
    OR pr.receipt_no ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(pr.invoice_no, '') ILIKE '%' || sqlc.arg(search)::text || '%'
    OR s.name ILIKE '%' || sqlc.arg(search)::text || '%'
  );

-- name: GetPurchaseReceipt :one
SELECT pr.*, s.name AS supplier_name, b.name AS branch_name
FROM purchase_receipts pr
JOIN suppliers s ON s.tenant_id = pr.tenant_id AND s.id = pr.supplier_id
JOIN branches b ON b.tenant_id = pr.tenant_id AND b.id = pr.branch_id
WHERE pr.tenant_id = sqlc.arg(tenant_id)
  AND pr.id = sqlc.arg(id);

-- name: GetPurchaseReceiptForUpdate :one
SELECT *
FROM purchase_receipts
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
FOR UPDATE;

-- name: DeletePurchaseReceiptItems :exec
DELETE FROM purchase_receipt_items
WHERE tenant_id = sqlc.arg(tenant_id)
  AND purchase_receipt_id = sqlc.arg(purchase_receipt_id);

-- name: CreatePurchaseReceiptItem :one
INSERT INTO purchase_receipt_items (
  tenant_id, purchase_receipt_id, product_id, product_unit_id, inventory_lot_id,
  quantity, factor_to_base, base_quantity, unit_price, line_total,
  lot_number, expiry_date, unit_name, tax_rate, tax_amount, discount_amount, note
) VALUES (
  sqlc.arg(tenant_id), sqlc.arg(purchase_receipt_id), sqlc.arg(product_id), sqlc.arg(product_unit_id),
  sqlc.arg(inventory_lot_id), sqlc.arg(quantity), sqlc.arg(factor_to_base), sqlc.arg(base_quantity),
  sqlc.arg(unit_price), sqlc.arg(line_total), sqlc.arg(lot_number), sqlc.arg(expiry_date),
  sqlc.arg(unit_name), sqlc.arg(tax_rate), sqlc.arg(tax_amount), sqlc.arg(discount_amount), sqlc.narg(note)
)
RETURNING *;

-- name: ListPurchaseReceiptItems :many
SELECT pri.*, p.code AS product_code, p.name AS product_name
FROM purchase_receipt_items pri
JOIN products p ON p.tenant_id = pri.tenant_id AND p.id = pri.product_id
WHERE pri.tenant_id = sqlc.arg(tenant_id)
  AND pri.purchase_receipt_id = sqlc.arg(purchase_receipt_id)
ORDER BY pri.created_at, pri.id;

-- name: ConfirmPurchaseReceipt :one
UPDATE purchase_receipts
SET status = 'confirmed',
    confirmed_at = now(),
    confirmed_by = sqlc.narg(confirmed_by),
    updated_by = sqlc.narg(confirmed_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND status = 'draft'
RETURNING *;

-- name: CancelPurchaseReceipt :one
UPDATE purchase_receipts
SET status = 'canceled',
    canceled_at = now(),
    canceled_by = sqlc.narg(canceled_by),
    cancel_reason = sqlc.narg(cancel_reason),
    updated_by = sqlc.narg(canceled_by),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND status = 'confirmed'
RETURNING *;

-- name: UpsertInventoryLotForPurchase :one
INSERT INTO inventory_lots (
  tenant_id, branch_id, product_id, lot_number, expiry_date, purchase_price,
  purchase_receipt_id, purchase_receipt_item_id, received_quantity_base, remaining_quantity_base
) VALUES (
  sqlc.arg(tenant_id), sqlc.arg(branch_id), sqlc.arg(product_id), sqlc.arg(lot_number), sqlc.arg(expiry_date),
  sqlc.arg(purchase_price), sqlc.narg(purchase_receipt_id), sqlc.narg(purchase_receipt_item_id), 0, 0
)
ON CONFLICT (tenant_id, branch_id, product_id, lot_number, expiry_date)
DO UPDATE SET purchase_price = EXCLUDED.purchase_price,
              updated_at = now()
RETURNING *;

-- name: AddInventoryLotQuantity :one
UPDATE inventory_lots
SET received_quantity_base = received_quantity_base + sqlc.arg(quantity_base),
    remaining_quantity_base = remaining_quantity_base + sqlc.arg(quantity_base),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
RETURNING *;

-- name: SubtractInventoryLotQuantity :one
UPDATE inventory_lots
SET remaining_quantity_base = remaining_quantity_base - sqlc.arg(quantity_base),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND remaining_quantity_base >= sqlc.arg(quantity_base)
RETURNING *;

-- name: GetInventoryBalanceForUpdate :one
SELECT *
FROM inventory_balances
WHERE tenant_id = sqlc.arg(tenant_id)
  AND branch_id = sqlc.arg(branch_id)
  AND product_id = sqlc.arg(product_id)
  AND inventory_lot_id = sqlc.arg(inventory_lot_id)
FOR UPDATE;

-- name: UpsertInventoryBalanceDelta :one
INSERT INTO inventory_balances (
  tenant_id, branch_id, product_id, inventory_lot_id, quantity_base, updated_at
) VALUES (
  sqlc.arg(tenant_id), sqlc.arg(branch_id), sqlc.arg(product_id), sqlc.arg(inventory_lot_id),
  sqlc.arg(delta_quantity_base), now()
)
ON CONFLICT (tenant_id, branch_id, product_id, inventory_lot_id)
DO UPDATE SET quantity_base = inventory_balances.quantity_base + EXCLUDED.quantity_base,
              updated_at = now()
RETURNING *;

-- name: InsertInventoryMovement :one
INSERT INTO inventory_movements (
  tenant_id, branch_id, product_id, product_unit_id, inventory_lot_id, movement_no,
  movement_type, source_type, source_id, quantity_base, before_quantity_base, after_quantity_base,
  unit_price, note, created_by
) VALUES (
  sqlc.arg(tenant_id), sqlc.arg(branch_id), sqlc.arg(product_id), sqlc.narg(product_unit_id),
  sqlc.narg(inventory_lot_id), sqlc.narg(movement_no), sqlc.arg(movement_type), sqlc.arg(source_type),
  sqlc.narg(source_id), sqlc.arg(quantity_base), sqlc.narg(before_quantity_base), sqlc.narg(after_quantity_base),
  sqlc.narg(unit_price), sqlc.narg(note), sqlc.narg(created_by)
)
RETURNING *;

-- name: InsertSupplierDebtEntry :one
INSERT INTO debt_entries (
  tenant_id, branch_id, party_type, party_id, source_type, source_id, direction, amount, created_by
) VALUES (
  sqlc.arg(tenant_id), sqlc.narg(branch_id), 'supplier', sqlc.arg(supplier_id), sqlc.arg(source_type),
  sqlc.narg(source_id), sqlc.arg(direction), sqlc.arg(amount), sqlc.narg(created_by)
)
RETURNING *;

-- name: CreateSupplierPayment :one
INSERT INTO supplier_payments (
  tenant_id, branch_id, supplier_id, purchase_receipt_id, payment_no, amount,
  payment_method, paid_at, note, created_by
) VALUES (
  sqlc.arg(tenant_id), sqlc.narg(branch_id), sqlc.arg(supplier_id), sqlc.narg(purchase_receipt_id),
  sqlc.arg(payment_no), sqlc.arg(amount), sqlc.arg(payment_method), sqlc.arg(paid_at),
  sqlc.narg(note), sqlc.narg(created_by)
)
RETURNING *;

-- name: AddPurchaseReceiptPaidAmount :one
UPDATE purchase_receipts
SET paid_amount = paid_amount + sqlc.arg(amount),
    payable_amount = GREATEST(total_amount - (paid_amount + sqlc.arg(amount)), 0),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id)
  AND id = sqlc.arg(id)
  AND status = 'confirmed'
RETURNING *;

-- name: ListSupplierPayments :many
SELECT sp.*, pr.receipt_no
FROM supplier_payments sp
LEFT JOIN purchase_receipts pr ON pr.tenant_id = sp.tenant_id AND pr.id = sp.purchase_receipt_id
WHERE sp.tenant_id = sqlc.arg(tenant_id)
  AND sp.supplier_id = sqlc.arg(supplier_id)
  AND sp.canceled_at IS NULL
ORDER BY sp.paid_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: GetSupplierDebtSummary :one
SELECT
  s.id AS supplier_id,
  s.code AS supplier_code,
  s.name AS supplier_name,
  COALESCE(receipts.total_purchased, 0)::numeric(18,2) AS total_purchased,
  COALESCE(payments.total_paid, 0)::numeric(18,2) AS total_paid,
  (COALESCE(receipts.total_purchased, 0) - COALESCE(payments.total_paid, 0))::numeric(18,2) AS debt_amount
FROM suppliers s
LEFT JOIN (
  SELECT tenant_id, supplier_id, sum(total_amount) AS total_purchased
  FROM purchase_receipts
  WHERE status = 'confirmed' AND canceled_at IS NULL
  GROUP BY tenant_id, supplier_id
) receipts ON receipts.tenant_id = s.tenant_id AND receipts.supplier_id = s.id
LEFT JOIN (
  SELECT tenant_id, supplier_id, sum(amount) AS total_paid
  FROM supplier_payments
  WHERE canceled_at IS NULL
  GROUP BY tenant_id, supplier_id
) payments ON payments.tenant_id = s.tenant_id AND payments.supplier_id = s.id
WHERE s.tenant_id = sqlc.arg(tenant_id)
  AND s.id = sqlc.arg(supplier_id)
  AND s.deleted_at IS NULL;

-- name: ListSupplierDebtReport :many
SELECT *
FROM (
  SELECT
    s.id AS supplier_id,
    s.code AS supplier_code,
    s.name AS supplier_name,
    COALESCE(receipts.total_purchased, 0)::numeric(18,2) AS total_purchased,
    COALESCE(payments.total_paid, 0)::numeric(18,2) AS total_paid,
    (COALESCE(receipts.total_purchased, 0) - COALESCE(payments.total_paid, 0))::numeric(18,2) AS debt_amount
  FROM suppliers s
  LEFT JOIN (
    SELECT tenant_id, supplier_id, sum(total_amount) AS total_purchased
    FROM purchase_receipts
    WHERE status = 'confirmed' AND canceled_at IS NULL
    GROUP BY tenant_id, supplier_id
  ) receipts ON receipts.tenant_id = s.tenant_id AND receipts.supplier_id = s.id
  LEFT JOIN (
    SELECT tenant_id, supplier_id, sum(amount) AS total_paid
    FROM supplier_payments
    WHERE canceled_at IS NULL
    GROUP BY tenant_id, supplier_id
  ) payments ON payments.tenant_id = s.tenant_id AND payments.supplier_id = s.id
  WHERE s.tenant_id = sqlc.arg(tenant_id)
    AND s.deleted_at IS NULL
) report
WHERE sqlc.arg(include_zero)::boolean OR report.debt_amount <> 0
ORDER BY report.debt_amount DESC, report.supplier_name;

-- name: ListInventoryStock :many
SELECT
  ib.tenant_id,
  ib.branch_id,
  b.name AS branch_name,
  ib.product_id,
  p.code AS product_code,
  p.name AS product_name,
  p.base_unit_name,
  ib.inventory_lot_id,
  il.lot_number,
  il.expiry_date,
  ib.quantity_base,
  il.purchase_price,
  ib.updated_at
FROM inventory_balances ib
JOIN branches b ON b.tenant_id = ib.tenant_id AND b.id = ib.branch_id
JOIN products p ON p.tenant_id = ib.tenant_id AND p.id = ib.product_id
JOIN inventory_lots il ON il.tenant_id = ib.tenant_id AND il.id = ib.inventory_lot_id
WHERE ib.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(branch_id)::uuid IS NULL OR ib.branch_id = sqlc.narg(branch_id)::uuid)
  AND (sqlc.narg(product_id)::uuid IS NULL OR ib.product_id = sqlc.narg(product_id)::uuid)
  AND (
    sqlc.arg(search)::text = ''
    OR p.name ILIKE '%' || sqlc.arg(search)::text || '%'
    OR p.code ILIKE '%' || sqlc.arg(search)::text || '%'
    OR il.lot_number ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY p.name, il.expiry_date, il.lot_number
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: ListInventoryNearExpiry :many
SELECT
  ib.branch_id,
  b.name AS branch_name,
  ib.product_id,
  p.code AS product_code,
  p.name AS product_name,
  p.base_unit_name,
  ib.inventory_lot_id,
  il.lot_number,
  il.expiry_date,
  ib.quantity_base
FROM inventory_balances ib
JOIN branches b ON b.tenant_id = ib.tenant_id AND b.id = ib.branch_id
JOIN products p ON p.tenant_id = ib.tenant_id AND p.id = ib.product_id
JOIN inventory_lots il ON il.tenant_id = ib.tenant_id AND il.id = ib.inventory_lot_id
WHERE ib.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(branch_id)::uuid IS NULL OR ib.branch_id = sqlc.narg(branch_id)::uuid)
  AND ib.quantity_base > 0
  AND il.expiry_date >= CURRENT_DATE
  AND il.expiry_date <= CURRENT_DATE + (sqlc.arg(days)::int * INTERVAL '1 day')
ORDER BY il.expiry_date, p.name;

-- name: ListInventoryExpired :many
SELECT
  ib.branch_id,
  b.name AS branch_name,
  ib.product_id,
  p.code AS product_code,
  p.name AS product_name,
  p.base_unit_name,
  ib.inventory_lot_id,
  il.lot_number,
  il.expiry_date,
  ib.quantity_base
FROM inventory_balances ib
JOIN branches b ON b.tenant_id = ib.tenant_id AND b.id = ib.branch_id
JOIN products p ON p.tenant_id = ib.tenant_id AND p.id = ib.product_id
JOIN inventory_lots il ON il.tenant_id = ib.tenant_id AND il.id = ib.inventory_lot_id
WHERE ib.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(branch_id)::uuid IS NULL OR ib.branch_id = sqlc.narg(branch_id)::uuid)
  AND ib.quantity_base > 0
  AND il.expiry_date < CURRENT_DATE
ORDER BY il.expiry_date, p.name;

-- name: ListInventoryLowStock :many
SELECT
  ib.branch_id,
  b.name AS branch_name,
  ib.product_id,
  p.code AS product_code,
  p.name AS product_name,
  p.base_unit_name,
  sum(ib.quantity_base)::numeric(18,6) AS quantity_base
FROM inventory_balances ib
JOIN branches b ON b.tenant_id = ib.tenant_id AND b.id = ib.branch_id
JOIN products p ON p.tenant_id = ib.tenant_id AND p.id = ib.product_id
WHERE ib.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(branch_id)::uuid IS NULL OR ib.branch_id = sqlc.narg(branch_id)::uuid)
GROUP BY ib.branch_id, b.name, ib.product_id, p.code, p.name, p.base_unit_name
HAVING sum(ib.quantity_base) <= sqlc.arg(threshold)::numeric
ORDER BY quantity_base ASC, p.name;

-- name: ListPurchasePriceComparison :many
SELECT
  pri.product_id,
  p.code AS product_code,
  p.name AS product_name,
  pr.supplier_id,
  s.name AS supplier_name,
  pri.unit_name,
  min(pri.unit_price)::numeric(18,2) AS min_price,
  max(pri.unit_price)::numeric(18,2) AS max_price,
  avg(pri.unit_price)::numeric(18,2) AS avg_price,
  max(pr.received_at) AS last_received_at
FROM purchase_receipt_items pri
JOIN purchase_receipts pr ON pr.tenant_id = pri.tenant_id AND pr.id = pri.purchase_receipt_id
JOIN products p ON p.tenant_id = pri.tenant_id AND p.id = pri.product_id
JOIN suppliers s ON s.tenant_id = pr.tenant_id AND s.id = pr.supplier_id
WHERE pri.tenant_id = sqlc.arg(tenant_id)
  AND pr.status = 'confirmed'
  AND pr.canceled_at IS NULL
  AND (sqlc.narg(product_id)::uuid IS NULL OR pri.product_id = sqlc.narg(product_id)::uuid)
GROUP BY pri.product_id, p.code, p.name, pr.supplier_id, s.name, pri.unit_name
ORDER BY p.name, avg_price ASC;
