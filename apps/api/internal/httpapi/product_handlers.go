package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	productsvc "github.com/nhathuoc/saas/apps/api/internal/products"
)

func (h *Handler) listProducts(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	page, ok := int32Query(c, "page", 1)
	if !ok {
		return
	}
	pageSize, ok := int32Query(c, "page_size", 20)
	if !ok {
		return
	}
	res, err := h.products.List(c.Request.Context(), authCtx, productsvc.ListProductsRequest{
		Search:      c.Query("search"),
		ProductType: c.Query("product_type"),
		Status:      c.Query("status"),
		CategoryID:  c.Query("category_id"),
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) listProductCategories(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	limit, ok := int32Query(c, "limit", 50)
	if !ok {
		return
	}
	items, err := h.products.ListCategoryOptions(c.Request.Context(), authCtx, c.Query("search"), limit)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createProductCategory(c *gin.Context) {
	var req productsvc.CreateProductCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.CreateCategoryOption(c.Request.Context(), authCtx, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"category": item})
}

func (h *Handler) listProductManufacturers(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	limit, ok := int32Query(c, "limit", 50)
	if !ok {
		return
	}
	items, err := h.products.ListManufacturerOptions(c.Request.Context(), authCtx, c.Query("search"), limit)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) searchProducts(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	limit, ok := int32Query(c, "limit", 10)
	if !ok {
		return
	}
	items, err := h.products.QuickSearch(c.Request.Context(), authCtx, productsvc.QuickSearchRequest{
		Search:   c.Query("q"),
		BranchID: c.GetHeader("X-Branch-ID"),
		Limit:    limit,
	})
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) getProduct(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	product, err := h.products.Get(c.Request.Context(), authCtx, productID)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"product": product})
}

func (h *Handler) createProduct(c *gin.Context) {
	var req productsvc.UpsertProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	product, err := h.products.Create(c.Request.Context(), authCtx, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"product": product})
}

func (h *Handler) updateProduct(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	var req productsvc.UpsertProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	authCtx, _ := currentAuth(c)
	product, err := h.products.Update(c.Request.Context(), authCtx, productID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"product": product})
}

func (h *Handler) stopSellingProduct(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	product, err := h.products.StopSelling(c.Request.Context(), authCtx, productID, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"product": product})
}

func (h *Handler) deleteProduct(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.products.SoftDelete(c.Request.Context(), authCtx, productID, productRequestMeta(c)); err != nil {
		writeProductError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseProductID(c *gin.Context) (uuid.UUID, bool) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_product_id"})
		return uuid.Nil, false
	}
	return productID, true
}

func int32Query(c *gin.Context, key string, fallback int32) (int32, bool) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_query", "field": key})
		return 0, false
	}
	return int32(value), true
}

func productRequestMeta(c *gin.Context) productsvc.RequestMeta {
	return productsvc.RequestMeta{
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	}
}

func writeProductError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, productsvc.ErrInvalidProduct):
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_PRODUCT"})
	case errors.Is(err, productsvc.ErrProductNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "PRODUCT_NOT_FOUND"})
	case errors.Is(err, productsvc.ErrDuplicateProductCode):
		c.JSON(http.StatusConflict, gin.H{"error": "DUPLICATE_PRODUCT_CODE"})
	case errors.Is(err, productsvc.ErrProductHasHistory):
		c.JSON(http.StatusConflict, gin.H{"error": "PRODUCT_HAS_TRANSACTIONS", "message": "stop selling this product instead"})
	case errors.Is(err, productsvc.ErrProductStopped):
		c.JSON(http.StatusConflict, gin.H{"error": "PRODUCT_STOPPED"})
	case errors.Is(err, productsvc.ErrBarcodeDuplicated):
		c.JSON(http.StatusConflict, gin.H{"error": "BARCODE_DUPLICATED"})
	case errors.Is(err, productsvc.ErrUnitDuplicated):
		c.JSON(http.StatusConflict, gin.H{"error": "UNIT_DUPLICATED"})
	case errors.Is(err, productsvc.ErrBaseUnitRequired):
		c.JSON(http.StatusConflict, gin.H{"error": "BASE_UNIT_REQUIRED"})
	case errors.Is(err, productsvc.ErrCannotDeleteBaseUnit):
		c.JSON(http.StatusConflict, gin.H{"error": "CANNOT_DELETE_BASE_UNIT"})
	case errors.Is(err, productsvc.ErrCannotDeleteUnitWithTransaction):
		c.JSON(http.StatusConflict, gin.H{"error": "CANNOT_DELETE_UNIT_WITH_TRANSACTIONS"})
	case errors.Is(err, productsvc.ErrPriceDuplicated):
		c.JSON(http.StatusConflict, gin.H{"error": "PRICE_DUPLICATED"})
	case errors.Is(err, productsvc.ErrPriceEffectiveDateInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "PRICE_EFFECTIVE_DATE_INVALID"})
	case errors.Is(err, productsvc.ErrBranchAccessDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": "BRANCH_ACCESS_DENIED"})
	case errors.Is(err, auth.ErrPermissionDenied):
		c.JSON(http.StatusForbidden, gin.H{"error": "PERMISSION_DENIED"})
	case errors.Is(err, productsvc.ErrInvalidExcelFile):
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_EXCEL_FILE"})
	case errors.Is(err, productsvc.ErrMissingRequiredSheet):
		c.JSON(http.StatusBadRequest, gin.H{"error": "MISSING_REQUIRED_SHEET"})
	case errors.Is(err, productsvc.ErrMissingRequiredColumn):
		c.JSON(http.StatusBadRequest, gin.H{"error": "MISSING_REQUIRED_COLUMN"})
	case errors.Is(err, productsvc.ErrProductImportPermission), errors.Is(err, productsvc.ErrProductExportPermission):
		c.JSON(http.StatusForbidden, gin.H{"error": "PERMISSION_DENIED"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": err.Error()})
	}
}
