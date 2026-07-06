package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	productsvc "github.com/nhathuoc/saas/apps/api/internal/products"
)

func (h *Handler) importProducts(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_EXCEL_FILE", "message": "missing file"})
		return
	}
	opened, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_EXCEL_FILE", "message": "cannot open file"})
		return
	}
	defer opened.Close()
	authCtx, _ := currentAuth(c)
	upsert, _ := strconv.ParseBool(c.DefaultQuery("upsert", "false"))
	autoCreate, _ := strconv.ParseBool(c.DefaultQuery("auto_create_refs", "true"))
	result, err := h.products.ImportExcel(c.Request.Context(), authCtx, file.Filename, opened, productsvc.ImportOptions{
		Upsert:        upsert,
		AutoCreateRef: autoCreate,
	}, productRequestMeta(c))
	if err != nil && len(result.Errors) == 0 {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": err == nil, "data": result})
}

func (h *Handler) exportProducts(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	file, err := h.products.ExportExcel(c.Request.Context(), authCtx, productsvc.ExportFilter{
		Keyword:        c.Query("keyword"),
		ProductType:    c.Query("product_type"),
		CategoryID:     c.Query("category_id"),
		Status:         c.Query("status"),
		ManufacturerID: c.Query("manufacturer_id"),
		IsPrescription: c.Query("is_prescription"),
	}, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	writeExcelFile(c, file)
}

func (h *Handler) productImportTemplate(c *gin.Context) {
	authCtx, _ := currentAuth(c)
	file, err := h.products.ImportTemplate(c.Request.Context(), authCtx, productRequestMeta(c))
	if err != nil {
		writeProductError(c, err)
		return
	}
	writeExcelFile(c, file)
}

func (h *Handler) listProductImportLogs(c *gin.Context) {
	limit, ok := int32Query(c, "limit", 20)
	if !ok {
		return
	}
	page, ok := int32Query(c, "page", 1)
	if !ok {
		return
	}
	authCtx, _ := currentAuth(c)
	items, err := h.products.ListImportLogs(c.Request.Context(), authCtx, limit, (page-1)*limit)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) getProductImportLog(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "INVALID_ID"})
		return
	}
	authCtx, _ := currentAuth(c)
	item, err := h.products.GetImportLog(c.Request.Context(), authCtx, id)
	if err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"import_log": item})
}

func writeExcelFile(c *gin.Context, file productsvc.ExcelFile) {
	c.Header("Content-Type", file.ContentType)
	c.Header("Content-Disposition", `attachment; filename="`+file.FileName+`"`)
	c.Data(http.StatusOK, file.ContentType, file.Data)
}
