package provision

import "testing"

func TestSlugCodeFoldsVietnameseName(t *testing.T) {
	got := SlugCode("Nhà thuốc Minh Tâm")
	if got != "NHA_THUOC_MINH_TAM" {
		t.Fatalf("expected NHA_THUOC_MINH_TAM, got %q", got)
	}
}

func TestNewTemporaryPassword(t *testing.T) {
	password, err := NewTemporaryPassword()
	if err != nil {
		t.Fatalf("generate password: %v", err)
	}
	if len(password) < 20 {
		t.Fatalf("expected strong temporary password, got %q", password)
	}
}
