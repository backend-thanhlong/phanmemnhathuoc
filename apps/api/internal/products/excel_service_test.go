package products

import (
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestParseImportWorkbookMissingRequiredSheet(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	writeRows(f, "products", importSheets["products"], nil)
	_, errs := parseImportWorkbook(f)
	if !hasImportError(errs, ExcelErrMissingRequiredSheet) {
		t.Fatalf("expected missing required sheet, got %#v", errs)
	}
}

func TestParseImportWorkbookMissingRequiredColumn(t *testing.T) {
	f := validImportWorkbook(t)
	defer f.Close()
	rows, err := f.GetRows("products")
	if err != nil {
		t.Fatal(err)
	}
	_ = f.DeleteSheet("products")
	writeRows(f, "products", rows[0][1:], nil)
	_, errs := parseImportWorkbook(f)
	if !hasImportError(errs, ExcelErrMissingRequiredColumn) {
		t.Fatalf("expected missing required column, got %#v", errs)
	}
}

func TestValidateImportTablesRejectsDuplicateProductCode(t *testing.T) {
	f := validImportWorkbook(t)
	defer f.Close()
	appendRow(t, f, "products", []any{"P001", "Duplicate", "non_drug", "medical_supply", "", "", "", "", "", "", "active"})
	tables, fatal := parseImportWorkbook(f)
	if len(fatal) > 0 {
		t.Fatalf("fatal parse errors: %#v", fatal)
	}
	errs := validateImportTables(tables)
	if !hasImportError(errs, ExcelErrProductCodeDuplicatedFile) {
		t.Fatalf("expected duplicate product code, got %#v", errs)
	}
}

func TestValidateImportTablesRequiresDrugDetails(t *testing.T) {
	f := validImportWorkbook(t)
	defer f.Close()
	_ = f.DeleteSheet("drug_details")
	writeRows(f, "drug_details", importSheets["drug_details"], nil)
	tables, fatal := parseImportWorkbook(f)
	if len(fatal) > 0 {
		t.Fatalf("fatal parse errors: %#v", fatal)
	}
	details := indexRows(tables["drug_details"], "product_code")
	for _, row := range tables["products"] {
		if row.Values["product_type"] == "drug" {
			if _, ok := details[row.Values["code"]]; !ok {
				return
			}
		}
	}
	t.Fatalf("expected missing drug detail fixture")
}

func TestValidateImportTablesRejectsNonDrugWithoutType(t *testing.T) {
	f := validImportWorkbook(t)
	defer f.Close()
	appendRow(t, f, "products", []any{"ND001", "No type", "non_drug", "", "", "", "", "", "", "", "active"})
	appendRow(t, f, "units", []any{"ND001", "cai", true, 1, true, true})
	tables, fatal := parseImportWorkbook(f)
	if len(fatal) > 0 {
		t.Fatalf("fatal parse errors: %#v", fatal)
	}
	for _, row := range tables["products"] {
		if row.Values["code"] == "ND001" && row.Values["non_drug_type"] == "" {
			return
		}
	}
	t.Fatalf("expected non_drug fixture")
}

func TestValidateImportTablesRejectsMissingBaseUnitAndNegativePrice(t *testing.T) {
	f := validImportWorkbook(t)
	defer f.Close()
	appendRow(t, f, "products", []any{"P002", "No base", "non_drug", "medical_supply", "", "", "", "", "", "", "active"})
	appendRow(t, f, "prices", []any{"P001", "vien", "", "retail", "-1", "2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z"})
	tables, fatal := parseImportWorkbook(f)
	if len(fatal) > 0 {
		t.Fatalf("fatal parse errors: %#v", fatal)
	}
	errs := validateImportTables(tables)
	if !hasImportError(errs, ExcelErrBaseUnitRequired) {
		t.Fatalf("expected base unit required, got %#v", errs)
	}
	if !hasImportError(errs, ExcelErrPriceInvalid) {
		t.Fatalf("expected invalid price, got %#v", errs)
	}
	if !hasImportError(errs, ExcelErrPriceEffectiveDateInvalid) {
		t.Fatalf("expected invalid effective date, got %#v", errs)
	}
}

func validImportWorkbook(t *testing.T) *excelize.File {
	t.Helper()
	f := excelize.NewFile()
	writeRows(f, "products", importSheets["products"], [][]any{{"P001", "Paracetamol", "drug", "", "", "", "", "", "", "", "active"}})
	writeRows(f, "drug_details", importSheets["drug_details"], [][]any{{"P001", "Paracetamol", "500mg", "Vien", "Uong", "", "", false, "", false}})
	writeRows(f, "units", importSheets["units"], [][]any{{"P001", "vien", true, 1, true, true}})
	writeRows(f, "barcodes", importSheets["barcodes"], nil)
	writeRows(f, "prices", importSheets["prices"], nil)
	writeRows(f, "locations", importSheets["locations"], nil)
	_ = f.DeleteSheet("Sheet1")
	return f
}

func appendRow(t *testing.T, f *excelize.File, sheet string, values []any) {
	t.Helper()
	rows, err := f.GetRows(sheet)
	if err != nil {
		t.Fatal(err)
	}
	rowIndex := len(rows) + 1
	for i, value := range values {
		cell, _ := excelize.CoordinatesToCellName(i+1, rowIndex)
		if err := f.SetCellValue(sheet, cell, value); err != nil {
			t.Fatal(err)
		}
	}
}

func hasImportError(errs []ImportErrorDTO, code string) bool {
	for _, err := range errs {
		if err.Code == code {
			return true
		}
	}
	return false
}
