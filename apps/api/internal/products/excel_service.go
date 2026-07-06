package products

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
	"github.com/xuri/excelize/v2"
)

var (
	ErrInvalidExcelFile        = errors.New("invalid excel file")
	ErrMissingRequiredSheet    = errors.New("missing required sheet")
	ErrMissingRequiredColumn   = errors.New("missing required column")
	ErrProductImportPermission = errors.New("product import permission denied")
	ErrProductExportPermission = errors.New("product export permission denied")
)

var importSheets = map[string][]string{
	"products":     {"code", "name", "product_type", "non_drug_type", "category_name", "package_spec", "manufacturer_name", "country_of_origin", "weight", "note", "status"},
	"drug_details": {"product_code", "active_ingredient", "strength", "dosage_form", "route_of_administration", "registration_number", "drug_group_name", "is_prescription", "storage_condition", "is_special_control"},
	"units":        {"product_code", "unit_name", "is_base_unit", "conversion_factor_to_base", "is_default_sale_unit", "is_default_purchase_unit"},
	"barcodes":     {"product_code", "unit_name", "barcode", "is_default"},
	"prices":       {"product_code", "unit_name", "branch_code", "price_type", "sale_price", "effective_from", "effective_to"},
	"locations":    {"product_code", "branch_code", "location_name", "shelf", "note"},
}

