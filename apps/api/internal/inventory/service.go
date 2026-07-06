package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

var (
	ErrInvalidSupplier    = errors.New("invalid supplier")
	ErrSupplierNotFound   = errors.New("supplier not found")
	ErrSupplierDuplicated = errors.New("supplier duplicated")
	ErrInvalidPurchase    = errors.New("invalid purchase")
	ErrPurchaseNotFound   = errors.New("purchase not found")
	ErrPurchaseStatus     = errors.New("invalid purchase status")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrBranchAccessDenied = errors.New("branch access denied")
	ErrPermissionDenied   = errors.New("permission denied")
)

type Service struct {
	pool   *pgxpool.Pool
	q      *db.Queries
	audits *audit.Writer
}

func NewService(pool *pgxpool.Pool, queries *db.Queries, auditWriter *audit.Writer) *Service {
	return &Service{pool: pool, q: queries, audits: auditWriter}
}

func (s *Service) ListSuppliers(ctx context.Context, actor auth.AuthContext, search string, page, pageSize int32) (SupplierListResponse, error) {
	page, pageSize = normalizePage(page, pageSize)
	params := db.ListSuppliersParams{
		TenantID:    pgconv.UUID(actor.TenantID),
		Search:      strings.TrimSpace(search),
		OffsetCount: (page - 1) * pageSize,
		LimitCount:  pageSize,
	}
	rows, err := s.q.ListSuppliers(ctx, params)
	if err != nil {
		return SupplierListResponse{}, err
	}
	total, err := s.q.CountSuppliers(ctx, db.CountSuppliersParams{TenantID: params.TenantID, Search: params.Search})
	if err != nil {
		return SupplierListResponse{}, err
	}
	items := make([]SupplierDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, supplierListDTO(row))
	}
	return SupplierListResponse{Data: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages(total, pageSize)}, nil
}

func (s *Service) GetSupplier(ctx context.Context, actor auth.AuthContext, id uuid.UUID) (SupplierDTO, error) {
	row, err := s.q.GetSupplier(ctx, db.GetSupplierParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SupplierDTO{}, ErrSupplierNotFound
		}
		return SupplierDTO{}, err
	}
	return supplierDetailDTO(row), nil
}

func (s *Service) CreateSupplier(ctx context.Context, actor auth.AuthContext, req SupplierRequest, meta RequestMeta) (SupplierDTO, error) {
	normalized, err := normalizeSupplier(req)
	if err != nil {
		return SupplierDTO{}, err
	}
	exists, err := s.q.SupplierCodeExists(ctx, db.SupplierCodeExistsParams{TenantID: pgconv.UUID(actor.TenantID), Code: normalized.Code})
	if err != nil {
		return SupplierDTO{}, err
	}
	if exists {
		return SupplierDTO{}, ErrSupplierDuplicated
	}
	row, err := s.q.CreateSupplier(ctx, db.CreateSupplierParams{
		TenantID:    pgconv.UUID(actor.TenantID),
		Code:        normalized.Code,
		Name:        normalized.Name,
		TaxCode:     pgconv.Text(normalized.TaxCode),
		Address:     pgconv.Text(normalized.Address),
		Phone:       pgconv.Text(normalized.Phone),
		Email:       pgconv.Text(normalized.Email),
		ContactName: pgconv.Text(normalized.ContactName),
		Note:        pgconv.Text(normalized.Note),
		Status:      normalized.Status,
		CreatedBy:   pgconv.UUID(actor.UserID),
		UpdatedBy:   pgconv.UUID(actor.UserID),
	})
	if err != nil {
		return SupplierDTO{}, mapDBError(err)
	}
	dto := supplierDTO(row)
	s.audits.Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "suppliers.create", ResourceType: "supplier", ResourceID: pgconv.FromUUID(row.ID), IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(dto)})
	return dto, nil
}

func (s *Service) UpdateSupplier(ctx context.Context, actor auth.AuthContext, id uuid.UUID, req SupplierRequest, meta RequestMeta) (SupplierDTO, error) {
	normalized, err := normalizeSupplier(req)
	if err != nil {
		return SupplierDTO{}, err
	}
	before, err := s.GetSupplier(ctx, actor, id)
	if err != nil {
		return SupplierDTO{}, err
	}
	exists, err := s.q.SupplierCodeExists(ctx, db.SupplierCodeExistsParams{TenantID: pgconv.UUID(actor.TenantID), Code: normalized.Code, ExcludeID: pgconv.UUID(id)})
	if err != nil {
		return SupplierDTO{}, err
	}
	if exists {
		return SupplierDTO{}, ErrSupplierDuplicated
	}
	row, err := s.q.UpdateSupplier(ctx, db.UpdateSupplierParams{
		TenantID:    pgconv.UUID(actor.TenantID),
		ID:          pgconv.UUID(id),
		Code:        normalized.Code,
		Name:        normalized.Name,
		TaxCode:     pgconv.Text(normalized.TaxCode),
		Address:     pgconv.Text(normalized.Address),
		Phone:       pgconv.Text(normalized.Phone),
		Email:       pgconv.Text(normalized.Email),
		ContactName: pgconv.Text(normalized.ContactName),
		Note:        pgconv.Text(normalized.Note),
		Status:      normalized.Status,
		UpdatedBy:   pgconv.UUID(actor.UserID),
	})
	if err != nil {
		return SupplierDTO{}, mapDBError(err)
	}
	dto := supplierDTO(row)
	s.audits.Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "suppliers.update", ResourceType: "supplier", ResourceID: id, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, BeforeData: mustJSON(before), AfterData: mustJSON(dto)})
	return dto, nil
}

