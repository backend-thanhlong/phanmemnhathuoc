package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/config"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

var rolePermissions = map[string][]string{
	authz.RoleSuperAdmin: {
		authz.PermissionTenantManage, authz.PermissionBranchManage, authz.PermissionUserManage,
		authz.PermissionRoleManage, authz.PermissionAuditRead, authz.PermissionProductRead,
		authz.PermissionProductWrite, authz.PermissionInventoryRead, authz.PermissionInventoryWrite,
		authz.PermissionInventoryAdjust, authz.PermissionSaleCreate, authz.PermissionSaleCancel,
		authz.PermissionPrescriptionWrite, authz.PermissionFinanceRead, authz.PermissionFinanceWrite,
		authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RoleAdmin: {
		authz.PermissionBranchManage, authz.PermissionUserManage, authz.PermissionRoleManage,
		authz.PermissionAuditRead, authz.PermissionProductRead, authz.PermissionProductWrite,
		authz.PermissionInventoryRead, authz.PermissionInventoryWrite, authz.PermissionInventoryAdjust,
		authz.PermissionSaleCreate, authz.PermissionSaleCancel, authz.PermissionPrescriptionWrite,
		authz.PermissionFinanceRead, authz.PermissionFinanceWrite, authz.PermissionReportView,
		authz.PermissionChangePassword,
	},
	authz.RoleManager: {
		authz.PermissionProductRead, authz.PermissionProductWrite, authz.PermissionInventoryRead,
		authz.PermissionInventoryWrite, authz.PermissionSaleCreate, authz.PermissionSaleCancel,
		authz.PermissionPrescriptionWrite, authz.PermissionFinanceRead, authz.PermissionFinanceWrite,
		authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RoleSales: {
		authz.PermissionProductRead, authz.PermissionInventoryRead, authz.PermissionSaleCreate,
		authz.PermissionPrescriptionWrite, authz.PermissionChangePassword,
	},
	authz.RoleOwner: {
		authz.PermissionBranchManage, authz.PermissionUserManage, authz.PermissionRoleManage,
		authz.PermissionAuditRead, authz.PermissionProductRead, authz.PermissionProductWrite,
		authz.PermissionInventoryRead, authz.PermissionInventoryWrite, authz.PermissionInventoryAdjust,
		authz.PermissionSaleCreate, authz.PermissionSaleCancel, authz.PermissionPrescriptionWrite,
		authz.PermissionFinanceRead, authz.PermissionFinanceWrite, authz.PermissionReportView,
		authz.PermissionChangePassword,
	},
	authz.RoleBranchManager: {
		authz.PermissionProductRead, authz.PermissionInventoryRead, authz.PermissionInventoryWrite,
		authz.PermissionSaleCreate, authz.PermissionSaleCancel, authz.PermissionPrescriptionWrite,
		authz.PermissionFinanceRead, authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RolePharmacistInCharge: {
		authz.PermissionProductRead, authz.PermissionInventoryRead, authz.PermissionSaleCreate,
		authz.PermissionPrescriptionWrite, authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RoleCashier: {
		authz.PermissionProductRead, authz.PermissionInventoryRead, authz.PermissionSaleCreate,
		authz.PermissionChangePassword,
	},
	authz.RoleWarehouse: {
		authz.PermissionProductRead, authz.PermissionInventoryRead, authz.PermissionInventoryWrite,
		authz.PermissionInventoryAdjust, authz.PermissionChangePassword,
	},
	authz.RoleAccountant: {
		authz.PermissionFinanceRead, authz.PermissionFinanceWrite, authz.PermissionReportView,
		authz.PermissionChangePassword,
	},
}

var roleNames = map[string]string{
	authz.RoleSuperAdmin:         "Super Admin hệ thống",
	authz.RoleAdmin:              "Admin",
	authz.RoleManager:            "Quản lý",
	authz.RoleSales:              "Bán hàng",
	authz.RoleOwner:              "Chủ nhà thuốc",
	authz.RoleBranchManager:      "Quản lý chi nhánh",
	authz.RolePharmacistInCharge: "Dược sĩ phụ trách chuyên môn",
	authz.RoleCashier:            "Nhân viên bán hàng",
	authz.RoleWarehouse:          "Thủ kho",
	authz.RoleAccountant:         "Kế toán",
}

func main() {
	ctx := context.Background()
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database pool failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	q := db.New(pool)
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	if raw := os.Getenv("SEED_TENANT_ID"); raw != "" {
		tenantID = uuid.MustParse(raw)
	}

	roleIDs, err := seedRoles(ctx, q, tenantID)
	if err != nil {
		logger.Error("seed roles failed", "error", err)
		os.Exit(1)
	}

	email := os.Getenv("SEED_SUPER_ADMIN_EMAIL")
	password := os.Getenv("SEED_SUPER_ADMIN_PASSWORD")
	if email != "" && password != "" && tenantID.String() == "00000000-0000-0000-0000-000000000001" {
		if err := seedSuperAdmin(ctx, q, tenantID, roleIDs[authz.RoleSuperAdmin], email, password); err != nil {
			logger.Error("seed super admin failed", "error", err)
			os.Exit(1)
		}
	}

	logger.Info("seed completed", "tenant_id", tenantID.String())
}

func seedRoles(ctx context.Context, q *db.Queries, tenantID uuid.UUID) (map[string]pgtype.UUID, error) {
	roleIDs := map[string]pgtype.UUID{}
	for roleCode, permissions := range rolePermissions {
		roleID, err := q.UpsertRole(ctx, db.UpsertRoleParams{
			TenantID:    pgconv.UUID(tenantID),
			Name:        roleNames[roleCode],
			Code:        roleCode,
			Description: pgconv.Text(roleNames[roleCode]),
		})
		if err != nil {
			return nil, err
		}
		roleIDs[roleCode] = roleID
		for _, permissionCode := range permissions {
			permissionID, err := q.GetPermissionIDByCode(ctx, permissionCode)
			if err != nil {
				return nil, err
			}
			if err := q.AssignPermissionToRole(ctx, db.AssignPermissionToRoleParams{RoleID: roleID, PermissionID: permissionID}); err != nil {
				return nil, err
			}
		}
	}
	return roleIDs, nil
}

func seedSuperAdmin(ctx context.Context, q *db.Queries, tenantID uuid.UUID, roleID pgtype.UUID, email string, password string) error {
	existing, err := q.GetUserForLogin(ctx, email)
	if err == nil {
		return q.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: existing.ID, RoleID: roleID})
	}
	if err != pgx.ErrNoRows {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	user, err := q.CreateUser(ctx, db.CreateUserParams{
		TenantID:     pgconv.UUID(tenantID),
		FullName:     "System Administrator",
		Email:        email,
		Phone:        pgtype.Text{},
		PasswordHash: hash,
		Status:       "active",
	})
	if err != nil {
		return err
	}
	return q.AssignRoleToUser(ctx, db.AssignRoleToUserParams{UserID: user.ID, RoleID: roleID})
}