func (s *Service) ImportExcel(ctx context.Context, actor auth.AuthContext, fileName string, reader io.Reader, opts ImportOptions, meta RequestMeta) (ImportResultDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsImport); err != nil {
		return ImportResultDTO{}, ErrProductImportPermission
	}
	if !opts.AutoCreateRef {
		opts.AutoCreateRef = true
	}
	startedAt := time.Now().UTC()
	importID := uuid.New()
	result := ImportResultDTO{ImportID: importID.String(), FileName: fileName}
	data, err := io.ReadAll(reader)
	if err != nil {
		result.Errors = append(result.Errors, importError("", 0, "file", ExcelErrInvalidFile, "cannot read file"))
		s.persistImportAudit(ctx, actor, importID, fileName, result, startedAt, "failed", meta)
		return result, ErrInvalidExcelFile
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		result.Errors = append(result.Errors, importError("", 0, "file", ExcelErrInvalidFile, "invalid xlsx file"))
		s.persistImportAudit(ctx, actor, importID, fileName, result, startedAt, "failed", meta)
		return result, ErrInvalidExcelFile
	}
	defer f.Close()
	tables, fatal := parseImportWorkbook(f)
	if len(fatal) > 0 {
		result.Errors = fatal
		result.FailedCount = len(fatal)
		s.persistImportAudit(ctx, actor, importID, fileName, result, startedAt, "failed", meta)
		return result, ErrInvalidExcelFile
	}
	fileErrors := validateImportTables(tables)
	detailByCode := indexRows(tables["drug_details"], "product_code")
	unitsByCode := groupRows(tables["units"], "product_code")
	barcodesByCode := groupRows(tables["barcodes"], "product_code")
	pricesByCode := groupRows(tables["prices"], "product_code")
	locationsByCode := groupRows(tables["locations"], "product_code")
	usedBarcode := map[string]struct{}{}
	for _, row := range tables["barcodes"] {
		barcode := strings.TrimSpace(row.Values["barcode"])
		if barcode == "" {
			continue
		}
		if _, ok := usedBarcode[barcode]; ok {
			fileErrors = append(fileErrors, importError("barcodes", row.Row, "barcode", ExcelErrBarcodeDuplicatedFile, "barcode duplicated in file"))
		}
		usedBarcode[barcode] = struct{}{}
	}
	errorRows := map[string]struct{}{}
	for _, e := range fileErrors {
		if e.Sheet == "products" {
			errorRows[strconv.Itoa(e.Row)] = struct{}{}
		}
		result.Errors = append(result.Errors, e)
	}
	importActor := actor
	importActor.Permissions = append(importActor.Permissions,
		authz.PermissionProductsCreate, authz.PermissionProductsUpdate,
		authz.PermissionProductsBarcode, authz.PermissionProductsUnit,
		authz.PermissionProductsPrice, authz.PermissionProductsLocation,
	)
	for _, row := range tables["products"] {
		code := strings.TrimSpace(row.Values["code"])
		if _, bad := errorRows[strconv.Itoa(row.Row)]; bad {
			result.FailedCount++
			continue
		}
		productType := strings.TrimSpace(row.Values["product_type"])
		if productType == "drug" {
			if _, ok := detailByCode[code]; !ok {
				result.Errors = append(result.Errors, importError("products", row.Row, "product_type", ExcelErrDrugDetailRequired, "drug detail row is required"))
				result.FailedCount++
				continue
			}
		}
		if productType == "non_drug" && strings.TrimSpace(row.Values["non_drug_type"]) == "" {
			result.Errors = append(result.Errors, importError("products", row.Row, "non_drug_type", ExcelErrNonDrugTypeRequired, "non_drug_type is required"))
			result.FailedCount++
			continue
		}
		existing, err := s.q.GetProductByCode(ctx, db.GetProductByCodeParams{TenantID: pgconv.UUID(actor.TenantID), Code: code})
		exists := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return result, err
		}
		if exists && !opts.Upsert {
			result.Errors = append(result.Errors, importError("products", row.Row, "code", ExcelErrProductCodeDuplicatedDB, "product code exists"))
			result.FailedCount++
			continue
		}
		req, err := s.importProductRequest(ctx, actor, row, detailByCode[code], unitsByCode[code], opts)
		if err != nil {
			result.Errors = append(result.Errors, importError("products", row.Row, "product", ExcelErrImportFailed, err.Error()))
			result.FailedCount++
			continue
		}
		var product ProductDetailDTO
		if exists {
			product, err = s.Update(ctx, importActor, pgconv.FromUUID(existing.ID), req, meta)
			if err == nil {
				result.UpdatedCount++
			}
		} else {
			product, err = s.Create(ctx, importActor, req, meta)
			if err == nil {
				result.CreatedCount++
			}
		}
		if err != nil {
			result.Errors = append(result.Errors, importError("products", row.Row, "product", ExcelErrImportFailed, err.Error()))
			result.FailedCount++
			continue
		}
		productID := uuid.MustParse(product.ID)
		s.importUnits(ctx, importActor, productID, unitsByCode[code], &result, meta)
		s.importBarcodes(ctx, importActor, productID, barcodesByCode[code], &result, meta)
		s.importPrices(ctx, importActor, productID, pricesByCode[code], &result, meta)
		s.importLocations(ctx, importActor, productID, locationsByCode[code], &result, meta)
		result.SuccessCount++
	}
	status := "completed"
	if result.FailedCount > 0 && result.SuccessCount > 0 {
		status = "partial_success"
	} else if result.FailedCount > 0 && result.SuccessCount == 0 {
		status = "failed"
	}
	s.persistImportAudit(ctx, actor, importID, fileName, result, startedAt, status, meta)
	return result, nil
}