func (s *Service) DeleteSupplier(ctx context.Context, actor auth.AuthContext, id uuid.UUID, meta RequestMeta) error {
	before, err := s.GetSupplier(ctx, actor, id)
	if err != nil {
		return err
	}
	row, err := s.q.SoftDeleteSupplier(ctx, db.SoftDeleteSupplierParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id), DeletedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return mapDBError(err)
	}
	s.audits.Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "suppliers.delete", ResourceType: "supplier", ResourceID: id, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, BeforeData: mustJSON(before), AfterData: mustJSON(supplierDTO(row))})
	return nil
}

func (s *Service) ListPurchaseReceipts(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID, search, status string, page, pageSize int32) (PurchaseReceiptListResponse, error) {
	page, pageSize = normalizePage(page, pageSize)
	branchParam := pgtype.UUID{}
	if branchID != uuid.Nil {
		if !hasBranchAccess(actor, branchID) {
			return PurchaseReceiptListResponse{}, ErrBranchAccessDenied
		}
		branchParam = pgconv.UUID(branchID)
	}
	params := db.ListPurchaseReceiptsParams{
		TenantID:    pgconv.UUID(actor.TenantID),
		BranchID:    branchParam,
		Status:      strings.TrimSpace(status),
		Search:      strings.TrimSpace(search),
		OffsetCount: (page - 1) * pageSize,
		LimitCount:  pageSize,
	}
	rows, err := s.q.ListPurchaseReceipts(ctx, params)
	if err != nil {
		return PurchaseReceiptListResponse{}, err
	}
	total, err := s.q.CountPurchaseReceipts(ctx, db.CountPurchaseReceiptsParams{TenantID: params.TenantID, BranchID: params.BranchID, Status: params.Status, Search: params.Search})
	if err != nil {
		return PurchaseReceiptListResponse{}, err
	}
	items := make([]PurchaseReceiptDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, purchaseListDTO(row))
	}
	return PurchaseReceiptListResponse{Data: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages(total, pageSize)}, nil
}

func (s *Service) GetPurchaseReceipt(ctx context.Context, actor auth.AuthContext, id uuid.UUID) (PurchaseReceiptDTO, error) {
	row, err := s.q.GetPurchaseReceipt(ctx, db.GetPurchaseReceiptParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PurchaseReceiptDTO{}, ErrPurchaseNotFound
		}
		return PurchaseReceiptDTO{}, err
	}
	if !hasBranchAccess(actor, pgconv.FromUUID(row.BranchID)) {
		return PurchaseReceiptDTO{}, ErrBranchAccessDenied
	}
	items, err := s.q.ListPurchaseReceiptItems(ctx, db.ListPurchaseReceiptItemsParams{TenantID: pgconv.UUID(actor.TenantID), PurchaseReceiptID: pgconv.UUID(id)})
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	dto := purchaseDetailDTO(row)
	dto.Items = make([]PurchaseReceiptItemDTO, 0, len(items))
	for _, item := range items {
		dto.Items = append(dto.Items, purchaseItemDTO(item))
	}
	return dto, nil
}

func (s *Service) CreatePurchaseReceipt(ctx context.Context, actor auth.AuthContext, req PurchaseReceiptRequest, meta RequestMeta) (PurchaseReceiptDTO, error) {
	return s.savePurchaseReceipt(ctx, actor, uuid.Nil, req, meta)
}

func (s *Service) UpdatePurchaseReceipt(ctx context.Context, actor auth.AuthContext, id uuid.UUID, req PurchaseReceiptRequest, meta RequestMeta) (PurchaseReceiptDTO, error) {
	return s.savePurchaseReceipt(ctx, actor, id, req, meta)
}

