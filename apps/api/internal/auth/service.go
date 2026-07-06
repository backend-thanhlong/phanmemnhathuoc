package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveAccount    = errors.New("inactive account")
	ErrInvalidRefresh     = errors.New("invalid refresh token")
	ErrPermissionDenied   = errors.New("permission denied")
	ErrInvalidProfile     = errors.New("invalid profile")
	ErrInvalidUser        = errors.New("invalid user")
	ErrInvalidUserAction  = errors.New("invalid user action")
)

var manageableRoleCodes = map[string]struct{}{
	authz.RoleAdmin:     {},
	authz.RoleManager:   {},
	authz.RoleSales:     {},
	authz.RoleWarehouse: {},
}

type RequestMeta struct {
	IPAddress string
	UserAgent string
}

type Service struct {
	q      *db.Queries
	jwt    *JWTService
	audits *audit.Writer
}

func NewService(q *db.Queries, jwtService *JWTService, auditWriter *audit.Writer) *Service {
	return &Service{q: q, jwt: jwtService, audits: auditWriter}
}

func (s *Service) VerifyAccess(raw string) (*AccessClaims, error) {
	return s.jwt.VerifyAccess(raw)
}

func (s *Service) Login(ctx context.Context, req LoginRequest, meta RequestMeta) (LoginResponse, error) {
	identifier := strings.TrimSpace(req.Identifier)
	user, err := s.q.GetUserForLogin(ctx, identifier)
	if err != nil {
		s.audits.Write(ctx, audit.Entry{
			Action:       "auth.login_failed",
			ResourceType: "user",
			IPAddress:    meta.IPAddress,
			UserAgent:    meta.UserAgent,
		})
		return LoginResponse{}, ErrInvalidCredentials
	}
	if user.Status != "active" || user.TenantStatus != "active" {
		return LoginResponse{}, ErrInactiveAccount
	}
	if !VerifyPassword(user.PasswordHash, req.Password) {
		s.audits.Write(ctx, audit.Entry{
			TenantID:     pgconv.FromUUID(user.TenantID),
			UserID:       pgconv.FromUUID(user.ID),
			Action:       "auth.login_failed",
			ResourceType: "user",
			ResourceID:   pgconv.FromUUID(user.ID),
			IPAddress:    meta.IPAddress,
			UserAgent:    meta.UserAgent,
		})
		return LoginResponse{}, ErrInvalidCredentials
	}

	authCtx, err := s.BuildContext(ctx, pgconv.FromUUID(user.ID))
	if err != nil {
		return LoginResponse{}, err
	}
	pair, err := s.issueTokens(ctx, authCtx, uuid.Nil, uuid.Nil, meta)
	if err != nil {
		return LoginResponse{}, err
	}
	_ = s.q.UpdateUserLastLogin(ctx, user.ID)
	s.audits.Write(ctx, audit.Entry{
		TenantID:     authCtx.TenantID,
		UserID:       authCtx.UserID,
		Action:       "auth.login",
		ResourceType: "user",
		ResourceID:   authCtx.UserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return s.loginResponse(authCtx, pair), nil
}

func (s *Service) Refresh(ctx context.Context, raw string, meta RequestMeta) (RefreshResponse, error) {
	token, err := s.q.GetRefreshTokenByHash(ctx, HashRefreshToken(raw))
	if err != nil {
		return RefreshResponse{}, ErrInvalidRefresh
	}
	if token.RevokedAt.Valid {
		_ = s.q.RevokeRefreshTokenFamily(ctx, token.FamilyID)
		return RefreshResponse{}, ErrInvalidRefresh
	}
	if !token.ExpiresAt.Valid || time.Now().After(token.ExpiresAt.Time) {
		_ = s.q.RevokeRefreshToken(ctx, token.ID)
		return RefreshResponse{}, ErrInvalidRefresh
	}
	authCtx, err := s.BuildContext(ctx, pgconv.FromUUID(token.UserID))
	if err != nil {
		return RefreshResponse{}, err
	}
	_ = s.q.MarkRefreshTokenUsed(ctx, token.ID)
	_ = s.q.RevokeRefreshToken(ctx, token.ID)
	pair, err := s.issueTokens(ctx, authCtx, pgconv.FromUUID(token.FamilyID), pgconv.FromUUID(token.ID), meta)
	if err != nil {
		return RefreshResponse{}, err
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     authCtx.TenantID,
		UserID:       authCtx.UserID,
		Action:       "auth.refresh",
		ResourceType: "refresh_token",
		ResourceID:   pgconv.FromUUID(token.ID),
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return RefreshResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.AccessExpiresIn,
	}, nil
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string, authCtx AuthContext, meta RequestMeta) {
	if rawRefreshToken != "" {
		if token, err := s.q.GetRefreshTokenByHash(ctx, HashRefreshToken(rawRefreshToken)); err == nil {
			_ = s.q.RevokeRefreshToken(ctx, token.ID)
		}
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     authCtx.TenantID,
		UserID:       authCtx.UserID,
		Action:       "auth.logout",
		ResourceType: "user",
		ResourceID:   authCtx.UserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
}

func (s *Service) BuildContext(ctx context.Context, userID uuid.UUID) (AuthContext, error) {
	user, err := s.q.GetUserAuthContext(ctx, pgconv.UUID(userID))
	if err != nil {
		return AuthContext{}, err
	}
	if user.Status != "active" || user.TenantStatus != "active" {
		return AuthContext{}, ErrInactiveAccount
	}
	roles, err := s.q.ListUserRoleCodes(ctx, user.ID)
	if err != nil {
		return AuthContext{}, err
	}
	permissions, err := s.q.ListUserPermissionCodes(ctx, user.ID)
	if err != nil {
		return AuthContext{}, err
	}
	branches, err := s.q.ListUserBranches(ctx, db.ListUserBranchesParams{UserID: user.ID, TenantID: user.TenantID})
	if err != nil {
		return AuthContext{}, err
	}
	branchIDs := make([]uuid.UUID, 0, len(branches))
	branchDTOs := make([]BranchDTO, 0, len(branches))
	for _, branch := range branches {
		id := pgconv.FromUUID(branch.ID)
		branchIDs = append(branchIDs, id)
		branchDTOs = append(branchDTOs, BranchDTO{
			ID:   id.String(),
			Code: branch.Code,
			Name: branch.Name,
		})
	}
	isSystemAdmin := user.TenantCode == "SYSTEM" && authz.Contains(roles, authz.RoleSuperAdmin)
	return AuthContext{
		UserID:        pgconv.FromUUID(user.ID),
		TenantID:      pgconv.FromUUID(user.TenantID),
		FullName:      user.FullName,
		Email:         user.Email,
		Phone:         user.Phone.String,
		TenantCode:    user.TenantCode,
		TenantName:    user.TenantName,
		Roles:         roles,
		Permissions:   permissions,
		BranchIDs:     branchIDs,
		Branches:      branchDTOs,
		IsSystemAdmin: isSystemAdmin,
	}, nil
}

func (s *Service) ChangePassword(ctx context.Context, authCtx AuthContext, req ChangePasswordRequest, meta RequestMeta) error {
	hash, err := s.q.GetUserPasswordByID(ctx, pgconv.UUID(authCtx.UserID))
	if err != nil {
		return err
	}
	if !VerifyPassword(hash, req.CurrentPassword) {
		return ErrInvalidCredentials
	}
	newHash, err := HashPassword(req.NewPassword)
	if err != nil {
		return err
	}
	if err := s.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           pgconv.UUID(authCtx.UserID),
		PasswordHash: newHash,
	}); err != nil {
		return err
	}
	_ = s.q.RevokeUserRefreshTokens(ctx, pgconv.UUID(authCtx.UserID))
	s.audits.Write(ctx, audit.Entry{
		TenantID:     authCtx.TenantID,
		UserID:       authCtx.UserID,
		Action:       "auth.change_password",
		ResourceType: "user",
		ResourceID:   authCtx.UserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return nil
}

func (s *Service) UpdateProfile(ctx context.Context, authCtx AuthContext, req UpdateProfileRequest, meta RequestMeta) (UserDTO, error) {
	fullName := strings.TrimSpace(req.FullName)
	phone := strings.TrimSpace(req.Phone)
	if fullName == "" {
		return UserDTO{}, ErrInvalidProfile
	}
	user, err := s.q.UpdateOwnProfile(ctx, db.UpdateOwnProfileParams{
		ID:       pgconv.UUID(authCtx.UserID),
		FullName: fullName,
		Phone:    pgconv.Text(phone),
	})
	if err != nil {
		return UserDTO{}, err
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     authCtx.TenantID,
		UserID:       authCtx.UserID,
		Action:       "auth.update_profile",
		ResourceType: "user",
		ResourceID:   authCtx.UserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return UserDTO{
		ID:       pgconv.FromUUID(user.ID).String(),
		FullName: user.FullName,
		Email:    user.Email,
		Phone:    user.Phone.String,
	}, nil
}

func (s *Service) ListUsers(ctx context.Context, actor AuthContext) ([]ManagedUserDTO, error) {
	if !actor.IsSystemAdmin && !authz.Contains(actor.Permissions, authz.PermissionUserManage) {
		return nil, ErrPermissionDenied
	}
	rows, err := s.q.ListTenantUsers(ctx, pgconv.UUID(actor.TenantID))
	if err != nil {
		return nil, err
	}
	users := make([]ManagedUserDTO, 0, len(rows))
	for _, row := range rows {
		user, err := s.managedUserDTO(ctx, managedUserRowFromList(row))
		if err != nil {
			return nil, err
		}
		if !hasManageableRole(user.Roles) {
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

func (s *Service) CreateUser(ctx context.Context, actor AuthContext, req CreateUserRequest, meta RequestMeta) (ManagedUserDTO, error) {
	if !actor.IsSystemAdmin && !authz.Contains(actor.Permissions, authz.PermissionUserManage) {
		return ManagedUserDTO{}, ErrPermissionDenied
	}
	fullName := strings.TrimSpace(req.FullName)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)
	roleCodes, err := normalizeManagedRoleCodes(req.RoleCodes)
	if err != nil || fullName == "" || email == "" {
		return ManagedUserDTO{}, ErrInvalidUser
	}
	passwordHash, err := HashPassword(req.Password)
	if err != nil {
		return ManagedUserDTO{}, err
	}
	user, err := s.q.CreateUser(ctx, db.CreateUserParams{
		TenantID:     pgconv.UUID(actor.TenantID),
		FullName:     fullName,
		Email:        email,
		Phone:        pgconv.Text(phone),
		PasswordHash: passwordHash,
		Status:       "active",
	})
	if err != nil {
		return ManagedUserDTO{}, err
	}
	createdID := pgconv.FromUUID(user.ID)
	if err := s.replaceUserRoles(ctx, actor.TenantID, createdID, roleCodes); err != nil {
		return ManagedUserDTO{}, err
	}
	if err := s.replaceUserBranches(ctx, actor.TenantID, createdID, req.BranchIDs); err != nil {
		return ManagedUserDTO{}, err
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "user.create",
		ResourceType: "user",
		ResourceID:   createdID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return s.loadManagedUser(ctx, actor.TenantID, createdID)
}

func (s *Service) UpdateUser(ctx context.Context, actor AuthContext, targetUserID uuid.UUID, req UpdateUserRequest, meta RequestMeta) (ManagedUserDTO, error) {
	if !actor.IsSystemAdmin && !authz.Contains(actor.Permissions, authz.PermissionUserManage) {
		return ManagedUserDTO{}, ErrPermissionDenied
	}
	fullName := strings.TrimSpace(req.FullName)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if fullName == "" || email == "" || (status != "active" && status != "inactive") {
		return ManagedUserDTO{}, ErrInvalidUser
	}
	current, err := s.ensureManagedTarget(ctx, actor.TenantID, targetUserID)
	if err != nil {
		return ManagedUserDTO{}, err
	}
	if current.ID == actor.UserID.String() && status != "active" {
		return ManagedUserDTO{}, ErrInvalidUserAction
	}
	if current.Status == "active" && status != "active" && authz.Contains(current.Roles, authz.RoleAdmin) {
		if err := s.ensureAnotherActiveAdmin(ctx, actor.TenantID); err != nil {
			return ManagedUserDTO{}, err
		}
	}
	updatedRow, err := s.q.UpdateManagedUser(ctx, db.UpdateManagedUserParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(targetUserID),
		FullName: fullName,
		Email:    email,
		Phone:    pgconv.Text(phone),
	})
	if err != nil {
		return ManagedUserDTO{}, err
	}
	row := managedUserRowFromUpdate(updatedRow)
	if row.Status != status {
		statusRow, err := s.q.UpdateUserStatus(ctx, db.UpdateUserStatusParams{
			TenantID: pgconv.UUID(actor.TenantID),
			ID:       pgconv.UUID(targetUserID),
			Status:   status,
		})
		if err != nil {
			return ManagedUserDTO{}, err
		}
		row = managedUserRowFromStatus(statusRow)
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "user.update",
		ResourceType: "user",
		ResourceID:   targetUserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return s.managedUserDTO(ctx, row)
}

func (s *Service) ResetUserPassword(ctx context.Context, actor AuthContext, targetUserID uuid.UUID, req ResetUserPasswordRequest, meta RequestMeta) error {
	if !actor.IsSystemAdmin && !authz.Contains(actor.Permissions, authz.PermissionUserManage) {
		return ErrPermissionDenied
	}
	if _, err := s.ensureManagedTarget(ctx, actor.TenantID, targetUserID); err != nil {
		return err
	}
	passwordHash, err := HashPassword(req.Password)
	if err != nil {
		return err
	}
	if err := s.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           pgconv.UUID(targetUserID),
		PasswordHash: passwordHash,
	}); err != nil {
		return err
	}
	_ = s.q.RevokeUserRefreshTokens(ctx, pgconv.UUID(targetUserID))
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "user.reset_password",
		ResourceType: "user",
		ResourceID:   targetUserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return nil
}

func (s *Service) AssignRoles(ctx context.Context, actor AuthContext, targetUserID uuid.UUID, req AssignRolesRequest, meta RequestMeta) error {
	if !actor.IsSystemAdmin && !authz.Contains(actor.Permissions, authz.PermissionRoleManage) {
		return ErrPermissionDenied
	}
	current, err := s.ensureManagedTarget(ctx, actor.TenantID, targetUserID)
	if err != nil {
		return err
	}
	roleCodes, err := normalizeManagedRoleCodes(req.RoleCodes)
	if err != nil {
		return err
	}
	if targetUserID == actor.UserID && roleCodes[0] != authz.RoleAdmin {
		return ErrInvalidUserAction
	}
	if authz.Contains(current.Roles, authz.RoleAdmin) && roleCodes[0] != authz.RoleAdmin && current.Status == "active" {
		if err := s.ensureAnotherActiveAdmin(ctx, actor.TenantID); err != nil {
			return err
		}
	}
	if err := s.replaceUserRoles(ctx, actor.TenantID, targetUserID, roleCodes); err != nil {
		return err
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "user.assign_roles",
		ResourceType: "user",
		ResourceID:   targetUserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return nil
}

func (s *Service) AssignBranches(ctx context.Context, actor AuthContext, targetUserID uuid.UUID, req AssignBranchesRequest, meta RequestMeta) error {
	if !actor.IsSystemAdmin && !authz.Contains(actor.Permissions, authz.PermissionBranchManage) {
		return ErrPermissionDenied
	}
	if _, err := s.ensureManagedTarget(ctx, actor.TenantID, targetUserID); err != nil {
		return err
	}
	if err := s.replaceUserBranches(ctx, actor.TenantID, targetUserID, req.BranchIDs); err != nil {
		return err
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "user.assign_branches",
		ResourceType: "user",
		ResourceID:   targetUserID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return nil
}

func (s *Service) HasBranchAccess(ctx context.Context, authCtx AuthContext, branchID uuid.UUID) (bool, error) {
	if authCtx.IsSystemAdmin {
		return true, nil
	}
	return s.q.UserHasBranchAccess(ctx, db.UserHasBranchAccessParams{
		UserID:   pgconv.UUID(authCtx.UserID),
		TenantID: pgconv.UUID(authCtx.TenantID),
		ID:       pgconv.UUID(branchID),
	})
}

func (s *Service) issueTokens(ctx context.Context, authCtx AuthContext, familyID uuid.UUID, rotatedFrom uuid.UUID, meta RequestMeta) (TokenPair, error) {
	access, expiresIn, err := s.jwt.SignAccess(authCtx)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	if familyID == uuid.Nil {
		familyID = uuid.New()
	}
	expiresAt := time.Now().UTC().Add(s.jwt.RefreshTTL())
	_, err = s.q.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		TenantID:      pgconv.UUID(authCtx.TenantID),
		UserID:        pgconv.UUID(authCtx.UserID),
		TokenHash:     HashRefreshToken(refresh),
		ExpiresAt:     pgconv.Time(expiresAt),
		Jti:           uuid.NewString(),
		FamilyID:      pgconv.UUID(familyID),
		UserAgent:     pgtype.Text{String: meta.UserAgent, Valid: meta.UserAgent != ""},
		IpAddress:     pgconv.NetIP(meta.IPAddress),
		RotatedFromID: pgconv.UUIDPtr(rotatedFrom),
	})
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:     access,
		RefreshToken:    refresh,
		AccessExpiresIn: expiresIn,
		RefreshExpires:  expiresAt,
	}, nil
}

func (s *Service) loginResponse(authCtx AuthContext, pair TokenPair) LoginResponse {
	return LoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.AccessExpiresIn,
		User: UserDTO{
			ID:       authCtx.UserID.String(),
			FullName: authCtx.FullName,
			Email:    authCtx.Email,
			Phone:    authCtx.Phone,
		},
		Tenant: TenantDTO{
			ID:   authCtx.TenantID.String(),
			Code: authCtx.TenantCode,
			Name: authCtx.TenantName,
		},
		Branches:    authCtx.Branches,
		Roles:       authCtx.Roles,
		Permissions: authCtx.Permissions,
	}
}

func (s *Service) replaceUserRoles(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, roleCodes []string) error {
	if err := s.q.DeleteUserRoles(ctx, pgconv.UUID(userID)); err != nil {
		return err
	}
	for _, code := range roleCodes {
		roleID, err := s.q.GetRoleIDByCode(ctx, db.GetRoleIDByCodeParams{
			TenantID: pgconv.UUID(tenantID),
			Code:     code,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrPermissionDenied
			}
			return err
		}
		if err := s.q.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: pgconv.UUID(userID), RoleID: roleID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) replaceUserBranches(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, branchIDs []string) error {
	if err := s.q.DeleteUserBranches(ctx, pgconv.UUID(userID)); err != nil {
		return err
	}
	for _, rawID := range branchIDs {
		branchID, err := uuid.Parse(rawID)
		if err != nil {
			return ErrInvalidUser
		}
		ok, err := s.q.BranchBelongsToTenant(ctx, db.BranchBelongsToTenantParams{
			TenantID: pgconv.UUID(tenantID),
			ID:       pgconv.UUID(branchID),
		})
		if err != nil {
			return err
		}
		if !ok {
			return ErrPermissionDenied
		}
		if err := s.q.AssignBranchToUser(ctx, db.AssignBranchToUserParams{UserID: pgconv.UUID(userID), BranchID: pgconv.UUID(branchID)}); err != nil {
			return err
		}
	}
	return nil
}

func normalizeManagedRoleCodes(roleCodes []string) ([]string, error) {
	if len(roleCodes) != 1 {
		return nil, ErrInvalidUser
	}
	code := strings.ToUpper(strings.TrimSpace(roleCodes[0]))
	if _, ok := manageableRoleCodes[code]; !ok {
		return nil, ErrInvalidUser
	}
	return []string{code}, nil
}

func (s *Service) ensureManagedTarget(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID) (ManagedUserDTO, error) {
	user, err := s.loadManagedUser(ctx, tenantID, userID)
	if err != nil {
		return ManagedUserDTO{}, err
	}
	if !hasManageableRole(user.Roles) {
		return ManagedUserDTO{}, ErrPermissionDenied
	}
	return user, nil
}

func (s *Service) ensureAnotherActiveAdmin(ctx context.Context, tenantID uuid.UUID) error {
	count, err := s.q.CountActiveTenantUsersByRole(ctx, db.CountActiveTenantUsersByRoleParams{
		TenantID: pgconv.UUID(tenantID),
		Code:     authz.RoleAdmin,
	})
	if err != nil {
		return err
	}
	if count <= 1 {
		return ErrInvalidUserAction
	}
	return nil
}

func (s *Service) loadManagedUser(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID) (ManagedUserDTO, error) {
	row, err := s.q.GetTenantUserByID(ctx, db.GetTenantUserByIDParams{
		TenantID: pgconv.UUID(tenantID),
		ID:       pgconv.UUID(userID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ManagedUserDTO{}, ErrPermissionDenied
		}
		return ManagedUserDTO{}, err
	}
	return s.managedUserDTO(ctx, managedUserRowFromGet(row))
}

type managedUserRow struct {
	ID        pgtype.UUID
	TenantID  pgtype.UUID
	FullName  string
	Email     string
	Phone     pgtype.Text
	Status    string
	CreatedAt pgtype.Timestamptz
	UpdatedAt pgtype.Timestamptz
}

func managedUserRowFromList(row db.ListTenantUsersRow) managedUserRow {
	return managedUserRow{
		ID:        row.ID,
		TenantID:  row.TenantID,
		FullName:  row.FullName,
		Email:     row.Email,
		Phone:     row.Phone,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func managedUserRowFromGet(row db.GetTenantUserByIDRow) managedUserRow {
	return managedUserRow{
		ID:        row.ID,
		TenantID:  row.TenantID,
		FullName:  row.FullName,
		Email:     row.Email,
		Phone:     row.Phone,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func managedUserRowFromUpdate(row db.UpdateManagedUserRow) managedUserRow {
	return managedUserRow{
		ID:        row.ID,
		TenantID:  row.TenantID,
		FullName:  row.FullName,
		Email:     row.Email,
		Phone:     row.Phone,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func managedUserRowFromStatus(row db.UpdateUserStatusRow) managedUserRow {
	return managedUserRow{
		ID:        row.ID,
		TenantID:  row.TenantID,
		FullName:  row.FullName,
		Email:     row.Email,
		Phone:     row.Phone,
		Status:    row.Status,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func (s *Service) managedUserDTO(ctx context.Context, row managedUserRow) (ManagedUserDTO, error) {
	roles, err := s.q.ListUserRoleCodes(ctx, row.ID)
	if err != nil {
		return ManagedUserDTO{}, err
	}
	branches, err := s.q.ListUserBranches(ctx, db.ListUserBranchesParams{UserID: row.ID, TenantID: row.TenantID})
	if err != nil {
		return ManagedUserDTO{}, err
	}
	branchDTOs := make([]BranchDTO, 0, len(branches))
	for _, branch := range branches {
		branchDTOs = append(branchDTOs, BranchDTO{
			ID:   pgconv.FromUUID(branch.ID).String(),
			Code: branch.Code,
			Name: branch.Name,
		})
	}
	createdAt := ""
	if row.CreatedAt.Valid {
		createdAt = row.CreatedAt.Time.Format(time.RFC3339)
	}
	updatedAt := ""
	if row.UpdatedAt.Valid {
		updatedAt = row.UpdatedAt.Time.Format(time.RFC3339)
	}
	return ManagedUserDTO{
		ID:        pgconv.FromUUID(row.ID).String(),
		FullName:  row.FullName,
		Email:     row.Email,
		Phone:     row.Phone.String,
		Status:    row.Status,
		Roles:     roles,
		Branches:  branchDTOs,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func hasManageableRole(roles []string) bool {
	for _, role := range roles {
		if _, ok := manageableRoleCodes[strings.ToUpper(strings.TrimSpace(role))]; ok {
			return true
		}
	}
	return false
}
