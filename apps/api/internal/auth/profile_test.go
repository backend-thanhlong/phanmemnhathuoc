package auth

import (
	"context"
	"errors"
	"testing"
)

func TestUpdateProfileRejectsBlankFullName(t *testing.T) {
	service := &Service{}

	_, err := service.UpdateProfile(context.Background(), AuthContext{}, UpdateProfileRequest{
		FullName: "   ",
		Phone:    "0900000000",
	}, RequestMeta{})

	if !errors.Is(err, ErrInvalidProfile) {
		t.Fatalf("expected ErrInvalidProfile, got %v", err)
	}
}