func (s *Service) savePurchaseReceipt(ctx context.Context, actor auth.AuthContext, id uuid.UUID, req PurchaseReceiptRequest, meta RequestMeta) (PurchaseReceiptDTO, error) {
	n, err := s.normalizePurchase(ctx, actor, req)
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)

	var receipt db.PurchaseReceipt
	if id == uuid.Nil {
		receipt, err = qtx.CreatePurchaseReceipt(ctx, db.CreatePurchaseReceiptParams{
			TenantID:        pgconv.UUID(actor.TenantID),
			BranchID:        pgconv.UUID(n.BranchID),
			SupplierID:      pgconv.UUID(n.SupplierID),
			PurchaseOrderID: pgconv.UUIDPtr(n.PurchaseOrderID),
			ReceiptNo:       n.ReceiptNo,
			DocumentNo:      pgconv.Text(n.DocumentNo),
			InvoiceNo:       pgconv.Text(n.InvoiceNo),
			ReceivedAt:      pgconv.Time(n.ReceivedAt),
			ReceivedBy:      pgconv.UUID(actor.UserID),
			Note:            pgconv.Text(n.Note),
			Subtotal:        n.Subtotal,
			TaxAmount:       n.TaxAmount,
			DiscountAmount:  n.DiscountAmount,
			TotalAmount:     n.TotalAmount,
			CreatedBy:       pgconv.UUID(actor.UserID),
			UpdatedBy:       pgconv.UUID(actor.UserID),
		})
	} else {
		receipt, err = qtx.UpdatePurchaseReceiptDraft(ctx, db.UpdatePurchaseReceiptDraftParams{
			TenantID:        pgconv.UUID(actor.TenantID),
			ID:              pgconv.UUID(id),
			SupplierID:      pgconv.UUID(n.SupplierID),
			PurchaseOrderID: pgconv.UUIDPtr(n.PurchaseOrderID),
			DocumentNo:      pgconv.Text(n.DocumentNo),
			InvoiceNo:       pgconv.Text(n.InvoiceNo),
			ReceivedAt:      pgconv.Time(n.ReceivedAt),
			ReceivedBy:      pgconv.UUID(actor.UserID),
			Note:            pgconv.Text(n.Note),
			Subtotal:        n.Subtotal,
			TaxAmount:       n.TaxAmount,
			DiscountAmount:  n.DiscountAmount,
			TotalAmount:     n.TotalAmount,
			UpdatedBy:       pgconv.UUID(actor.UserID),
		})
	}
	if err != nil {
		return PurchaseReceiptDTO{}, mapDBError(err)
	}
	receiptID := pgconv.FromUUID(receipt.ID)
	if err := qtx.DeletePurchaseReceiptItems(ctx, db.DeletePurchaseReceiptItemsParams{TenantID: pgconv.UUID(actor.TenantID), PurchaseReceiptID: pgconv.UUID(receiptID)}); err != nil {
		return PurchaseReceiptDTO{}, err
	}
	for _, item := range n.Items {
		lot, err := qtx.UpsertInventoryLotForPurchase(ctx, db.UpsertInventoryLotForPurchaseParams{
			TenantID:              pgconv.UUID(actor.TenantID),
			BranchID:              pgconv.UUID(n.BranchID),
			ProductID:             pgconv.UUID(item.ProductID),
			LotNumber:             item.LotNumber,
			ExpiryDate:            pgtype.Date{Time: item.ExpiryDate, Valid: true},
			PurchasePrice:         item.UnitPrice,
			PurchaseReceiptID:     pgconv.UUID(receiptID),
			PurchaseReceiptItemID: pgtype.UUID{},
		})
		if err != nil {
			return PurchaseReceiptDTO{}, mapDBError(err)
		}
		if _, err := qtx.CreatePurchaseReceiptItem(ctx, db.CreatePurchaseReceiptItemParams{
			TenantID:          pgconv.UUID(actor.TenantID),
			PurchaseReceiptID: pgconv.UUID(receiptID),
			ProductID:         pgconv.UUID(item.ProductID),
			ProductUnitID:     pgconv.UUID(item.ProductUnitID),
			InventoryLotID:    lot.ID,
			Quantity:          item.Quantity,
			FactorToBase:      item.FactorToBase,
			BaseQuantity:      item.BaseQuantity,
			UnitPrice:         item.UnitPrice,
			LineTotal:         item.LineTotal,
			LotNumber:         pgconv.Text(item.LotNumber),
			ExpiryDate:        pgtype.Date{Time: item.ExpiryDate, Valid: true},
			UnitName:          pgconv.Text(item.UnitName),
			TaxRate:           item.TaxRate,
			TaxAmount:         item.TaxAmount,
			DiscountAmount:    item.DiscountAmount,
			Note:              pgconv.Text(item.Note),
		}); err != nil {
			return PurchaseReceiptDTO{}, mapDBError(err)
		}
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: n.BranchID, UserID: actor.UserID, Action: "purchases.save", ResourceType: "purchase_receipt", ResourceID: receiptID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(map[string]any{"id": receiptID, "status": receipt.Status})})
	if err := tx.Commit(ctx); err != nil {
		return PurchaseReceiptDTO{}, err
	}
	return s.GetPurchaseReceipt(ctx, actor, receiptID)
}

