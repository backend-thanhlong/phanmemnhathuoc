package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	salessvc "github.com/nhathuoc/saas/apps/api/internal/sales"
)

func (h *Handler) login(c *gin.Context) {
	var req auth.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	res, err := h.auth.Login(c.Request.Context(), req, requestMeta(c))
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) refresh(c *gin.Context) {
	var req auth.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	res, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken, requestMeta(c))
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) logout(c *gin.Context) {
	var req auth.RefreshRequest
	_ = c.ShouldBindJSON(&req)
	if authCtx, ok := currentAuth(c); ok {
		h.auth.Logout(c.Request.Context(), req.RefreshToken, authCtx, requestMeta(c))
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":        authCtx.UserID.String(),
			"full_name": authCtx.FullName,
			"email":     authCtx.Email,
			"phone":     authCtx.Phone,
		},
		"tenant": gin.H{
			"id":   authCtx.TenantID.String(),
			"code": authCtx.TenantCode,
			"name": authCtx.TenantName,
		},
		"branches":    authCtx.Branches,
		"roles":       authCtx.Roles,
		"permissions": authCtx.Permissions,
	})
}

func (h *Handler) changePassword(c *gin.Context) {
	var req auth.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.auth.ChangePassword(c.Request.Context(), authCtx, req, requestMeta(c)); err != nil {
		writeAuthError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) updateProfile(c *gin.Context) {
	var req auth.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	user, err := h.auth.UpdateProfile(c.Request.Context(), authCtx, req, requestMeta(c))
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) listUsers(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	users, err := h.auth.ListUsers(c.Request.Context(), authCtx)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": users})
}

func (h *Handler) createUser(c *gin.Context) {
	var req auth.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	user, err := h.auth.CreateUser(c.Request.Context(), authCtx, req, requestMeta(c))
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) updateUser(c *gin.Context) {
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user_id"})
		return
	}
	var req auth.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	user, err := h.auth.UpdateUser(c.Request.Context(), authCtx, targetID, req, requestMeta(c))
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) resetUserPassword(c *gin.Context) {
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user_id"})
		return
	}
	var req auth.ResetUserPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.auth.ResetUserPassword(c.Request.Context(), authCtx, targetID, req, requestMeta(c)); err != nil {
		writeAuthError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) assignRoles(c *gin.Context) {
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user_id"})
		return
	}
	var req auth.AssignRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.auth.AssignRoles(c.Request.Context(), authCtx, targetID, req, requestMeta(c)); err != nil {
		writeAuthError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) assignBranches(c *gin.Context) {
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user_id"})
		return
	}
	var req auth.AssignBranchesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.auth.AssignBranches(c.Request.Context(), authCtx, targetID, req, requestMeta(c)); err != nil {
		writeAuthError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) dashboard(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"revenue_today":       18450000,
		"invoice_count":       126,
		"low_stock_count":     18,
		"near_expiry_count":   9,
		"customer_debt":       7420000,
		"supplier_debt":       31500000,
		"top_products":        []string{"Paracetamol 500mg", "Vitamin C 1000mg", "Omeprazole 20mg"},
		"generated_at_utc":    time.Now().UTC(),
		"default_branch_id":   c.GetString("branch_id"),
		"default_branch_name": "Chi nhánh Trung tâm",
	})
}

func (h *Handler) listBranches(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	c.JSON(http.StatusOK, gin.H{"data": authCtx.Branches})
}

func (h *Handler) createSalesInvoice(c *gin.Context) {
	h.createSaleOrder(c)
}

func (h *Handler) listPrescriptions(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, err := h.sales.ListPrescriptions(c.Request.Context(), authCtx, c.Query("search"), int32(limit))
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createPrescription(c *gin.Context) {
	var req salessvc.PrescriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	prescription, err := h.sales.CreatePrescription(c.Request.Context(), authCtx, req)
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"prescription": prescription})
}

func (h *Handler) listCustomers(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	items, err := h.sales.ListCustomers(c.Request.Context(), authCtx, c.Query("search"), int32(limit))
	if err != nil {
		writeSalesError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) cashbook(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": []gin.H{
		{"transaction_no": "PT-0001", "type": "receipt", "category": "sale", "amount": 128000, "created_at": time.Now().UTC()},
		{"transaction_no": "PC-0001", "type": "payment", "category": "supplier", "amount": 2500000, "created_at": time.Now().UTC()},
	}})
}

func (h *Handler) expiryReport(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": []gin.H{
		{"product_name": "Vitamin C 1000mg", "lot_number": "VTC2403", "expiry_date": "2026-08-20", "quantity_base": 160},
	}})
}

func (h *Handler) auditLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": []gin.H{
		{"action": "sale.create", "resource_type": "sales_invoice", "resource_id": "dev", "created_at": time.Now().UTC()},
	}})
}

func requestMeta(c *gin.Context) auth.RequestMeta {
	return auth.RequestMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	}
}

func writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials), errors.Is(err, auth.ErrInvalidRefresh):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials"})
	case errors.Is(err, auth.ErrInactiveAccount):
		c.JSON(http.StatusForbidden, gin.H{"error": "inactive_account"})
	case errors.Is(err, auth.ErrPermissionDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": "permission_denied"})
	case errors.Is(err, auth.ErrInvalidProfile):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_profile"})
	case errors.Is(err, auth.ErrInvalidUser):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user"})
	case errors.Is(err, auth.ErrInvalidUserAction):
		c.JSON(http.StatusConflict, gin.H{"error": "invalid_user_action"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
	}
}
