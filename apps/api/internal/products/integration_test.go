package products

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/db"
)

func TestProductChildServicesIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run product child integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	defer pool.Close()

	q := db.New(pool)
	service := NewService(pool, q, audit.NewWriter(q))
	tenantID, branchID, userID := seedProductTestTenant(t, ctx, pool)
	actor := auth.AuthContext{
		TenantID: tenantID,
		UserID:   userID,
		BranchIDs: []uuid.UUID{
			branchID,
		},
		Permissions: []string{
			authz.PermissionProductsView,
			authz.PermissionProductsCreate,
			authz.PermissionProductsUpdate,
			authz.PermissionProductsBarcode,
			authz.PermissionProductsUnit,
			authz.PermissionProductsPrice,
			authz.PermissionProductsLocation,
		},
	}

	product, err := service.Create(ctx, actor, UpsertProductRequest{
		Code:         "P-" + uuid.NewString()[:8],
		Name:         "Paracetamol 500mg",
		ProductType:  "drug",
		BaseUnitName: "vien",
		DrugDetails: &DrugDetailsRequest{
			ActiveIngredient: "Paracetamol",
		},
	}, RequestMeta{})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	productID := uuid.MustParse(product.ID)
	units, err := service.ListUnits(ctx, actor, productID)
	if err != nil || len(units) != 1 || !units[0].IsBase {
		t.Fatalf("expected one base unit, units=%v err=%v", units, err)
	}
	baseUnitID := uuid.MustParse(units[0].ID)

	barcode, err := service.CreateBarcode(ctx, actor, productID, BarcodeRequest{
		ProductUnitID: baseUnitID.String(),
		Code:          "BC-" + uuid.NewString()[:8],
		IsDefault:     true,
	}, RequestMeta{})
	if err != nil {
		t.Fatalf("create barcode: %v", err)
	}
	if _, err := service.CreateBarcode(ctx, actor, productID, BarcodeRequest{
		ProductUnitID: baseUnitID.String(),
		Code:          barcode.Code,
	}, RequestMeta{}); !errors.Is(err, ErrBarcodeDuplicated) {
		t.Fatalf("expected duplicate barcode error, got %v", err)
	}

	otherTenantID, _, otherUserID := seedProductTestTenant(t, ctx, pool)
	otherActor := actor
	otherActor.TenantID = otherTenantID
	otherActor.UserID = otherUserID
	if _, err := service.ListBarcodes(ctx, otherActor, productID); !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("expected tenant isolation product not found, got %v", err)
	}

	boxUnit, err := service.CreateUnit(ctx, actor, productID, UnitRequest{
		Code:           "HOP",
		UnitName:       "hop",
		FactorToBase:   "100",
		IsPurchaseUnit: true,
		IsSaleUnit:     true,
	}, RequestMeta{})
	if err != nil {
		t.Fatalf("create unit: %v", err)
	}
	if err := service.DeleteUnit(ctx, actor, productID, baseUnitID, RequestMeta{}); !errors.Is(err, ErrCannotDeleteBaseUnit) {
		t.Fatalf("expected cannot delete base unit, got %v", err)
	}
	units, err = service.ListUnits(ctx, actor, productID)
	if err != nil {
		t.Fatalf("list units after create: %v", err)
	}
	baseCount := 0
	for _, unit := range units {
		if unit.IsBase {
			baseCount++
		}
	}
	if baseCount != 1 {
		t.Fatalf("expected exactly one base unit, got %d", baseCount)
	}

	price, err := service.CreatePrice(ctx, actor, productID, PriceRequest{
		ProductUnitID: baseUnitID.String(),
		PriceType:     "retail",
		Price:         "12000",
		StartsAt:      "2026-01-01T00:00:00Z",
		Reason:        "initial",
	}, RequestMeta{})
	if err != nil {
		t.Fatalf("create global price: %v", err)
	}
	if _, err := service.CreatePrice(ctx, actor, productID, PriceRequest{
		ProductUnitID: baseUnitID.String(),
		PriceType:     "retail",
		Price:         "13000",
		StartsAt:      "2026-01-02T00:00:00Z",
	}, RequestMeta{}); !errors.Is(err, ErrPriceDuplicated) {
		t.Fatalf("expected duplicate price, got %v", err)
	}
	if _, err := service.CreatePrice(ctx, actor, productID, PriceRequest{
		BranchID:      branchID.String(),
		ProductUnitID: uuid.MustParse(boxUnit.ID).String(),
		PriceType:     "retail",
		Price:         "100000",
		StartsAt:      "2026-01-01T00:00:00Z",
	}, RequestMeta{}); err != nil {
		t.Fatalf("create branch price: %v", err)
	}
	if _, err := service.UpdatePrice(ctx, actor, productID, uuid.MustParse(price.ID), PriceRequest{
		ProductUnitID: baseUnitID.String(),
		PriceType:     "retail",
		Price:         "12500",
		StartsAt:      "2026-01-01T00:00:00Z",
		Reason:        "adjust",
	}, RequestMeta{}); err != nil {
		t.Fatalf("update price: %v", err)
	}
	history, err := service.ListPriceHistory(ctx, actor, productID, 10, 0)
	if err != nil || len(history) == 0 {
		t.Fatalf("expected price history, history=%v err=%v", history, err)
	}
	noPriceActor := actor
	noPriceActor.Permissions = []string{authz.PermissionProductsView}
	if _, err := service.UpdatePrice(ctx, noPriceActor, productID, uuid.MustParse(price.ID), PriceRequest{
		ProductUnitID: baseUnitID.String(),
		PriceType:     "retail",
		Price:         "13000",
		StartsAt:      "2026-01-01T00:00:00Z",
	}, RequestMeta{}); !errors.Is(err, auth.ErrPermissionDenied) {
		t.Fatalf("expected price permission denied, got %v", err)
	}

	location, err := service.CreateLocation(ctx, actor, productID, LocationRequest{
		BranchID:     branchID.String(),
		LocationName: "Ke A1",
		IsDefault:    true,
	}, RequestMeta{})
	if err != nil {
		t.Fatalf("create location: %v", err)
	}
	noBranchActor := actor
	noBranchActor.BranchIDs = nil
	if _, err := service.UpdateLocation(ctx, noBranchActor, productID, uuid.MustParse(location.ID), LocationRequest{
		LocationName: "Ke A2",
	}, RequestMeta{}); !errors.Is(err, ErrBranchAccessDenied) {
		t.Fatalf("expected branch access denied, got %v", err)
	}
	assertAuditCount(t, ctx, pool, tenantID, productID)
}