func (s *Service) ConfirmPurchaseReceipt(ctx context.Context, actor auth.AuthContext, id uuid.UUID, meta RequestMeta) (PurchaseReceiptDTO, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	receipt, err := qtx.GetPurchaseReceiptForUpdate(ctx, db.GetPurchaseReceiptForUpdateParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id)})
	if err != nil {
		return PurchaseReceiptDTO{}, mapPurchaseNotFound(err)
	}
	branchID := pgconv.FromUUID(receipt.BranchID)
	if !hasBranchAccess(actor, branchID) {
		return PurchaseReceiptDTO{}, ErrBranchAccessDenied
	}
	if receipt.Status != "draft" {
		return PurchaseReceiptDTO{}, ErrPurchaseStatus
	}
	items, err := qtx.ListPurchaseReceiptItems(ctx, db.ListPurchaseReceiptItemsParams{TenantID: pgconv.UUID(actor.TenantID), PurchaseReceiptID: pgconv.UUID(id)})
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	if len(items) == 0 {
		return PurchaseReceiptDTO{}, ErrInvalidPurchase
	}
	for _, item := range items {
		before := numericFromInt(0)
		balance, err := qtx.GetInventoryBalanceForUpdate(ctx, db.GetInventoryBalanceForUpdateParams{
			TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, ProductID: item.ProductID, InventoryLotID: item.InventoryLotID,
		})
		if err == nil {
			before = balance.QuantityBase
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return PurchaseReceiptDTO{}, err
		}
		after := addNumeric(before, item.BaseQuantity)
		if _, err := qtx.AddInventoryLotQuantity(ctx, db.AddInventoryLotQuantityParams{TenantID: pgconv.UUID(actor.TenantID), ID: item.InventoryLotID, QuantityBase: item.BaseQuantity}); err != nil {
			return PurchaseReceiptDTO{}, mapDBError(err)
		}
		if _, err := qtx.UpsertInventoryBalanceDelta(ctx, db.UpsertInventoryBalanceDeltaParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, ProductID: item.ProductID, InventoryLotID: item.InventoryLotID, DeltaQuantityBase: item.BaseQuantity}); err != nil {
			return PurchaseReceiptDTO{}, err
		}
		if _, err := qtx.InsertInventoryMovement(ctx, db.InsertInventoryMovementParams{
			TenantID:           pgconv.UUID(actor.TenantID),
			BranchID:           receipt.BranchID,
			ProductID:          item.ProductID,
			ProductUnitID:      item.ProductUnitID,
			InventoryLotID:     item.InventoryLotID,
			MovementNo:         pgconv.Text("MV-" + time.Now().UTC().Format("20060102150405")),
			MovementType:       "in",
			SourceType:         "purchase_receipt",
			SourceID:           pgconv.UUID(id),
			QuantityBase:       item.BaseQuantity,
			BeforeQuantityBase: before,
			AfterQuantityBase:  after,
			UnitPrice:          item.UnitPrice,
			Note:               pgconv.Text("purchase confirm"),
			CreatedBy:          pgconv.UUID(actor.UserID),
		}); err != nil {
			return PurchaseReceiptDTO{}, err
		}
	}
	confirmed, err := qtx.ConfirmPurchaseReceipt(ctx, db.ConfirmPurchaseReceiptParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id), ConfirmedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return PurchaseReceiptDTO{}, mapDBError(err)
	}
	if _, err := qtx.InsertSupplierDebtEntry(ctx, db.InsertSupplierDebtEntryParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, SupplierID: receipt.SupplierID, SourceType: "purchase_receipt", SourceID: pgconv.UUID(id), Direction: "increase", Amount: receipt.TotalAmount, CreatedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return PurchaseReceiptDTO{}, err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: branchID, UserID: actor.UserID, Action: "purchases.confirm", ResourceType: "purchase_receipt", ResourceID: id, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(purchaseDTO(confirmed))})
	if err := tx.Commit(ctx); err != nil {
		return PurchaseReceiptDTO{}, err
	}
	return s.GetPurchaseReceipt(ctx, actor, id)
}

func (s *Service) CancelPurchaseReceipt(ctx context.Context, actor auth.AuthContext, id uuid.UUID, reason string, meta RequestMeta) (PurchaseReceiptDTO, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	receipt, err := qtx.GetPurchaseReceiptForUpdate(ctx, db.GetPurchaseReceiptForUpdateParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id)})
	if err != nil {
		return PurchaseReceiptDTO{}, mapPurchaseNotFound(err)
	}
	branchID := pgconv.FromUUID(receipt.BranchID)
	if !hasBranchAccess(actor, branchID) {
		return PurchaseReceiptDTO{}, ErrBranchAccessDenied
	}
	if receipt.Status != "confirmed" {
		return PurchaseReceiptDTO{}, ErrPurchaseStatus
	}
	items, err := qtx.ListPurchaseReceiptItems(ctx, db.ListPurchaseReceiptItemsParams{TenantID: pgconv.UUID(actor.TenantID), PurchaseReceiptID: pgconv.UUID(id)})
	if err != nil {
		return PurchaseReceiptDTO{}, err
	}
	for _, item := range items {
		balance, err := qtx.GetInventoryBalanceForUpdate(ctx, db.GetInventoryBalanceForUpdateParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, ProductID: item.ProductID, InventoryLotID: item.InventoryLotID})
		if err != nil {
			return PurchaseReceiptDTO{}, ErrInsufficientStock
		}
		if compareNumeric(balance.QuantityBase, item.BaseQuantity) < 0 {
			return PurchaseReceiptDTO{}, ErrInsufficientStock
		}
		before := balance.QuantityBase
		after := subtractNumeric(before, item.BaseQuantity)
		if _, err := qtx.SubtractInventoryLotQuantity(ctx, db.SubtractInventoryLotQuantityParams{TenantID: pgconv.UUID(actor.TenantID), ID: item.InventoryLotID, QuantityBase: item.BaseQuantity}); err != nil {
			return PurchaseReceiptDTO{}, ErrInsufficientStock
		}
		negative := negateNumeric(item.BaseQuantity)
		if _, err := qtx.UpsertInventoryBalanceDelta(ctx, db.UpsertInventoryBalanceDeltaParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, ProductID: item.ProductID, InventoryLotID: item.InventoryLotID, DeltaQuantityBase: negative}); err != nil {
			return PurchaseReceiptDTO{}, err
		}
		if _, err := qtx.InsertInventoryMovement(ctx, db.InsertInventoryMovementParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, ProductID: item.ProductID, ProductUnitID: item.ProductUnitID, InventoryLotID: item.InventoryLotID, MovementType: "reversal", SourceType: "purchase_cancel", SourceID: pgconv.UUID(id), QuantityBase: negative, BeforeQuantityBase: before, AfterQuantityBase: after, UnitPrice: item.UnitPrice, Note: pgconv.Text(reason), CreatedBy: pgconv.UUID(actor.UserID)}); err != nil {
			return PurchaseReceiptDTO{}, err
		}
	}
	canceled, err := qtx.CancelPurchaseReceipt(ctx, db.CancelPurchaseReceiptParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(id), CanceledBy: pgconv.UUID(actor.UserID), CancelReason: pgconv.Text(reason)})
	if err != nil {
		return PurchaseReceiptDTO{}, mapDBError(err)
	}
	if _, err := qtx.InsertSupplierDebtEntry(ctx, db.InsertSupplierDebtEntryParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: receipt.BranchID, SupplierID: receipt.SupplierID, SourceType: "purchase_cancel", SourceID: pgconv.UUID(id), Direction: "decrease", Amount: receipt.TotalAmount, CreatedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return PurchaseReceiptDTO{}, err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: branchID, UserID: actor.UserID, Action: "purchases.cancel", ResourceType: "purchase_receipt", ResourceID: id, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(purchaseDTO(canceled))})
	if err := tx.Commit(ctx); err != nil {
		return PurchaseReceiptDTO{}, err
	}
	return s.GetPurchaseReceipt(ctx, actor, id)
}

