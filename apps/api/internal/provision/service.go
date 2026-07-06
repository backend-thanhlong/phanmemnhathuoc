package provision

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"math/big"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

var (
	ErrInvalidRequest    = errors.New("invalid pharmacy request")
	ErrOwnerEmailExists  = errors.New("owner email already exists")
	ErrOwnerNotFound     = errors.New("owner not found")
	ErrTenantCodeExists  = errors.New("tenant code already exists")
	ErrPasswordGenerated = errors.New("temporary password generation failed")
)

type RequestMeta struct {
	IPAddress string
	UserAgent string
}

type Service struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func NewService(pool *pgxpool.Pool, queries *db.Queries) *Service {
	return &Service{pool: pool, q: queries}
}

func (s *Service) CreatePharmacy(ctx context.Context, actor auth.AuthContext, req CreatePharmacyRequest, meta RequestMeta) (CreatePharmacyResponse, error) {
	tenantName := strings.TrimSpace(req.TenantName)
	ownerName := strings.TrimSpace(req.OwnerFullName)
	ownerEmail := strings.TrimSpace(req.OwnerEmail)
	ownerPhone := strings.TrimSpace(req.OwnerPhone)
	branchName := strings.TrimSpace(req.BranchName)
	if branchName == "" {
		branchName = tenantName
	}
	if tenantName == "" || ownerName == "" || ownerEmail == "" {
		return CreatePharmacyResponse{}, ErrInvalidRequest
	}

	tenantCode, err := s.nextTenantCode(ctx, tenantName)
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	tempPassword, err := NewTemporaryPassword()
	if err != nil {
		return CreatePharmacyResponse{}, ErrPasswordGenerated
	}
	passwordHash, err := auth.HashPassword(tempPassword)
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	trialDays := req.TrialDays
	if trialDays <= 0 {
		trialDays = 14
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.q.WithTx(tx)
	tenant, err := qtx.CreateTenant(ctx, db.CreateTenantParams{Name: tenantName, Code: tenantCode})
	if err != nil {
		if isUniqueViolation(err) {
			return CreatePharmacyResponse{}, ErrTenantCodeExists
		}
		return CreatePharmacyResponse{}, err
	}
	tenantID := pgconv.FromUUID(tenant.ID)
	branchCode, err := nextBranchCode(ctx, qtx, tenantID, "MAIN")
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	branch, err := qtx.CreateBranch(ctx, db.CreateBranchParams{
		TenantID: pgconv.UUID(tenantID),
		Name:     branchName,
		Code:     branchCode,
		Phone:    pgconv.Text(strings.TrimSpace(req.BranchPhone)),
		Address:  pgconv.Text(strings.TrimSpace(req.BranchAddress)),
	})
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	roleIDs, err := seedTenantRoles(ctx, qtx, tenantID)
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	planID := pgtype.UUID{}
	if strings.TrimSpace(req.PlanID) != "" {
		parsedPlanID, err := uuid.Parse(strings.TrimSpace(req.PlanID))
		if err != nil {
			return CreatePharmacyResponse{}, ErrInvalidRequest
		}
		planID = pgconv.UUID(parsedPlanID)
	} else {
		plan, err := qtx.GetDefaultPlan(ctx)
		if err != nil {
			return CreatePharmacyResponse{}, err
		}
		planID = plan.ID
	}
	now := time.Now().UTC()
	subscription, err := qtx.CreateSubscription(ctx, db.CreateSubscriptionParams{
		TenantID:      pgconv.UUID(tenantID),
		PlanID:        planID,
		StartsAt:      pgtype.Date{Time: now, Valid: true},
		EndsAt:        pgtype.Date{Time: now.AddDate(0, 0, trialDays), Valid: true},
		Status:        "trial",
		PaymentStatus: "unpaid",
	})
	if err != nil {
		return CreatePharmacyResponse{}, err
	}
	owner, err := qtx.CreateUser(ctx, db.CreateUserParams{
		TenantID:     pgconv.UUID(tenantID),
		FullName:     ownerName,
		Email:        ownerEmail,
		Phone:        pgconv.Text(ownerPhone),
		PasswordHash: passwordHash,
		Status:       "active",
	})
	if err != nil {
		if isUniqueViolation(err) {
			return CreatePharmacyResponse{}, ErrOwnerEmailExists
		}
		return CreatePharmacyResponse{}, err
	}
	ownerID := pgconv.FromUUID(owner.ID)
	if err := qtx.AssignRoleToUser(ctx, db.AssignRoleToUserParams{
		UserID: owner.ID,
		RoleID: roleIDs[authz.RoleOwner],
	}); err != nil {
		return CreatePharmacyResponse{}, err
	}
	if err := qtx.AssignBranchToUser(ctx, db.AssignBranchToUserParams{
		UserID:   owner.ID,
		BranchID: branch.ID,
	}); err != nil {
		return CreatePharmacyResponse{}, err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "system.pharmacy.create",
		ResourceType: "tenant",
		ResourceID:   tenantID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	if err := tx.Commit(ctx); err != nil {
		return CreatePharmacyResponse{}, err
	}

	return CreatePharmacyResponse{
		Tenant: TenantDTO{
			ID:     tenantID.String(),
			Name:   tenant.Name,
			Code:   tenant.Code,
			Status: tenant.Status,
		},
		Branch: BranchDTO{
			ID:      pgconv.FromUUID(branch.ID).String(),
			Name:    branch.Name,
			Code:    branch.Code,
			Phone:   branch.Phone.String,
			Address: branch.Address.String,
		},
		Owner: OwnerDTO{
			ID:       ownerID.String(),
			FullName: owner.FullName,
			Email:    owner.Email,
			Phone:    owner.Phone.String,
		},
		Subscription:      subscriptionDTO(subscription),
		TemporaryPassword: tempPassword,
	}, nil
}

func (s *Service) Dashboard(ctx context.Context) (DashboardDTO, error) {
	row, err := s.q.GetSystemDashboard(ctx)
	if err != nil {
		return DashboardDTO{}, err
	}
	return DashboardDTO{
		TenantCount:               row.TenantCount,
		ActiveTenantCount:         row.ActiveTenantCount,
		BlockedTenantCount:        row.BlockedTenantCount,
		NewTenantCount:            row.NewTenantCount,
		BranchCount:               row.BranchCount,
		UserCount:                 row.UserCount,
		InvoiceCount:              row.InvoiceCount,
		GrossSales:                numericString(row.GrossSales),
		ExpiringSubscriptionCount: row.ExpiringSubscriptionCount,
		OpenTicketCount:           row.OpenTicketCount,
	}, nil
}

func (s *Service) ListPharmacies(ctx context.Context) ([]PharmacyDTO, error) {
	rows, err := s.q.ListPharmacies(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]PharmacyDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, PharmacyDTO{
			ID:                 pgconv.FromUUID(row.ID).String(),
			Name:               row.Name,
			Code:               row.Code,
			Status:             row.Status,
			CreatedAt:          timeString(row.CreatedAt),
			PlanName:           row.PlanName.String,
			SubscriptionStatus: row.SubscriptionStatus.String,
			PaymentStatus:      row.PaymentStatus.String,
			EndsAt:             dateString(row.EndsAt),
			BranchCount:        row.BranchCount,
			UserCount:          row.UserCount,
		})
	}
	return items, nil
}