func (s *Service) ExportExcel(ctx context.Context, actor auth.AuthContext, filter ExportFilter, meta RequestMeta) (ExcelFile, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsExport); err != nil {
		return ExcelFile{}, ErrProductExportPermission
	}
	categoryID, err := optionalUUID(filter.CategoryID)
	if err != nil {
		return ExcelFile{}, ErrInvalidProduct
	}
	manufacturerID, err := optionalUUID(filter.ManufacturerID)
	if err != nil {
		return ExcelFile{}, ErrInvalidProduct
	}
	isPrescription := pgtype.Bool{}
	if strings.TrimSpace(filter.IsPrescription) != "" {
		parsed, err := strconv.ParseBool(strings.TrimSpace(filter.IsPrescription))
		if err != nil {
			return ExcelFile{}, ErrInvalidProduct
		}
		isPrescription = pgtype.Bool{Bool: parsed, Valid: true}
	}
	productRows, err := s.q.ExportProducts(ctx, db.ExportProductsParams{
		TenantID:       pgconv.UUID(actor.TenantID),
		Keyword:        pgconv.Text(strings.TrimSpace(filter.Keyword)),
		ProductType:    pgconv.Text(normalizeProductType(filter.ProductType)),
		CategoryID:     categoryID,
		Status:         pgconv.Text(normalizeStatus(filter.Status)),
		ManufacturerID: manufacturerID,
		IsPrescription: isPrescription,
	})
	if err != nil {
		return ExcelFile{}, err
	}
	f := excelize.NewFile()
	defer f.Close()
	writeExportProducts(f, productRows)
	drugRows, _ := s.q.ExportDrugDetails(ctx, pgconv.UUID(actor.TenantID))
	unitRows, _ := s.q.ExportProductUnits(ctx, pgconv.UUID(actor.TenantID))
	barcodeRows, _ := s.q.ExportProductBarcodes(ctx, pgconv.UUID(actor.TenantID))
	priceRows, _ := s.q.ExportProductPrices(ctx, pgconv.UUID(actor.TenantID))
	locationRows, _ := s.q.ExportProductLocations(ctx, pgconv.UUID(actor.TenantID))
	writeRows(f, "drug_details", []string{"product_code", "active_ingredient", "strength", "dosage_form", "route_of_administration", "registration_number", "drug_group_name", "is_prescription", "storage_condition", "is_special_control"}, exportDrugRows(drugRows))
	writeRows(f, "units", importSheets["units"], exportUnitRows(unitRows))
	writeRows(f, "barcodes", importSheets["barcodes"], exportBarcodeRows(barcodeRows))
	writeRows(f, "prices", importSheets["prices"], exportPriceRows(priceRows))
	writeRows(f, "locations", importSheets["locations"], exportLocationRows(locationRows))
	f.DeleteSheet("Sheet1")
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return ExcelFile{}, err
	}
	fileName := "products-export-" + time.Now().UTC().Format("20060102150405") + ".xlsx"
	s.audits.Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "products.export", ResourceType: "product_export", ResourceID: uuid.New(), IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(map[string]any{"filter": filter, "exported_count": len(productRows), "file_name": fileName})})
	return ExcelFile{FileName: fileName, ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Data: buf.Bytes()}, nil
}

func (s *Service) ImportTemplate(ctx context.Context, actor auth.AuthContext, meta RequestMeta) (ExcelFile, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsImport); err != nil {
		return ExcelFile{}, ErrProductImportPermission
	}
	f := excelize.NewFile()
	defer f.Close()
	writeRows(f, "products", importSheets["products"], [][]any{
		{"PCT500", "Paracetamol 500mg", "drug", "", "Thuoc giam dau", "Hop 10 vi x 10 vien", "DHG Pharma", "Viet Nam", "", "Hang mau", "active"},
		{"KT001", "Khau trang y te", "non_drug", "medical_supply", "Vat tu y te", "Hop 50 cai", "ABC Medical", "Viet Nam", "", "Hang mau", "active"},
	})
	writeRows(f, "drug_details", importSheets["drug_details"], [][]any{{"PCT500", "Paracetamol", "500mg", "Vien nen", "Uong", "VD-00001-20", "Giam dau ha sot", false, "Noi kho mat", false}})
	writeRows(f, "units", importSheets["units"], [][]any{{"PCT500", "vien", true, 1, true, false}, {"PCT500", "hop", false, 100, true, true}, {"KT001", "cai", true, 1, true, false}})
	writeRows(f, "barcodes", importSheets["barcodes"], [][]any{{"PCT500", "hop", "893000000001", true}})
	writeRows(f, "prices", importSheets["prices"], [][]any{{"PCT500", "hop", "", "retail", 120000, "2026-01-01T00:00:00Z", ""}})
	writeRows(f, "locations", importSheets["locations"], [][]any{{"PCT500", "MAIN", "Ke A1", "", "Gan quay ban"}})
	writeRows(f, "instructions", []string{"topic", "description"}, [][]any{
		{"required", "products.code, products.name, products.product_type are required"},
		{"product_type", "valid values: drug, non_drug"},
		{"price_type", "valid values: retail, wholesale, promotion"},
		{"note", "Do not import cost price or stock quantity in this module"},
	})
	f.DeleteSheet("Sheet1")
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return ExcelFile{}, err
	}
	return ExcelFile{FileName: "products-import-template.xlsx", ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Data: buf.Bytes()}, nil
}