func (s *Service) RecordSupplierPayment(ctx context.Context, actor auth.AuthContext, supplierID uuid.UUID, req SupplierPaymentRequest, meta RequestMeta) (SupplierPaymentDTO, error) {
	amount, err := positiveNumeric(req.Amount, 2)
	if err != nil {
		return SupplierPaymentDTO{}, ErrInvalidPurchase
	}
	branchID, err := optionalUUID(req.BranchID)
	if err != nil {
		return SupplierPaymentDTO{}, ErrInvalidPurchase
	}
	if branchID.Valid && !hasBranchAccess(actor, pgconv.FromUUID(branchID)) {
		return SupplierPaymentDTO{}, ErrBranchAccessDenied
	}
	receiptID, err := optionalUUID(req.PurchaseReceiptID)
	if err != nil {
		return SupplierPaymentDTO{}, ErrInvalidPurchase
	}
	paidAt, err := parseTimeDefault(req.PaidAt, time.Now().UTC())
	if err != nil {
		return SupplierPaymentDTO{}, ErrInvalidPurchase
	}
	paymentNo := strings.TrimSpace(req.PaymentNo)
	if paymentNo == "" {
		paymentNo = "SP-" + time.Now().UTC().Format("20060102150405")
	}
	method := strings.TrimSpace(req.PaymentMethod)
	if method == "" {
		method = "cash"
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SupplierPaymentDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	payment, err := qtx.CreateSupplierPayment(ctx, db.CreateSupplierPaymentParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: branchID, SupplierID: pgconv.UUID(supplierID), PurchaseReceiptID: receiptID, PaymentNo: paymentNo, Amount: amount, PaymentMethod: method, PaidAt: pgconv.Time(paidAt), Note: pgconv.Text(req.Note), CreatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return SupplierPaymentDTO{}, mapDBError(err)
	}
	if receiptID.Valid {
		if _, err := qtx.AddPurchaseReceiptPaidAmount(ctx, db.AddPurchaseReceiptPaidAmountParams{TenantID: pgconv.UUID(actor.TenantID), ID: receiptID, Amount: amount}); err != nil {
			return SupplierPaymentDTO{}, mapDBError(err)
		}
	}
	if _, err := qtx.InsertSupplierDebtEntry(ctx, db.InsertSupplierDebtEntryParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: branchID, SupplierID: pgconv.UUID(supplierID), SourceType: "supplier_payment", SourceID: payment.ID, Direction: "decrease", Amount: amount, CreatedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return SupplierPaymentDTO{}, err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: pgconv.FromUUID(branchID), UserID: actor.UserID, Action: "supplier_debt.pay", ResourceType: "supplier_payment", ResourceID: pgconv.FromUUID(payment.ID), IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(paymentDTO(payment, ""))})
	if err := tx.Commit(ctx); err != nil {
		return SupplierPaymentDTO{}, err
	}
	return paymentDTO(payment, ""), nil
}

func (s *Service) SupplierDebt(ctx context.Context, actor auth.AuthContext, supplierID uuid.UUID) (SupplierDebtDTO, error) {
	row, err := s.q.GetSupplierDebtSummary(ctx, db.GetSupplierDebtSummaryParams{TenantID: pgconv.UUID(actor.TenantID), SupplierID: pgconv.UUID(supplierID)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SupplierDebtDTO{}, ErrSupplierNotFound
		}
		return SupplierDebtDTO{}, err
	}
	return SupplierDebtDTO{SupplierID: uuidString(row.SupplierID), SupplierCode: row.SupplierCode, SupplierName: row.SupplierName, TotalPurchased: numericString(row.TotalPurchased, 2), TotalPaid: numericString(row.TotalPaid, 2), DebtAmount: numericString(row.DebtAmount, 2)}, nil
}

func (s *Service) SupplierPayments(ctx context.Context, actor auth.AuthContext, supplierID uuid.UUID, page, pageSize int32) ([]SupplierPaymentDTO, error) {
	page, pageSize = normalizePage(page, pageSize)
	rows, err := s.q.ListSupplierPayments(ctx, db.ListSupplierPaymentsParams{TenantID: pgconv.UUID(actor.TenantID), SupplierID: pgconv.UUID(supplierID), OffsetCount: (page - 1) * pageSize, LimitCount: pageSize})
	if err != nil {
		return nil, err
	}
	items := make([]SupplierPaymentDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, paymentRowDTO(row))
	}
	return items, nil
}

