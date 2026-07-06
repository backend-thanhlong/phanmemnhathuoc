package sales

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

type sqlDBTX interface {
	Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
	QueryRow(context.Context, string, ...interface{}) pgx.Row
}

type posProductRow struct {
	ProductID, UnitID                                                   pgtype.UUID
	ProductCode, ProductName, UnitName                                  string
	FactorToBase, SalePrice, AvailableQuantityBase                      pgtype.Numeric
	MatchedBarcode, ActiveIngredient, RegistrationNumber, NextLotNumber string
	PrescriptionRequired                                                bool
	NextExpiryDate                                                      pgtype.Date
}

func (r posProductRow) dto() POSProductDTO {
	return POSProductDTO{
		ProductID: uuidString(r.ProductID), ProductCode: r.ProductCode, ProductName: r.ProductName,
		UnitID: uuidString(r.UnitID), UnitName: r.UnitName, FactorToBase: numericString(r.FactorToBase, 6),
		SalePrice: numericString(r.SalePrice, 2), MatchedBarcode: r.MatchedBarcode,
		ActiveIngredient: r.ActiveIngredient, RegistrationNumber: r.RegistrationNumber,
		PrescriptionRequired: r.PrescriptionRequired, AvailableQuantityBase: numericString(r.AvailableQuantityBase, 6),
		NextLotNumber: r.NextLotNumber, NextExpiryDate: dateString(r.NextExpiryDate),
	}
}

type productForSale struct {
	ProductCode, ProductName, UnitName string
	FactorToBase                       pgtype.Numeric
	PrescriptionRequired               bool
}

func (s *Service) getProductForSale(ctx context.Context, tenantID, productID, unitID uuid.UUID) (productForSale, error) {
	var row productForSale
	err := s.pool.QueryRow(ctx, `
SELECT p.code, p.name, pu.unit_name, pu.factor_to_base, COALESCE(dd.prescription_required, false)::boolean
FROM products p
JOIN product_units pu ON pu.tenant_id = p.tenant_id AND pu.product_id = p.id AND pu.id = $3 AND pu.deleted_at IS NULL AND pu.is_sale_unit
LEFT JOIN drug_details dd ON dd.tenant_id = p.tenant_id AND dd.product_id = p.id
WHERE p.tenant_id = $1 AND p.id = $2 AND p.deleted_at IS NULL AND p.status = 'active'`,
		tenantID, productID, unitID).Scan(&row.ProductCode, &row.ProductName, &row.UnitName, &row.FactorToBase, &row.PrescriptionRequired)
	return row, err
}

func (s *Service) insertPrescription(ctx context.Context, tx pgx.Tx, actor auth.AuthContext, fallbackCustomerID uuid.UUID, req PrescriptionRequest) (uuid.UUID, error) {
	customerID, err := parseOptionalUUID(firstNonEmpty(req.CustomerID, fallbackCustomerID.String()))
	if err != nil {
		return uuid.Nil, ErrInvalidSale
	}
	prescribedAt := pgtype.Date{}
	if strings.TrimSpace(req.PrescribedAt) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.PrescribedAt))
		if err != nil {
			return uuid.Nil, ErrInvalidSale
		}
		prescribedAt = pgtype.Date{Time: parsed, Valid: true}
	}
	var id uuid.UUID
	if err := tx.QueryRow(ctx, `
INSERT INTO prescriptions (tenant_id, customer_id, doctor_name, clinic_name, prescribed_at, note, created_by)
VALUES ($1,$2,$3,$4,$5,$6,$7)
RETURNING id`,
		actor.TenantID, uuidOrNil(customerID), textOrNil(req.DoctorName), textOrNil(req.ClinicName), prescribedAt, textOrNil(req.Note), actor.UserID,
	).Scan(&id); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

type lockedOrder struct {
	ID, BranchID, CustomerID uuid.UUID
	Status                   string
}