func (s *Service) ListImportLogs(ctx context.Context, actor auth.AuthContext, limit, offset int32) ([]ImportLogDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsImport); err != nil {
		return nil, ErrProductImportPermission
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.q.ListProductImportLogs(ctx, db.ListProductImportLogsParams{TenantID: pgconv.UUID(actor.TenantID), LimitCount: limit, OffsetCount: offset})
	if err != nil {
		return nil, err
	}
	items := make([]ImportLogDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, importLogDTO(row))
	}
	return items, nil
}

func (s *Service) GetImportLog(ctx context.Context, actor auth.AuthContext, id uuid.UUID) (ImportLogDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsImport); err != nil {
		return ImportLogDTO{}, ErrProductImportPermission
	}
	row, err := s.q.GetProductImportLog(ctx, db.GetProductImportLogParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id)})
	if err != nil {
		return ImportLogDTO{}, mapChildNotFound(err)
	}
	return importLogDTO(row), nil
}

type excelRow struct {
	Sheet  string
	Row    int
	Values map[string]string
}

func parseImportWorkbook(f *excelize.File) (map[string][]excelRow, []ImportErrorDTO) {
	result := map[string][]excelRow{}
	var errs []ImportErrorDTO
	for sheet, cols := range importSheets {
		rows, err := f.GetRows(sheet)
		if err != nil || len(rows) == 0 {
			errs = append(errs, importError(sheet, 0, "sheet", ExcelErrMissingRequiredSheet, "required sheet is missing"))
			continue
		}
		header := headerIndex(rows[0])
		for _, col := range cols {
			if _, ok := header[col]; !ok {
				errs = append(errs, importError(sheet, 1, col, ExcelErrMissingRequiredColumn, "required column is missing"))
			}
		}
		for i := 1; i < len(rows); i++ {
			values := map[string]string{}
			empty := true
			for col := range header {
				idx := header[col]
				if idx < len(rows[i]) {
					values[col] = strings.TrimSpace(rows[i][idx])
					if values[col] != "" {
						empty = false
					}
				}
			}
			if !empty {
				result[sheet] = append(result[sheet], excelRow{Sheet: sheet, Row: i + 1, Values: values})
			}
		}
	}
	if len(errs) > 0 {
		return result, errs
	}
	return result, nil
}