func (s *Service) InventoryStock(ctx context.Context, actor auth.AuthContext, branchID, productID uuid.UUID, search string, page, pageSize int32) ([]InventoryStockDTO, error) {
	page, pageSize = normalizePage(page, pageSize)
	branchParam := pgtype.UUID{}
	if branchID != uuid.Nil {
		if !hasBranchAccess(actor, branchID) {
			return nil, ErrBranchAccessDenied
		}
		branchParam = pgconv.UUID(branchID)
	}
	rows, err := s.q.ListInventoryStock(ctx, db.ListInventoryStockParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: branchParam, ProductID: pgconv.UUIDPtr(productID), Search: strings.TrimSpace(search), OffsetCount: (page - 1) * pageSize, LimitCount: pageSize})
	if err != nil {
		return nil, err
	}
	items := make([]InventoryStockDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, inventoryStockDTO(row))
	}
	return items, nil
}

func (s *Service) NearExpiry(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID, days int32) ([]InventoryStockDTO, error) {
	if days <= 0 {
		days = 90
	}
	branchParam := pgtype.UUID{}
	if branchID != uuid.Nil {
		if !hasBranchAccess(actor, branchID) {
			return nil, ErrBranchAccessDenied
		}
		branchParam = pgconv.UUID(branchID)
	}
	rows, err := s.q.ListInventoryNearExpiry(ctx, db.ListInventoryNearExpiryParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: branchParam, Days: days})
	if err != nil {
		return nil, err
	}
	items := make([]InventoryStockDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, nearExpiryDTO(row))
	}
	return items, nil
}

func (s *Service) Expired(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID) ([]InventoryStockDTO, error) {
	branchParam := pgtype.UUID{}
	if branchID != uuid.Nil {
		if !hasBranchAccess(actor, branchID) {
			return nil, ErrBranchAccessDenied
		}
		branchParam = pgconv.UUID(branchID)
	}
	rows, err := s.q.ListInventoryExpired(ctx, db.ListInventoryExpiredParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: branchParam})
	if err != nil {
		return nil, err
	}
	items := make([]InventoryStockDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, expiredDTO(row))
	}
	return items, nil
}

func (s *Service) LowStock(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID, threshold string) ([]InventoryStockDTO, error) {
	limit, err := nonNegativeNumeric(firstNonEmpty(threshold, "0"), 6)
	if err != nil {
		return nil, ErrInvalidPurchase
	}
	branchParam := pgtype.UUID{}
	if branchID != uuid.Nil {
		if !hasBranchAccess(actor, branchID) {
			return nil, ErrBranchAccessDenied
		}
		branchParam = pgconv.UUID(branchID)
	}
	rows, err := s.q.ListInventoryLowStock(ctx, db.ListInventoryLowStockParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: branchParam, Threshold: limit})
	if err != nil {
		return nil, err
	}
	items := make([]InventoryStockDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, lowStockDTO(row))
	}
	return items, nil
}

func (s *Service) SupplierDebtReport(ctx context.Context, actor auth.AuthContext, includeZero bool) ([]SupplierDebtDTO, error) {
	rows, err := s.q.ListSupplierDebtReport(ctx, db.ListSupplierDebtReportParams{TenantID: pgconv.UUID(actor.TenantID), IncludeZero: includeZero})
	if err != nil {
		return nil, err
	}
	items := make([]SupplierDebtDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, SupplierDebtDTO{SupplierID: uuidString(row.SupplierID), SupplierCode: row.SupplierCode, SupplierName: row.SupplierName, TotalPurchased: numericString(row.TotalPurchased, 2), TotalPaid: numericString(row.TotalPaid, 2), DebtAmount: numericString(row.DebtAmount, 2)})
	}
	return items, nil
}

func (s *Service) PriceComparison(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) ([]PriceComparisonDTO, error) {
	rows, err := s.q.ListPurchasePriceComparison(ctx, db.ListPurchasePriceComparisonParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUIDPtr(productID)})
	if err != nil {
		return nil, err
	}
	items := make([]PriceComparisonDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, PriceComparisonDTO{ProductID: uuidString(row.ProductID), ProductCode: row.ProductCode, ProductName: row.ProductName, SupplierID: uuidString(row.SupplierID), SupplierName: row.SupplierName, UnitName: textString(row.UnitName), MinPrice: numericString(row.MinPrice, 2), MaxPrice: numericString(row.MaxPrice, 2), AvgPrice: numericString(row.AvgPrice, 2), LastReceivedAt: anyTimeString(row.LastReceivedAt)})
	}
	return items, nil
}

type normalizedSupplier struct{ Code, Name, TaxCode, Address, Phone, Email, ContactName, Note, Status string }

type normalizedPurchase struct {
	BranchID, SupplierID, PurchaseOrderID            uuid.UUID
	ReceiptNo, DocumentNo, InvoiceNo, Note           string
	ReceivedAt                                       time.Time
	Items                                            []normalizedPurchaseItem
	Subtotal, TaxAmount, DiscountAmount, TotalAmount pgtype.Numeric
}

type normalizedPurchaseItem struct {
	ProductID, ProductUnitID                                                                       uuid.UUID
	Quantity, FactorToBase, BaseQuantity, UnitPrice, TaxRate, TaxAmount, DiscountAmount, LineTotal pgtype.Numeric
	LotNumber, UnitName, Note                                                                      string
	ExpiryDate                                                                                     time.Time
}

