package products

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nhathuoc/saas/apps/api/internal/audit"
	"github.com/nhathuoc/saas/apps/api/internal/auth"
	"github.com/nhathuoc/saas/apps/api/internal/authz"
	"github.com/nhathuoc/saas/apps/api/internal/db"
	"github.com/nhathuoc/saas/apps/api/internal/platform/pgconv"
)

var (
	ErrProductStopped                  = errors.New("product stopped")
	ErrBarcodeDuplicated               = errors.New("barcode duplicated")
	ErrUnitDuplicated                  = errors.New("unit duplicated")
	ErrBaseUnitRequired                = errors.New("base unit required")
	ErrCannotDeleteBaseUnit            = errors.New("cannot delete base unit")
	ErrCannotDeleteUnitWithTransaction = errors.New("cannot delete unit with transactions")
	ErrPriceDuplicated                 = errors.New("price duplicated")
	ErrPriceEffectiveDateInvalid       = errors.New("price effective date invalid")
	ErrBranchAccessDenied              = errors.New("branch access denied")
)

func (s *Service) ListBarcodes(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) ([]BarcodeDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsView, authz.PermissionProductRead); err != nil {
		return nil, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, true); err != nil {
		return nil, err
	}
	rows, err := s.q.ListProductBarcodes(ctx, db.ListProductBarcodesParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
	if err != nil {
		return nil, err
	}
	items := make([]BarcodeDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, barcodeDTO(row))
	}
	return items, nil
}

func (s *Service) CreateBarcode(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req BarcodeRequest, meta RequestMeta) (BarcodeDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsBarcode); err != nil {
		return BarcodeDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return BarcodeDTO{}, err
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return BarcodeDTO{}, ErrInvalidProduct
	}
	unitID, err := optionalUUID(req.ProductUnitID)
	if err != nil {
		return BarcodeDTO{}, ErrInvalidProduct
	}
	if unitID.Valid {
		if _, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: unitID}); err != nil {
			return BarcodeDTO{}, mapChildNotFound(err)
		}
	}
	exists, err := s.q.ProductBarcodeExists(ctx, db.ProductBarcodeExistsParams{TenantID: pgconv.UUID(actor.TenantID), Code: code})
	if err != nil {
		return BarcodeDTO{}, err
	}
	if exists {
		return BarcodeDTO{}, ErrBarcodeDuplicated
	}
	row, err := s.q.CreateProductBarcode(ctx, db.CreateProductBarcodeParams{
		TenantID:      pgconv.UUID(actor.TenantID),
		ProductID:     pgconv.UUID(productID),
		ProductUnitID: unitID,
		Code:          code,
		IsDefault:     req.IsDefault,
	})
	if err != nil {
		return BarcodeDTO{}, mapChildDBError(err)
	}
	dto := barcodeDTO(row)
	s.writeAudit(ctx, actor, "products.barcode.create", "product_barcode", pgconv.FromUUID(row.ID), nil, dto, meta)
	return dto, nil
}

func (s *Service) UpdateBarcode(ctx context.Context, actor auth.AuthContext, productID, barcodeID uuid.UUID, req BarcodeRequest, meta RequestMeta) (BarcodeDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsBarcode); err != nil {
		return BarcodeDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return BarcodeDTO{}, err
	}
	before, err := s.q.GetProductBarcode(ctx, db.GetProductBarcodeParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(barcodeID)})
	if err != nil {
		return BarcodeDTO{}, mapChildNotFound(err)
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return BarcodeDTO{}, ErrInvalidProduct
	}
	unitID, err := optionalUUID(req.ProductUnitID)
	if err != nil {
		return BarcodeDTO{}, ErrInvalidProduct
	}
	if unitID.Valid {
		if _, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: unitID}); err != nil {
			return BarcodeDTO{}, mapChildNotFound(err)
		}
	}
	exists, err := s.q.ProductBarcodeExists(ctx, db.ProductBarcodeExistsParams{TenantID: pgconv.UUID(actor.TenantID), Code: code, ExcludeID: pgconv.UUID(barcodeID)})
	if err != nil {
		return BarcodeDTO{}, err
	}
	if exists {
		return BarcodeDTO{}, ErrBarcodeDuplicated
	}
	row, err := s.q.UpdateProductBarcode(ctx, db.UpdateProductBarcodeParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(barcodeID), ProductUnitID: unitID, Code: code, IsDefault: req.IsDefault})
	if err != nil {
		return BarcodeDTO{}, mapChildDBError(err)
	}
	dto := barcodeDTO(row)
	s.writeAudit(ctx, actor, "products.barcode.update", "product_barcode", barcodeID, barcodeDTO(before), dto, meta)
	return dto, nil
}

