package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	productsvc "github.com/nhathuoc/saas/apps/api/internal/products"
)

func (h *Handler) listProductBarcodes(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListBarcodes(c.Request.Context(), authCtx, productID)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createProductBarcode(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	var req productsvc.BarcodeRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.CreateBarcode(c.Request.Context(), authCtx, productID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"barcode": item})
}

func (h *Handler) updateProductBarcode(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "barcodeId")
	if !ok {
		return
	}
	var req productsvc.BarcodeRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.UpdateBarcode(c.Request.Context(), authCtx, productID, childID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"barcode": item})
}

func (h *Handler) deleteProductBarcode(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "barcodeId")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.products.DeleteBarcode(c.Request.Context(), authCtx, productID, childID, productRequestMeta(c)); err != nil {
		writeProductError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listProductUnits(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListUnits(c.Request.Context(), authCtx, productID)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createProductUnit(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	var req productsvc.UnitRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.CreateUnit(c.Request.Context(), authCtx, productID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"unit": item})
}

func (h *Handler) updateProductUnit(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "unitId")
	if !ok {
		return
	}
	var req productsvc.UnitRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.UpdateUnit(c.Request.Context(), authCtx, productID, childID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unit": item})
}

func (h *Handler) deleteProductUnit(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "unitId")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.products.DeleteUnit(c.Request.Context(), authCtx, productID, childID, productRequestMeta(c)); err != nil {
		writeProductError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listUnitConversions(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListConversions(c.Request.Context(), authCtx, productID)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createUnitConversion(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	var req productsvc.ConversionRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.CreateConversion(c.Request.Context(), authCtx, productID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"conversion": item})
}

func (h *Handler) updateUnitConversion(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "conversionId")
	if !ok {
		return
	}
	var req productsvc.ConversionRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.UpdateConversion(c.Request.Context(), authCtx, productID, childID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"conversion": item})
}

func (h *Handler) deleteUnitConversion(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "conversionId")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.products.DeleteConversion(c.Request.Context(), authCtx, productID, childID, productRequestMeta(c)); err != nil {
		writeProductError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listProductPrices(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListPrices(c.Request.Context(), authCtx, productID)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createProductPrice(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	var req productsvc.PriceRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.CreatePrice(c.Request.Context(), authCtx, productID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"price": item})
}

func (h *Handler) updateProductPrice(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "priceId")
	if !ok {
		return
	}
	var req productsvc.PriceRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.UpdatePrice(c.Request.Context(), authCtx, productID, childID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"price": item})
}

func (h *Handler) deleteProductPrice(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "priceId")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.products.DeletePrice(c.Request.Context(), authCtx, productID, childID, productRequestMeta(c)); err != nil {
		writeProductError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listProductPriceHistory(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	limit, ok := int32Query(c, "limit", 50)
	if !ok {
		return
	}
	page, ok := int32Query(c, "page", 1)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListPriceHistory(c.Request.Context(), authCtx, productID, limit, (page-1)*limit)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) listProductLocations(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListLocations(c.Request.Context(), authCtx, productID)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) createProductLocation(c *gin.Context) {
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	var req productsvc.LocationRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.CreateLocation(c.Request.Context(), authCtx, productID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"location": item})
}

func (h *Handler) updateProductLocation(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "locationId")
	if !ok {
		return
	}
	var req productsvc.LocationRequest
	if !bindProductJSON(c, &req) {
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.UpdateLocation(c.Request.Context(), authCtx, productID, childID, req, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"location": item})
}

func (h *Handler) deleteProductLocation(c *gin.Context) {
	productID, childID, ok := parseProductChildIDs(c, "locationId")
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	if err := h.products.DeleteLocation(c.Request.Context(), authCtx, productID, childID, productRequestMeta(c)); err != nil {
		writeProductError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindProductJSON(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_REQUEST", "message": err.Error()})
		return false
	}
	return true
}

func parseProductChildIDs(c *gin.Context, childParam string) (productID, childID uuid.UUID, ok bool) {
	productID, ok = parseProductID(c)
	if !ok {
		return uuid.Nil, uuid.Nil, false
	}
	childID, err := uuid.Parse(c.Param(childParam))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_ID", "field": childParam})
		return uuid.Nil, uuid.Nil, false
	}
	return productID, childID, true
}