func (s *Service) GetPharmacy(ctx context.Context, tenantID uuid.UUID) (PharmacyDetailDTO, error) {
	row, err := s.q.GetPharmacyDetail(ctx, pgconv.UUID(tenantID))
	if err != nil {
		return PharmacyDetailDTO{}, err
	}
	return PharmacyDetailDTO{
		ID:                 pgconv.FromUUID(row.ID).String(),
		Name:               row.Name,
		Code:               row.Code,
		Status:             row.Status,
		CreatedAt:          timeString(row.CreatedAt),
		PlanID:             pgconv.FromUUID(row.PlanID).String(),
		PlanName:           row.PlanName.String,
		SubscriptionID:     pgconv.FromUUID(row.SubscriptionID).String(),
		SubscriptionStatus: row.SubscriptionStatus.String,
		PaymentStatus:      row.PaymentStatus.String,
		StartsAt:           dateString(row.StartsAt),
		EndsAt:             dateString(row.EndsAt),
		BranchCount:        row.BranchCount,
		UserCount:          row.UserCount,
		InvoiceCount:       row.InvoiceCount,
		GrossSales:         numericString(row.GrossSales),
	}, nil
}

func (s *Service) UpdateTenantStatus(ctx context.Context, actor auth.AuthContext, tenantID uuid.UUID, status string, meta RequestMeta) (TenantDTO, error) {
	status = strings.TrimSpace(status)
	if status != "active" && status != "suspended" && status != "expired" {
		return TenantDTO{}, ErrInvalidRequest
	}
	tenant, err := s.q.UpdateTenantStatus(ctx, db.UpdateTenantStatusParams{ID: pgconv.UUID(tenantID), Status: status})
	if err != nil {
		return TenantDTO{}, err
	}
	audit.NewWriter(s.q).Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "system.pharmacy.update_status",
		ResourceType: "tenant",
		ResourceID:   tenantID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return TenantDTO{ID: tenantID.String(), Name: tenant.Name, Code: tenant.Code, Status: tenant.Status}, nil
}