func (s *Service) DeleteBarcode(ctx context.Context, actor auth.AuthContext, productID, barcodeID uuid.UUID, meta RequestMeta) error {
	if err := requireProductPermission(actor, authz.PermissionProductsBarcode); err != nil {
		return err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return err
	}
	before, err := s.q.GetProductBarcode(ctx, db.GetProductBarcodeParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(barcodeID)})
	if err != nil {
		return mapChildNotFound(err)
	}
	if err := s.q.SoftDeleteProductBarcode(ctx, db.SoftDeleteProductBarcodeParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(barcodeID), DeletedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return mapChildDBError(err)
	}
	s.writeAudit(ctx, actor, "products.barcode.delete", "product_barcode", barcodeID, barcodeDTO(before), nil, meta)
	return nil
}

func (s *Service) ListUnits(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) ([]UnitDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsView, authz.PermissionProductRead); err != nil {
		return nil, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, true); err != nil {
		return nil, err
	}
	rows, err := s.q.ListProductUnits(ctx, db.ListProductUnitsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
	if err != nil {
		return nil, err
	}
	items := make([]UnitDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, unitDTO(row))
	}
	return items, nil
}

func (s *Service) CreateUnit(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req UnitRequest, meta RequestMeta) (UnitDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsUnit); err != nil {
		return UnitDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return UnitDTO{}, err
	}
	unitName := strings.TrimSpace(req.UnitName)
	if unitName == "" {
		return UnitDTO{}, ErrInvalidProduct
	}
	factor, err := positiveNumeric(req.FactorToBase, 6)
	if err != nil {
		return UnitDTO{}, err
	}
	exists, err := s.q.ProductUnitNameExists(ctx, db.ProductUnitNameExistsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), UnitName: unitName})
	if err != nil {
		return UnitDTO{}, err
	}
	if exists {
		return UnitDTO{}, ErrUnitDuplicated
	}
	isBase := req.IsBase
	if _, err := s.q.GetBaseUnitByProduct(ctx, db.GetBaseUnitByProductParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)}); errors.Is(err, pgx.ErrNoRows) {
		isBase = true
	} else if err != nil {
		return UnitDTO{}, err
	}
	if isBase {
		hasTransactions, err := s.q.ProductHasTransactions(ctx, db.ProductHasTransactionsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
		if err != nil {
			return UnitDTO{}, err
		}
		if hasTransactions {
			return UnitDTO{}, ErrCannotDeleteUnitWithTransaction
		}
		factor = numericFromInt(1)
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = unitCode(unitName)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return UnitDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	if isBase {
		if err := qtx.ClearProductBaseUnits(ctx, db.ClearProductBaseUnitsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), UpdatedBy: pgconv.UUID(actor.UserID)}); err != nil {
			return UnitDTO{}, err
		}
	}
	row, err := qtx.CreateProductUnit(ctx, db.CreateProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), Code: code, UnitName: unitName, FactorToBase: factor, IsBase: isBase, IsPurchaseUnit: req.IsPurchaseUnit, IsSaleUnit: req.IsSaleUnit, CreatedBy: pgconv.UUID(actor.UserID), UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return UnitDTO{}, mapChildDBError(err)
	}
	dto := unitDTO(row)
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "products.unit.create", ResourceType: "product_unit", ResourceID: pgconv.FromUUID(row.ID), IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(dto)})
	if err := tx.Commit(ctx); err != nil {
		return UnitDTO{}, err
	}
	return dto, nil
}

