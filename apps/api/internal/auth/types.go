package auth

import (
	"time"

	"github.com/google/uuid"
)

type BranchDTO struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type TenantDTO struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type UserDTO struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone,omitempty"`
}

type ManagedUserDTO struct {
	ID        string      `json:"id"`
	FullName  string      `json:"full_name"`
	Email     string      `json:"email"`
	Phone     string      `json:"phone,omitempty"`
	Status    string      `json:"status"`
	Roles     []string    `json:"roles"`
	Branches  []BranchDTO `json:"branches"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type LoginResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	User         UserDTO     `json:"user"`
	Tenant       TenantDTO   `json:"tenant"`
	Branches     []BranchDTO `json:"branches"`
	Roles        []string    `json:"roles"`
	Permissions  []string    `json:"permissions"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Phone    string `json:"phone"`
}

type CreateUserRequest struct {
	FullName  string   `json:"full_name" binding:"required"`
	Email     string   `json:"email" binding:"required,email"`
	Phone     string   `json:"phone"`
	Password  string   `json:"password" binding:"required,min=8"`
	RoleCodes []string `json:"role_codes"`
	BranchIDs []string `json:"branch_ids"`
}

type UpdateUserRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Status   string `json:"status" binding:"required"`
}

type ResetUserPasswordRequest struct {
	Password string `json:"password" binding:"required,min=8"`
}

type AssignRolesRequest struct {
	RoleCodes []string `json:"role_codes" binding:"required"`
}

type AssignBranchesRequest struct {
	BranchIDs []string `json:"branch_ids" binding:"required"`
}

type AuthContext struct {
	UserID        uuid.UUID
	TenantID      uuid.UUID
	FullName      string
	Email         string
	Phone         string
	TenantCode    string
	TenantName    string
	Roles         []string
	Permissions   []string
	BranchIDs     []uuid.UUID
	Branches      []BranchDTO
	IsSystemAdmin bool
}

type TokenPair struct {
	AccessToken     string
	RefreshToken    string
	AccessExpiresIn int64
	RefreshExpires  time.Time
}
