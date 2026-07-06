package sales

type RequestMeta struct {
	IPAddress string
	UserAgent string
}

type SaleRequest struct {
	BranchID            string               `json:"branch_id"`
	CustomerID          string               `json:"customer_id"`
	PrescriptionID      string               `json:"prescription_id"`
	Prescription        *PrescriptionRequest `json:"prescription,omitempty"`
	OrderDiscountAmount string               `json:"order_discount_amount"`
	Note                string               `json:"note"`
	Items               []SaleItemRequest    `json:"items"`
	Payments            []SalePaymentRequest `json:"payments"`
}

type SaleItemRequest struct {
	LineKey        string `json:"line_key"`
	ProductID      string `json:"product_id"`
	ProductUnitID  string `json:"product_unit_id"`
	Quantity       string `json:"quantity"`
	UnitPrice      string `json:"unit_price"`
	DiscountAmount string `json:"discount_amount"`
}

type SalePaymentRequest struct {
	Method      string `json:"method"`
	Amount      string `json:"amount"`
	ReferenceNo string `json:"reference_no"`
	Note        string `json:"note"`
}

type PrescriptionRequest struct {
	CustomerID   string `json:"customer_id"`
	DoctorName   string `json:"doctor_name"`
	ClinicName   string `json:"clinic_name"`
	PrescribedAt string `json:"prescribed_at"`
	Note         string `json:"note"`
}

type ReturnRequest struct {
	Reason string              `json:"reason"`
	Items  []ReturnItemRequest `json:"items"`
}

type ReturnItemRequest struct {
	SalesItemID string `json:"sales_item_id"`
	Quantity    string `json:"quantity"`
}

type POSProductDTO struct {
	ProductID             string `json:"product_id"`
	ProductCode           string `json:"product_code"`
	ProductName           string `json:"product_name"`
	UnitID                string `json:"unit_id"`
	UnitName              string `json:"unit_name"`
	FactorToBase          string `json:"factor_to_base"`
	SalePrice             string `json:"sale_price"`
	MatchedBarcode        string `json:"matched_barcode,omitempty"`
	ActiveIngredient      string `json:"active_ingredient,omitempty"`
	RegistrationNumber    string `json:"registration_number,omitempty"`
	PrescriptionRequired  bool   `json:"prescription_required"`
	AvailableQuantityBase string `json:"available_quantity_base"`
	NextLotNumber         string `json:"next_lot_number,omitempty"`
	NextExpiryDate        string `json:"next_expiry_date,omitempty"`
}

type SaleDTO struct {
	ID                  string          `json:"id"`
	BranchID            string          `json:"branch_id"`
	CustomerID          string          `json:"customer_id,omitempty"`
	PrescriptionID      string          `json:"prescription_id,omitempty"`
	OrderNo             string          `json:"order_no"`
	Status              string          `json:"status"`
	Subtotal            string          `json:"subtotal"`
	LineDiscountAmount  string          `json:"line_discount_amount"`
	OrderDiscountAmount string          `json:"order_discount_amount"`
	TotalAmount         string          `json:"total_amount"`
	PaidAmount          string          `json:"paid_amount"`
	DebtAmount          string          `json:"debt_amount"`
	Note                string          `json:"note,omitempty"`
	CreatedAt           string          `json:"created_at"`
	CanceledAt          string          `json:"canceled_at,omitempty"`
	CancelReason        string          `json:"cancel_reason,omitempty"`
	Items               []SaleItemDTO   `json:"items"`
	Payments            []PaymentDTO    `json:"payments"`
	Returns             []SaleReturnDTO `json:"returns,omitempty"`
}

type SaleItemDTO struct {
	ID                   string `json:"id"`
	LineKey              string `json:"line_key"`
	ProductID            string `json:"product_id"`
	ProductCode          string `json:"product_code"`
	ProductName          string `json:"product_name"`
	ProductUnitID        string `json:"product_unit_id"`
	UnitName             string `json:"unit_name"`
	InventoryLotID       string `json:"inventory_lot_id"`
	LotNumber            string `json:"lot_number"`
	ExpiryDate           string `json:"expiry_date"`
	Quantity             string `json:"quantity"`
	FactorToBase         string `json:"factor_to_base"`
	BaseQuantity         string `json:"base_quantity"`
	UnitPrice            string `json:"unit_price"`
	DiscountAmount       string `json:"discount_amount"`
	LineTotal            string `json:"line_total"`
	ReturnedQuantityBase string `json:"returned_quantity_base"`
}

type PaymentDTO struct {
	ID          string `json:"id"`
	PaymentNo   string `json:"payment_no"`
	Method      string `json:"method"`
	Amount      string `json:"amount"`
	Status      string `json:"status"`
	ReferenceNo string `json:"reference_no,omitempty"`
	Note        string `json:"note,omitempty"`
	PaidAt      string `json:"paid_at"`
}

type SaleReturnDTO struct {
	ID           string              `json:"id"`
	SalesOrderID string              `json:"sales_order_id"`
	ReturnNo     string              `json:"return_no"`
	Status       string              `json:"status"`
	RefundAmount string              `json:"refund_amount"`
	Reason       string              `json:"reason,omitempty"`
	CreatedAt    string              `json:"created_at"`
	Items        []SaleReturnItemDTO `json:"items,omitempty"`
}

type SaleReturnItemDTO struct {
	ID             string `json:"id"`
	SalesItemID    string `json:"sales_item_id"`
	ProductID      string `json:"product_id"`
	ProductUnitID  string `json:"product_unit_id"`
	InventoryLotID string `json:"inventory_lot_id"`
	Quantity       string `json:"quantity"`
	BaseQuantity   string `json:"base_quantity"`
	UnitPrice      string `json:"unit_price"`
	RefundAmount   string `json:"refund_amount"`
}

type PrescriptionDTO struct {
	ID           string `json:"id"`
	CustomerID   string `json:"customer_id,omitempty"`
	CustomerName string `json:"customer_name,omitempty"`
	DoctorName   string `json:"doctor_name,omitempty"`
	ClinicName   string `json:"clinic_name,omitempty"`
	PrescribedAt string `json:"prescribed_at,omitempty"`
	Note         string `json:"note,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
}

type CustomerDTO struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Phone    string `json:"phone,omitempty"`
	Debt     string `json:"debt"`
}
