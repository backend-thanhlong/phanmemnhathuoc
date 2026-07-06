package sales

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

var (
	ErrInvalidSale          = errors.New("invalid sale")
	ErrSaleNotFound         = errors.New("sale not found")
	ErrInvalidSaleStatus    = errors.New("invalid sale status")
	ErrInsufficientStock    = errors.New("insufficient stock")
	ErrBranchAccessDenied   = errors.New("branch access denied")
	ErrPrescriptionRequired = errors.New("prescription required")
	ErrCustomerRequired     = errors.New("customer required")
	ErrInvalidReturn        = errors.New("invalid return")
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func (s *Service) SearchPOSProducts(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID, search string, limit int32) ([]POSProductDTO, error) {
	if !hasBranchAccess(actor, branchID) {
		return nil, ErrBranchAccessDenied
	}
	search = strings.TrimSpace(search)
	if search == "" {
		return []POSProductDTO{}, nil
	}
	if limit <= 0 || limit > 30 {
		limit = 12
	}
	rows, err := s.pool.Query(ctx, `
SELECT
  p.id, p.code, p.name, pu.id, pu.unit_name, pu.factor_to_base,
  COALESCE(price_row.price, 0)::numeric(18,2),
  COALESCE(pb.code, ''), COALESCE(dd.active_ingredient, ''), COALESCE(dd.registration_number, ''),
  COALESCE(dd.prescription_required, false)::boolean,
  COALESCE(stock.quantity_base, 0)::numeric(18,6),
  COALESCE(next_lot.lot_number, ''), next_lot.expiry_date
FROM products p
JOIN product_units pu ON pu.tenant_id = p.tenant_id AND pu.product_id = p.id AND pu.deleted_at IS NULL AND pu.is_sale_unit
LEFT JOIN product_barcodes pb ON pb.tenant_id = p.tenant_id AND pb.product_id = p.id AND pb.product_unit_id = pu.id AND pb.deleted_at IS NULL
LEFT JOIN drug_details dd ON dd.tenant_id = p.tenant_id AND dd.product_id = p.id
LEFT JOIN LATERAL (
  SELECT pp.price
  FROM product_prices pp
  WHERE pp.tenant_id = p.tenant_id AND pp.product_id = p.id AND pp.product_unit_id = pu.id
    AND pp.price_type = 'retail' AND pp.deleted_at IS NULL AND pp.starts_at <= now()
    AND (pp.ends_at IS NULL OR pp.ends_at > now())
    AND (pp.branch_id IS NULL OR pp.branch_id = $2)
  ORDER BY CASE WHEN pp.branch_id = $2 THEN 0 ELSE 1 END, pp.starts_at DESC
  LIMIT 1
) price_row ON true
LEFT JOIN LATERAL (
  SELECT sum(ib.quantity_base)::numeric(18,6) AS quantity_base
  FROM inventory_balances ib
  JOIN inventory_lots il ON il.tenant_id = ib.tenant_id AND il.id = ib.inventory_lot_id
  WHERE ib.tenant_id = p.tenant_id AND ib.branch_id = $2 AND ib.product_id = p.id
    AND ib.quantity_base > 0 AND il.expiry_date >= CURRENT_DATE
) stock ON true
LEFT JOIN LATERAL (
  SELECT il.lot_number, il.expiry_date
  FROM inventory_balances ib
  JOIN inventory_lots il ON il.tenant_id = ib.tenant_id AND il.id = ib.inventory_lot_id
  WHERE ib.tenant_id = p.tenant_id AND ib.branch_id = $2 AND ib.product_id = p.id
    AND ib.quantity_base > 0 AND il.expiry_date >= CURRENT_DATE
  ORDER BY il.expiry_date, il.created_at, il.id
  LIMIT 1
) next_lot ON true
WHERE p.tenant_id = $1 AND p.deleted_at IS NULL AND p.status = 'active'
  AND (p.code ILIKE '%' || $3::text || '%' OR p.name ILIKE '%' || $3::text || '%'
    OR pb.code = $3::text OR dd.active_ingredient ILIKE '%' || $3::text || '%'
    OR dd.registration_number ILIKE '%' || $3::text || '%')
ORDER BY CASE WHEN pb.code = $3::text THEN 0 WHEN p.code = $3::text THEN 1 WHEN p.name ILIKE $3::text || '%' THEN 2 ELSE 3 END,
  p.name, pu.is_base DESC, pu.factor_to_base
LIMIT $4`, actor.TenantID, branchID, search, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []POSProductDTO{}
	for rows.Next() {
		var row posProductRow
		if err := rows.Scan(&row.ProductID, &row.ProductCode, &row.ProductName, &row.UnitID, &row.UnitName, &row.FactorToBase, &row.SalePrice, &row.MatchedBarcode, &row.ActiveIngredient, &row.RegistrationNumber, &row.PrescriptionRequired, &row.AvailableQuantityBase, &row.NextLotNumber, &row.NextExpiryDate); err != nil {
			return nil, err
		}
		items = append(items, row.dto())
	}
	return items, rows.Err()
}

func (s *Service) CreateSale(ctx context.Context, actor auth.AuthContext, req SaleRequest, meta RequestMeta) (SaleDTO, error) {
	n, err := s.normalizeSale(ctx, actor, req)
	if err != nil {
		return SaleDTO{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SaleDTO{}, err
	}
	defer tx.Rollback(ctx)

	prescriptionID := n.PrescriptionID
	if prescriptionID == uuid.Nil && n.Prescription != nil {
		prescriptionID, err = s.insertPrescription(ctx, tx, actor, n.CustomerID, *n.Prescription)
		if err != nil {
			return SaleDTO{}, err
		}
	}

	orderID := uuid.Nil
	if err := tx.QueryRow(ctx, `
INSERT INTO sales_orders (
  tenant_id, branch_id, customer_id, prescription_id, order_no, status,
  subtotal, line_discount_amount, order_discount_amount, total_amount, paid_amount, debt_amount,
  note, created_by, updated_by
) VALUES ($1,$2,$3,$4,$5,'paid',$6,$7,$8,$9,$10,$11,$12,$13,$13)
RETURNING id`,
		actor.TenantID, n.BranchID, uuidOrNil(n.CustomerID), uuidOrNil(prescriptionID), n.OrderNo,
		n.Subtotal, n.LineDiscountAmount, n.OrderDiscountAmount, n.TotalAmount, n.PaidAmount, n.DebtAmount,
		textOrNil(n.Note), actor.UserID,
	).Scan(&orderID); err != nil {
		return SaleDTO{}, err
	}

	for _, payment := range n.Payments {
		paymentID := uuid.Nil
		if err := tx.QueryRow(ctx, `
INSERT INTO payments (
  tenant_id, branch_id, sales_order_id, payment_no, method, amount, status,
  reference_no, note, paid_at, created_by
) VALUES ($1,$2,$3,$4,$5,$6,'confirmed',$7,$8,now(),$9)
RETURNING id`,
			actor.TenantID, n.BranchID, orderID, payment.PaymentNo, payment.Method, payment.Amount,
			textOrNil(payment.ReferenceNo), textOrNil(payment.Note), actor.UserID,
		).Scan(&paymentID); err != nil {
			return SaleDTO{}, err
		}
		if payment.Method == "debt" {
			if _, err := tx.Exec(ctx, `
INSERT INTO debt_entries (tenant_id, branch_id, party_type, party_id, source_type, source_id, direction, amount, created_by)
VALUES ($1,$2,'customer',$3,'sales_order',$4,'increase',$5,$6)`,
				actor.TenantID, n.BranchID, n.CustomerID, orderID, payment.Amount, actor.UserID); err != nil {
				return SaleDTO{}, err
			}
		}
	}

	for _, item := range n.Items {
		if err := s.allocateAndInsertItem(ctx, tx, actor, n.BranchID, orderID, item); err != nil {
			return SaleDTO{}, err
		}
	}

	audit.NewWriter(db.New(tx)).Write(ctx, audit.Entry{
		TenantID: actor.TenantID, BranchID: n.BranchID, UserID: actor.UserID,
		Action: "sales.create", ResourceType: "sales_order", ResourceID: orderID,
		IPAddress: meta.IPAddress, UserAgent: meta.UserAgent,
		AfterData: mustJSON(map[string]any{"id": orderID, "order_no": n.OrderNo, "total_amount": numericString(n.TotalAmount, 2)}),
	})
	if err := tx.Commit(ctx); err != nil {
		return SaleDTO{}, err
	}
	return s.GetSale(ctx, actor, orderID)
}

func (s *Service) GetSale(ctx context.Context, actor auth.AuthContext, id uuid.UUID) (SaleDTO, error) {
	order, err := s.getSaleHeader(ctx, s.pool, actor, id)
	if err != nil {
		return SaleDTO{}, err
	}
	if !hasBranchAccess(actor, uuid.MustParse(order.BranchID)) {
		return SaleDTO{}, ErrBranchAccessDenied
	}
	items, err := s.listSaleItems(ctx, s.pool, actor.TenantID, id)
	if err != nil {
		return SaleDTO{}, err
	}
	payments, err := s.listPayments(ctx, s.pool, actor.TenantID, id)
	if err != nil {
		return SaleDTO{}, err
	}
	returns, err := s.listReturns(ctx, s.pool, actor.TenantID, id)
	if err != nil {
		return SaleDTO{}, err
	}
	order.Items = items
	order.Payments = payments
	order.Returns = returns
	return order, nil
}

func (s *Service) CancelSale(ctx context.Context, actor auth.AuthContext, id uuid.UUID, reason string, meta RequestMeta) (SaleDTO, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SaleDTO{}, err
	}
	defer tx.Rollback(ctx)
	header, err := lockOrder(ctx, tx, actor.TenantID, id)
	if err != nil {
		return SaleDTO{}, err
	}
	if !hasBranchAccess(actor, header.BranchID) {
		return SaleDTO{}, ErrBranchAccessDenied
	}
	if header.Status == "canceled" || header.Status == "partially_returned" || header.Status == "returned" {
		return SaleDTO{}, ErrInvalidSaleStatus
	}
	items, err := s.listSaleItems(ctx, tx, actor.TenantID, id)
	if err != nil {
		return SaleDTO{}, err
	}
	for _, item := range items {
		baseQty, err := numericFromString(item.BaseQuantity, 6)
		if err != nil {
			return SaleDTO{}, ErrInvalidSale
		}
		before, after, err := addStock(ctx, tx, actor.TenantID, header.BranchID, uuid.MustParse(item.ProductID), uuid.MustParse(item.InventoryLotID), baseQty)
		if err != nil {
			return SaleDTO{}, err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO inventory_movements (
  tenant_id, branch_id, product_id, product_unit_id, inventory_lot_id, movement_no,
  movement_type, source_type, source_id, quantity_base, before_quantity_base, after_quantity_base,
  unit_price, note, created_by
) VALUES ($1,$2,$3,$4,$5,$6,'reversal','sales_cancel',$7,$8,$9,$10,$11,$12,$13)`,
			actor.TenantID, header.BranchID, uuid.MustParse(item.ProductID), uuid.MustParse(item.ProductUnitID), uuid.MustParse(item.InventoryLotID),
			movementNo("MV"), id, baseQty, before, after, numericFromStringMust(item.UnitPrice, 2), textOrNil(reason), actor.UserID); err != nil {
			return SaleDTO{}, err
		}
	}
	if _, err := tx.Exec(ctx, `
UPDATE sales_orders
SET status = 'canceled', canceled_at = now(), cancel_reason = $3, canceled_by = $4, updated_by = $4, updated_at = now()
WHERE tenant_id = $1 AND id = $2`, actor.TenantID, id, textOrNil(reason), actor.UserID); err != nil {
		return SaleDTO{}, err
	}
	if header.CustomerID != uuid.Nil {
		debtRows, err := tx.Query(ctx, `
SELECT amount
FROM payments
WHERE tenant_id = $1 AND sales_order_id = $2 AND method = 'debt' AND status <> 'canceled'`, actor.TenantID, id)
		if err != nil {
			return SaleDTO{}, err
		}
		for debtRows.Next() {
			var amount pgtype.Numeric
			if err := debtRows.Scan(&amount); err != nil {
				debtRows.Close()
				return SaleDTO{}, err
			}
			if _, err := tx.Exec(ctx, `
INSERT INTO debt_entries (tenant_id, branch_id, party_type, party_id, source_type, source_id, direction, amount, created_by)
VALUES ($1,$2,'customer',$3,'sales_cancel',$4,'decrease',$5,$6)`,
				actor.TenantID, header.BranchID, header.CustomerID, id, amount, actor.UserID); err != nil {
				debtRows.Close()
				return SaleDTO{}, err
			}
		}
		if err := debtRows.Err(); err != nil {
			debtRows.Close()
			return SaleDTO{}, err
		}
		debtRows.Close()
	}
	if _, err := tx.Exec(ctx, `
UPDATE payments
SET status = 'canceled', canceled_at = now(), canceled_by = $3
WHERE tenant_id = $1 AND sales_order_id = $2 AND status <> 'canceled'`, actor.TenantID, id, actor.UserID); err != nil {
		return SaleDTO{}, err
	}
	audit.NewWriter(db.New(tx)).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: header.BranchID, UserID: actor.UserID, Action: "sales.cancel", ResourceType: "sales_order", ResourceID: id, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(map[string]any{"id": id, "reason": reason})})
	if err := tx.Commit(ctx); err != nil {
		return SaleDTO{}, err
	}
	return s.GetSale(ctx, actor, id)
}

func (s *Service) CreateReturn(ctx context.Context, actor auth.AuthContext, saleID uuid.UUID, req ReturnRequest, meta RequestMeta) (SaleReturnDTO, error) {
	if len(req.Items) == 0 {
		return SaleReturnDTO{}, ErrInvalidReturn
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SaleReturnDTO{}, err
	}
	defer tx.Rollback(ctx)
	header, err := lockOrder(ctx, tx, actor.TenantID, saleID)
	if err != nil {
		return SaleReturnDTO{}, err
	}
	if !hasBranchAccess(actor, header.BranchID) {
		return SaleReturnDTO{}, ErrBranchAccessDenied
	}
	if header.Status == "canceled" || header.Status == "returned" {
		return SaleReturnDTO{}, ErrInvalidSaleStatus
	}
	returnID := uuid.Nil
	returnNo := codeNo("TH")
	refundTotal := numericFromInt(0)
	if err := tx.QueryRow(ctx, `
INSERT INTO sale_returns (tenant_id, branch_id, sales_order_id, return_no, status, refund_amount, reason, created_by)
VALUES ($1,$2,$3,$4,'completed',0,$5,$6)
RETURNING id`, actor.TenantID, header.BranchID, saleID, returnNo, textOrNil(req.Reason), actor.UserID).Scan(&returnID); err != nil {
		return SaleReturnDTO{}, err
	}
	for _, raw := range req.Items {
		itemID, err := uuid.Parse(strings.TrimSpace(raw.SalesItemID))
		if err != nil {
			return SaleReturnDTO{}, ErrInvalidReturn
		}
		returnQty, returnQtyRat, err := positiveNumericRat(raw.Quantity, 6)
		if err != nil {
			return SaleReturnDTO{}, ErrInvalidReturn
		}
		item, err := lockSaleItem(ctx, tx, actor.TenantID, saleID, itemID)
		if err != nil {
			return SaleReturnDTO{}, err
		}
		available := subtractNumeric(item.BaseQuantity, item.ReturnedQuantityBase)
		returnBaseRat := new(big.Rat).Mul(returnQtyRat, numericRat(item.FactorToBase))
		returnBase := numericFromRat(returnBaseRat, 6)
		if compareNumeric(available, returnBase) < 0 {
			return SaleReturnDTO{}, ErrInvalidReturn
		}
		lineRefundRat := new(big.Rat).Mul(returnQtyRat, numericRat(item.UnitPrice))
		refund := numericFromRat(lineRefundRat, 2)
		refundTotal = addMoney(refundTotal, refund)
		before, after, err := addStock(ctx, tx, actor.TenantID, header.BranchID, item.ProductID, item.InventoryLotID, returnBase)
		if err != nil {
			return SaleReturnDTO{}, err
		}
		if _, err := tx.Exec(ctx, `
UPDATE sales_items
SET returned_quantity_base = returned_quantity_base + $4
WHERE tenant_id = $1 AND sales_order_id = $2 AND id = $3`, actor.TenantID, saleID, itemID, returnBase); err != nil {
			return SaleReturnDTO{}, err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO sale_return_items (
  tenant_id, sale_return_id, sales_order_id, sales_item_id, product_id, product_unit_id, inventory_lot_id,
  quantity, factor_to_base, base_quantity, unit_price, refund_amount
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
			actor.TenantID, returnID, saleID, itemID, item.ProductID, item.ProductUnitID, item.InventoryLotID,
			returnQty, item.FactorToBase, returnBase, item.UnitPrice, refund); err != nil {
			return SaleReturnDTO{}, err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO inventory_movements (
  tenant_id, branch_id, product_id, product_unit_id, inventory_lot_id, movement_no,
  movement_type, source_type, source_id, quantity_base, before_quantity_base, after_quantity_base,
  unit_price, note, created_by
) VALUES ($1,$2,$3,$4,$5,$6,'return_in','sale_return',$7,$8,$9,$10,$11,$12,$13)`,
			actor.TenantID, header.BranchID, item.ProductID, item.ProductUnitID, item.InventoryLotID, movementNo("MV"),
			returnID, returnBase, before, after, item.UnitPrice, textOrNil(req.Reason), actor.UserID); err != nil {
			return SaleReturnDTO{}, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE sale_returns SET refund_amount = $3 WHERE tenant_id = $1 AND id = $2`, actor.TenantID, returnID, refundTotal); err != nil {
		return SaleReturnDTO{}, err
	}
	if header.CustomerID != uuid.Nil {
		var debtPaid pgtype.Numeric
		if err := tx.QueryRow(ctx, `
SELECT COALESCE(sum(amount), 0)::numeric(18,2)
FROM payments
WHERE tenant_id = $1 AND sales_order_id = $2 AND method = 'debt' AND status <> 'canceled'`, actor.TenantID, saleID).Scan(&debtPaid); err != nil {
			return SaleReturnDTO{}, err
		}
		debtDecrease := refundTotal
		if compareNumeric(debtPaid, debtDecrease) < 0 {
			debtDecrease = debtPaid
		}
		if compareNumeric(debtDecrease, numericFromInt(0)) > 0 {
			if _, err := tx.Exec(ctx, `
INSERT INTO debt_entries (tenant_id, branch_id, party_type, party_id, source_type, source_id, direction, amount, created_by)
VALUES ($1,$2,'customer',$3,'sale_return',$4,'decrease',$5,$6)`,
				actor.TenantID, header.BranchID, header.CustomerID, returnID, debtDecrease, actor.UserID); err != nil {
				return SaleReturnDTO{}, err
			}
		}
	}
	status, err := returnStatus(ctx, tx, actor.TenantID, saleID)
	if err != nil {
		return SaleReturnDTO{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE sales_orders SET status = $3, updated_at = now(), updated_by = $4 WHERE tenant_id = $1 AND id = $2`, actor.TenantID, saleID, status, actor.UserID); err != nil {
		return SaleReturnDTO{}, err
	}
	audit.NewWriter(db.New(tx)).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: header.BranchID, UserID: actor.UserID, Action: "sales.return", ResourceType: "sale_return", ResourceID: returnID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(map[string]any{"id": returnID, "sales_order_id": saleID, "refund_amount": numericString(refundTotal, 2)})})
	if err := tx.Commit(ctx); err != nil {
		return SaleReturnDTO{}, err
	}
	returns, err := s.listReturns(ctx, s.pool, actor.TenantID, saleID)
	if err != nil || len(returns) == 0 {
		return SaleReturnDTO{}, err
	}
	return returns[0], nil
}

func (s *Service) ListPrescriptions(ctx context.Context, actor auth.AuthContext, search string, limit int32) ([]PrescriptionDTO, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
SELECT p.id, p.customer_id, COALESCE(c.full_name, ''), COALESCE(p.doctor_name, ''), COALESCE(p.clinic_name, ''), p.prescribed_at, COALESCE(p.note, ''), p.created_at
FROM prescriptions p
LEFT JOIN customers c ON c.tenant_id = p.tenant_id AND c.id = p.customer_id
WHERE p.tenant_id = $1
  AND ($2 = '' OR COALESCE(c.full_name, '') ILIKE '%' || $2 || '%' OR COALESCE(p.doctor_name, '') ILIKE '%' || $2 || '%' OR COALESCE(p.clinic_name, '') ILIKE '%' || $2 || '%')
ORDER BY p.created_at DESC
LIMIT $3`, actor.TenantID, strings.TrimSpace(search), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PrescriptionDTO{}
	for rows.Next() {
		var id, customerID pgtype.UUID
		var customerName, doctor, clinic, note string
		var prescribed pgtype.Date
		var created pgtype.Timestamptz
		if err := rows.Scan(&id, &customerID, &customerName, &doctor, &clinic, &prescribed, &note, &created); err != nil {
			return nil, err
		}
		items = append(items, PrescriptionDTO{ID: uuidString(id), CustomerID: uuidString(customerID), CustomerName: customerName, DoctorName: doctor, ClinicName: clinic, PrescribedAt: dateString(prescribed), Note: note, CreatedAt: timeString(created)})
	}
	return items, rows.Err()
}

func (s *Service) CreatePrescription(ctx context.Context, actor auth.AuthContext, req PrescriptionRequest) (PrescriptionDTO, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PrescriptionDTO{}, err
	}
	defer tx.Rollback(ctx)
	customerID, _ := optionalUUID(firstNonEmpty(req.CustomerID))
	id, err := s.insertPrescription(ctx, tx, actor, pgconv.FromUUID(customerID), req)
	if err != nil {
		return PrescriptionDTO{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PrescriptionDTO{}, err
	}
	rows, err := s.ListPrescriptions(ctx, actor, id.String(), 1)
	if err == nil && len(rows) > 0 {
		return rows[0], nil
	}
	return PrescriptionDTO{ID: id.String()}, nil
}

func (s *Service) ListCustomers(ctx context.Context, actor auth.AuthContext, search string, limit int32) ([]CustomerDTO, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
SELECT c.id, c.full_name, COALESCE(c.phone, ''),
  COALESCE(sum(CASE WHEN de.direction = 'increase' THEN de.amount ELSE -de.amount END), 0)::numeric(18,2) AS debt
FROM customers c
LEFT JOIN debt_entries de ON de.tenant_id = c.tenant_id AND de.party_type = 'customer' AND de.party_id = c.id
WHERE c.tenant_id = $1 AND c.deleted_at IS NULL
  AND ($2 = '' OR c.full_name ILIKE '%' || $2 || '%' OR COALESCE(c.phone, '') ILIKE '%' || $2 || '%')
GROUP BY c.id, c.full_name, c.phone
ORDER BY c.full_name
LIMIT $3`, actor.TenantID, strings.TrimSpace(search), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []CustomerDTO{}
	for rows.Next() {
		var id pgtype.UUID
		var name, phone string
		var debt pgtype.Numeric
		if err := rows.Scan(&id, &name, &phone, &debt); err != nil {
			return nil, err
		}
		items = append(items, CustomerDTO{ID: uuidString(id), FullName: name, Phone: phone, Debt: numericString(debt, 2)})
	}
	return items, rows.Err()
}

type normalizedSale struct {
	BranchID            uuid.UUID
	CustomerID          uuid.UUID
	PrescriptionID      uuid.UUID
	Prescription        *PrescriptionRequest
	OrderNo             string
	Note                string
	Items               []normalizedSaleItem
	Payments            []normalizedPayment
	Subtotal            pgtype.Numeric
	LineDiscountAmount  pgtype.Numeric
	OrderDiscountAmount pgtype.Numeric
	TotalAmount         pgtype.Numeric
	PaidAmount          pgtype.Numeric
	DebtAmount          pgtype.Numeric
}

type normalizedSaleItem struct {
	LineKey                                                                    string
	ProductID, ProductUnitID                                                   uuid.UUID
	ProductCode, ProductName                                                   string
	UnitName                                                                   string
	PrescriptionRequired                                                       bool
	Quantity, FactorToBase, BaseQuantity, UnitPrice, DiscountAmount, LineTotal pgtype.Numeric
}

type normalizedPayment struct {
	PaymentNo, Method, ReferenceNo, Note string
	Amount                               pgtype.Numeric
}

func (s *Service) normalizeSale(ctx context.Context, actor auth.AuthContext, req SaleRequest) (normalizedSale, error) {
	branchID, err := parseRequiredUUID(req.BranchID)
	if err != nil {
		return normalizedSale{}, ErrInvalidSale
	}
	if !hasBranchAccess(actor, branchID) {
		return normalizedSale{}, ErrBranchAccessDenied
	}
	customerID, err := parseOptionalUUID(req.CustomerID)
	if err != nil {
		return normalizedSale{}, ErrInvalidSale
	}
	prescriptionID, err := parseOptionalUUID(req.PrescriptionID)
	if err != nil {
		return normalizedSale{}, ErrInvalidSale
	}
	if len(req.Items) == 0 {
		return normalizedSale{}, ErrInvalidSale
	}
	var subtotalRat, lineDiscountRat, totalBeforeOrderRat big.Rat
	requiresPrescription := false
	items := make([]normalizedSaleItem, 0, len(req.Items))
	for index, raw := range req.Items {
		productID, err := parseRequiredUUID(raw.ProductID)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		unitID, err := parseRequiredUUID(raw.ProductUnitID)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		qty, qtyRat, err := positiveNumericRat(raw.Quantity, 6)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		unitPrice, priceRat, err := nonNegativeNumericRat(raw.UnitPrice, 2)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		discount, discountRat, err := nonNegativeNumericRat(firstNonEmpty(raw.DiscountAmount, "0"), 2)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		product, err := s.getProductForSale(ctx, actor.TenantID, productID, unitID)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		var lineSubRat big.Rat
		lineSubRat.Mul(qtyRat, priceRat)
		if discountRat.Cmp(&lineSubRat) > 0 {
			return normalizedSale{}, ErrInvalidSale
		}
		var lineTotalRat big.Rat
		lineTotalRat.Sub(&lineSubRat, discountRat)
		var baseRat big.Rat
		baseRat.Mul(qtyRat, numericRat(product.FactorToBase))
		lineKey := strings.TrimSpace(raw.LineKey)
		if lineKey == "" {
			lineKey = fmt.Sprintf("line-%d", index+1)
		}
		subtotalRat.Add(&subtotalRat, &lineSubRat)
		lineDiscountRat.Add(&lineDiscountRat, discountRat)
		totalBeforeOrderRat.Add(&totalBeforeOrderRat, &lineTotalRat)
		if product.PrescriptionRequired {
			requiresPrescription = true
		}
		items = append(items, normalizedSaleItem{
			LineKey: lineKey, ProductID: productID, ProductUnitID: unitID,
			ProductCode: product.ProductCode, ProductName: product.ProductName, UnitName: product.UnitName,
			PrescriptionRequired: product.PrescriptionRequired,
			Quantity:             qty, FactorToBase: product.FactorToBase, BaseQuantity: numericFromRat(&baseRat, 6),
			UnitPrice: unitPrice, DiscountAmount: discount, LineTotal: numericFromRat(&lineTotalRat, 2),
		})
	}
	if requiresPrescription && prescriptionID == uuid.Nil && req.Prescription == nil {
		return normalizedSale{}, ErrPrescriptionRequired
	}
	orderDiscount, orderDiscountRat, err := nonNegativeNumericRat(firstNonEmpty(req.OrderDiscountAmount, "0"), 2)
	if err != nil {
		return normalizedSale{}, ErrInvalidSale
	}
	if orderDiscountRat.Cmp(&totalBeforeOrderRat) > 0 {
		return normalizedSale{}, ErrInvalidSale
	}
	var totalRat big.Rat
	totalRat.Sub(&totalBeforeOrderRat, orderDiscountRat)
	if totalRat.Sign() <= 0 {
		return normalizedSale{}, ErrInvalidSale
	}
	if len(req.Payments) == 0 {
		return normalizedSale{}, ErrInvalidSale
	}
	var paidRat, debtRat big.Rat
	payments := make([]normalizedPayment, 0, len(req.Payments))
	for _, raw := range req.Payments {
		method := strings.TrimSpace(raw.Method)
		if method == "" {
			method = "cash"
		}
		if method != "cash" && method != "bank_transfer" && method != "vietqr" && method != "debt" {
			return normalizedSale{}, ErrInvalidSale
		}
		amount, amountRat, err := positiveNumericRat(raw.Amount, 2)
		if err != nil {
			return normalizedSale{}, ErrInvalidSale
		}
		paidRat.Add(&paidRat, amountRat)
		if method == "debt" {
			if customerID == uuid.Nil {
				return normalizedSale{}, ErrCustomerRequired
			}
			debtRat.Add(&debtRat, amountRat)
		}
		payments = append(payments, normalizedPayment{PaymentNo: codeNo("PM"), Method: method, Amount: amount, ReferenceNo: strings.TrimSpace(raw.ReferenceNo), Note: strings.TrimSpace(raw.Note)})
	}
	if paidRat.Cmp(&totalRat) != 0 {
		return normalizedSale{}, ErrInvalidSale
	}
	return normalizedSale{
		BranchID: branchID, CustomerID: customerID, PrescriptionID: prescriptionID, Prescription: req.Prescription,
		OrderNo: codeNo("HD"), Note: strings.TrimSpace(req.Note), Items: items, Payments: payments,
		Subtotal: numericFromRat(&subtotalRat, 2), LineDiscountAmount: numericFromRat(&lineDiscountRat, 2),
		OrderDiscountAmount: orderDiscount, TotalAmount: numericFromRat(&totalRat, 2),
		PaidAmount: numericFromRat(&paidRat, 2), DebtAmount: numericFromRat(&debtRat, 2),
	}, nil
}

func (s *Service) allocateAndInsertItem(ctx context.Context, tx pgx.Tx, actor auth.AuthContext, branchID, orderID uuid.UUID, item normalizedSaleItem) error {
	rows, err := tx.Query(ctx, `
SELECT ib.inventory_lot_id, ib.quantity_base, il.lot_number, il.expiry_date
FROM inventory_balances ib
JOIN inventory_lots il ON il.tenant_id = ib.tenant_id AND il.id = ib.inventory_lot_id
WHERE ib.tenant_id = $1 AND ib.branch_id = $2 AND ib.product_id = $3
  AND ib.quantity_base > 0 AND il.expiry_date >= CURRENT_DATE
ORDER BY il.expiry_date, il.created_at, il.id
FOR UPDATE OF ib`, actor.TenantID, branchID, item.ProductID)
	if err != nil {
		return err
	}
	defer rows.Close()
	remaining := item.BaseQuantity
	for rows.Next() && compareNumeric(remaining, numericFromInt(0)) > 0 {
		var lotID pgtype.UUID
		var available pgtype.Numeric
		var lotNumber string
		var expiry pgtype.Date
		if err := rows.Scan(&lotID, &available, &lotNumber, &expiry); err != nil {
			return err
		}
		allocBase := available
		if compareNumeric(allocBase, remaining) > 0 {
			allocBase = remaining
		}
		remaining = subtractNumeric(remaining, allocBase)
		before := available
		after := subtractNumeric(before, allocBase)
		lotUUID := pgconv.FromUUID(lotID)
		tag, err := tx.Exec(ctx, `
UPDATE inventory_lots
SET remaining_quantity_base = remaining_quantity_base - $3, updated_at = now()
WHERE tenant_id = $1 AND id = $2 AND remaining_quantity_base >= $3`, actor.TenantID, lotUUID, allocBase)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInsufficientStock
		}
		tag, err = tx.Exec(ctx, `
UPDATE inventory_balances
SET quantity_base = quantity_base - $5, updated_at = now()
WHERE tenant_id = $1 AND branch_id = $2 AND product_id = $3 AND inventory_lot_id = $4 AND quantity_base >= $5`,
			actor.TenantID, branchID, item.ProductID, lotUUID, allocBase)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInsufficientStock
		}
		allocQty := divideNumeric(allocBase, item.FactorToBase, 6)
		discountAlloc := proportionalMoney(item.DiscountAmount, allocBase, item.BaseQuantity)
		lineTotal := subtractMoney(multiplyMoney(allocQty, item.UnitPrice), discountAlloc)
		if _, err := tx.Exec(ctx, `
INSERT INTO sales_items (
  tenant_id, sales_order_id, request_line_key, product_id, product_unit_id, inventory_lot_id,
  lot_number, expiry_date, unit_name, quantity, factor_to_base, base_quantity, unit_price, discount_amount, line_total
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
			actor.TenantID, orderID, item.LineKey, item.ProductID, item.ProductUnitID, lotUUID,
			lotNumber, expiry, item.UnitName, allocQty, item.FactorToBase, allocBase, item.UnitPrice, discountAlloc, lineTotal); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
INSERT INTO inventory_movements (
  tenant_id, branch_id, product_id, product_unit_id, inventory_lot_id, movement_no,
  movement_type, source_type, source_id, quantity_base, before_quantity_base, after_quantity_base,
  unit_price, note, created_by
) VALUES ($1,$2,$3,$4,$5,$6,'out','sales_order',$7,$8,$9,$10,$11,'sale', $12)`,
			actor.TenantID, branchID, item.ProductID, item.ProductUnitID, lotUUID, movementNo("MV"),
			orderID, negateNumeric(allocBase), before, after, item.UnitPrice, actor.UserID); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if compareNumeric(remaining, numericFromInt(0)) > 0 {
		return ErrInsufficientStock
	}
	return nil
}