func normalizeSupplier(req SupplierRequest) (normalizedSupplier, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return normalizedSupplier{}, ErrInvalidSupplier
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = codeFromName("NCC", name)
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "inactive" {
		return normalizedSupplier{}, ErrInvalidSupplier
	}
	return normalizedSupplier{Code: code, Name: name, TaxCode: strings.TrimSpace(req.TaxCode), Address: strings.TrimSpace(req.Address), Phone: strings.TrimSpace(req.Phone), Email: strings.TrimSpace(req.Email), ContactName: strings.TrimSpace(req.ContactName), Note: strings.TrimSpace(req.Note), Status: status}, nil
}

func (s *Service) normalizePurchase(ctx context.Context, actor auth.AuthContext, req PurchaseReceiptRequest) (normalizedPurchase, error) {
	branchID, err := parseRequiredUUID(req.BranchID)
	if err != nil {
		return normalizedPurchase{}, ErrInvalidPurchase
	}
	if !hasBranchAccess(actor, branchID) {
		return normalizedPurchase{}, ErrBranchAccessDenied
	}
	supplierID, err := parseRequiredUUID(req.SupplierID)
	if err != nil {
		return normalizedPurchase{}, ErrInvalidPurchase
	}
	if _, err := s.GetSupplier(ctx, actor, supplierID); err != nil {
		return normalizedPurchase{}, err
	}
	receivedAt, err := parseTimeDefault(req.ReceivedAt, time.Now().UTC())
	if err != nil {
		return normalizedPurchase{}, ErrInvalidPurchase
	}
	receiptNo := strings.TrimSpace(req.ReceiptNo)
	if receiptNo == "" {
		receiptNo = "PN-" + time.Now().UTC().Format("20060102150405")
	}
	if len(req.Items) == 0 {
		return normalizedPurchase{}, ErrInvalidPurchase
	}
	var subtotalRat, taxRat, discountRat, totalRat big.Rat
	items := make([]normalizedPurchaseItem, 0, len(req.Items))
	for _, raw := range req.Items {
		productID, err := parseRequiredUUID(raw.ProductID)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		unitID, err := parseRequiredUUID(raw.ProductUnitID)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		unit, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(unitID)})
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		qty, qtyRat, err := positiveNumericRat(raw.Quantity, 6)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		unitPrice, priceRat, err := nonNegativeNumericRat(raw.UnitPrice, 2)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		taxRate, taxRateRat, err := nonNegativeNumericRat(firstNonEmpty(raw.TaxRate, "0"), 4)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		discount, discountValueRat, err := nonNegativeNumericRat(firstNonEmpty(raw.DiscountAmount, "0"), 2)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		factorRat := numericRat(unit.FactorToBase)
		var baseRat big.Rat
		baseRat.Mul(qtyRat, factorRat)
		var lineSubRat big.Rat
		lineSubRat.Mul(qtyRat, priceRat)
		var lineTaxRat big.Rat
		lineTaxRat.Mul(&lineSubRat, taxRateRat)
		lineTaxRat.Quo(&lineTaxRat, big.NewRat(100, 1))
		var lineTotalRat big.Rat
		lineTotalRat.Add(&lineSubRat, &lineTaxRat)
		lineTotalRat.Sub(&lineTotalRat, discountValueRat)
		if lineTotalRat.Sign() < 0 {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		expiry, err := parseDate(raw.ExpiryDate)
		if err != nil {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		lotNumber := strings.TrimSpace(raw.LotNumber)
		if lotNumber == "" {
			return normalizedPurchase{}, ErrInvalidPurchase
		}
		subtotalRat.Add(&subtotalRat, &lineSubRat)
		taxRat.Add(&taxRat, &lineTaxRat)
		discountRat.Add(&discountRat, discountValueRat)
		totalRat.Add(&totalRat, &lineTotalRat)
		items = append(items, normalizedPurchaseItem{
			ProductID: productID, ProductUnitID: unitID, Quantity: qty, FactorToBase: unit.FactorToBase,
			BaseQuantity: numericFromRat(&baseRat, 6), UnitPrice: unitPrice, TaxRate: taxRate,
			TaxAmount: numericFromRat(&lineTaxRat, 2), DiscountAmount: discount, LineTotal: numericFromRat(&lineTotalRat, 2),
			LotNumber: lotNumber, UnitName: unit.UnitName, Note: strings.TrimSpace(raw.Note), ExpiryDate: expiry,
		})
	}
	orderID, err := optionalUUID(req.PurchaseOrderID)
	if err != nil {
		return normalizedPurchase{}, ErrInvalidPurchase
	}
	return normalizedPurchase{
		BranchID: branchID, SupplierID: supplierID, PurchaseOrderID: pgconv.FromUUID(orderID),
		ReceiptNo: receiptNo, DocumentNo: strings.TrimSpace(req.DocumentNo), InvoiceNo: strings.TrimSpace(req.InvoiceNo),
		ReceivedAt: receivedAt, Note: strings.TrimSpace(req.Note), Items: items,
		Subtotal: numericFromRat(&subtotalRat, 2), TaxAmount: numericFromRat(&taxRat, 2), DiscountAmount: numericFromRat(&discountRat, 2), TotalAmount: numericFromRat(&totalRat, 2),
	}, nil
}

func hasBranchAccess(actor auth.AuthContext, branchID uuid.UUID) bool {
	if actor.IsSystemAdmin {
		return true
	}
	for _, id := range actor.BranchIDs {
		if id == branchID {
			return true
		}
	}
	return false
}

func mapPurchaseNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPurchaseNotFound
	}
	return err
}

func mapDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrSupplierDuplicated
		case "23503", "23514":
			return ErrInvalidPurchase
		}
	}
	return err
}

