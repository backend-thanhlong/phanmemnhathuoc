package inventory

type RequestMeta struct {
	IPAddress string
	UserAgent string
}

type SupplierRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	TaxCode     string `json:"tax_code"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	ContactName string `json:"contact_name"`
	Note        string `json:"note"`
	Status      string `json:"status"`
}

type SupplierDTO struct {
	ID             string `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	TaxCode        string `json:"tax_code,omitempty"`
	Address        string `json:"address,omitempty"`
	Phone          string `json:"phone,omitempty"`
	Email          string `json:"email,omitempty"`
	ContactName    string `json:"contact_name,omitempty"`
	Note           string `json:"note,omitempty"`
	Status         string `json:"status"`
	TotalPurchased string `json:"total_purchased,omitempty"`
	TotalPaid      string `json:"total_paid,omitempty"`
	DebtAmount     string `json:"debt_amount,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type SupplierListResponse struct {
	Data       []SupplierDTO `json:"data"`
	Total      int64         `json:"total"`
	Page       int32         `json:"page"`
	PageSize   int32         `json:"page_size"`
	TotalPages int32         `json:"total_pages"`
}

type PurchaseReceiptRequest struct {
	BranchID        string                       `json:"branch_id"`
	SupplierID      string                       `json:"supplier_id"`
	PurchaseOrderID string                       `json:"purchase_order_id"`
	ReceiptNo       string                       `json:"receipt_no"`
	DocumentNo      string                       `json:"document_no"`
	InvoiceNo       string                       `json:"invoice_no"`
	ReceivedAt      string                       `json:"received_at"`
	Note            string                       `json:"note"`
	Items           []PurchaseReceiptItemRequest `json:"items"`
}

type PurchaseReceiptItemRequest struct {
	ProductID      string `json:"product_id"`
	ProductUnitID  string `json:"product_unit_id"`
	Quantity       string `json:"quantity"`
	UnitPrice      string `json:"unit_price"`
	LotNumber      string `json:"lot_number"`
	ExpiryDate     string `json:"expiry_date"`
	TaxRate        string `json:"tax_rate"`
	DiscountAmount string `json:"discount_amount"`
	Note           string `json:"note"`
}

type PurchaseReceiptDTO struct {
	ID             string                   `json:"id"`
	BranchID       string                   `json:"branch_id"`
	BranchName     string                   `json:"branch_name,omitempty"`
	SupplierID     string                   `json:"supplier_id"`
	SupplierName   string                   `json:"supplier_name,omitempty"`
	ReceiptNo      string                   `json:"receipt_no"`
	DocumentNo     string                   `json:"document_no,omitempty"`
	InvoiceNo      string                   `json:"invoice_no,omitempty"`
	ReceivedAt     string                   `json:"received_at"`
	Status         string                   `json:"status"`
	Note           string                   `json:"note,omitempty"`
	Subtotal       string                   `json:"subtotal"`
	TaxAmount      string                   `json:"tax_amount"`
	DiscountAmount string                   `json:"discount_amount"`
	TotalAmount    string                   `json:"total_amount"`
	PaidAmount     string                   `json:"paid_amount"`
	PayableAmount  string                   `json:"payable_amount"`
	Items          []PurchaseReceiptItemDTO `json:"items,omitempty"`
	CreatedAt      string                   `json:"created_at,omitempty"`
	ConfirmedAt    string                   `json:"confirmed_at,omitempty"`
	CanceledAt     string                   `json:"canceled_at,omitempty"`
}

type PurchaseReceiptItemDTO struct {
	ID             string `json:"id"`
	ProductID      string `json:"product_id"`
	ProductCode    string `json:"product_code,omitempty"`
	ProductName    string `json:"product_name,omitempty"`
	ProductUnitID  string `json:"product_unit_id"`
	UnitName       string `json:"unit_name"`
	Quantity       string `json:"quantity"`
	BaseQuantity   string `json:"base_quantity"`
	UnitPrice      string `json:"unit_price"`
	LotNumber      string `json:"lot_number"`
	ExpiryDate     string `json:"expiry_date"`
	TaxRate        string `json:"tax_rate"`
	TaxAmount      string `json:"tax_amount"`
	DiscountAmount string `json:"discount_amount"`
	LineTotal      string `json:"line_total"`
	Note           string `json:"note,omitempty"`
}

type PurchaseReceiptListResponse struct {
	Data       []PurchaseReceiptDTO `json:"data"`
	Total      int64                `json:"total"`
	Page       int32                `json:"page"`
	PageSize   int32                `json:"page_size"`
	TotalPages int32                `json:"total_pages"`
}

type CancelPurchaseRequest struct {
	Reason string `json:"reason"`
}

type SupplierPaymentRequest struct {
	BranchID          string `json:"branch_id"`
	PurchaseReceiptID string `json:"purchase_receipt_id"`
	PaymentNo         string `json:"payment_no"`
	Amount            string `json:"amount"`
	PaymentMethod     string `json:"payment_method"`
	PaidAt            string `json:"paid_at"`
	Note              string `json:"note"`
}

type SupplierPaymentDTO struct {
	ID                string `json:"id"`
	SupplierID        string `json:"supplier_id"`
	PurchaseReceiptID string `json:"purchase_receipt_id,omitempty"`
	ReceiptNo         string `json:"receipt_no,omitempty"`
	PaymentNo         string `json:"payment_no"`
	Amount            string `json:"amount"`
	PaymentMethod     string `json:"payment_method"`
	PaidAt            string `json:"paid_at"`
	Note              string `json:"note,omitempty"`
	CreatedAt         string `json:"created_at,omitempty"`
}

type SupplierDebtDTO struct {
	SupplierID     string `json:"supplier_id"`
	SupplierCode   string `json:"supplier_code"`
	SupplierName   string `json:"supplier_name"`
	TotalPurchased string `json:"total_purchased"`
	TotalPaid      string `json:"total_paid"`
	DebtAmount     string `json:"debt_amount"`
}

type InventoryStockDTO struct {
	BranchID       string `json:"branch_id"`
	BranchName     string `json:"branch_name"`
	ProductID      string `json:"product_id"`
	ProductCode    string `json:"product_code"`
	ProductName    string `json:"product_name"`
	BaseUnitName   string `json:"base_unit_name"`
	InventoryLotID string `json:"inventory_lot_id,omitempty"`
	LotNumber      string `json:"lot_number,omitempty"`
	ExpiryDate     string `json:"expiry_date,omitempty"`
	QuantityBase   string `json:"quantity_base"`
	PurchasePrice  string `json:"purchase_price,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

type PriceComparisonDTO struct {
	ProductID      string `json:"product_id"`
	ProductCode    string `json:"product_code"`
	ProductName    string `json:"product_name"`
	SupplierID     string `json:"supplier_id"`
	SupplierName   string `json:"supplier_name"`
	UnitName       string `json:"unit_name"`
	MinPrice       string `json:"min_price"`
	MaxPrice       string `json:"max_price"`
	AvgPrice       string `json:"avg_price"`
	LastReceivedAt string `json:"last_received_at,omitempty"`
}