func (s *Service) UpdateUnit(ctx context.Context, actor auth.AuthContext, productID, unitID uuid.UUID, req UnitRequest, meta RequestMeta) (UnitDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsUnit); err != nil {
		return UnitDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return UnitDTO{}, err
	}
	before, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(unitID)})
	if err != nil {
		return UnitDTO{}, mapChildNotFound(err)
	}
	unitName := strings.TrimSpace(req.UnitName)
	if unitName == "" {
		return UnitDTO{}, ErrInvalidProduct
	}
	factor, err := positiveNumeric(req.FactorToBase, 6)
	if err != nil {
		return UnitDTO{}, err
	}
	if before.IsBase && !req.IsBase {
		return UnitDTO{}, ErrBaseUnitRequired
	}
	if req.IsBase && !before.IsBase {
		hasTransactions, err := s.q.ProductHasTransactions(ctx, db.ProductHasTransactionsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
		if err != nil {
			return UnitDTO{}, err
		}
		if hasTransactions {
			return UnitDTO{}, ErrCannotDeleteUnitWithTransaction
		}
		factor = numericFromInt(1)
	}
	exists, err := s.q.ProductUnitNameExists(ctx, db.ProductUnitNameExistsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), UnitName: unitName, ExcludeID: pgconv.UUID(unitID)})
	if err != nil {
		return UnitDTO{}, err
	}
	if exists {
		return UnitDTO{}, ErrUnitDuplicated
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		code = unitCode(unitName)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return UnitDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	if req.IsBase && !before.IsBase {
		if err := qtx.ClearProductBaseUnits(ctx, db.ClearProductBaseUnitsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), UpdatedBy: pgconv.UUID(actor.UserID)}); err != nil {
			return UnitDTO{}, err
		}
	}
	row, err := qtx.UpdateProductUnit(ctx, db.UpdateProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(unitID), Code: code, UnitName: unitName, FactorToBase: factor, IsBase: req.IsBase, IsPurchaseUnit: req.IsPurchaseUnit, IsSaleUnit: req.IsSaleUnit, UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return UnitDTO{}, mapChildDBError(err)
	}
	dto := unitDTO(row)
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, UserID: actor.UserID, Action: "products.unit.update", ResourceType: "product_unit", ResourceID: unitID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, BeforeData: mustJSON(unitDTO(before)), AfterData: mustJSON(dto)})
	if err := tx.Commit(ctx); err != nil {
		return UnitDTO{}, err
	}
	return dto, nil
}

func (s *Service) DeleteUnit(ctx context.Context, actor auth.AuthContext, productID, unitID uuid.UUID, meta RequestMeta) error {
	if err := requireProductPermission(actor, authz.PermissionProductsUnit); err != nil {
		return err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return err
	}
	before, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(unitID)})
	if err != nil {
		return mapChildNotFound(err)
	}
	if before.IsBase {
		count, err := s.q.CountOtherActiveProductUnits(ctx, db.CountOtherActiveProductUnitsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ExcludeID: pgconv.UUID(unitID)})
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrCannotDeleteBaseUnit
		}
		return ErrBaseUnitRequired
	}
	hasTransactions, err := s.q.ProductUnitHasTransactions(ctx, db.ProductUnitHasTransactionsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ProductUnitID: pgconv.UUID(unitID)})
	if err != nil {
		return err
	}
	if hasTransactions {
		return ErrCannotDeleteUnitWithTransaction
	}
	if err := s.q.SoftDeleteProductUnit(ctx, db.SoftDeleteProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(unitID), DeletedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return mapChildDBError(err)
	}
	s.writeAudit(ctx, actor, "products.unit.delete", "product_unit", unitID, unitDTO(before), nil, meta)
	return nil
}

func (s *Service) ListConversions(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) ([]ConversionDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsView, authz.PermissionProductRead); err != nil {
		return nil, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, true); err != nil {
		return nil, err
	}
	rows, err := s.q.ListUnitConversions(ctx, db.ListUnitConversionsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
	if err != nil {
		return nil, err
	}
	items := make([]ConversionDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, conversionDTO(row))
	}
	return items, nil
}

func (s *Service) CreateConversion(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req ConversionRequest, meta RequestMeta) (ConversionDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsUnit); err != nil {
		return ConversionDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return ConversionDTO{}, err
	}
	fromID, toID, factor, err := s.normalizeConversion(ctx, actor, productID, req)
	if err != nil {
		return ConversionDTO{}, err
	}
	row, err := s.q.CreateUnitConversion(ctx, db.CreateUnitConversionParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), FromUnitID: fromID, ToUnitID: toID, Factor: factor, CreatedBy: pgconv.UUID(actor.UserID), UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return ConversionDTO{}, mapChildDBError(err)
	}
	dto := conversionDTO(row)
	s.writeAudit(ctx, actor, "products.unit_conversion.create", "unit_conversion", pgconv.FromUUID(row.ID), nil, dto, meta)
	return dto, nil
}

func (s *Service) UpdateConversion(ctx context.Context, actor auth.AuthContext, productID, conversionID uuid.UUID, req ConversionRequest, meta RequestMeta) (ConversionDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsUnit); err != nil {
		return ConversionDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return ConversionDTO{}, err
	}
	before, err := s.q.GetUnitConversion(ctx, db.GetUnitConversionParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(conversionID)})
	if err != nil {
		return ConversionDTO{}, mapChildNotFound(err)
	}
	fromID, toID, factor, err := s.normalizeConversion(ctx, actor, productID, req)
	if err != nil {
		return ConversionDTO{}, err
	}
	row, err := s.q.UpdateUnitConversion(ctx, db.UpdateUnitConversionParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(conversionID), FromUnitID: fromID, ToUnitID: toID, Factor: factor, UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return ConversionDTO{}, mapChildDBError(err)
	}
	dto := conversionDTO(row)
	s.writeAudit(ctx, actor, "products.unit_conversion.update", "unit_conversion", conversionID, conversionDTO(before), dto, meta)
	return dto, nil
}

