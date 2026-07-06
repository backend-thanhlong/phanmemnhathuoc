package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTAccessTokenRoundTrip(t *testing.T) {
	service := NewJWTService("test-secret", time.Minute, time.Hour)
	userID := uuid.New()
	tenantID := uuid.New()

	token, expiresIn, err := service.SignAccess(AuthContext{
		UserID:      userID,
		TenantID:    tenantID,
		Roles:       []string{"OWNER"},
		Permissions: []string{"product.read"},
		BranchIDs:   []uuid.UUID{uuid.New()},
	})
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	if expiresIn != 60 {
		t.Fatalf("expected 60 seconds, got %d", expiresIn)
	}

	claims, err := service.VerifyAccess(token)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if claims.Subject != userID.String() {
		t.Fatalf("expected subject %s, got %s", userID.String(), claims.Subject)
	}
	if claims.TenantID != tenantID.String() {
		t.Fatalf("expected tenant %s, got %s", tenantID.String(), claims.TenantID)
	}
}

func TestRefreshTokenHashIsStable(t *testing.T) {
	token, err := NewRefreshToken()
	if err != nil {
		t.Fatalf("new refresh token: %v", err)
	}
	first := HashRefreshToken(token)
	second := HashRefreshToken(token)
	if first == "" || first != second {
		t.Fatal("expected stable non-empty refresh hash")
	}
}
