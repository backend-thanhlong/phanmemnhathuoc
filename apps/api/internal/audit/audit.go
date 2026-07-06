package audit

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

type Writer struct {
	q *db.Queries
}

func NewWriter(q *db.Queries) *Writer {
	return &Writer{q: q}
}

type Entry struct {
	TenantID     uuid.UUID
	BranchID     uuid.UUID
	UserID       uuid.UUID
	Action       string
	ResourceType string
	ResourceID   uuid.UUID
	IPAddress    string
	UserAgent    string
	BeforeData   []byte
	AfterData    []byte
}

func (w *Writer) Write(ctx context.Context, entry Entry) {
	_ = w.q.CreateAuditLog(ctx, db.CreateAuditLogParams{
		TenantID:     pgconv.UUIDPtr(entry.TenantID),
		BranchID:     pgconv.UUIDPtr(entry.BranchID),
		UserID:       pgconv.UUIDPtr(entry.UserID),
		Action:       entry.Action,
		ResourceType: entry.ResourceType,
		ResourceID:   pgconv.UUIDPtr(entry.ResourceID),
		IpAddress:    pgconv.NetIP(entry.IPAddress),
		UserAgent:    pgtype.Text{String: entry.UserAgent, Valid: entry.UserAgent != ""},
		BeforeData:   entry.BeforeData,
		AfterData:    entry.AfterData,
	})
}