func (s *Service) ResetOwnerPassword(ctx context.Context, actor auth.AuthContext, tenantID uuid.UUID, meta RequestMeta) (ResetOwnerPasswordResponse, error) {
	owner, err := s.q.GetTenantOwner(ctx, pgconv.UUID(tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ResetOwnerPasswordResponse{}, ErrOwnerNotFound
		}
		return ResetOwnerPasswordResponse{}, err
	}
	if owner.Status != "active" {
		return ResetOwnerPasswordResponse{}, ErrOwnerNotFound
	}
	tempPassword, err := NewTemporaryPassword()
	if err != nil {
		return ResetOwnerPasswordResponse{}, ErrPasswordGenerated
	}
	passwordHash, err := auth.HashPassword(tempPassword)
	if err != nil {
		return ResetOwnerPasswordResponse{}, err
	}
	if err := s.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           owner.ID,
		PasswordHash: passwordHash,
	}); err != nil {
		return ResetOwnerPasswordResponse{}, err
	}
	_ = s.q.RevokeUserRefreshTokens(ctx, owner.ID)
	ownerID := pgconv.FromUUID(owner.ID)
	audit.NewWriter(s.q).Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "system.pharmacy.reset_owner_password",
		ResourceType: "user",
		ResourceID:   ownerID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
	})
	return ResetOwnerPasswordResponse{
		Owner: OwnerDTO{
			ID:       ownerID.String(),
			FullName: owner.FullName,
			Email:    owner.Email,
			Phone:    owner.Phone.String,
		},
		TemporaryPassword: tempPassword,
	}, nil
}

func (s *Service) ListPlans(ctx context.Context) ([]PlanDTO, error) {
	rows, err := s.q.ListPlans(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]PlanDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, planDTO(row))
	}
	return items, nil
}

func (s *Service) CreatePlan(ctx context.Context, req UpsertPlanRequest) (PlanDTO, error) {
	code := SlugCode(req.Code)
	if code == "" {
		code = SlugCode(req.Name)
	}
	if code == "" || strings.TrimSpace(req.Name) == "" {
		return PlanDTO{}, ErrInvalidRequest
	}
	status := req.Status
	if status == "" {
		status = "active"
	}
	price, err := numericFromString(req.MonthlyPrice)
	if err != nil {
		return PlanDTO{}, ErrInvalidRequest
	}
	plan, err := s.q.CreatePlan(ctx, db.CreatePlanParams{
		Code:         code,
		Name:         strings.TrimSpace(req.Name),
		MonthlyPrice: price,
		MaxBranches:  positiveOrDefault(req.MaxBranches, 1),
		MaxUsers:     positiveOrDefault(req.MaxUsers, 3),
		Status:       status,
	})
	if err != nil {
		return PlanDTO{}, err
	}
	return planDTO(plan), nil
}

func (s *Service) UpdatePlan(ctx context.Context, id uuid.UUID, req UpsertPlanRequest) (PlanDTO, error) {
	status := req.Status
	if status == "" {
		status = "active"
	}
	price, err := numericFromString(req.MonthlyPrice)
	if err != nil || strings.TrimSpace(req.Name) == "" {
		return PlanDTO{}, ErrInvalidRequest
	}
	plan, err := s.q.UpdatePlan(ctx, db.UpdatePlanParams{
		ID:           pgconv.UUID(id),
		Name:         strings.TrimSpace(req.Name),
		MonthlyPrice: price,
		MaxBranches:  positiveOrDefault(req.MaxBranches, 1),
		MaxUsers:     positiveOrDefault(req.MaxUsers, 3),
		Status:       status,
	})
	if err != nil {
		return PlanDTO{}, err
	}
	return planDTO(plan), nil
}