func (s *Service) DeleteConversion(ctx context.Context, actor auth.AuthContext, productID, conversionID uuid.UUID, meta RequestMeta) error {
	if err := requireProductPermission(actor, authz.PermissionProductsUnit); err != nil {
		return err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return err
	}
	before, err := s.q.GetUnitConversion(ctx, db.GetUnitConversionParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(conversionID)})
	if err != nil {
		return mapChildNotFound(err)
	}
	if err := s.q.SoftDeleteUnitConversion(ctx, db.SoftDeleteUnitConversionParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(conversionID), DeletedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return mapChildDBError(err)
	}
	s.writeAudit(ctx, actor, "products.unit_conversion.delete", "unit_conversion", conversionID, conversionDTO(before), nil, meta)
	return nil
}

func (s *Service) ListPrices(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) ([]PriceDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsView, authz.PermissionProductRead); err != nil {
		return nil, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, true); err != nil {
		return nil, err
	}
	rows, err := s.q.ListProductPrices(ctx, db.ListProductPricesParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
	if err != nil {
		return nil, err
	}
	items := make([]PriceDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, priceDTO(row))
	}
	return items, nil
}

func (s *Service) CreatePrice(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req PriceRequest, meta RequestMeta) (PriceDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsPrice); err != nil {
		return PriceDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return PriceDTO{}, err
	}
	n, err := s.normalizePrice(ctx, actor, productID, req)
	if err != nil {
		return PriceDTO{}, err
	}
	overlaps, err := s.q.CheckOverlappingEffectivePrice(ctx, db.CheckOverlappingEffectivePriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ProductUnitID: n.ProductUnitID, PriceType: n.PriceType, BranchID: n.BranchID, StartsAt: n.StartsAt, EndsAt: n.EndsAt})
	if err != nil {
		return PriceDTO{}, err
	}
	if overlaps {
		return PriceDTO{}, ErrPriceDuplicated
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PriceDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	row, err := qtx.CreateProductPrice(ctx, db.CreateProductPriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ProductUnitID: n.ProductUnitID, BranchID: n.BranchID, PriceType: n.PriceType, Price: n.Price, Currency: n.Currency, StartsAt: n.StartsAt, EndsAt: n.EndsAt, CreatedBy: pgconv.UUID(actor.UserID), UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return PriceDTO{}, mapChildDBError(err)
	}
	if _, err := qtx.CreateProductPriceHistory(ctx, db.CreateProductPriceHistoryParams{TenantID: pgconv.UUID(actor.TenantID), ProductPriceID: row.ID, ProductID: pgconv.UUID(productID), ProductUnitID: row.ProductUnitID, BranchID: row.BranchID, PriceType: row.PriceType, NewPrice: row.Price, ChangedBy: pgconv.UUID(actor.UserID), Reason: pgconv.Text(n.Reason)}); err != nil {
		return PriceDTO{}, err
	}
	dto := priceDTO(row)
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: pgconv.FromUUID(row.BranchID), UserID: actor.UserID, Action: "products.price.create", ResourceType: "product_price", ResourceID: pgconv.FromUUID(row.ID), IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, AfterData: mustJSON(dto)})
	if err := tx.Commit(ctx); err != nil {
		return PriceDTO{}, err
	}
	return dto, nil
}

