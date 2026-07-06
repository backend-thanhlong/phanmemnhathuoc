package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	inventorysvc "github.com/nhathuoc/saas/apps/api/internal/inventory"
)

func (h *Handler) listSuppliers(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	page, pageSize := pagination(c)
	res, err := h.inventory.ListSuppliers(c.Request.Context(), authCtx, c.Query("search"), page, pageSize)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) createSupplier(c *gin.Context) {
	var req inventorysvc.SupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	supplier, err := h.inventory.CreateSupplier(c.Request.Context(), authCtx, req, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"supplier": supplier})
}

func (h *Handler) getSupplier(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SUPPLIER_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	supplier, err := h.inventory.GetSupplier(c.Request.Context(), authCtx, id)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"supplier": supplier})
}

func (h *Handler) updateSupplier(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SUPPLIER_ID")
	if !ok {
		return
	}
	var req inventorysvc.SupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	supplier, err := h.inventory.UpdateSupplier(c.Request.Context(), authCtx, id, req, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"supplier": supplier})
}

func (h *Handler) deleteSupplier(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SUPPLIER_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.inventory.DeleteSupplier(c.Request.Context(), authCtx, id, inventoryRequestMeta(c)); err != nil {
		writeInventoryError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getSupplierDebt(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SUPPLIER_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	debt, err := h.inventory.SupplierDebt(c.Request.Context(), authCtx, id)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"debt": debt})
}

func (h *Handler) listSupplierPayments(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SUPPLIER_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	page, pageSize := pagination(c)
	payments, err := h.inventory.SupplierPayments(c.Request.Context(), authCtx, id, page, pageSize)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": payments})
}

func (h *Handler) createSupplierPayment(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SUPPLIER_ID")
	if !ok {
		return
	}
	var req inventorysvc.SupplierPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	payment, err := h.inventory.RecordSupplierPayment(c.Request.Context(), authCtx, id, req, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"payment": payment})
}

func (h *Handler) listPurchaseReceipts(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	page, pageSize := pagination(c)
	branchID := optionalUUIDQuery(c, "branch_id")
	res, err := h.inventory.ListPurchaseReceipts(c.Request.Context(), authCtx, branchID, c.Query("search"), c.Query("status"), page, pageSize)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) createPurchaseReceipt(c *gin.Context) {
	var req inventorysvc.PurchaseReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	receipt, err := h.inventory.CreatePurchaseReceipt(c.Request.Context(), authCtx, req, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"purchase_receipt": receipt})
}

func (h *Handler) getPurchaseReceipt(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_PURCHASE_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	receipt, err := h.inventory.GetPurchaseReceipt(c.Request.Context(), authCtx, id)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"purchase_receipt": receipt})
}

func (h *Handler) updatePurchaseReceipt(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_PURCHASE_ID")
	if !ok {
		return
	}
	var req inventorysvc.PurchaseReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	receipt, err := h.inventory.UpdatePurchaseReceipt(c.Request.Context(), authCtx, id, req, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"purchase_receipt": receipt})
}

func (h *Handler) confirmPurchaseReceipt(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_PURCHASE_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	receipt, err := h.inventory.ConfirmPurchaseReceipt(c.Request.Context(), authCtx, id, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"purchase_receipt": receipt})
}

func (h *Handler) cancelPurchaseReceipt(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_PURCHASE_ID")
	if !ok {
		return
	}
	var req inventorysvc.CancelPurchaseRequest
	_ = c.ShouldBindJSON(&req)
	authCtx, _ := currentAuth(c)
	receipt, err := h.inventory.CancelPurchaseReceipt(c.Request.Context(), authCtx, id, req.Reason, inventoryRequestMeta(c))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"purchase_receipt": receipt})
}

func (h *Handler) listInventory(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	page, pageSize := pagination(c)
	items, err := h.inventory.InventoryStock(c.Request.Context(), authCtx, optionalUUIDQuery(c, "branch_id"), optionalUUIDQuery(c, "product_id"), c.Query("search"), page, pageSize)
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) inventoryNearExpiry(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	days, _ := strconv.Atoi(c.DefaultQuery("days", "90"))
	items, err := h.inventory.NearExpiry(c.Request.Context(), authCtx, optionalUUIDQuery(c, "branch_id"), int32(days))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) inventoryExpired(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	items, err := h.inventory.Expired(c.Request.Context(), authCtx, optionalUUIDQuery(c, "branch_id"))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) inventoryLowStock(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	items, err := h.inventory.LowStock(c.Request.Context(), authCtx, optionalUUIDQuery(c, "branch_id"), c.DefaultQuery("threshold", "0"))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) supplierDebtReport(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	items, err := h.inventory.SupplierDebtReport(c.Request.Context(), authCtx, c.Query("include_zero") == "true")
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) purchasePriceComparison(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	items, err := h.inventory.PriceComparison(c.Request.Context(), authCtx, optionalUUIDQuery(c, "product_id"))
	if err != nil {
		writeInventoryError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func inventoryRequestMeta(c *gin.Context) inventorysvc.RequestMeta {
	return inventorysvc.RequestMeta{IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent()}
}

func pagination(c *gin.Context) (int32, int32) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return int32(page), int32(pageSize)
}

func optionalUUIDQuery(c *gin.Context, key string) uuid.UUID {
	value := c.Query(key)
	if value == "" {
		return uuid.Nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func parseUUIDParam(c *gin.Context, key string, code string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(key))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": code})
		return uuid.Nil, false
	}
	return id, true
}

func writeInventoryError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, inventorysvc.ErrInvalidSupplier):
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_SUPPLIER"})
	case errors.Is(err, inventorysvc.ErrSupplierDuplicated):
		c.JSON(http.StatusConflict, gin.H{"error": "SUPPLIER_DUPLICATED"})
	case errors.Is(err, inventorysvc.ErrSupplierNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "SUPPLIER_NOT_FOUND"})
	case errors.Is(err, inventorysvc.ErrInvalidPurchase):
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_PURCHASE"})
	case errors.Is(err, inventorysvc.ErrPurchaseNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "PURCHASE_NOT_FOUND"})
	case errors.Is(err, inventorysvc.ErrPurchaseStatus):
		c.JSON(http.StatusConflict, gin.H{"error": "INVALID_PURCHASE_STATUS"})
	case errors.Is(err, inventorysvc.ErrInsufficientStock):
		c.JSON(http.StatusConflict, gin.H{"error": "INSUFFICIENT_STOCK"})
	case errors.Is(err, inventorysvc.ErrBranchAccessDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": "BRANCH_ACCESS_DENIED"})
	case errors.Is(err, inventorysvc.ErrPermissionDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": "PERMISSION_DENIED"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL_ERROR", "message": err.Error()})
	}
}
