package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	salessvc "github.com/nhathuoc/saas/apps/api/internal/sales"
)

func (h *Handler) searchPOSProducts(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	branchID, ok := branchIDFromContext(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "12"))
	items, err := h.sales.SearchPOSProducts(c.Request.Context(), authCtx, branchID, c.Query("q"), int32(limit))
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createSaleOrder(c *gin.Context) {
	var req salessvc.SaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	if branchID, ok := branchIDFromContext(c); ok {
		req.BranchID = branchID.String()
	}
	authCtx, _ := currentAuth(c)
	sale, err := h.sales.CreateSale(c.Request.Context(), authCtx, req, salesRequestMeta(c))
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"sale_order": sale})
}

func (h *Handler) getSaleOrder(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SALE_ID")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	sale, err := h.sales.GetSale(c.Request.Context(), authCtx, id)
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"sale_order": sale})
}

func (h *Handler) cancelSaleOrder(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SALE_ID")
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	authCtx, _ := currentAuth(c)
	sale, err := h.sales.CancelSale(c.Request.Context(), authCtx, id, req.Reason, salesRequestMeta(c))
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"sale_order": sale})
}

func (h *Handler) createSaleReturn(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id", "INVALID_SALE_ID")
	if !ok {
		return
	}
	var req salessvc.ReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	ret, err := h.sales.CreateReturn(c.Request.Context(), authCtx, id, req, salesRequestMeta(c))
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"sale_return": ret})
}

func salesRequestMeta(c *gin.Context) salessvc.RequestMeta {
	return salessvc.RequestMeta{IPAddress: c.ClientIP(), UserAgent: c.Request.UserAgent()}
}

func branchIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	raw := c.GetString("branch_id")
	id, err := uuid.Parse(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_BRANCH_CONTEXT"})
		return uuid.Nil, false
	}
	return id, true
}

func writeSalesError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, salessvc.ErrInvalidSale):
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_SALE"})
	case errors.Is(err, salessvc.ErrSaleNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "SALE_NOT_FOUND"})
	case errors.Is(err, salessvc.ErrInvalidSaleStatus):
		c.JSON(http.StatusConflict, gin.H{"error": "INVALID_SALE_STATUS"})
	case errors.Is(err, salessvc.ErrInsufficientStock):
		c.JSON(http.StatusConflict, gin.H{"error": "INSUFFICIENT_STOCK"})
	case errors.Is(err, salessvc.ErrBranchAccessDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": "BRANCH_ACCESS_DENIED"})
	case errors.Is(err, salessvc.ErrPrescriptionRequired):
		c.JSON(http.StatusBadRequest, gin.H{"error": "PRESCRIPTION_REQUIRED"})
	case errors.Is(err, salessvc.ErrCustomerRequired):
		c.JSON(http.StatusBadRequest, gin.H{"error": "CUSTOMER_REQUIRED"})
	case errors.Is(err, salessvc.ErrInvalidReturn):
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_RETURN"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "INTERNAL_ERROR", "message": err.Error()})
	}
}
