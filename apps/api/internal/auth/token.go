package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTService struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

type AccessClaims struct {
	TenantID      string   `json:"tenant_id"`
	Roles         []string `json:"roles"`
	Permissions   []string `json:"permissions"`
	BranchIDs     []string `json:"branch_ids"`
	IsSystemAdmin bool     `json:"is_system_admin"`
	jwt.RegisteredClaims
}

func NewJWTService(secret string, accessTTL time.Duration, refreshTTL time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (s *JWTService) AccessTTL() time.Duration {
	return s.accessTTL
}

func (s *JWTService) RefreshTTL() time.Duration {
	return s.refreshTTL
}

func (s *JWTService) SignAccess(ctx AuthContext) (string, int64, error) {
	now := time.Now().UTC()
	branchIDs := make([]string, 0, len(ctx.BranchIDs))
	for _, branchID := range ctx.BranchIDs {
		branchIDs = append(branchIDs, branchID.String())
	}
	claims := AccessClaims{
		TenantID:      ctx.TenantID.String(),
		Roles:         ctx.Roles,
		Permissions:   ctx.Permissions,
		BranchIDs:     branchIDs,
		IsSystemAdmin: ctx.IsSystemAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   ctx.UserID.String(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	raw, err := token.SignedString(s.secret)
	return raw, int64(s.accessTTL.Seconds()), err
}

func (s *JWTService) VerifyAccess(raw string) (*AccessClaims, error) {
	token, err := jwt.ParseWithClaims(raw, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func NewRefreshToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