func validateImportTables(tables map[string][]excelRow) []ImportErrorDTO {
	var errs []ImportErrorDTO
	seen := map[string]int{}
	productRows := map[string]int{}
	for _, row := range tables["products"] {
		code := strings.TrimSpace(row.Values["code"])
		name := strings.TrimSpace(row.Values["name"])
		productType := strings.TrimSpace(row.Values["product_type"])
		if code == "" {
			errs = append(errs, importError("products", row.Row, "code", ExcelErrProductCodeRequired, "code is required"))
		}
		if name == "" {
			errs = append(errs, importError("products", row.Row, "name", ExcelErrProductNameRequired, "name is required"))
		}
		if productType != "drug" && productType != "non_drug" {
			errs = append(errs, importError("products", row.Row, "product_type", ExcelErrProductTypeInvalid, "product_type must be drug or non_drug"))
		}
		if first, ok := seen[strings.ToLower(code)]; ok && code != "" {
			errs = append(errs, importError("products", row.Row, "code", ExcelErrProductCodeDuplicatedFile, fmt.Sprintf("product code duplicated with row %d", first)))
		} else if code != "" {
			seen[strings.ToLower(code)] = row.Row
			productRows[strings.ToLower(code)] = row.Row
		}
	}
	baseCount := map[string]int{}
	unitNames := map[string]map[string]int{}
	for _, row := range tables["units"] {
		code := strings.ToLower(strings.TrimSpace(row.Values["product_code"]))
		unit := strings.ToLower(strings.TrimSpace(row.Values["unit_name"]))
		if unit == "" {
			errs = append(errs, importError("units", row.Row, "unit_name", ExcelErrUnitNotFound, "unit_name is required"))
		}
		if _, ok := unitNames[code]; !ok {
			unitNames[code] = map[string]int{}
		}
		if first, ok := unitNames[code][unit]; ok && unit != "" {
			errs = append(errs, importError("units", row.Row, "unit_name", "UNIT_DUPLICATED", fmt.Sprintf("unit duplicated with row %d", first)))
		} else if unit != "" {
			unitNames[code][unit] = row.Row
		}
		if parseBool(row.Values["is_base_unit"]) {
			baseCount[code]++
		}
	}
	for code, count := range baseCount {
		if count > 1 {
			errs = append(errs, importError("units", 0, "is_base_unit", ExcelErrMultipleBaseUnits, "multiple base units for product "+code))
		}
	}
	for code, row := range productRows {
		if baseCount[code] == 0 {
			errs = append(errs, importError("units", row, "is_base_unit", ExcelErrBaseUnitRequired, "base unit is required"))
		}
	}
	for _, row := range tables["prices"] {
		if _, err := nonNegativeNumeric(row.Values["sale_price"], 2); err != nil {
			errs = append(errs, importError("prices", row.Row, "sale_price", ExcelErrPriceInvalid, "sale_price must be greater than or equal to zero"))
		}
		start, startErr := parseNullableTime(row.Values["effective_from"])
		end, endErr := parseNullableTime(row.Values["effective_to"])
		if startErr != nil || endErr != nil || (start.Valid && end.Valid && !start.Time.Before(end.Time)) {
			errs = append(errs, importError("prices", row.Row, "effective_from", ExcelErrPriceEffectiveDateInvalid, "effective_from must be before effective_to"))
		}
	}
	return errs
}

func (s *Service) importProductRequest(ctx context.Context, actor auth.AuthContext, product excelRow, drug excelRow, unitRows []excelRow, opts ImportOptions) (UpsertProductRequest, error) {
	categoryID, err := s.resolveCategory(ctx, actor, product.Values["category_name"])
	if err != nil {
		return UpsertProductRequest{}, err
	}
	manufacturerID, err := s.resolveManufacturer(ctx, actor, product.Values["manufacturer_name"], product.Values["country_of_origin"])
	if err != nil {
		return UpsertProductRequest{}, err
	}
	req := UpsertProductRequest{
		Code:             product.Values["code"],
		Name:             product.Values["name"],
		ProductType:      product.Values["product_type"],
		NonDrugType:      product.Values["non_drug_type"],
		CategoryID:       uuidString(categoryID),
		ManufacturerID:   uuidString(manufacturerID),
		PackageSpec:      product.Values["package_spec"],
		CountryOfOrigin:  product.Values["country_of_origin"],
		Weight:           product.Values["weight"],
		Note:             product.Values["note"],
		BaseUnitName:     baseUnitFromRows(product.Values["code"], unitRows),
		StorageCondition: drug.Values["storage_condition"],
	}
	if req.ProductType == "drug" {
		drugGroupID, err := s.resolveDrugGroup(ctx, actor, drug.Values["drug_group_name"])
		if err != nil {
			return UpsertProductRequest{}, err
		}
		req.DrugDetails = &DrugDetailsRequest{
			ActiveIngredient:      drug.Values["active_ingredient"],
			Strength:              drug.Values["strength"],
			DosageForm:            drug.Values["dosage_form"],
			RouteOfAdministration: drug.Values["route_of_administration"],
			RegistrationNumber:    drug.Values["registration_number"],
			DrugGroupID:           uuidString(drugGroupID),
			PrescriptionRequired:  parseBool(drug.Values["is_prescription"]),
			StorageCondition:      drug.Values["storage_condition"],
			SpecialControlled:     parseBool(drug.Values["is_special_control"]),
		}
	}
	if req.BaseUnitName == "" {
		return UpsertProductRequest{}, ErrBaseUnitRequired
	}
	return req, nil
}

