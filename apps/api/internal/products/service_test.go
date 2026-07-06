package products

import (
	"errors"
	"testing"
)

func TestNormalizeRequestAcceptsNonDrugProductType(t *testing.T) {
	req, err := normalizeRequest(UpsertProductRequest{
		Code:         "SP001",
		Name:         "Khau trang y te",
		ProductType:  "non_drug",
		NonDrugType:  "medical_supply",
		BaseUnitName: "cai",
	})
	if err != nil {
		t.Fatalf("normalize non_drug request: %v", err)
	}
	if req.ProductType != "non_drug" {
		t.Fatalf("expected product_type non_drug, got %q", req.ProductType)
	}
}

func TestNormalizeRequestRejectsOtherProductType(t *testing.T) {
	_, err := normalizeRequest(UpsertProductRequest{
		Code:         "SP001",
		Name:         "Khau trang y te",
		ProductType:  "other",
		NonDrugType:  "medical_supply",
		BaseUnitName: "cai",
	})
	if !errors.Is(err, ErrInvalidProduct) {
		t.Fatalf("expected ErrInvalidProduct, got %v", err)
	}
}

func TestNormalizeRequestRequiresDrugDetailsForDrug(t *testing.T) {
	_, err := normalizeRequest(UpsertProductRequest{
		Code:         "TH001",
		Name:         "Paracetamol 500mg",
		ProductType:  "drug",
		BaseUnitName: "vien",
	})
	if !errors.Is(err, ErrInvalidProduct) {
		t.Fatalf("expected ErrInvalidProduct, got %v", err)
	}
}

func TestNormalizeRequestRequiresNonDrugTypeForNonDrug(t *testing.T) {
	_, err := normalizeRequest(UpsertProductRequest{
		Code:         "SP001",
		Name:         "Khau trang y te",
		ProductType:  "non_drug",
		BaseUnitName: "cai",
	})
	if !errors.Is(err, ErrInvalidProduct) {
		t.Fatalf("expected ErrInvalidProduct, got %v", err)
	}
}