func (s *Service) UpdatePrice(ctx context.Context, actor auth.AuthContext, productID, priceID uuid.UUID, req PriceRequest, meta RequestMeta) (PriceDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsPrice); err != nil {
		return PriceDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return PriceDTO{}, err
	}
	before, err := s.q.GetProductPrice(ctx, db.GetProductPriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(priceID)})
	if err != nil {
		return PriceDTO{}, mapChildNotFound(err)
	}
	n, err := s.normalizePrice(ctx, actor, productID, req)
	if err != nil {
		return PriceDTO{}, err
	}
	overlaps, err := s.q.CheckOverlappingEffectivePrice(ctx, db.CheckOverlappingEffectivePriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ProductUnitID: n.ProductUnitID, PriceType: n.PriceType, BranchID: n.BranchID, StartsAt: n.StartsAt, EndsAt: n.EndsAt, ExcludeID: pgconv.UUID(priceID)})
	if err != nil {
		return PriceDTO{}, err
	}
	if overlaps {
		return PriceDTO{}, ErrPriceDuplicated
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PriceDTO{}, err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	row, err := qtx.UpdateProductPrice(ctx, db.UpdateProductPriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(priceID), ProductUnitID: n.ProductUnitID, BranchID: n.BranchID, PriceType: n.PriceType, Price: n.Price, Currency: n.Currency, StartsAt: n.StartsAt, EndsAt: n.EndsAt, UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return PriceDTO{}, mapChildDBError(err)
	}
	if _, err := qtx.CreateProductPriceHistory(ctx, db.CreateProductPriceHistoryParams{TenantID: pgconv.UUID(actor.TenantID), ProductPriceID: row.ID, ProductID: pgconv.UUID(productID), ProductUnitID: row.ProductUnitID, BranchID: row.BranchID, PriceType: row.PriceType, OldPrice: before.Price, NewPrice: row.Price, ChangedBy: pgconv.UUID(actor.UserID), Reason: pgconv.Text(n.Reason)}); err != nil {
		return PriceDTO{}, err
	}
	dto := priceDTO(row)
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: pgconv.FromUUID(row.BranchID), UserID: actor.UserID, Action: "products.price.update", ResourceType: "product_price", ResourceID: priceID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, BeforeData: mustJSON(priceDTO(before)), AfterData: mustJSON(dto)})
	if err := tx.Commit(ctx); err != nil {
		return PriceDTO{}, err
	}
	return dto, nil
}

func (s *Service) DeletePrice(ctx context.Context, actor auth.AuthContext, productID, priceID uuid.UUID, meta RequestMeta) error {
	if err := requireProductPermission(actor, authz.PermissionProductsPrice); err != nil {
		return err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return err
	}
	before, err := s.q.GetProductPrice(ctx, db.GetProductPriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(priceID)})
	if err != nil {
		return mapChildNotFound(err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	qtx := s.q.WithTx(tx)
	if err := qtx.SoftDeleteProductPrice(ctx, db.SoftDeleteProductPriceParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(priceID), DeletedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return mapChildDBError(err)
	}
	if _, err := qtx.CreateProductPriceHistory(ctx, db.CreateProductPriceHistoryParams{TenantID: pgconv.UUID(actor.TenantID), ProductPriceID: before.ID, ProductID: pgconv.UUID(productID), ProductUnitID: before.ProductUnitID, BranchID: before.BranchID, PriceType: before.PriceType, OldPrice: before.Price, NewPrice: numericFromInt(0), ChangedBy: pgconv.UUID(actor.UserID), Reason: pgconv.Text("delete")}); err != nil {
		return err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: pgconv.FromUUID(before.BranchID), UserID: actor.UserID, Action: "products.price.delete", ResourceType: "product_price", ResourceID: priceID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, BeforeData: mustJSON(priceDTO(before))})
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func (s *Service) ListPriceHistory(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, limit, offset int32) ([]PriceHistoryDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsView, authz.PermissionProductRead); err != nil {
		return nil, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, true); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.q.ListProductPriceHistory(ctx, db.ListProductPriceHistoryParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), LimitCount: limit, OffsetCount: offset})
	if err != nil {
		return nil, err
	}
	items := make([]PriceHistoryDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, priceHistoryDTO(row))
	}
	return items, nil
}

func (s *Service) ListLocations(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) ([]LocationDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsView, authz.PermissionProductRead); err != nil {
		return nil, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, true); err != nil {
		return nil, err
	}
	rows, err := s.q.ListProductLocations(ctx, db.ListProductLocationsParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID)})
	if err != nil {
		return nil, err
	}
	items := make([]LocationDTO, 0, len(rows))
	for _, row := range rows {
		if actor.IsSystemAdmin || actorHasBranch(actor, pgconv.FromUUID(row.BranchID)) {
			items = append(items, locationDTO(row))
		}
	}
	return items, nil
}

func (s *Service) CreateLocation(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req LocationRequest, meta RequestMeta) (LocationDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsLocation); err != nil {
		return LocationDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return LocationDTO{}, err
	}
	branchID, err := s.normalizeBranch(ctx, actor, req.BranchID)
	if err != nil {
		return LocationDTO{}, err
	}
	locationName := strings.TrimSpace(req.LocationName)
	if locationName == "" {
		return LocationDTO{}, ErrInvalidProduct
	}
	row, err := s.q.CreateProductLocation(ctx, db.CreateProductLocationParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: pgconv.UUID(branchID), ProductID: pgconv.UUID(productID), LocationName: locationName, Note: pgconv.Text(strings.TrimSpace(req.Note)), IsDefault: req.IsDefault, CreatedBy: pgconv.UUID(actor.UserID), UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return LocationDTO{}, mapChildDBError(err)
	}
	dto := locationDTO(row)
	s.writeAuditWithBranch(ctx, actor, branchID, "products.location.create", "product_location", pgconv.FromUUID(row.ID), nil, dto, meta)
	return dto, nil
}