func (s *Service) ListSubscriptions(ctx context.Context) ([]SubscriptionDTO, error) {
	rows, err := s.q.ListSubscriptions(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]SubscriptionDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, SubscriptionDTO{
			ID:            pgconv.FromUUID(row.ID).String(),
			TenantID:      pgconv.FromUUID(row.TenantID).String(),
			TenantName:    row.TenantName,
			PlanName:      row.PlanName,
			StartsAt:      dateString(row.StartsAt),
			EndsAt:        dateString(row.EndsAt),
			Status:        row.Status,
			PaymentStatus: row.PaymentStatus,
		})
	}
	return items, nil
}

func (s *Service) UpdateSubscription(ctx context.Context, id uuid.UUID, req UpdateSubscriptionRequest) (SubscriptionDTO, error) {
	planID, err := uuid.Parse(strings.TrimSpace(req.PlanID))
	if err != nil {
		return SubscriptionDTO{}, ErrInvalidRequest
	}
	startsAt, err := parseDate(req.StartsAt)
	if err != nil {
		return SubscriptionDTO{}, ErrInvalidRequest
	}
	endsAt, err := parseDate(req.EndsAt)
	if err != nil {
		return SubscriptionDTO{}, ErrInvalidRequest
	}
	row, err := s.q.UpdateSubscription(ctx, db.UpdateSubscriptionParams{
		ID:            pgconv.UUID(id),
		PlanID:        pgconv.UUID(planID),
		StartsAt:      startsAt,
		EndsAt:        endsAt,
		Status:        req.Status,
		PaymentStatus: req.PaymentStatus,
	})
	if err != nil {
		return SubscriptionDTO{}, err
	}
	return subscriptionDTO(row), nil
}

func (s *Service) ListTenantNotes(ctx context.Context, tenantID uuid.UUID) ([]TenantNoteDTO, error) {
	rows, err := s.q.ListTenantNotes(ctx, pgconv.UUID(tenantID))
	if err != nil {
		return nil, err
	}
	items := make([]TenantNoteDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, TenantNoteDTO{
			ID:        pgconv.FromUUID(row.ID).String(),
			TenantID:  pgconv.FromUUID(row.TenantID).String(),
			UserID:    pgconv.FromUUID(row.UserID).String(),
			Note:      row.Note,
			CreatedAt: timeString(row.CreatedAt),
		})
	}
	return items, nil
}

func (s *Service) CreateTenantNote(ctx context.Context, actor auth.AuthContext, tenantID uuid.UUID, req CreateTenantNoteRequest) (TenantNoteDTO, error) {
	note := strings.TrimSpace(req.Note)
	if note == "" {
		return TenantNoteDTO{}, ErrInvalidRequest
	}
	row, err := s.q.CreateTenantNote(ctx, db.CreateTenantNoteParams{TenantID: pgconv.UUID(tenantID), UserID: pgconv.UUID(actor.UserID), Note: note})
	if err != nil {
		return TenantNoteDTO{}, err
	}
	return TenantNoteDTO{ID: pgconv.FromUUID(row.ID).String(), TenantID: tenantID.String(), UserID: actor.UserID.String(), Note: row.Note, CreatedAt: timeString(row.CreatedAt)}, nil
}

func (s *Service) ListSupportTickets(ctx context.Context) ([]SupportTicketDTO, error) {
	rows, err := s.q.ListSupportTickets(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]SupportTicketDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, supportTicketDTO(row))
	}
	return items, nil
}

func (s *Service) CreateSupportTicket(ctx context.Context, actor auth.AuthContext, req CreateSupportTicketRequest) (SupportTicketDTO, error) {
	tenantID, err := uuid.Parse(strings.TrimSpace(req.TenantID))
	if err != nil || strings.TrimSpace(req.Title) == "" {
		return SupportTicketDTO{}, ErrInvalidRequest
	}
	priority := strings.TrimSpace(req.Priority)
	if priority == "" {
		priority = "normal"
	}
	row, err := s.q.CreateSupportTicket(ctx, db.CreateSupportTicketParams{
		TenantID:    pgconv.UUID(tenantID),
		CreatedBy:   pgconv.UUID(actor.UserID),
		Title:       strings.TrimSpace(req.Title),
		Description: pgconv.Text(strings.TrimSpace(req.Description)),
		Priority:    priority,
	})
	if err != nil {
		return SupportTicketDTO{}, err
	}
	return supportTicketDTO(row), nil
}

