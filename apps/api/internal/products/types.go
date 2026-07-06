package products

type RequestMeta struct {
	IPAddress string
	UserAgent string
}

type DrugDetailsRequest struct {
	ActiveIngredient      string `json:"active_ingredient"`
	Strength              string `json:"strength"`
	DosageForm            string `json:"dosage_form"`
	RouteOfAdministration string `json:"route_of_administration"`
	RegistrationNumber    string `json:"registration_number"`
	DrugGroupID           string `json:"drug_group_id"`
	PrescriptionRequired  bool   `json:"prescription_required"`
	StorageCondition      string `json:"storage_condition"`
	SpecialControlled     bool   `json:"special_controlled"`
}

type UpsertProductRequest struct {
	Code             string              `json:"code"`
	Name             string              `json:"name"`
	ProductType      string              `json:"product_type"`
	CategoryID       string              `json:"category_id"`
	ManufacturerID   string              `json:"manufacturer_id"`
	ManufacturerName string              `json:"manufacturer_name"`
	PackageSpec      string              `json:"package_spec"`
	CountryOfOrigin  string              `json:"country_of_origin"`
	Weight           string              `json:"weight"`
	Note             string              `json:"note"`
	NonDrugType      string              `json:"non_drug_type"`
	StorageCondition string              `json:"storage_condition"`
	BaseUnitName     string              `json:"base_unit_name"`
	DrugDetails      *DrugDetailsRequest `json:"drug_details"`
}

type ListProductsRequest struct {
	Search      string
	ProductType string
	Status      string
	CategoryID  string
	Page        int32
	PageSize    int32
}

type ProductListResponse struct {
	Data       []ProductSummaryDTO `json:"data"`
	Total      int64               `json:"total"`
	Page       int32               `json:"page"`
	PageSize   int32               `json:"page_size"`
	TotalPages int32               `json:"total_pages"`
}

type ProductSummaryDTO struct {
	ID                   string `json:"id"`
	Code                 string `json:"code"`
	Name                 string `json:"name"`
	ProductType          string `json:"product_type"`
	Status               string `json:"status"`
	CategoryID           string `json:"category_id,omitempty"`
	CategoryName         string `json:"category_name,omitempty"`
	ManufacturerID       string `json:"manufacturer_id,omitempty"`
	ManufacturerName     string `json:"manufacturer_name,omitempty"`
	BaseUnitName         string `json:"base_unit_name"`
	ActiveIngredient     string `json:"active_ingredient,omitempty"`
	Strength             string `json:"strength,omitempty"`
	DosageForm           string `json:"dosage_form,omitempty"`
	RegistrationNumber   string `json:"registration_number,omitempty"`
	PrescriptionRequired bool   `json:"prescription_required"`
	CreatedAt            string `json:"created_at,omitempty"`
	UpdatedAt            string `json:"updated_at,omitempty"`
}

type ProductDetailDTO struct {
	ID               string          `json:"id"`
	Code             string          `json:"code"`
	Name             string          `json:"name"`
	ProductType      string          `json:"product_type"`
	Status           string          `json:"status"`
	CategoryID       string          `json:"category_id,omitempty"`
	CategoryName     string          `json:"category_name,omitempty"`
	ManufacturerID   string          `json:"manufacturer_id,omitempty"`
	ManufacturerName string          `json:"manufacturer_name,omitempty"`
	PackageSpec      string          `json:"package_spec,omitempty"`
	CountryOfOrigin  string          `json:"country_of_origin,omitempty"`
	Weight           string          `json:"weight,omitempty"`
	Note             string          `json:"note,omitempty"`
	NonDrugType      string          `json:"non_drug_type,omitempty"`
	StorageCondition string          `json:"storage_condition,omitempty"`
	BaseUnitName     string          `json:"base_unit_name"`
	CreatedAt        string          `json:"created_at,omitempty"`
	CreatedBy        string          `json:"created_by,omitempty"`
	UpdatedAt        string          `json:"updated_at,omitempty"`
	UpdatedBy        string          `json:"updated_by,omitempty"`
	StoppedAt        string          `json:"stopped_at,omitempty"`
	StoppedBy        string          `json:"stopped_by,omitempty"`
	DrugDetails      *DrugDetailsDTO `json:"drug_details,omitempty"`
}

type ProductCategoryOptionDTO struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type CreateProductCategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ManufacturerOptionDTO struct {
	ID      string `json:"id"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Country string `json:"country,omitempty"`
}

type DrugDetailsDTO struct {
	ActiveIngredient      string `json:"active_ingredient"`
	Strength              string `json:"strength,omitempty"`
	DosageForm            string `json:"dosage_form,omitempty"`
	RouteOfAdministration string `json:"route_of_administration,omitempty"`
	RegistrationNumber    string `json:"registration_number,omitempty"`
	DrugGroupID           string `json:"drug_group_id,omitempty"`
	DrugGroupName         string `json:"drug_group_name,omitempty"`
	PrescriptionRequired  bool   `json:"prescription_required"`
	StorageCondition      string `json:"storage_condition,omitempty"`
	SpecialControlled     bool   `json:"special_controlled"`
}

type QuickSearchRequest struct {
	Search   string
	BranchID string
	Limit    int32
}

type QuickSearchItemDTO struct {
	ProductID            string `json:"product_id"`
	ProductCode          string `json:"product_code"`
	ProductName          string `json:"product_name"`
	ProductType          string `json:"product_type"`
	Status               string `json:"status"`
	UnitID               string `json:"unit_id"`
	UnitName             string `json:"unit_name"`
	FactorToBase         string `json:"factor_to_base"`
	MatchedBarcode       string `json:"matched_barcode,omitempty"`
	SalePrice            string `json:"sale_price,omitempty"`
	ActiveIngredient     string `json:"active_ingredient,omitempty"`
	PrescriptionRequired bool   `json:"prescription_required"`
}
