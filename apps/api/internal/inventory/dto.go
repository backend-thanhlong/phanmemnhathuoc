package inventory

import (
	"github.com/nhathuoc/saas/apps/api/internal/db"
)

func supplierDTO(row db.Supplier) SupplierDTO {
	return SupplierDTO{
		ID:          uuidString(row.ID),
		Code:        row.Code,
		Name:        row.Name,
		TaxCode:     textString(row.TaxCode),
		Address:     textString(row.Address),
		Phone:       textString(row.Phone),
		Email:       textString(row.Email),
		ContactName: textString(row.ContactName),
		Note:        textString(row.Note),
		Status:      row.Status,
		CreatedAt:   timeString(row.CreatedAt),
		UpdatedAt:   timeString(row.UpdatedAt),
	}
}

func supplierListDTO(row db.ListSuppliersRow) SupplierDTO {
	dto := SupplierDTO{
		ID:             uuidString(row.ID),
		Code:           row.Code,
		Name:           row.Name,
		TaxCode:        textString(row.TaxCode),
		Address:        textString(row.Address),
		Phone:          textString(row.Phone),
		Email:          textString(row.Email),
		ContactName:    textString(row.ContactName),
		Note:           textString(row.Note),
		Status:         row.Status,
		TotalPurchased: numericString(row.TotalPurchased, 2),
		TotalPaid:      numericString(row.TotalPaid, 2),
		DebtAmount:     numericString(row.DebtAmount, 2),
		CreatedAt:      timeString(row.CreatedAt),
		UpdatedAt:      timeString(row.UpdatedAt),
	}
	return dto
}

func supplierDetailDTO(row db.GetSupplierRow) SupplierDTO {
	return SupplierDTO{
		ID:             uuidString(row.ID),
		Code:           row.Code,
		Name:           row.Name,
		TaxCode:        textString(row.TaxCode),
		Address:        textString(row.Address),
		Phone:          textString(row.Phone),
		Email:          textString(row.Email),
		ContactName:    textString(row.ContactName),
		Note:           textString(row.Note),
		Status:         row.Status,
		TotalPurchased: numericString(row.TotalPurchased, 2),
		TotalPaid:      numericString(row.TotalPaid, 2),
		DebtAmount:     numericString(row.DebtAmount, 2),
		CreatedAt:      timeString(row.CreatedAt),
		UpdatedAt:      timeString(row.UpdatedAt),
	}
}

func purchaseDTO(row db.PurchaseReceipt) PurchaseReceiptDTO {
	return PurchaseReceiptDTO{
		ID:             uuidString(row.ID),
		BranchID:       uuidString(row.BranchID),
		SupplierID:     uuidString(row.SupplierID),
		ReceiptNo:      row.ReceiptNo,
		DocumentNo:     textString(row.DocumentNo),
		InvoiceNo:      textString(row.InvoiceNo),
		ReceivedAt:     timeString(row.ReceivedAt),
		Status:         row.Status,
		Note:           textString(row.Note),
		Subtotal:       numericString(row.Subtotal, 2),
		TaxAmount:      numericString(row.TaxAmount, 2),
		DiscountAmount: numericString(row.DiscountAmount, 2),
		TotalAmount:    numericString(row.TotalAmount, 2),
		PaidAmount:     numericString(row.PaidAmount, 2),
		PayableAmount:  numericString(row.PayableAmount, 2),
		CreatedAt:      timeString(row.CreatedAt),
		ConfirmedAt:    timeString(row.ConfirmedAt),
		CanceledAt:     timeString(row.CanceledAt),
	}
}

func purchaseListDTO(row db.ListPurchaseReceiptsRow) PurchaseReceiptDTO {
	dto := PurchaseReceiptDTO{
		ID:             uuidString(row.ID),
		BranchID:       uuidString(row.BranchID),
		BranchName:     row.BranchName,
		SupplierID:     uuidString(row.SupplierID),
		SupplierName:   row.SupplierName,
		ReceiptNo:      row.ReceiptNo,
		DocumentNo:     textString(row.DocumentNo),
		InvoiceNo:      textString(row.InvoiceNo),
		ReceivedAt:     timeString(row.ReceivedAt),
		Status:         row.Status,
		Note:           textString(row.Note),
		Subtotal:       numericString(row.Subtotal, 2),
		TaxAmount:      numericString(row.TaxAmount, 2),
		DiscountAmount: numericString(row.DiscountAmount, 2),
		TotalAmount:    numericString(row.TotalAmount, 2),
		PaidAmount:     numericString(row.PaidAmount, 2),
		PayableAmount:  numericString(row.PayableAmount, 2),
		CreatedAt:      timeString(row.CreatedAt),
		ConfirmedAt:    timeString(row.ConfirmedAt),
		CanceledAt:     timeString(row.CanceledAt),
	}
	return dto
}

