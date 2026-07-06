package sales

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
)

func TestSaleIntegrationFEFOAndReturn(t *testing.T) {
	ctx, pool, service := salesTestDB(t)
	actor, productID, unitID, oldLotID, _ := seedSaleTestStock(t, ctx, pool, "10", "10")

	req := saleRequest(productID, unitID, "15", "1000")
	req.BranchID = actor.BranchIDs[0].String()
	sale, err := service.CreateSale(ctx, actor, req, RequestMeta{})
	if err != nil {
		t.Fatalf("create sale: %v", err)
	}
	if len(sale.Items) != 2 {
		t.Fatalf("expected FEFO split across two lots, got %d items", len(sale.Items))
	}
	if sale.Items[0].LotNumber != "LOT-OLD" {
		t.Fatalf("expected old lot first, got %s", sale.Items[0].LotNumber)
	}

	ret, err := service.CreateReturn(ctx, actor, uuid.MustParse(sale.ID), ReturnRequest{
		Reason: "customer returned",
		Items:  []ReturnItemRequest{{SalesItemID: sale.Items[0].ID, Quantity: "5"}},
	}, RequestMeta{})
	if err != nil {
		t.Fatalf("create return: %v", err)
	}
	if ret.RefundAmount != "5000.00" {
		t.Fatalf("expected refund 5000.00, got %s", ret.RefundAmount)
	}
	var remaining string
	if err := pool.QueryRow(ctx, `
SELECT quantity_base::text
FROM inventory_balances
WHERE tenant_id = $1 AND branch_id = $2 AND product_id = $3 AND inventory_lot_id = $4`,
		actor.TenantID, actor.BranchIDs[0], productID, oldLotID).Scan(&remaining); err != nil {
		t.Fatalf("read returned balance: %v", err)
	}
	if remaining != "5.000000" {
		t.Fatalf("expected old lot remaining 5.000000, got %s", remaining)
	}
}

func TestSaleIntegrationInsufficientStockRollsBack(t *testing.T) {
	ctx, pool, service := salesTestDB(t)
	actor, productID, unitID, _, _ := seedSaleTestStock(t, ctx, pool, "5", "0")
	before := countSalesOrders(t, ctx, pool, actor.TenantID)
	req := saleRequest(productID, unitID, "99", "1000")
	req.BranchID = actor.BranchIDs[0].String()
	_, err := service.CreateSale(ctx, actor, req, RequestMeta{})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("expected insufficient stock, got %v", err)
	}
	after := countSalesOrders(t, ctx, pool, actor.TenantID)
	if after != before {
		t.Fatalf("expected rollback to keep order count %d, got %d", before, after)
	}
}

func TestSaleIntegrationConcurrentSalesDoNotOversell(t *testing.T) {
	ctx, pool, service := salesTestDB(t)
	actor, productID, unitID, _, _ := seedSaleTestStock(t, ctx, pool, "10", "0")
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	insufficient := 0
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := saleRequest(productID, unitID, "3", "1000")
			req.BranchID = actor.BranchIDs[0].String()
			_, err := service.CreateSale(ctx, actor, req, RequestMeta{})
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				successes++
				return
			}
			if errors.Is(err, ErrInsufficientStock) {
				insufficient++
				return
			}
			t.Errorf("unexpected concurrent sale error: %v", err)
		}()
	}
	wg.Wait()
	if successes != 3 || insufficient != 2 {
		t.Fatalf("expected 3 successes and 2 insufficient errors, got %d and %d", successes, insufficient)
	}
	var remaining string
	if err := pool.QueryRow(ctx, `
SELECT sum(quantity_base)::numeric(18,6)::text
FROM inventory_balances
WHERE tenant_id = $1 AND branch_id = $2 AND product_id = $3`,
		actor.TenantID, actor.BranchIDs[0], productID).Scan(&remaining); err != nil {
		t.Fatalf("read remaining stock: %v", err)
	}
	if remaining != "1.000000" {
		t.Fatalf("expected remaining stock 1.000000, got %s", remaining)
	}
}