func (s *Service) importUnits(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, rows []excelRow, result *ImportResultDTO, meta RequestMeta) {
	for _, row := range rows {
		if strings.TrimSpace(row.Values["unit_name"]) == "" {
			continue
		}
		_, err := s.CreateUnit(ctx, actor, productID, UnitRequest{UnitName: row.Values["unit_name"], FactorToBase: firstNonEmpty(row.Values["conversion_factor_to_base"], "1"), IsBase: parseBool(row.Values["is_base_unit"]), IsSaleUnit: parseBool(row.Values["is_default_sale_unit"]), IsPurchaseUnit: parseBool(row.Values["is_default_purchase_unit"])}, meta)
		if err != nil && !errors.Is(err, ErrUnitDuplicated) {
			result.Errors = append(result.Errors, importError("units", row.Row, "unit_name", ExcelErrImportFailed, err.Error()))
		}
	}
}

func (s *Service) importBarcodes(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, rows []excelRow, result *ImportResultDTO, meta RequestMeta) {
	for _, row := range rows {
		barcode := strings.TrimSpace(row.Values["barcode"])
		if barcode == "" {
			continue
		}
		unitID := ""
		if strings.TrimSpace(row.Values["unit_name"]) != "" {
			unit, err := s.q.GetProductUnitByName(ctx, db.GetProductUnitByNameParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), UnitName: row.Values["unit_name"]})
			if err != nil {
				result.Errors = append(result.Errors, importError("barcodes", row.Row, "unit_name", ExcelErrUnitNotFound, "unit not found"))
				continue
			}
			unitID = uuidString(unit.ID)
		}
		_, err := s.CreateBarcode(ctx, actor, productID, BarcodeRequest{ProductUnitID: unitID, Code: barcode, IsDefault: parseBool(row.Values["is_default"])}, meta)
		if errors.Is(err, ErrBarcodeDuplicated) {
			result.Errors = append(result.Errors, importError("barcodes", row.Row, "barcode", ExcelErrBarcodeDuplicatedDB, "barcode exists"))
		} else if err != nil {
			result.Errors = append(result.Errors, importError("barcodes", row.Row, "barcode", ExcelErrImportFailed, err.Error()))
		}
	}
}

func (s *Service) importPrices(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, rows []excelRow, result *ImportResultDTO, meta RequestMeta) {
	for _, row := range rows {
		unit, err := s.q.GetProductUnitByName(ctx, db.GetProductUnitByNameParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), UnitName: row.Values["unit_name"]})
		if err != nil {
			result.Errors = append(result.Errors, importError("prices", row.Row, "unit_name", ExcelErrUnitNotFound, "unit not found"))
			continue
		}
		branchID := ""
		if strings.TrimSpace(row.Values["branch_code"]) != "" {
			branch, err := s.q.GetBranchByCode(ctx, db.GetBranchByCodeParams{TenantID: pgconv.UUID(actor.TenantID), Code: row.Values["branch_code"]})
			if err != nil {
				result.Errors = append(result.Errors, importError("prices", row.Row, "branch_code", ExcelErrBranchNotFound, "branch not found"))
				continue
			}
			branchID = uuidString(branch.ID)
		}
		_, err = s.CreatePrice(ctx, actor, productID, PriceRequest{ProductUnitID: uuidString(unit.ID), BranchID: branchID, PriceType: row.Values["price_type"], Price: row.Values["sale_price"], StartsAt: row.Values["effective_from"], EndsAt: row.Values["effective_to"], Reason: "import"}, meta)
		if errors.Is(err, ErrPriceEffectiveDateInvalid) {
			result.Errors = append(result.Errors, importError("prices", row.Row, "effective_from", ExcelErrPriceEffectiveDateInvalid, "invalid effective date"))
		} else if err != nil {
			result.Errors = append(result.Errors, importError("prices", row.Row, "sale_price", ExcelErrPriceInvalid, err.Error()))
		}
	}
}

