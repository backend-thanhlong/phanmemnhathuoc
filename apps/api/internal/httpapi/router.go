package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/config"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	inventorysvc "github.com/nhathuoc/saas/apps/api/internal/inventory"
	productsvc "github.com/nhathuoc/saas/apps/api/internal/products"
	"github.com/nhathuoc/saas/apps/api/internal/provision"
	salessvc "github.com/nhathuoc/saas/apps/api/internal/sales"
)

type Handler struct {
	cfg       config.Config
	logger    *slog.Logger
	queries   *db.Queries
	auth      *auth.Service
	system    *provision.Service
	products  *productsvc.Service
	inventory *inventorysvc.Service
	sales     *salessvc.Service
}

func NewRouter(cfg config.Config, logger *slog.Logger, pool *pgxpool.Pool) http.Handler {
	gin.SetMode(gin.ReleaseMode)

	queries := db.New(pool)
	jwtService := auth.NewJWTService(cfg.JWTAccessSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	authService := auth.NewService(queries, jwtService, audit.NewWriter(queries))
	provisionService := provision.NewService(pool, queries)
	productService := productsvc.NewService(pool, queries, audit.NewWriter(queries))
	inventoryService := inventorysvc.NewService(pool, queries, audit.NewWriter(queries))
	salesService := salessvc.NewService(pool)
	h := &Handler{cfg: cfg, logger: logger, queries: queries, auth: authService, system: provisionService, products: productService, inventory: inventoryService, sales: salesService}
	r := gin.New()
	r.Use(gin.Recovery(), cors(), requestLogger(logger), requestContext())

	r.GET("/healthz", h.health)

	v1 := r.Group("/api/v1")
	v1.GET("/meta", h.meta)
	v1.POST("/auth/login", h.login)
	v1.POST("/auth/refresh", h.refresh)

	protected := v1.Group("")
	protected.Use(requireAuth(h.auth), requireTenant())
	protected.POST("/auth/logout", h.logout)
	protected.GET("/auth/me", h.me)
	protected.PATCH("/auth/profile", h.updateProfile)
	protected.POST("/auth/change-password", h.changePassword)
	system := protected.Group("/system")
	system.Use(requireSystemAdmin())
	system.GET("/dashboard", h.systemDashboard)
	system.GET("/pharmacies", h.listSystemPharmacies)
	system.POST("/pharmacies", h.createSystemPharmacy)
	system.GET("/pharmacies/:id", h.getSystemPharmacy)
	system.PATCH("/pharmacies/:id/status", h.updateSystemPharmacyStatus)
	system.POST("/pharmacies/:id/reset-owner-password", h.resetSystemPharmacyOwnerPassword)
	system.GET("/pharmacies/:id/notes", h.listSystemTenantNotes)
	system.POST("/pharmacies/:id/notes", h.createSystemTenantNote)
	system.GET("/plans", h.listSystemPlans)
	system.POST("/plans", h.createSystemPlan)
	system.PATCH("/plans/:id", h.updateSystemPlan)
	system.GET("/subscriptions", h.listSystemSubscriptions)
	system.PATCH("/subscriptions/:id", h.updateSystemSubscription)
	system.GET("/support-tickets", h.listSystemSupportTickets)
	system.POST("/support-tickets", h.createSystemSupportTicket)
	protected.GET("/users", requirePermission(authz.PermissionUserManage), h.listUsers)
	protected.POST("/users", requirePermission(authz.PermissionUserManage), h.createUser)
	protected.PATCH("/users/:id", requirePermission(authz.PermissionUserManage), h.updateUser)
	protected.POST("/users/:id/reset-password", requirePermission(authz.PermissionUserManage), h.resetUserPassword)
	protected.POST("/users/:id/roles", requirePermission(authz.PermissionRoleManage), h.assignRoles)
	protected.POST("/users/:id/branches", requirePermission(authz.PermissionBranchManage), h.assignBranches)
	protected.GET("/dashboard", requireBranch(h.auth), requirePermission(authz.PermissionReportView), h.dashboard)
	protected.GET("/branches", h.listBranches)
	protected.GET("/products", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProducts)
	protected.POST("/products", requireAnyPermission(authz.PermissionProductsCreate, authz.PermissionProductWrite), h.createProduct)
	protected.GET("/products/categories", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductCategories)
	protected.POST("/products/categories", requireAnyPermission(authz.PermissionProductsCreate, authz.PermissionProductWrite), h.createProductCategory)
	protected.GET("/products/manufacturers", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductManufacturers)
	protected.GET("/products/search", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.searchProducts)
	protected.POST("/products/import", requirePermission(authz.PermissionProductsImport), h.importProducts)
	protected.GET("/products/export", requirePermission(authz.PermissionProductsExport), h.exportProducts)
	protected.GET("/products/import-template", requirePermission(authz.PermissionProductsImport), h.productImportTemplate)
	protected.GET("/products/import-logs", requirePermission(authz.PermissionProductsImport), h.listProductImportLogs)
	protected.GET("/products/import-logs/:id", requirePermission(authz.PermissionProductsImport), h.getProductImportLog)
	protected.GET("/products/:id/barcodes", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductBarcodes)
	protected.POST("/products/:id/barcodes", requirePermission(authz.PermissionProductsBarcode), h.createProductBarcode)
	protected.PATCH("/products/:id/barcodes/:barcodeId", requirePermission(authz.PermissionProductsBarcode), h.updateProductBarcode)
	protected.DELETE("/products/:id/barcodes/:barcodeId", requirePermission(authz.PermissionProductsBarcode), h.deleteProductBarcode)
	protected.GET("/products/:id/units", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductUnits)
	protected.POST("/products/:id/units", requirePermission(authz.PermissionProductsUnit), h.createProductUnit)
	protected.PATCH("/products/:id/units/:unitId", requirePermission(authz.PermissionProductsUnit), h.updateProductUnit)
	protected.DELETE("/products/:id/units/:unitId", requirePermission(authz.PermissionProductsUnit), h.deleteProductUnit)
	protected.GET("/products/:id/unit-conversions", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listUnitConversions)
	protected.POST("/products/:id/unit-conversions", requirePermission(authz.PermissionProductsUnit), h.createUnitConversion)
	protected.PATCH("/products/:id/unit-conversions/:conversionId", requirePermission(authz.PermissionProductsUnit), h.updateUnitConversion)
	protected.DELETE("/products/:id/unit-conversions/:conversionId", requirePermission(authz.PermissionProductsUnit), h.deleteUnitConversion)
	protected.GET("/products/:id/prices", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductPrices)
	protected.POST("/products/:id/prices", requirePermission(authz.PermissionProductsPrice), h.createProductPrice)
	protected.PATCH("/products/:id/prices/:priceId", requirePermission(authz.PermissionProductsPrice), h.updateProductPrice)
	protected.DELETE("/products/:id/prices/:priceId", requirePermission(authz.PermissionProductsPrice), h.deleteProductPrice)
	protected.GET("/products/:id/price-history", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductPriceHistory)
	protected.GET("/products/:id/locations", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.listProductLocations)
	protected.POST("/products/:id/locations", requirePermission(authz.PermissionProductsLocation), h.createProductLocation)
	protected.PATCH("/products/:id/locations/:locationId", requirePermission(authz.PermissionProductsLocation), h.updateProductLocation)
	protected.DELETE("/products/:id/locations/:locationId", requirePermission(authz.PermissionProductsLocation), h.deleteProductLocation)
	protected.GET("/products/:id", requireAnyPermission(authz.PermissionProductsView, authz.PermissionProductRead), h.getProduct)
	protected.PATCH("/products/:id", requireAnyPermission(authz.PermissionProductsUpdate, authz.PermissionProductWrite), h.updateProduct)
	protected.POST("/products/:id/stop-selling", requireAnyPermission(authz.PermissionProductsStopSell, authz.PermissionProductWrite), h.stopSellingProduct)
	protected.DELETE("/products/:id", requireAnyPermission(authz.PermissionProductsDelete, authz.PermissionProductWrite), h.deleteProduct)
	protected.GET("/suppliers", requirePermission(authz.PermissionSuppliersView), h.listSuppliers)
	protected.POST("/suppliers", requirePermission(authz.PermissionSuppliersCreate), h.createSupplier)
	protected.GET("/suppliers/:id", requirePermission(authz.PermissionSuppliersView), h.getSupplier)
	protected.PATCH("/suppliers/:id", requirePermission(authz.PermissionSuppliersUpdate), h.updateSupplier)
	protected.DELETE("/suppliers/:id", requirePermission(authz.PermissionSuppliersDelete), h.deleteSupplier)
	protected.GET("/suppliers/:id/debt", requirePermission(authz.PermissionSupplierDebtView), h.getSupplierDebt)
	protected.GET("/suppliers/:id/payments", requirePermission(authz.PermissionSupplierDebtView), h.listSupplierPayments)
	protected.POST("/suppliers/:id/payments", requirePermission(authz.PermissionSupplierDebtPay), h.createSupplierPayment)
	protected.GET("/purchase-receipts", requirePermission(authz.PermissionPurchasesView), h.listPurchaseReceipts)
	protected.POST("/purchase-receipts", requirePermission(authz.PermissionPurchasesCreate), h.createPurchaseReceipt)
	protected.GET("/purchase-receipts/:id", requirePermission(authz.PermissionPurchasesView), h.getPurchaseReceipt)
	protected.PATCH("/purchase-receipts/:id", requirePermission(authz.PermissionPurchasesUpdate), h.updatePurchaseReceipt)
	protected.POST("/purchase-receipts/:id/confirm", requirePermission(authz.PermissionPurchasesConfirm), h.confirmPurchaseReceipt)
	protected.POST("/purchase-receipts/:id/cancel", requirePermission(authz.PermissionPurchasesCancel), h.cancelPurchaseReceipt)
	protected.GET("/inventory/balances", requirePermission(authz.PermissionInventoryRead), h.listInventory)
	protected.GET("/inventory/near-expiry", requirePermission(authz.PermissionInventoryRead), h.inventoryNearExpiry)
	protected.GET("/inventory/expired", requirePermission(authz.PermissionInventoryRead), h.inventoryExpired)
	protected.GET("/inventory/low-stock", requirePermission(authz.PermissionInventoryRead), h.inventoryLowStock)
	protected.GET("/reports/supplier-debts", requirePermission(authz.PermissionSupplierDebtView), h.supplierDebtReport)
	protected.GET("/reports/product-purchase-price-comparison", requirePermission(authz.PermissionReportsInventory), h.purchasePriceComparison)
	protected.GET("/pos/products/search", requireBranch(h.auth), requireAnyPermission(authz.PermissionSalesCreate, authz.PermissionSaleCreate), h.searchPOSProducts)
	protected.POST("/sales-invoices", requireBranch(h.auth), requireAnyPermission(authz.PermissionSalesCreate, authz.PermissionSaleCreate), h.createSaleOrder)
	protected.POST("/sales-orders", requireBranch(h.auth), requireAnyPermission(authz.PermissionSalesCreate, authz.PermissionSaleCreate), h.createSaleOrder)
	protected.GET("/sales-orders/:id", requireBranch(h.auth), requirePermission(authz.PermissionSalesView), h.getSaleOrder)
	protected.POST("/sales-orders/:id/cancel", requireBranch(h.auth), requireAnyPermission(authz.PermissionSalesCancel, authz.PermissionSaleCancel), h.cancelSaleOrder)
	protected.POST("/sales-orders/:id/returns", requireBranch(h.auth), requirePermission(authz.PermissionSalesReturn), h.createSaleReturn)
	protected.GET("/prescriptions", requireBranch(h.auth), requirePermission(authz.PermissionPrescriptionWrite), h.listPrescriptions)
	protected.POST("/prescriptions", requireBranch(h.auth), requirePermission(authz.PermissionPrescriptionWrite), h.createPrescription)
	protected.GET("/customers", h.listCustomers)
	protected.GET("/finance/cashbook", requireBranch(h.auth), requirePermission(authz.PermissionFinanceRead), h.cashbook)
	protected.GET("/reports/expiry", requireBranch(h.auth), requirePermission(authz.PermissionReportView), h.expiryReport)
	protected.GET("/audit-logs", requirePermission(authz.PermissionAuditRead), h.auditLogs)

	return r
}

func cors() gin.HandlerFunc {
	allowedOrigins := map[string]struct{}{
		"http://localhost:3000": {},
		"http://localhost:3001": {},
		"http://127.0.0.1:3000": {},
		"http://127.0.0.1:3001": {},
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if _, ok := allowedOrigins[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Branch-ID")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (h *Handler) meta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":    "Nhà Thuốc SaaS API",
		"version": "v1",
		"stack": []string{
			"go", "gin", "postgresql", "sqlc", "redis", "asynq",
		},
	})
}
