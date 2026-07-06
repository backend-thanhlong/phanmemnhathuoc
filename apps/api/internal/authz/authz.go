package authz

const (
	RoleSuperAdmin              = "SUPER_ADMIN"
	RoleAdmin                   = "ADMIN"
	RoleSales                   = "SALES"
	RoleManager                 = "MANAGER"
	RoleOwner                   = "OWNER"
	RoleBranchManager           = "BRANCH_MANAGER"
	RolePharmacistInCharge      = "PHARMACIST_IN_CHARGE"
	RoleCashier                 = "CASHIER"
	RoleWarehouse               = "WAREHOUSE"
	RoleAccountant              = "ACCOUNTANT"
	PermissionTenantManage      = "tenant.manage"
	PermissionBranchManage      = "branch.manage"
	PermissionUserManage        = "user.manage"
	PermissionRoleManage        = "role.manage"
	PermissionAuditRead         = "audit.read"
	PermissionProductRead       = "product.read"
	PermissionProductWrite      = "product.write"
	PermissionProductsView      = "products.view"
	PermissionProductsCreate    = "products.create"
	PermissionProductsUpdate    = "products.update"
	PermissionProductsDelete    = "products.delete"
	PermissionProductsStopSell  = "products.stop_selling"
	PermissionProductsImport    = "products.import"
	PermissionProductsExport    = "products.export"
	PermissionProductsPrice     = "products.manage_price"
	PermissionProductsBarcode   = "products.manage_barcode"
	PermissionProductsUnit      = "products.manage_unit"
	PermissionProductsLocation  = "products.manage_location"
	PermissionInventoryRead     = "inventory.read"
	PermissionInventoryWrite    = "inventory.write"
	PermissionInventoryAdjust   = "inventory.adjust"
	PermissionSuppliersView     = "suppliers.view"
	PermissionSuppliersCreate   = "suppliers.create"
	PermissionSuppliersUpdate   = "suppliers.update"
	PermissionSuppliersDelete   = "suppliers.delete"
	PermissionPurchasesView     = "purchases.view"
	PermissionPurchasesCreate   = "purchases.create"
	PermissionPurchasesUpdate   = "purchases.update"
	PermissionPurchasesConfirm  = "purchases.confirm"
	PermissionPurchasesCancel   = "purchases.cancel"
	PermissionSupplierDebtView  = "supplier_debt.view"
	PermissionSupplierDebtPay   = "supplier_debt.pay"
	PermissionReportsInventory  = "reports.inventory"
	PermissionSaleCreate        = "sale.create"
	PermissionSaleCancel        = "sale.cancel"
	PermissionSalesView         = "sales.view"
	PermissionSalesCreate       = "sales.create"
	PermissionSalesCancel       = "sales.cancel"
	PermissionSalesReturn       = "sales.return"
	PermissionPrescriptionWrite = "prescription.write"
	PermissionFinanceRead       = "finance.read"
	PermissionFinanceWrite      = "finance.write"
	PermissionReportView        = "report.view"
	PermissionChangePassword    = "auth.change_password"
)

func Contains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

func HasAnyRole(roles []string, values ...string) bool {
	for _, value := range values {
		if Contains(roles, value) {
			return true
		}
	}
	return false
}
