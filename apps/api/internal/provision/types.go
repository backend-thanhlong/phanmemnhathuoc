package provision

type CreatePharmacyRequest struct {
	TenantName    string `json:"tenant_name" binding:"required"`
	OwnerFullName string `json:"owner_full_name" binding:"required"`
	OwnerEmail    string `json:"owner_email" binding:"required,email"`
	OwnerPhone    string `json:"owner_phone"`
	BranchName    string `json:"branch_name"`
	BranchPhone   string `json:"branch_phone"`
	BranchAddress string `json:"branch_address"`
	PlanID        string `json:"plan_id"`
	TrialDays     int    `json:"trial_days"`
}

type TenantDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

type BranchDTO struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Code    string `json:"code"`
	Phone   string `json:"phone,omitempty"`
	Address string `json:"address,omitempty"`
}

type OwnerDTO struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone,omitempty"`
}

type PharmacyDTO struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Code               string `json:"code"`
	Status             string `json:"status"`
	CreatedAt          string `json:"created_at"`
	PlanName           string `json:"plan_name"`
	SubscriptionStatus string `json:"subscription_status"`
	PaymentStatus      string `json:"payment_status"`
	EndsAt             string `json:"ends_at"`
	BranchCount        int32  `json:"branch_count"`
	UserCount          int32  `json:"user_count"`
}

type CreatePharmacyResponse struct {
	Tenant            TenantDTO       `json:"tenant"`
	Branch            BranchDTO       `json:"branch"`
	Owner             OwnerDTO        `json:"owner"`
	Subscription      SubscriptionDTO `json:"subscription"`
	TemporaryPassword string          `json:"temporary_password"`
}

type ResetOwnerPasswordResponse struct {
	Owner             OwnerDTO `json:"owner"`
	TemporaryPassword string   `json:"temporary_password"`
}

type DashboardDTO struct {
	TenantCount               int32  `json:"tenant_count"`
	ActiveTenantCount         int32  `json:"active_tenant_count"`
	BlockedTenantCount        int32  `json:"blocked_tenant_count"`
	NewTenantCount            int32  `json:"new_tenant_count"`
	BranchCount               int32  `json:"branch_count"`
	UserCount                 int32  `json:"user_count"`
	InvoiceCount              int32  `json:"invoice_count"`
	GrossSales                string `json:"gross_sales"`
	ExpiringSubscriptionCount int32  `json:"expiring_subscription_count"`
	OpenTicketCount           int32  `json:"open_ticket_count"`
}

type PlanDTO struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	MonthlyPrice string `json:"monthly_price"`
	MaxBranches  int32  `json:"max_branches"`
	MaxUsers     int32  `json:"max_users"`
	Status       string `json:"status"`
}

type UpsertPlanRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name" binding:"required"`
	MonthlyPrice string `json:"monthly_price"`
	MaxBranches  int32  `json:"max_branches"`
	MaxUsers     int32  `json:"max_users"`
	Status       string `json:"status"`
}

type SubscriptionDTO struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	TenantName    string `json:"tenant_name,omitempty"`
	PlanID        string `json:"plan_id,omitempty"`
	PlanName      string `json:"plan_name,omitempty"`
	StartsAt      string `json:"starts_at"`
	EndsAt        string `json:"ends_at"`
	Status        string `json:"status"`
	PaymentStatus string `json:"payment_status"`
}

type UpdateSubscriptionRequest struct {
	PlanID        string `json:"plan_id" binding:"required"`
	StartsAt      string `json:"starts_at" binding:"required"`
	EndsAt        string `json:"ends_at" binding:"required"`
	Status        string `json:"status" binding:"required"`
	PaymentStatus string `json:"payment_status" binding:"required"`
}

type PharmacyDetailDTO struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Code               string `json:"code"`
	Status             string `json:"status"`
	CreatedAt          string `json:"created_at"`
	PlanID             string `json:"plan_id"`
	PlanName           string `json:"plan_name"`
	SubscriptionID     string `json:"subscription_id"`
	SubscriptionStatus string `json:"subscription_status"`
	PaymentStatus      string `json:"payment_status"`
	StartsAt           string `json:"starts_at"`
	EndsAt             string `json:"ends_at"`
	BranchCount        int32  `json:"branch_count"`
	UserCount          int32  `json:"user_count"`
	InvoiceCount       int32  `json:"invoice_count"`
	GrossSales         string `json:"gross_sales"`
}

type UpdateTenantStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type TenantNoteDTO struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	UserID    string `json:"user_id"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

type CreateTenantNoteRequest struct {
	Note string `json:"note" binding:"required"`
}

type SupportTicketDTO struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type CreateSupportTicketRequest struct {
	TenantID    string `json:"tenant_id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}