func seedProductTestTenant(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	tenantID := uuid.New()
	branchID := uuid.New()
	userID := uuid.New()
	suffix := uuid.NewString()[:8]
	if _, err := pool.Exec(ctx, `
		INSERT INTO tenants (id, name, code, status) VALUES ($1, $2, $3, 'active')
	`, tenantID, "Tenant "+suffix, "T"+suffix); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO branches (id, tenant_id, name, code, is_active) VALUES ($1, $2, 'Main', $3, true)
	`, branchID, tenantID, "MAIN-"+suffix); err != nil {
		t.Fatalf("seed branch: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (id, tenant_id, full_name, email, password_hash, status) VALUES ($1, $2, 'Tester', $3, 'x', 'active')
	`, userID, tenantID, "tester-"+suffix+"@local.test"); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return tenantID, branchID, userID
}

func assertAuditCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID uuid.UUID, productID uuid.UUID) {
	t.Helper()
	var count int64
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM audit_logs
		WHERE tenant_id = $1
		  AND resource_type IN ('product_barcode', 'product_unit', 'product_price', 'product_location')
	`, tenantID).Scan(&count); err != nil {
		t.Fatalf("count audit logs: %v", err)
	}
	if count < 4 {
		t.Fatalf("expected audit logs for child changes, got %d for product %s", count, productID)
	}
}