func salesTestDB(t *testing.T) (context.Context, *pgxpool.Pool, *Service) {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run sales integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool, NewService(pool)
}

func seedSaleTestStock(t *testing.T, ctx context.Context, pool *pgxpool.Pool, oldQuantity string, newQuantity string) (auth.AuthContext, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	tenantID := uuid.New()
	branchID := uuid.New()
	userID := uuid.New()
	productID := uuid.New()
	unitID := uuid.New()
	oldLotID := uuid.New()
	newLotID := uuid.New()
	suffix := uuid.NewString()[:8]
	if _, err := pool.Exec(ctx, `INSERT INTO tenants (id, name, code, status) VALUES ($1, $2, $3, 'active')`, tenantID, "Tenant "+suffix, "T"+suffix); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO branches (id, tenant_id, name, code, is_active) VALUES ($1, $2, 'Main', $3, true)`, branchID, tenantID, "B"+suffix); err != nil {
		t.Fatalf("seed branch: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, tenant_id, full_name, email, password_hash, status) VALUES ($1, $2, 'Cashier', $3, 'x', 'active')`, userID, tenantID, "cashier-"+suffix+"@local.test"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO products (id, tenant_id, code, name, product_type, base_unit_name, status)
VALUES ($1, $2, $3, 'Paracetamol Test', 'drug', 'vien', 'active')`, productID, tenantID, "P"+suffix); err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO drug_details (tenant_id, product_id, active_ingredient, prescription_required)
VALUES ($1, $2, 'Paracetamol', false)`, tenantID, productID); err != nil {
		t.Fatalf("seed drug details: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO product_units (id, tenant_id, product_id, code, unit_name, factor_to_base, is_base, is_sale_unit, is_purchase_unit)
VALUES ($1, $2, $3, 'VIEN', 'vien', 1, true, true, true)`, unitID, tenantID, productID); err != nil {
		t.Fatalf("seed unit: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO inventory_lots (id, tenant_id, branch_id, product_id, lot_number, expiry_date, remaining_quantity_base, received_quantity_base)
VALUES
  ($1, $2, $3, $4, 'LOT-OLD', CURRENT_DATE + INTERVAL '30 days', $6::numeric, $6::numeric),
  ($5, $2, $3, $4, 'LOT-NEW', CURRENT_DATE + INTERVAL '90 days', $7::numeric, $7::numeric)`,
		oldLotID, tenantID, branchID, productID, newLotID, oldQuantity, newQuantity); err != nil {
		t.Fatalf("seed lots: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO inventory_balances (tenant_id, branch_id, product_id, inventory_lot_id, quantity_base)
VALUES
  ($1, $2, $3, $4, $6::numeric),
  ($1, $2, $3, $5, $7::numeric)`,
		tenantID, branchID, productID, oldLotID, newLotID, oldQuantity, newQuantity); err != nil {
		t.Fatalf("seed balances: %v", err)
	}
	return auth.AuthContext{TenantID: tenantID, UserID: userID, BranchIDs: []uuid.UUID{branchID}}, productID, unitID, oldLotID, newLotID
}

func saleRequest(productID, unitID uuid.UUID, qty, price string) SaleRequest {
	total := "0"
	if qty == "15" && price == "1000" {
		total = "15000"
	} else if qty == "99" && price == "1000" {
		total = "99000"
	} else if qty == "3" && price == "1000" {
		total = "3000"
	}
	return SaleRequest{
		Items: []SaleItemRequest{{
			ProductID:     productID.String(),
			ProductUnitID: unitID.String(),
			Quantity:      qty,
			UnitPrice:     price,
		}},
		Payments: []SalePaymentRequest{{Method: "cash", Amount: total}},
	}
}

func countSalesOrders(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sales_orders WHERE tenant_id = $1`, tenantID).Scan(&count); err != nil {
		t.Fatalf("count sales orders: %v", err)
	}
	return count
}