func (s *Service) nextTenantCode(ctx context.Context, name string) (string, error) {
	base := SlugCode(name)
	if base == "" {
		base = "PHARMACY"
	}
	for index := 0; index < 100; index++ {
		code := base
		if index > 0 {
			code = base + "-" + intSuffix(index+1)
		}
		exists, err := s.q.TenantCodeExists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", ErrTenantCodeExists
}

func nextBranchCode(ctx context.Context, q *db.Queries, tenantID uuid.UUID, base string) (string, error) {
	for index := 0; index < 100; index++ {
		code := base
		if index > 0 {
			code = base + "-" + intSuffix(index+1)
		}
		exists, err := q.BranchCodeExists(ctx, db.BranchCodeExistsParams{
			TenantID: pgconv.UUID(tenantID),
			Code:     code,
		})
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", ErrTenantCodeExists
}

func seedTenantRoles(ctx context.Context, q *db.Queries, tenantID uuid.UUID) (map[string]pgtype.UUID, error) {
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

func NewTemporaryPassword() (string, error) {
	bytes := make([]byte, 18)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "Nt!" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

func SlugCode(value string) string {
	value = foldVietnamese(strings.TrimSpace(value))
	var builder strings.Builder
	lastSep := false
	for _, r := range strings.ToUpper(value) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			lastSep = false
			continue
		}
		if !lastSep && builder.Len() > 0 {
			builder.WriteRune('_')
			lastSep = true
		}
	}
	return strings.Trim(builder.String(), "_")
}

func foldVietnamese(value string) string {
	replacer := strings.NewReplacer(
		"à", "a", "á", "a", "ạ", "a", "ả", "a", "ã", "a", "â", "a", "ầ", "a", "ấ", "a", "ậ", "a", "ẩ", "a", "ẫ", "a", "ă", "a", "ằ", "a", "ắ", "a", "ặ", "a", "ẳ", "a", "ẵ", "a",
		"è", "e", "é", "e", "ẹ", "e", "ẻ", "e", "ẽ", "e", "ê", "e", "ề", "e", "ế", "e", "ệ", "e", "ể", "e", "ễ", "e",
		"ì", "i", "í", "i", "ị", "i", "ỉ", "i", "ĩ", "i",
		"ò", "o", "ó", "o", "ọ", "o", "ỏ", "o", "õ", "o", "ô", "o", "ồ", "o", "ố", "o", "ộ", "o", "ổ", "o", "ỗ", "o", "ơ", "o", "ờ", "o", "ớ", "o", "ợ", "o", "ở", "o", "ỡ", "o",
		"ù", "u", "ú", "u", "ụ", "u", "ủ", "u", "ũ", "u", "ư", "u", "ừ", "u", "ứ", "u", "ự", "u", "ử", "u", "ữ", "u",
		"ỳ", "y", "ý", "y", "ỵ", "y", "ỷ", "y", "ỹ", "y",
		"đ", "d",
		"À", "A", "Á", "A", "Ạ", "A", "Ả", "A", "Ã", "A", "Â", "A", "Ầ", "A", "Ấ", "A", "Ậ", "A", "Ẩ", "A", "Ẫ", "A", "Ă", "A", "Ằ", "A", "Ắ", "A", "Ặ", "A", "Ẳ", "A", "Ẵ", "A",
		"È", "E", "É", "E", "Ẹ", "E", "Ẻ", "E", "Ẽ", "E", "Ê", "E", "Ề", "E", "Ế", "E", "Ệ", "E", "Ể", "E", "Ễ", "E",
		"Ì", "I", "Í", "I", "Ị", "I", "Ỉ", "I", "Ĩ", "I",
		"Ò", "O", "Ó", "O", "Ọ", "O", "Ỏ", "O", "Õ", "O", "Ô", "O", "Ồ", "O", "Ố", "O", "Ộ", "O", "Ổ", "O", "Ỗ", "O", "Ơ", "O", "Ờ", "O", "Ớ", "O", "Ợ", "O", "Ở", "O", "Ỡ", "O",
		"Ù", "U", "Ú", "U", "Ụ", "U", "Ủ", "U", "Ũ", "U", "Ư", "U", "Ừ", "U", "Ứ", "U", "Ự", "U", "Ử", "U", "Ữ", "U",
		"Ỳ", "Y", "Ý", "Y", "Ỵ", "Y", "Ỷ", "Y", "Ỹ", "Y",
		"Đ", "D",
	)
	return replacer.Replace(value)
}

func intSuffix(value int) string {
	const digits = "0123456789"
	if value == 0 {
		return "0"
	}
	var buf [20]byte
	index := len(buf)
	for value > 0 {
		index--
		buf[index] = digits[value%10]
		value /= 10
	}
	return string(buf[index:])
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func planDTO(row db.Plan) PlanDTO {
	return PlanDTO{
		ID:           pgconv.FromUUID(row.ID).String(),
		Code:         row.Code,
		Name:         row.Name,
		MonthlyPrice: numericString(row.MonthlyPrice),
		MaxBranches:  row.MaxBranches,
		MaxUsers:     row.MaxUsers,
		Status:       row.Status,
	}
}

func subscriptionDTO(row db.Subscription) SubscriptionDTO {
	return SubscriptionDTO{
		ID:            pgconv.FromUUID(row.ID).String(),
		TenantID:      pgconv.FromUUID(row.TenantID).String(),
		PlanID:        pgconv.FromUUID(row.PlanID).String(),
		StartsAt:      dateString(row.StartsAt),
		EndsAt:        dateString(row.EndsAt),
		Status:        row.Status,
		PaymentStatus: row.PaymentStatus,
	}
}

func supportTicketDTO(row db.SupportTicket) SupportTicketDTO {
	return SupportTicketDTO{
		ID:          pgconv.FromUUID(row.ID).String(),
		TenantID:    pgconv.FromUUID(row.TenantID).String(),
		Title:       row.Title,
		Description: row.Description.String,
		Priority:    row.Priority,
		Status:      row.Status,
		CreatedAt:   timeString(row.CreatedAt),
	}
}

func positiveOrDefault(value int32, fallback int32) int32 {
	if value <= 0 {
		return fallback
	}
	return value
}

func parseDate(value string) (pgtype.Date, error) {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return pgtype.Date{}, err
	}
	return pgtype.Date{Time: parsed, Valid: true}, nil
}

func dateString(value pgtype.Date) string {
	if !value.Valid {
		return ""
	}
	return value.Time.Format("2006-01-02")
}

func timeString(value pgtype.Timestamptz) string {
	if !value.Valid {
		return ""
	}
	return value.Time.UTC().Format("2006-01-02T15:04:05Z")
}

func numericFromString(value string) (pgtype.Numeric, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		value = "0"
	}
	negative := false
	if strings.HasPrefix(value, "-") {
		negative = true
		value = strings.TrimPrefix(value, "-")
	}
	parts := strings.SplitN(value, ".", 2)
	whole := parts[0]
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if len(fraction) > 2 {
		fraction = fraction[:2]
	}
	for len(fraction) < 2 {
		fraction += "0"
	}
	raw := strings.TrimLeft(whole+fraction, "0")
	if raw == "" {
		raw = "0"
	}
	cents := new(big.Int)
	if _, ok := cents.SetString(raw, 10); !ok {
		return pgtype.Numeric{}, ErrInvalidRequest
	}
	if negative {
		cents.Neg(cents)
	}
	return pgtype.Numeric{Int: cents, Exp: -2, Valid: true}, nil
}

func numericString(value pgtype.Numeric) string {
	if !value.Valid || value.Int == nil {
		return "0.00"
	}
	numerator := new(big.Int).Set(value.Int)
	denominator := big.NewInt(1)
	if value.Exp >= 0 {
		numerator.Mul(numerator, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(value.Exp)), nil))
	} else {
		denominator.Exp(big.NewInt(10), big.NewInt(int64(-value.Exp)), nil)
	}
	return new(big.Rat).SetFrac(numerator, denominator).FloatString(2)
}