func lockOrder(ctx context.Context, q sqlDBTX, tenantID, id uuid.UUID) (lockedOrder, error) {
	var row lockedOrder
	var customerID pgtype.UUID
	err := q.QueryRow(ctx, `SELECT id, branch_id, customer_id, status FROM sales_orders WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, id).Scan(&row.ID, &row.BranchID, &customerID, &row.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedOrder{}, ErrSaleNotFound
	}
	row.CustomerID = pgconv.FromUUID(customerID)
	return row, err
}

type lockedSaleItem struct {
	ID, ProductID, ProductUnitID, InventoryLotID                          uuid.UUID
	Quantity, FactorToBase, BaseQuantity, UnitPrice, ReturnedQuantityBase pgtype.Numeric
}

func lockSaleItem(ctx context.Context, q sqlDBTX, tenantID, saleID, itemID uuid.UUID) (lockedSaleItem, error) {
	var row lockedSaleItem
	err := q.QueryRow(ctx, `
SELECT id, product_id, product_unit_id, inventory_lot_id, quantity, factor_to_base, base_quantity, unit_price, returned_quantity_base
FROM sales_items
WHERE tenant_id = $1 AND sales_order_id = $2 AND id = $3
FOR UPDATE`, tenantID, saleID, itemID).Scan(&row.ID, &row.ProductID, &row.ProductUnitID, &row.InventoryLotID, &row.Quantity, &row.FactorToBase, &row.BaseQuantity, &row.UnitPrice, &row.ReturnedQuantityBase)
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedSaleItem{}, ErrInvalidReturn
	}
	return row, err
}

func addStock(ctx context.Context, q sqlDBTX, tenantID, branchID, productID, lotID uuid.UUID, qty pgtype.Numeric) (pgtype.Numeric, pgtype.Numeric, error) {
	var before pgtype.Numeric
	if err := q.QueryRow(ctx, `
SELECT quantity_base
FROM inventory_balances
WHERE tenant_id = $1 AND branch_id = $2 AND product_id = $3 AND inventory_lot_id = $4
FOR UPDATE`, tenantID, branchID, productID, lotID).Scan(&before); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return pgtype.Numeric{}, pgtype.Numeric{}, err
		}
		before = numericFromInt(0)
	}
	after := addNumeric(before, qty)
	if _, err := q.Exec(ctx, `
UPDATE inventory_lots
SET remaining_quantity_base = remaining_quantity_base + $3, updated_at = now()
WHERE tenant_id = $1 AND id = $2`, tenantID, lotID, qty); err != nil {
		return pgtype.Numeric{}, pgtype.Numeric{}, err
	}
	if _, err := q.Exec(ctx, `
INSERT INTO inventory_balances (tenant_id, branch_id, product_id, inventory_lot_id, quantity_base, updated_at)
VALUES ($1,$2,$3,$4,$5,now())
ON CONFLICT (tenant_id, branch_id, product_id, inventory_lot_id)
DO UPDATE SET quantity_base = inventory_balances.quantity_base + EXCLUDED.quantity_base, updated_at = now()`,
		tenantID, branchID, productID, lotID, qty); err != nil {
		return pgtype.Numeric{}, pgtype.Numeric{}, err
	}
	return before, after, nil
}

func returnStatus(ctx context.Context, q sqlDBTX, tenantID, saleID uuid.UUID) (string, error) {
	var total, returned pgtype.Numeric
	if err := q.QueryRow(ctx, `
SELECT COALESCE(sum(base_quantity),0)::numeric(18,6), COALESCE(sum(returned_quantity_base),0)::numeric(18,6)
FROM sales_items
WHERE tenant_id = $1 AND sales_order_id = $2`, tenantID, saleID).Scan(&total, &returned); err != nil {
		return "", err
	}
	if compareNumeric(returned, numericFromInt(0)) == 0 {
		return "paid", nil
	}
	if compareNumeric(returned, total) >= 0 {
		return "returned", nil
	}
	return "partially_returned", nil
}

func (s *Service) getSaleHeader(ctx context.Context, q sqlDBTX, actor auth.AuthContext, id uuid.UUID) (SaleDTO, error) {
	var dto SaleDTO
	var orderID, branchID, customerID, prescriptionID pgtype.UUID
	var note pgtype.Text
	var createdAt, canceledAt pgtype.Timestamptz
	var subtotal, lineDiscount, orderDiscount, total, paid, debt pgtype.Numeric
	var cancelReason pgtype.Text
	err := q.QueryRow(ctx, `
SELECT id, branch_id, customer_id, prescription_id, order_no, status,
  subtotal, line_discount_amount, order_discount_amount, total_amount, paid_amount, debt_amount,
  note, created_at, canceled_at, cancel_reason
FROM sales_orders
WHERE tenant_id = $1 AND id = $2`, actor.TenantID, id).Scan(&orderID, &branchID, &customerID, &prescriptionID, &dto.OrderNo, &dto.Status, &subtotal, &lineDiscount, &orderDiscount, &total, &paid, &debt, &note, &createdAt, &canceledAt, &cancelReason)
	if errors.Is(err, pgx.ErrNoRows) {
		return SaleDTO{}, ErrSaleNotFound
	}
	if err != nil {
		return SaleDTO{}, err
	}
	dto.ID = uuidString(orderID)
	dto.BranchID = uuidString(branchID)
	dto.CustomerID = uuidString(customerID)
	dto.PrescriptionID = uuidString(prescriptionID)
	dto.Subtotal = numericString(subtotal, 2)
	dto.LineDiscountAmount = numericString(lineDiscount, 2)
	dto.OrderDiscountAmount = numericString(orderDiscount, 2)
	dto.TotalAmount = numericString(total, 2)
	dto.PaidAmount = numericString(paid, 2)
	dto.DebtAmount = numericString(debt, 2)
	dto.Note = textString(note)
	dto.CreatedAt = timeString(createdAt)
	dto.CanceledAt = timeString(canceledAt)
	dto.CancelReason = textString(cancelReason)
	return dto, nil
}

func (s *Service) listSaleItems(ctx context.Context, q sqlDBTX, tenantID, saleID uuid.UUID) ([]SaleItemDTO, error) {
	rows, err := q.Query(ctx, `
SELECT si.id, si.request_line_key, si.product_id, p.code, p.name, si.product_unit_id, si.unit_name,
  si.inventory_lot_id, si.lot_number, si.expiry_date, si.quantity, si.factor_to_base, si.base_quantity,
  si.unit_price, si.discount_amount, si.line_total, si.returned_quantity_base
FROM sales_items si
JOIN products p ON p.tenant_id = si.tenant_id AND p.id = si.product_id
WHERE si.tenant_id = $1 AND si.sales_order_id = $2
ORDER BY si.created_at, si.request_line_key, si.expiry_date`, tenantID, saleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SaleItemDTO{}
	for rows.Next() {
		var row SaleItemDTO
		var id, productID, unitID, lotID pgtype.UUID
		var expiry pgtype.Date
		var quantity, factor, base, unitPrice, discount, lineTotal, returned pgtype.Numeric
		if err := rows.Scan(&id, &row.LineKey, &productID, &row.ProductCode, &row.ProductName, &unitID, &row.UnitName, &lotID, &row.LotNumber, &expiry, &quantity, &factor, &base, &unitPrice, &discount, &lineTotal, &returned); err != nil {
			return nil, err
		}
		row.ID = uuidString(id)
		row.ProductID = uuidString(productID)
		row.ProductUnitID = uuidString(unitID)
		row.InventoryLotID = uuidString(lotID)
		row.ExpiryDate = dateString(expiry)
		row.Quantity = numericString(quantity, 6)
		row.FactorToBase = numericString(factor, 6)
		row.BaseQuantity = numericString(base, 6)
		row.UnitPrice = numericString(unitPrice, 2)
		row.DiscountAmount = numericString(discount, 2)
		row.LineTotal = numericString(lineTotal, 2)
		row.ReturnedQuantityBase = numericString(returned, 6)
		items = append(items, row)
	}
	return items, rows.Err()
}

func (s *Service) listPayments(ctx context.Context, q sqlDBTX, tenantID, saleID uuid.UUID) ([]PaymentDTO, error) {
	rows, err := q.Query(ctx, `
SELECT id, COALESCE(payment_no, ''), method, amount, status, COALESCE(reference_no, ''), COALESCE(note, ''), paid_at
FROM payments
WHERE tenant_id = $1 AND sales_order_id = $2
ORDER BY paid_at, id`, tenantID, saleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []PaymentDTO{}
	for rows.Next() {
		var id pgtype.UUID
		var item PaymentDTO
		var amount pgtype.Numeric
		var paidAt pgtype.Timestamptz
		if err := rows.Scan(&id, &item.PaymentNo, &item.Method, &amount, &item.Status, &item.ReferenceNo, &item.Note, &paidAt); err != nil {
			return nil, err
		}
		item.ID = uuidString(id)
		item.Amount = numericString(amount, 2)
		item.PaidAt = timeString(paidAt)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) listReturns(ctx context.Context, q sqlDBTX, tenantID, saleID uuid.UUID) ([]SaleReturnDTO, error) {
	rows, err := q.Query(ctx, `
SELECT id, sales_order_id, return_no, status, refund_amount, COALESCE(reason, ''), created_at
FROM sale_returns
WHERE tenant_id = $1 AND sales_order_id = $2
ORDER BY created_at DESC`, tenantID, saleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SaleReturnDTO{}
	for rows.Next() {
		var row SaleReturnDTO
		var id, orderID pgtype.UUID
		var refund pgtype.Numeric
		var created pgtype.Timestamptz
		if err := rows.Scan(&id, &orderID, &row.ReturnNo, &row.Status, &refund, &row.Reason, &created); err != nil {
			return nil, err
		}
		row.ID = uuidString(id)
		row.SalesOrderID = uuidString(orderID)
		row.RefundAmount = numericString(refund, 2)
		row.CreatedAt = timeString(created)
		row.Items = []SaleReturnItemDTO{}
		itemRows, err := q.Query(ctx, `
SELECT id, sales_item_id, product_id, product_unit_id, inventory_lot_id, quantity, base_quantity, unit_price, refund_amount
FROM sale_return_items
WHERE tenant_id = $1 AND sale_return_id = $2
ORDER BY created_at`, tenantID, pgconv.FromUUID(id))
		if err != nil {
			return nil, err
		}
		for itemRows.Next() {
			var item SaleReturnItemDTO
			var itemID, salesItemID, productID, unitID, lotID pgtype.UUID
			var quantity, base, unitPrice, refundAmount pgtype.Numeric
			if err := itemRows.Scan(&itemID, &salesItemID, &productID, &unitID, &lotID, &quantity, &base, &unitPrice, &refundAmount); err != nil {
				itemRows.Close()
				return nil, err
			}
			item.ID = uuidString(itemID)
			item.SalesItemID = uuidString(salesItemID)
			item.ProductID = uuidString(productID)
			item.ProductUnitID = uuidString(unitID)
			item.InventoryLotID = uuidString(lotID)
			item.Quantity = numericString(quantity, 6)
			item.BaseQuantity = numericString(base, 6)
			item.UnitPrice = numericString(unitPrice, 2)
			item.RefundAmount = numericString(refundAmount, 2)
			row.Items = append(row.Items, item)
		}
		if err := itemRows.Err(); err != nil {
			itemRows.Close()
			return nil, err
		}
		itemRows.Close()
		items = append(items, row)
	}
	return items, rows.Err()
}

func hasBranchAccess(actor auth.AuthContext, branchID uuid.UUID) bool {
	if actor.IsSystemAdmin {
		return true
	}
	for _, id := range actor.BranchIDs {
		if id == branchID {
			return true
		}
	}
	return false
}

func parseRequiredUUID(value string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(value))
}

func parseOptionalUUID(value string) (uuid.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" || value == uuid.Nil.String() {
		return uuid.Nil, nil
	}
	return uuid.Parse(value)
}

func optionalUUID(value string) (pgtype.UUID, error) {
	id, err := parseOptionalUUID(value)
	if err != nil || id == uuid.Nil {
		return pgtype.UUID{}, err
	}
	return pgconv.UUID(id), nil
}

func uuidOrNil(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

func textOrNil(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func codeNo(prefix string) string {
	return fmt.Sprintf("%s-%s-%s", prefix, time.Now().UTC().Format("20060102150405"), strings.ToUpper(uuid.NewString()[:6]))
}

func movementNo(prefix string) string {
	return codeNo(prefix)
}

func positiveNumericRat(value string, scale int32) (pgtype.Numeric, *big.Rat, error) {
	n, r, err := nonNegativeNumericRat(value, scale)
	if err != nil {
		return pgtype.Numeric{}, nil, err
	}
	if r.Sign() <= 0 {
		return pgtype.Numeric{}, nil, ErrInvalidSale
	}
	return n, r, nil
}

func nonNegativeNumericRat(value string, scale int32) (pgtype.Numeric, *big.Rat, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		value = "0"
	}
	r := new(big.Rat)
	if _, ok := r.SetString(value); !ok || r.Sign() < 0 {
		return pgtype.Numeric{}, nil, ErrInvalidSale
	}
	return numericFromRat(r, scale), r, nil
}

func numericFromString(value string, maxScale int32) (pgtype.Numeric, error) {
	value = strings.TrimSpace(value)
	negative := false
	if strings.HasPrefix(value, "-") {
		negative = true
		value = strings.TrimPrefix(value, "-")
	}
	parts := strings.SplitN(value, ".", 2)
	whole := parts[0]
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if whole == "" {
		whole = "0"
	}
	if len(fraction) > int(maxScale) {
		return pgtype.Numeric{}, ErrInvalidSale
	}
	for _, r := range whole + fraction {
		if r < '0' || r > '9' {
			return pgtype.Numeric{}, ErrInvalidSale
		}
	}
	raw := strings.TrimLeft(whole+fraction, "0")
	if raw == "" {
		raw = "0"
	}
	intValue := new(big.Int)
	if _, ok := intValue.SetString(raw, 10); !ok {
		return pgtype.Numeric{}, ErrInvalidSale
	}
	if negative {
		intValue.Neg(intValue)
	}
	return pgtype.Numeric{Int: intValue, Exp: -int32(len(fraction)), Valid: true}, nil
}

func numericFromStringMust(value string, scale int32) pgtype.Numeric {
	n, _ := numericFromString(value, scale)
	return n
}

func numericFromRat(r *big.Rat, scale int32) pgtype.Numeric {
	text := r.FloatString(int(scale))
	n, err := numericFromString(text, scale)
	if err != nil {
		return pgtype.Numeric{}
	}
	return n
}

func numericFromInt(value int64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(value), Exp: 0, Valid: true}
}

func numericRat(value pgtype.Numeric) *big.Rat {
	if !value.Valid || value.Int == nil {
		return big.NewRat(0, 1)
	}
	numerator := new(big.Int).Set(value.Int)
	denominator := big.NewInt(1)
	if value.Exp >= 0 {
		numerator.Mul(numerator, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(value.Exp)), nil))
	} else {
		denominator.Exp(big.NewInt(10), big.NewInt(int64(-value.Exp)), nil)
	}
	return new(big.Rat).SetFrac(numerator, denominator)
}

func numericString(value pgtype.Numeric, scale int) string {
	return numericRat(value).FloatString(scale)
}

func addNumeric(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Add(numericRat(a), numericRat(b))
	return numericFromRat(&r, 6)
}

func addMoney(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Add(numericRat(a), numericRat(b))
	return numericFromRat(&r, 2)
}

func subtractMoney(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Sub(numericRat(a), numericRat(b))
	return numericFromRat(&r, 2)
}

func subtractNumeric(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Sub(numericRat(a), numericRat(b))
	return numericFromRat(&r, 6)
}

func negateNumeric(value pgtype.Numeric) pgtype.Numeric {
	r := numericRat(value)
	r.Neg(r)
	return numericFromRat(r, 6)
}

func divideNumeric(a, b pgtype.Numeric, scale int32) pgtype.Numeric {
	var r big.Rat
	if numericRat(b).Sign() == 0 {
		return numericFromInt(0)
	}
	r.Quo(numericRat(a), numericRat(b))
	return numericFromRat(&r, scale)
}

func multiplyMoney(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Mul(numericRat(a), numericRat(b))
	return numericFromRat(&r, 2)
}

func proportionalMoney(amount, part, total pgtype.Numeric) pgtype.Numeric {
	totalRat := numericRat(total)
	if totalRat.Sign() == 0 {
		return numericFromInt(0)
	}
	var r big.Rat
	r.Mul(numericRat(amount), numericRat(part))
	r.Quo(&r, totalRat)
	return numericFromRat(&r, 2)
}

func compareNumeric(a, b pgtype.Numeric) int {
	return numericRat(a).Cmp(numericRat(b))
}

func uuidString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return uuid.UUID(value.Bytes).String()
}

func textString(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func timeString(value pgtype.Timestamptz) string {
	if !value.Valid {
		return ""
	}
	return value.Time.UTC().Format(time.RFC3339)
}

func dateString(value pgtype.Date) string {
	if !value.Valid {
		return ""
	}
	return value.Time.Format("2006-01-02")
}

func mustJSON(value any) []byte {
	data, _ := json.Marshal(value)
	return data
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" && strings.TrimSpace(value) != uuid.Nil.String() {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func totalPages(total int64, pageSize int32) int32 {
	if total == 0 {
		return 0
	}
	return int32(math.Ceil(float64(total) / float64(pageSize)))
}