func parseRequiredUUID(value string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(value))
}

func optionalUUID(value string) (pgtype.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.UUID{}, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgconv.UUID(id), nil
}

func parseTimeDefault(value string, fallback time.Time) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	if !strings.Contains(value, "T") {
		value += "T00:00:00Z"
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", strings.TrimSpace(value))
}

func positiveNumeric(value string, scale int32) (pgtype.Numeric, error) {
	n, r, err := positiveNumericRat(value, scale)
	if err != nil {
		return pgtype.Numeric{}, err
	}
	if r.Sign() <= 0 {
		return pgtype.Numeric{}, ErrInvalidPurchase
	}
	return n, nil
}

func nonNegativeNumeric(value string, scale int32) (pgtype.Numeric, error) {
	n, r, err := nonNegativeNumericRat(value, scale)
	if err != nil {
		return pgtype.Numeric{}, err
	}
	if r.Sign() < 0 {
		return pgtype.Numeric{}, ErrInvalidPurchase
	}
	return n, nil
}

func positiveNumericRat(value string, scale int32) (pgtype.Numeric, *big.Rat, error) {
	n, r, err := nonNegativeNumericRat(value, scale)
	if err != nil {
		return pgtype.Numeric{}, nil, err
	}
	if r.Sign() <= 0 {
		return pgtype.Numeric{}, nil, ErrInvalidPurchase
	}
	return n, r, nil
}

func nonNegativeNumericRat(value string, scale int32) (pgtype.Numeric, *big.Rat, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		value = "0"
	}
	r := new(big.Rat)
	if _, ok := r.SetString(value); !ok || r.Sign() < 0 {
		return pgtype.Numeric{}, nil, ErrInvalidPurchase
	}
	return numericFromRat(r, scale), r, nil
}

func numericFromRat(r *big.Rat, scale int32) pgtype.Numeric {
	text := r.FloatString(int(scale))
	n, err := numericFromString(text, scale)
	if err != nil {
		return pgtype.Numeric{}
	}
	return n
}

func numericFromString(value string, maxScale int32) (pgtype.Numeric, error) {
	value = strings.TrimSpace(value)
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
	if whole == "" {
		whole = "0"
	}
	if len(fraction) > int(maxScale) {
		return pgtype.Numeric{}, ErrInvalidPurchase
	}
	for _, r := range whole + fraction {
		if r < '0' || r > '9' {
			return pgtype.Numeric{}, ErrInvalidPurchase
		}
	}
	raw := strings.TrimLeft(whole+fraction, "0")
	if raw == "" {
		raw = "0"
	}
	intValue := new(big.Int)
	if _, ok := intValue.SetString(raw, 10); !ok {
		return pgtype.Numeric{}, ErrInvalidPurchase
	}
	if negative {
		intValue.Neg(intValue)
	}
	return pgtype.Numeric{Int: intValue, Exp: -int32(len(fraction)), Valid: true}, nil
}

func numericFromInt(value int64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(value), Exp: 0, Valid: true}
}

func numericRat(value pgtype.Numeric) *big.Rat {
	if !value.Valid || value.Int == nil {
		return big.NewRat(0, 1)
	}
	numerator := new(big.Int).Set(value.Int)
	denominator := big.NewInt(1)
	if value.Exp >= 0 {
		numerator.Mul(numerator, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(value.Exp)), nil))
	} else {
		denominator.Exp(big.NewInt(10), big.NewInt(int64(-value.Exp)), nil)
	}
	return new(big.Rat).SetFrac(numerator, denominator)
}

func numericString(value pgtype.Numeric, scale int) string {
	return numericRat(value).FloatString(scale)
}

func addNumeric(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Add(numericRat(a), numericRat(b))
	return numericFromRat(&r, 6)
}

func subtractNumeric(a, b pgtype.Numeric) pgtype.Numeric {
	var r big.Rat
	r.Sub(numericRat(a), numericRat(b))
	return numericFromRat(&r, 6)
}

func negateNumeric(value pgtype.Numeric) pgtype.Numeric {
	r := numericRat(value)
	r.Neg(r)
	return numericFromRat(r, 6)
}

func compareNumeric(a, b pgtype.Numeric) int {
	return numericRat(a).Cmp(numericRat(b))
}

func uuidString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return uuid.UUID(value.Bytes).String()
}

func textString(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func timeString(value pgtype.Timestamptz) string {
	if !value.Valid {
		return ""
	}
	return value.Time.UTC().Format(time.RFC3339)
}

func anyTimeString(value any) string {
	switch typed := value.(type) {
	case time.Time:
		return typed.UTC().Format(time.RFC3339)
	case pgtype.Timestamptz:
		return timeString(typed)
	default:
		return ""
	}
}

func dateString(value pgtype.Date) string {
	if !value.Valid {
		return ""
	}
	return value.Time.Format("2006-01-02")
}

func mustJSON(value any) []byte {
	data, _ := json.Marshal(value)
	return data
}

func normalizePage(page, pageSize int32) (int32, int32) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

func totalPages(total int64, pageSize int32) int32 {
	if total == 0 {
		return 0
	}
	return int32(math.Ceil(float64(total) / float64(pageSize)))
}

func codeFromName(prefix, name string) string {
	code := strings.ToUpper(strings.TrimSpace(name))
	code = strings.ReplaceAll(code, " ", "_")
	if len(code) > 24 {
		code = code[:24]
	}
	return fmt.Sprintf("%s-%s", prefix, code)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
