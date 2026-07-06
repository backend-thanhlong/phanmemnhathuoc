package products

type BarcodeRequest struct {
	ProductUnitID string `json:"product_unit_id"`
	Code          string `json:"code"`
	IsDefault     bool   `json:"is_default"`
}

type BarcodeDTO struct {
	ID            string `json:"id"`
	ProductID     string `json:"product_id"`
	ProductUnitID string `json:"product_unit_id,omitempty"`
	Code          string `json:"code"`
	IsDefault     bool   `json:"is_default"`
	CreatedAt     string `json:"created_at,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

type UnitRequest struct {
	Code           string `json:"code"`
	UnitName       string `json:"unit_name"`
	FactorToBase   string `json:"factor_to_base"`
	IsBase         bool   `json:"is_base"`
	IsPurchaseUnit bool   `json:"is_purchase_unit"`
	IsSaleUnit     bool   `json:"is_sale_unit"`
}

type UnitDTO struct {
	ID             string `json:"id"`
	ProductID      string `json:"product_id"`
	Code           string `json:"code"`
	UnitName       string `json:"unit_name"`
	FactorToBase   string `json:"factor_to_base"`
	IsBase         bool   `json:"is_base"`
	IsPurchaseUnit bool   `json:"is_purchase_unit"`
	IsSaleUnit     bool   `json:"is_sale_unit"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type ConversionRequest struct {
	FromUnitID string `json:"from_unit_id"`
	ToUnitID   string `json:"to_unit_id"`
	Factor     string `json:"factor"`
}

type ConversionDTO struct {
	ID         string `json:"id"`
	ProductID  string `json:"product_id"`
	FromUnitID string `json:"from_unit_id"`
	ToUnitID   string `json:"to_unit_id"`
	Factor     string `json:"factor"`
	CreatedAt  string `json:"created_at,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

type PriceRequest struct {
	BranchID      string `json:"branch_id"`
	ProductUnitID string `json:"product_unit_id"`
	PriceType     string `json:"price_type"`
	Price         string `json:"price"`
	Currency      string `json:"currency"`
	StartsAt      string `json:"starts_at"`
	EndsAt        string `json:"ends_at"`
	Reason        string `json:"reason"`
}

type PriceDTO struct {
	ID            string `json:"id"`
	ProductID     string `json:"product_id"`
	ProductUnitID string `json:"product_unit_id"`
	BranchID      string `json:"branch_id,omitempty"`
	PriceType     string `json:"price_type"`
	Price         string `json:"price"`
	Currency      string `json:"currency"`
	StartsAt      string `json:"starts_at"`
	EndsAt        string `json:"ends_at,omitempty"`
	CreatedAt     string `json:"created_at,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

type PriceHistoryDTO struct {
	ID             string `json:"id"`
	ProductPriceID string `json:"product_price_id"`
	ProductID      string `json:"product_id"`
	ProductUnitID  string `json:"product_unit_id"`
	BranchID       string `json:"branch_id,omitempty"`
	PriceType      string `json:"price_type"`
	OldPrice       string `json:"old_price,omitempty"`
	NewPrice       string `json:"new_price"`
	ChangedBy      string `json:"changed_by,omitempty"`
	ChangedAt      string `json:"changed_at,omitempty"`
	Reason         string `json:"reason,omitempty"`
}

type LocationRequest struct {
	BranchID     string `json:"branch_id"`
	LocationName string `json:"location_name"`
	Note         string `json:"note"`
	IsDefault    bool   `json:"is_default"`
}

type LocationDTO struct {
	ID           string `json:"id"`
	ProductID    string `json:"product_id"`
	BranchID     string `json:"branch_id"`
	LocationName string `json:"location_name"`
	Note         string `json:"note,omitempty"`
	IsDefault    bool   `json:"is_default"`
	CreatedAt    string `json:"created_at,omitempty"`
	UpdatedAt    string `json:"updated_at,omitempty"`
}
