package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nhathuoc/saas/apps/api/internal/provision"
)

func (h *Handler) systemDashboard(c *gin.Context) {
	res, err := h.system.Dashboard(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) createSystemPharmacy(c *gin.Context) {
	var req provision.CreatePharmacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	res, err := h.system.CreatePharmacy(c.Request.Context(), authCtx, req, provision.RequestMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *Handler) listSystemPharmacies(c *gin.Context) {
	items, err := h.system.ListPharmacies(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) getSystemPharmacy(c *gin.Context) {
	tenantID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	item, err := h.system.GetPharmacy(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pharmacy_not_found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) updateSystemPharmacyStatus(c *gin.Context) {
	tenantID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req provision.UpdateTenantStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	res, err := h.system.UpdateTenantStatus(c.Request.Context(), authCtx, tenantID, req.Status, provision.RequestMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"tenant": res})
}

func (h *Handler) resetSystemPharmacyOwnerPassword(c *gin.Context) {
	tenantID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	res, err := h.system.ResetOwnerPassword(c.Request.Context(), authCtx, tenantID, provision.RequestMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) listSystemPlans(c *gin.Context) {
	items, err := h.system.ListPlans(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createSystemPlan(c *gin.Context) {
	var req provision.UpsertPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	item, err := h.system.CreatePlan(c.Request.Context(), req)
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) updateSystemPlan(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req provision.UpsertPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	item, err := h.system.UpdatePlan(c.Request.Context(), id, req)
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) listSystemSubscriptions(c *gin.Context) {
	items, err := h.system.ListSubscriptions(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) updateSystemSubscription(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req provision.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	item, err := h.system.UpdateSubscription(c.Request.Context(), id, req)
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) listSystemTenantNotes(c *gin.Context) {
	tenantID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	items, err := h.system.ListTenantNotes(c.Request.Context(), tenantID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createSystemTenantNote(c *gin.Context) {
	tenantID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req provision.CreateTenantNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.system.CreateTenantNote(c.Request.Context(), authCtx, tenantID, req)
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) listSystemSupportTickets(c *gin.Context) {
	items, err := h.system.ListSupportTickets(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createSystemSupportTicket(c *gin.Context) {
	var req provision.CreateSupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.system.CreateSupportTicket(c.Request.Context(), authCtx, req)
	if err != nil {
		writeProvisionError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func parseIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_id"})
		return uuid.Nil, false
	}
	return id, true
}

func writeProvisionError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, provision.ErrInvalidRequest):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
	case errors.Is(err, provision.ErrOwnerEmailExists):
		c.JSON(http.StatusConflict, gin.H{"error": "owner_email_exists"})
	case errors.Is(err, provision.ErrOwnerNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "owner_not_found"})
	case errors.Is(err, provision.ErrTenantCodeExists):
		c.JSON(http.StatusConflict, gin.H{"error": "tenant_code_exists"})
	case errors.Is(err, provision.ErrPasswordGenerated):
		c.JSON(http.StatusInternalServerError, gin.H{"error": "temporary_password_failed"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
	}
}