func purchaseDetailDTO(row db.GetPurchaseReceiptRow) PurchaseReceiptDTO {
	return PurchaseReceiptDTO{
		ID:             uuidString(row.ID),
		BranchID:       uuidString(row.BranchID),
		BranchName:     row.BranchName,
		SupplierID:     uuidString(row.SupplierID),
		SupplierName:   row.SupplierName,
		ReceiptNo:      row.ReceiptNo,
		DocumentNo:     textString(row.DocumentNo),
		InvoiceNo:      textString(row.InvoiceNo),
		ReceivedAt:     timeString(row.ReceivedAt),
		Status:         row.Status,
		Note:           textString(row.Note),
		Subtotal:       numericString(row.Subtotal, 2),
		TaxAmount:      numericString(row.TaxAmount, 2),
		DiscountAmount: numericString(row.DiscountAmount, 2),
		TotalAmount:    numericString(row.TotalAmount, 2),
		PaidAmount:     numericString(row.PaidAmount, 2),
		PayableAmount:  numericString(row.PayableAmount, 2),
		CreatedAt:      timeString(row.CreatedAt),
		ConfirmedAt:    timeString(row.ConfirmedAt),
		CanceledAt:     timeString(row.CanceledAt),
	}
}

func purchaseItemDTO(row db.ListPurchaseReceiptItemsRow) PurchaseReceiptItemDTO {
	return PurchaseReceiptItemDTO{
		ID:             uuidString(row.ID),
		ProductID:      uuidString(row.ProductID),
		ProductCode:    row.ProductCode,
		ProductName:    row.ProductName,
		ProductUnitID:  uuidString(row.ProductUnitID),
		UnitName:       textString(row.UnitName),
		Quantity:       numericString(row.Quantity, 6),
		BaseQuantity:   numericString(row.BaseQuantity, 6),
		UnitPrice:      numericString(row.UnitPrice, 2),
		LotNumber:      textString(row.LotNumber),
		ExpiryDate:     dateString(row.ExpiryDate),
		TaxRate:        numericString(row.TaxRate, 4),
		TaxAmount:      numericString(row.TaxAmount, 2),
		DiscountAmount: numericString(row.DiscountAmount, 2),
		LineTotal:      numericString(row.LineTotal, 2),
		Note:           textString(row.Note),
	}
}

func paymentDTO(row db.SupplierPayment, receiptNo string) SupplierPaymentDTO {
	return SupplierPaymentDTO{
		ID:                uuidString(row.ID),
		SupplierID:        uuidString(row.SupplierID),
		PurchaseReceiptID: uuidString(row.PurchaseReceiptID),
		ReceiptNo:         receiptNo,
		PaymentNo:         row.PaymentNo,
		Amount:            numericString(row.Amount, 2),
		PaymentMethod:     row.PaymentMethod,
		PaidAt:            timeString(row.PaidAt),
		Note:              textString(row.Note),
		CreatedAt:         timeString(row.CreatedAt),
	}
}

func paymentRowDTO(row db.ListSupplierPaymentsRow) SupplierPaymentDTO {
	return SupplierPaymentDTO{
		ID:                uuidString(row.ID),
		SupplierID:        uuidString(row.SupplierID),
		PurchaseReceiptID: uuidString(row.PurchaseReceiptID),
		ReceiptNo:         textString(row.ReceiptNo),
		PaymentNo:         row.PaymentNo,
		Amount:            numericString(row.Amount, 2),
		PaymentMethod:     row.PaymentMethod,
		PaidAt:            timeString(row.PaidAt),
		Note:              textString(row.Note),
		CreatedAt:         timeString(row.CreatedAt),
	}
}

func inventoryStockDTO(row db.ListInventoryStockRow) InventoryStockDTO {
	return InventoryStockDTO{
		BranchID:       uuidString(row.BranchID),
		BranchName:     row.BranchName,
		ProductID:      uuidString(row.ProductID),
		ProductCode:    row.ProductCode,
		ProductName:    row.ProductName,
		BaseUnitName:   row.BaseUnitName,
		InventoryLotID: uuidString(row.InventoryLotID),
		LotNumber:      row.LotNumber,
		ExpiryDate:     dateString(row.ExpiryDate),
		QuantityBase:   numericString(row.QuantityBase, 6),
		PurchasePrice:  numericString(row.PurchasePrice, 2),
		UpdatedAt:      timeString(row.UpdatedAt),
	}
}

func nearExpiryDTO(row db.ListInventoryNearExpiryRow) InventoryStockDTO {
	return InventoryStockDTO{BranchID: uuidString(row.BranchID), BranchName: row.BranchName, ProductID: uuidString(row.ProductID), ProductCode: row.ProductCode, ProductName: row.ProductName, BaseUnitName: row.BaseUnitName, InventoryLotID: uuidString(row.InventoryLotID), LotNumber: row.LotNumber, ExpiryDate: dateString(row.ExpiryDate), QuantityBase: numericString(row.QuantityBase, 6)}
}

func expiredDTO(row db.ListInventoryExpiredRow) InventoryStockDTO {
	return InventoryStockDTO{BranchID: uuidString(row.BranchID), BranchName: row.BranchName, ProductID: uuidString(row.ProductID), ProductCode: row.ProductCode, ProductName: row.ProductName, BaseUnitName: row.BaseUnitName, InventoryLotID: uuidString(row.InventoryLotID), LotNumber: row.LotNumber, ExpiryDate: dateString(row.ExpiryDate), QuantityBase: numericString(row.QuantityBase, 6)}
}

func lowStockDTO(row db.ListInventoryLowStockRow) InventoryStockDTO {
	return InventoryStockDTO{BranchID: uuidString(row.BranchID), BranchName: row.BranchName, ProductID: uuidString(row.ProductID), ProductCode: row.ProductCode, ProductName: row.ProductName, BaseUnitName: row.BaseUnitName, QuantityBase: numericString(row.QuantityBase, 6)}
}
