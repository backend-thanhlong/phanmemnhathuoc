package products

type ImportOptions struct {
	Upsert        bool
	AutoCreateRef bool
}

type ImportErrorDTO struct {
	Sheet   string `json:"sheet"`
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ImportResultDTO struct {
	ImportID     string           `json:"import_id"`
	FileName     string           `json:"file_name"`
	SuccessCount int              `json:"success_count"`
	FailedCount  int              `json:"failed_count"`
	CreatedCount int              `json:"created_count"`
	UpdatedCount int              `json:"updated_count"`
	Errors       []ImportErrorDTO `json:"errors"`
}

type ImportLogDTO struct {
	ID           string           `json:"id"`
	FileName     string           `json:"file_name"`
	Status       string           `json:"status"`
	SuccessCount int32            `json:"success_count"`
	FailedCount  int32            `json:"failed_count"`
	CreatedCount int32            `json:"created_count"`
	UpdatedCount int32            `json:"updated_count"`
	Errors       []ImportErrorDTO `json:"errors"`
	StartedAt    string           `json:"started_at,omitempty"`
	FinishedAt   string           `json:"finished_at,omitempty"`
	CreatedAt    string           `json:"created_at,omitempty"`
}

type ExportFilter struct {
	Keyword        string
	ProductType    string
	CategoryID     string
	Status         string
	ManufacturerID string
	IsPrescription string
}

type ExcelFile struct {
	FileName    string
	ContentType string
	Data        []byte
}

const (
	ExcelErrInvalidFile               = "INVALID_EXCEL_FILE"
	ExcelErrMissingRequiredSheet      = "MISSING_REQUIRED_SHEET"
	ExcelErrMissingRequiredColumn     = "MISSING_REQUIRED_COLUMN"
	ExcelErrProductCodeRequired       = "PRODUCT_CODE_REQUIRED"
	ExcelErrProductNameRequired       = "PRODUCT_NAME_REQUIRED"
	ExcelErrProductTypeInvalid        = "PRODUCT_TYPE_INVALID"
	ExcelErrProductCodeDuplicatedFile = "PRODUCT_CODE_DUPLICATED_IN_FILE"
	ExcelErrProductCodeDuplicatedDB   = "PRODUCT_CODE_DUPLICATED_IN_DATABASE"
	ExcelErrBarcodeDuplicatedFile     = "BARCODE_DUPLICATED_IN_FILE"
	ExcelErrBarcodeDuplicatedDB       = "BARCODE_DUPLICATED_IN_DATABASE"
	ExcelErrDrugDetailRequired        = "DRUG_DETAIL_REQUIRED"
	ExcelErrNonDrugTypeRequired       = "NON_DRUG_TYPE_REQUIRED"
	ExcelErrBaseUnitRequired          = "BASE_UNIT_REQUIRED"
	ExcelErrMultipleBaseUnits         = "MULTIPLE_BASE_UNITS"
	ExcelErrUnitNotFound              = "UNIT_NOT_FOUND"
	ExcelErrPriceInvalid              = "PRICE_INVALID"
	ExcelErrPriceEffectiveDateInvalid = "PRICE_EFFECTIVE_DATE_INVALID"
	ExcelErrBranchNotFound            = "BRANCH_NOT_FOUND"
	ExcelErrPermissionDenied          = "PERMISSION_DENIED"
	ExcelErrImportPartialSuccess      = "IMPORT_PARTIAL_SUCCESS"
	ExcelErrImportFailed              = "IMPORT_FAILED"
)