var rolePermissions = map[string][]string{
	authz.RoleAdmin: {
		authz.PermissionBranchManage, authz.PermissionUserManage, authz.PermissionRoleManage,
		authz.PermissionAuditRead, authz.PermissionProductRead, authz.PermissionProductWrite,
		authz.PermissionProductsView, authz.PermissionProductsCreate, authz.PermissionProductsUpdate,
		authz.PermissionProductsDelete, authz.PermissionProductsStopSell, authz.PermissionProductsImport,
		authz.PermissionProductsExport, authz.PermissionProductsPrice, authz.PermissionProductsBarcode,
		authz.PermissionProductsUnit, authz.PermissionProductsLocation,
		authz.PermissionInventoryRead, authz.PermissionInventoryWrite, authz.PermissionInventoryAdjust,
		authz.PermissionSaleCreate, authz.PermissionSaleCancel, authz.PermissionPrescriptionWrite,
		authz.PermissionFinanceRead, authz.PermissionFinanceWrite, authz.PermissionReportView,
		authz.PermissionChangePassword,
	},
	authz.RoleManager: {
		authz.PermissionProductRead, authz.PermissionProductWrite, authz.PermissionInventoryRead,
		authz.PermissionProductsView, authz.PermissionProductsCreate, authz.PermissionProductsUpdate,
		authz.PermissionProductsStopSell, authz.PermissionProductsImport, authz.PermissionProductsExport,
		authz.PermissionProductsPrice, authz.PermissionProductsBarcode, authz.PermissionProductsUnit,
		authz.PermissionProductsLocation,
		authz.PermissionInventoryWrite, authz.PermissionSaleCreate, authz.PermissionSaleCancel,
		authz.PermissionPrescriptionWrite, authz.PermissionFinanceRead, authz.PermissionFinanceWrite,
		authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RoleSales: {
		authz.PermissionProductRead, authz.PermissionProductsView, authz.PermissionInventoryRead, authz.PermissionSaleCreate,
		authz.PermissionPrescriptionWrite, authz.PermissionChangePassword,
	},
	authz.RoleOwner: {
		authz.PermissionBranchManage, authz.PermissionUserManage, authz.PermissionRoleManage,
		authz.PermissionAuditRead, authz.PermissionProductRead, authz.PermissionProductWrite,
		authz.PermissionProductsView, authz.PermissionProductsCreate, authz.PermissionProductsUpdate,
		authz.PermissionProductsDelete, authz.PermissionProductsStopSell, authz.PermissionProductsImport,
		authz.PermissionProductsExport, authz.PermissionProductsPrice, authz.PermissionProductsBarcode,
		authz.PermissionProductsUnit, authz.PermissionProductsLocation,
		authz.PermissionInventoryRead, authz.PermissionInventoryWrite, authz.PermissionInventoryAdjust,
		authz.PermissionSaleCreate, authz.PermissionSaleCancel, authz.PermissionPrescriptionWrite,
		authz.PermissionFinanceRead, authz.PermissionFinanceWrite, authz.PermissionReportView,
		authz.PermissionChangePassword,
	},
	authz.RoleBranchManager: {
		authz.PermissionProductRead, authz.PermissionProductsView, authz.PermissionProductsUpdate,
		authz.PermissionProductsExport, authz.PermissionProductsLocation,
		authz.PermissionInventoryRead, authz.PermissionInventoryWrite,
		authz.PermissionSaleCreate, authz.PermissionSaleCancel, authz.PermissionPrescriptionWrite,
		authz.PermissionFinanceRead, authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RolePharmacistInCharge: {
		authz.PermissionProductRead, authz.PermissionProductsView, authz.PermissionProductsExport,
		authz.PermissionInventoryRead, authz.PermissionSaleCreate,
		authz.PermissionPrescriptionWrite, authz.PermissionReportView, authz.PermissionChangePassword,
	},
	authz.RoleCashier: {
		authz.PermissionProductRead, authz.PermissionProductsView, authz.PermissionInventoryRead, authz.PermissionSaleCreate,
		authz.PermissionChangePassword,
	},
	authz.RoleWarehouse: {
		authz.PermissionProductRead, authz.PermissionProductsView, authz.PermissionProductsUnit,
		authz.PermissionProductsBarcode, authz.PermissionProductsLocation,
		authz.PermissionInventoryRead, authz.PermissionInventoryWrite,
		authz.PermissionInventoryAdjust, authz.PermissionChangePassword,
	},
	authz.RoleAccountant: {
		authz.PermissionFinanceRead, authz.PermissionFinanceWrite, authz.PermissionReportView,
		authz.PermissionChangePassword,
	},
}

var roleNames = map[string]string{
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