func (s *Service) UpdateLocation(ctx context.Context, actor auth.AuthContext, productID, locationID uuid.UUID, req LocationRequest, meta RequestMeta) (LocationDTO, error) {
	if err := requireProductPermission(actor, authz.PermissionProductsLocation); err != nil {
		return LocationDTO{}, err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return LocationDTO{}, err
	}
	before, err := s.q.GetProductLocationByID(ctx, db.GetProductLocationByIDParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(locationID)})
	if err != nil {
		return LocationDTO{}, mapChildNotFound(err)
	}
	branchID := pgconv.FromUUID(before.BranchID)
	if strings.TrimSpace(req.BranchID) != "" {
		branchID, err = s.normalizeBranch(ctx, actor, req.BranchID)
		if err != nil {
			return LocationDTO{}, err
		}
	} else if !actor.IsSystemAdmin && !actorHasBranch(actor, branchID) {
		return LocationDTO{}, ErrBranchAccessDenied
	}
	locationName := strings.TrimSpace(req.LocationName)
	if locationName == "" {
		return LocationDTO{}, ErrInvalidProduct
	}
	row, err := s.q.UpdateProductLocation(ctx, db.UpdateProductLocationParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: pgconv.UUID(branchID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(locationID), LocationName: locationName, Note: pgconv.Text(strings.TrimSpace(req.Note)), IsDefault: req.IsDefault, UpdatedBy: pgconv.UUID(actor.UserID)})
	if err != nil {
		return LocationDTO{}, mapChildDBError(err)
	}
	dto := locationDTO(row)
	s.writeAuditWithBranch(ctx, actor, branchID, "products.location.update", "product_location", locationID, locationDTO(before), dto, meta)
	return dto, nil
}

func (s *Service) DeleteLocation(ctx context.Context, actor auth.AuthContext, productID, locationID uuid.UUID, meta RequestMeta) error {
	if err := requireProductPermission(actor, authz.PermissionProductsLocation); err != nil {
		return err
	}
	if _, err := s.ensureProduct(ctx, actor, productID, false); err != nil {
		return err
	}
	before, err := s.q.GetProductLocationByID(ctx, db.GetProductLocationByIDParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(locationID)})
	if err != nil {
		return mapChildNotFound(err)
	}
	branchID := pgconv.FromUUID(before.BranchID)
	if !actor.IsSystemAdmin && !actorHasBranch(actor, branchID) {
		return ErrBranchAccessDenied
	}
	if err := s.q.SoftDeleteProductLocation(ctx, db.SoftDeleteProductLocationParams{TenantID: pgconv.UUID(actor.TenantID), BranchID: before.BranchID, ProductID: pgconv.UUID(productID), ID: pgconv.UUID(locationID), DeletedBy: pgconv.UUID(actor.UserID)}); err != nil {
		return mapChildDBError(err)
	}
	s.writeAuditWithBranch(ctx, actor, branchID, "products.location.delete", "product_location", locationID, locationDTO(before), nil, meta)
	return nil
}

func (s *Service) ensureProduct(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, allowStopped bool) (db.Product, error) {
	product, err := s.q.GetProduct(ctx, db.GetProductParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(productID)})
	if err != nil {
		return db.Product{}, mapChildNotFound(err)
	}
	if !allowStopped && product.Status == "stopped" {
		return db.Product{}, ErrProductStopped
	}
	return product, nil
}

func requireProductPermission(actor auth.AuthContext, permissions ...string) error {
	if actor.IsSystemAdmin {
		return nil
	}
	for _, permission := range permissions {
		if authz.Contains(actor.Permissions, permission) {
			return nil
		}
	}
	return auth.ErrPermissionDenied
}

func (s *Service) normalizeConversion(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req ConversionRequest) (pgtype.UUID, pgtype.UUID, pgtype.Numeric, error) {
	fromID, err := parseRequiredUUID(req.FromUnitID)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.Numeric{}, ErrInvalidProduct
	}
	toID, err := parseRequiredUUID(req.ToUnitID)
	if err != nil || fromID == toID {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.Numeric{}, ErrInvalidProduct
	}
	factor, err := positiveNumeric(req.Factor, 6)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.Numeric{}, err
	}
	if _, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(fromID)}); err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.Numeric{}, mapChildNotFound(err)
	}
	if _, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(toID)}); err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, pgtype.Numeric{}, mapChildNotFound(err)
	}
	return pgconv.UUID(fromID), pgconv.UUID(toID), factor, nil
}