func (s *Service) importLocations(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, rows []excelRow, result *ImportResultDTO, meta RequestMeta) {
	for _, row := range rows {
		branch, err := s.q.GetBranchByCode(ctx, db.GetBranchByCodeParams{TenantID: pgconv.UUID(actor.TenantID), Code: row.Values["branch_code"]})
		if err != nil {
			result.Errors = append(result.Errors, importError("locations", row.Row, "branch_code", ExcelErrBranchNotFound, "branch not found"))
			continue
		}
		name := strings.TrimSpace(row.Values["location_name"])
		if shelf := strings.TrimSpace(row.Values["shelf"]); shelf != "" {
			name = strings.TrimSpace(name + " " + shelf)
		}
		_, err = s.CreateLocation(ctx, actor, productID, LocationRequest{BranchID: uuidString(branch.ID), LocationName: name, Note: row.Values["note"]}, meta)
		if err != nil {
			result.Errors = append(result.Errors, importError("locations", row.Row, "location_name", ExcelErrImportFailed, err.Error()))
		}
	}
}

func (s *Service) resolveManufacturer(ctx context.Context, actor auth.AuthContext, name string, country string) (pgtype.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return pgtype.UUID{}, nil
	}
	row, err := s.q.GetManufacturerByName(ctx, db.GetManufacturerByNameParams{TenantID: pgconv.UUID(actor.TenantID), Name: name})
	if err == nil {
		return row.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, err
	}
	created, err := s.q.CreateManufacturer(ctx, db.CreateManufacturerParams{TenantID: pgconv.UUID(actor.TenantID), Code: unitCode(name), Name: name, Country: pgconv.Text(country), CreatedBy: pgconv.UUID(actor.UserID), UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return pgtype.UUID{}, err
	}
	return created.ID, nil
}

func (s *Service) resolveCategory(ctx context.Context, actor auth.AuthContext, name string) (pgtype.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return pgtype.UUID{}, nil
	}
	row, err := s.q.GetProductCategoryByName(ctx, db.GetProductCategoryByNameParams{TenantID: pgconv.UUID(actor.TenantID), Name: name})
	if err == nil {
		return row.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, err
	}
	created, err := s.q.CreateProductCategory(ctx, db.CreateProductCategoryParams{TenantID: pgconv.UUID(actor.TenantID), Code: unitCode(name), Name: name})
	if err != nil {
		return pgtype.UUID{}, err
	}
	return created.ID, nil
}

func (s *Service) resolveDrugGroup(ctx context.Context, actor auth.AuthContext, name string) (pgtype.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return pgtype.UUID{}, nil
	}
	row, err := s.q.GetDrugGroupByName(ctx, db.GetDrugGroupByNameParams{TenantID: pgconv.UUID(actor.TenantID), Name: name})
	if err == nil {
		return row.ID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, err
	}
	created, err := s.q.CreateDrugGroup(ctx, db.CreateDrugGroupParams{TenantID: pgconv.UUID(actor.TenantID), Code: unitCode(name), Name: name})
	if err != nil {
		return pgtype.UUID{}, err
	}
	return created.ID, nil
}

func (s *Service) persistImportAudit(ctx context.Context, actor auth.AuthContext, importID uuid.UUID, fileName string, result ImportResultDTO, startedAt time.Time, status string, meta RequestMeta) {
	errorsJSON := mustJSON(result.Errors)
	finishedAt := time.Now().UTC()
	_, _ = s.q.CreateProductImportLog(ctx, db.CreateProductImportLogParams{ID: pgconv.UUID(importID), TenantID: pgconv.UUID(actor.TenantID), UserID: pgconv.UUID(actor.UserID), FileName: fileName, Status: status, SuccessCount: int32(result.SuccessCount), FailedCount: int32(result.FailedCount), CreatedCount: int32(result.CreatedCount), UpdatedCount: int32(result.UpdatedCount), ErrorSummary: errorsJSON, StartedAt: pgconv.Time(startedAt), FinishedAt: pgconv.Time(finishedAt)})
	s.audits.Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "products.import", ResourceType: "product_import", ResourceID: importID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(map[string]any{"file_name": fileName, "success_count": result.SuccessCount, "failed_count": result.FailedCount, "created_count": result.CreatedCount, "updated_count": result.UpdatedCount})})
}