type normalizedPrice struct {
	BranchID      pgtype.UUID
	ProductUnitID pgtype.UUID
	PriceType     string
	Price         pgtype.Numeric
	Currency      string
	StartsAt      pgtype.Timestamptz
	EndsAt        pgtype.Timestamptz
	Reason        string
}

func (s *Service) normalizePrice(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req PriceRequest) (normalizedPrice, error) {
	unitID, err := parseRequiredUUID(req.ProductUnitID)
	if err != nil {
		return normalizedPrice{}, ErrInvalidProduct
	}
	if _, err := s.q.GetProductUnit(ctx, db.GetProductUnitParams{TenantID: pgconv.UUID(actor.TenantID), ProductID: pgconv.UUID(productID), ID: pgconv.UUID(unitID)}); err != nil {
		return normalizedPrice{}, mapChildNotFound(err)
	}
	branchID, err := optionalUUID(req.BranchID)
	if err != nil {
		return normalizedPrice{}, ErrInvalidProduct
	}
	if branchID.Valid {
		id := pgconv.FromUUID(branchID)
		if err := s.ensureBranchAccess(ctx, actor, id); err != nil {
			return normalizedPrice{}, err
		}
	}
	priceType := strings.ToLower(strings.TrimSpace(req.PriceType))
	if priceType == "" {
		priceType = "retail"
	}
	if priceType != "retail" && priceType != "wholesale" && priceType != "promotion" {
		return normalizedPrice{}, ErrInvalidProduct
	}
	price, err := nonNegativeNumeric(req.Price, 2)
	if err != nil {
		return normalizedPrice{}, err
	}
	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "VND"
	}
	startsAt, err := parseOptionalTime(req.StartsAt, time.Now().UTC())
	if err != nil {
		return normalizedPrice{}, ErrPriceEffectiveDateInvalid
	}
	endsAt, err := parseNullableTime(req.EndsAt)
	if err != nil {
		return normalizedPrice{}, ErrPriceEffectiveDateInvalid
	}
	if endsAt.Valid && !startsAt.Time.Before(endsAt.Time) {
		return normalizedPrice{}, ErrPriceEffectiveDateInvalid
	}
	return normalizedPrice{BranchID: branchID, ProductUnitID: pgconv.UUID(unitID), PriceType: priceType, Price: price, Currency: currency, StartsAt: startsAt, EndsAt: endsAt, Reason: strings.TrimSpace(req.Reason)}, nil
}

func (s *Service) normalizeBranch(ctx context.Context, actor auth.AuthContext, raw string) (uuid.UUID, error) {
	branchID, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, ErrInvalidProduct
	}
	if err := s.ensureBranchAccess(ctx, actor, branchID); err != nil {
		return uuid.Nil, err
	}
	return branchID, nil
}

func (s *Service) ensureBranchAccess(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID) error {
	ok, err := s.q.BranchBelongsToTenant(ctx, db.BranchBelongsToTenantParams{TenantID: pgconv.UUID(actor.TenantID), ID: pgconv.UUID(branchID)})
	if err != nil {
		return err
	}
	if !ok {
		return ErrBranchAccessDenied
	}
	if actor.IsSystemAdmin || actorHasBranch(actor, branchID) {
		return nil
	}
	return ErrBranchAccessDenied
}

func actorHasBranch(actor auth.AuthContext, branchID uuid.UUID) bool {
	for _, allowed := range actor.BranchIDs {
		if allowed == branchID {
			return true
		}
	}
	return false
}

func (s *Service) writeAudit(ctx context.Context, actor auth.AuthContext, action, resourceType string, resourceID uuid.UUID, before any, after any, meta RequestMeta) {
	s.writeAuditWithBranch(ctx, actor, uuid.Nil, action, resourceType, resourceID, before, after, meta)
}

func (s *Service) writeAuditWithBranch(ctx context.Context, actor auth.AuthContext, branchID uuid.UUID, action, resourceType string, resourceID uuid.UUID, before any, after any, meta RequestMeta) {
	s.audits.Write(ctx, audit.Entry{TenantID: actor.TenantID, BranchID: branchID, UserID: actor.UserID, Action: action, ResourceType: resourceType, ResourceID: resourceID, IPAddress: meta.IPAddress, UserAgent: meta.UserAgent, BeforeData: mustJSON(before), AfterData: mustJSON(after)})
}

func mapChildNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrProductNotFound
	}
	return err
}

func mapChildDBError(err error) error {
	mapped := mapDBError(err)
	if errors.Is(mapped, ErrInvalidProduct) && strings.Contains(err.Error(), "product_barcodes") {
		return ErrBarcodeDuplicated
	}
	if errors.Is(mapped, ErrInvalidProduct) && strings.Contains(err.Error(), "product_units") {
		return ErrUnitDuplicated
	}
	return mapped
}

func barcodeDTO(row db.ProductBarcode) BarcodeDTO {
	return BarcodeDTO{ID: uuidString(row.ID), ProductID: uuidString(row.ProductID), ProductUnitID: uuidString(row.ProductUnitID), Code: row.Code, IsDefault: row.IsDefault, CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt)}
}

func unitDTO(row db.ProductUnit) UnitDTO {
	return UnitDTO{ID: uuidString(row.ID), ProductID: uuidString(row.ProductID), Code: row.Code, UnitName: row.UnitName, FactorToBase: numericString(row.FactorToBase, 6), IsBase: row.IsBase, IsPurchaseUnit: row.IsPurchaseUnit, IsSaleUnit: row.IsSaleUnit, CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt)}
}

func conversionDTO(row db.UnitConversion) ConversionDTO {
	return ConversionDTO{ID: uuidString(row.ID), ProductID: uuidString(row.ProductID), FromUnitID: uuidString(row.FromUnitID), ToUnitID: uuidString(row.ToUnitID), Factor: numericString(row.Factor, 6), CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt)}
}

func priceDTO(row db.ProductPrice) PriceDTO {
	return PriceDTO{ID: uuidString(row.ID), ProductID: uuidString(row.ProductID), ProductUnitID: uuidString(row.ProductUnitID), BranchID: uuidString(row.BranchID), PriceType: row.PriceType, Price: numericString(row.Price, 2), Currency: row.Currency, StartsAt: timeString(row.StartsAt), EndsAt: timeString(row.EndsAt), CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt)}
}

func priceHistoryDTO(row db.ProductPriceHistory) PriceHistoryDTO {
	return PriceHistoryDTO{ID: uuidString(row.ID), ProductPriceID: uuidString(row.ProductPriceID), ProductID: uuidString(row.ProductID), ProductUnitID: uuidString(row.ProductUnitID), BranchID: uuidString(row.BranchID), PriceType: row.PriceType, OldPrice: numericString(row.OldPrice, 2), NewPrice: numericString(row.NewPrice, 2), ChangedBy: uuidString(row.ChangedBy), ChangedAt: timeString(row.ChangedAt), Reason: textString(row.Reason)}
}

func locationDTO(row db.ProductLocation) LocationDTO {
	return LocationDTO{ID: uuidString(row.ID), ProductID: uuidString(row.ProductID), BranchID: uuidString(row.BranchID), LocationName: row.LocationName, Note: textString(row.Note), IsDefault: row.IsDefault, CreatedAt: timeString(row.CreatedAt), UpdatedAt: timeString(row.UpdatedAt)}
}

func parseRequiredUUID(value string) (uuid.UUID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return uuid.Nil, ErrInvalidProduct
	}
	return uuid.Parse(value)
}

func positiveNumeric(value string, scale int32) (pgtype.Numeric, error) {
	n, err := optionalNumeric(value, scale)
	if err != nil || !n.Valid || n.Int == nil || n.Int.Sign() <= 0 {
		return pgtype.Numeric{}, ErrInvalidProduct
	}
	return n, nil
}

func nonNegativeNumeric(value string, scale int32) (pgtype.Numeric, error) {
	n, err := optionalNumeric(value, scale)
	if err != nil || !n.Valid || n.Int == nil || n.Int.Sign() < 0 {
		return pgtype.Numeric{}, ErrInvalidProduct
	}
	return n, nil
}

func parseOptionalTime(value string, fallback time.Time) (pgtype.Timestamptz, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgconv.Time(fallback), nil
	}
	return parseRequiredTime(value)
}

func parseNullableTime(value string) (pgtype.Timestamptz, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Timestamptz{}, nil
	}
	return parseRequiredTime(value)
}

func parseRequiredTime(value string) (pgtype.Timestamptz, error) {
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return pgtype.Timestamptz{}, err
	}
	return pgconv.Time(parsed.UTC()), nil
}

func unitCode(unitName string) string {
	code := strings.ToUpper(strings.TrimSpace(unitName))
	code = strings.ReplaceAll(code, " ", "_")
	if code == "" {
		return "UNIT"
	}
	return code
}