func importLogDTO(row db.ProductImportLog) ImportLogDTO {
	var errorsDTO []ImportErrorDTO
	_ = json.Unmarshal(row.ErrorSummary, &errorsDTO)
	return ImportLogDTO{ID: uuidString(row.ID), FileName: row.FileName, Status: row.Status, SuccessCount: row.SuccessCount, FailedCount: row.FailedCount, CreatedCount: row.CreatedCount, UpdatedCount: row.UpdatedCount, Errors: errorsDTO, StartedAt: timeString(row.StartedAt), FinishedAt: timeString(row.FinishedAt), CreatedAt: timeString(row.CreatedAt)}
}

func importError(sheet string, row int, field string, code string, message string) ImportErrorDTO {
	return ImportErrorDTO{Sheet: sheet, Row: row, Field: field, Code: code, Message: message}
}

func headerIndex(row []string) map[string]int {
	out := map[string]int{}
	for i, cell := range row {
		out[strings.ToLower(strings.TrimSpace(cell))] = i
	}
	return out
}

func indexRows(rows []excelRow, key string) map[string]excelRow {
	out := map[string]excelRow{}
	for _, row := range rows {
		out[strings.TrimSpace(row.Values[key])] = row
	}
	return out
}

func groupRows(rows []excelRow, key string) map[string][]excelRow {
	out := map[string][]excelRow{}
	for _, row := range rows {
		out[strings.TrimSpace(row.Values[key])] = append(out[strings.TrimSpace(row.Values[key])], row)
	}
	return out
}

func parseBool(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return value == "true" || value == "1" || value == "yes" || value == "y" || value == "co" || value == "có"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func baseUnitFromRows(productCode string, rows []excelRow) string {
	for _, row := range rows {
		if strings.EqualFold(row.Values["product_code"], productCode) && parseBool(row.Values["is_base_unit"]) {
			return row.Values["unit_name"]
		}
	}
	return ""
}

func writeRows(f *excelize.File, sheet string, headers []string, rows [][]any) {
	f.NewSheet(sheet)
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, header)
	}
	for r, row := range rows {
		for c, value := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, value)
		}
	}
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, col, col, 18)
	}
}

func writeExportProducts(f *excelize.File, rows []db.ExportProductsRow) {
	body := make([][]any, 0, len(rows))
	for _, row := range rows {
		body = append(body, []any{row.Code, row.Name, row.ProductType, textString(row.NonDrugType), textString(row.CategoryName), textString(row.PackageSpec), textString(row.ManufacturerName), textString(row.CountryOfOrigin), numericString(row.Weight, 6), textString(row.Note), row.Status})
	}
	writeRows(f, "products", importSheets["products"], body)
}

func exportDrugRows(rows []db.ExportDrugDetailsRow) [][]any {
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, []any{row.ProductCode, row.ActiveIngredient, textString(row.Strength), textString(row.DosageForm), textString(row.RouteOfAdministration), textString(row.RegistrationNumber), textString(row.DrugGroupName), row.PrescriptionRequired, textString(row.StorageCondition), row.SpecialControlled})
	}
	return out
}

func exportUnitRows(rows []db.ExportProductUnitsRow) [][]any {
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, []any{row.ProductCode, row.UnitName, row.IsBase, numericString(row.FactorToBase, 6), row.IsSaleUnit, row.IsPurchaseUnit})
	}
	return out
}

func exportBarcodeRows(rows []db.ExportProductBarcodesRow) [][]any {
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, []any{row.ProductCode, textString(row.UnitName), row.Barcode, row.IsDefault})
	}
	return out
}

func exportPriceRows(rows []db.ExportProductPricesRow) [][]any {
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, []any{row.ProductCode, row.UnitName, textString(row.BranchCode), row.PriceType, numericString(row.Price, 2), timeString(row.StartsAt), timeString(row.EndsAt)})
	}
	return out
}

func exportLocationRows(rows []db.ExportProductLocationsRow) [][]any {
	out := make([][]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, []any{row.ProductCode, row.BranchCode, row.LocationName, "", textString(row.Note)})
	}
	return out
}
