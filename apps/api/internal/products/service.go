package products

import (
	"context"
	"encoding/json"
	"errors"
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
	ErrInvalidProduct       = errors.New("invalid product")
	ErrProductNotFound      = errors.New("product not found")
	ErrDuplicateProductCode = errors.New("duplicate product code")
	ErrProductHasHistory    = errors.New("product has transactions")
)

var validNonDrugTypes = map[string]struct{}{
	"cosmetic":          {},
	"health_supplement": {},
	"medical_device":    {},
	"medical_supply":    {},
	"consumer_good":     {},
}

type Service struct {
	pool   *pgxpool.Pool
	q      *db.Queries
	audits *audit.Writer
}

func NewService(pool *pgxpool.Pool, queries *db.Queries, auditWriter *audit.Writer) *Service {
	return &Service{pool: pool, q: queries, audits: auditWriter}
}

func (s *Service) ListCategoryOptions(ctx context.Context, actor auth.AuthContext, search string, limit int32) ([]ProductCategoryOptionDTO, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.q.ListProductCategoriesForProductForm(ctx, db.ListProductCategoriesForProductFormParams{
		TenantID:   pgconv.UUID(actor.TenantID),
		Search:     strings.TrimSpace(search),
		LimitCount: limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]ProductCategoryOptionDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, ProductCategoryOptionDTO{
			ID:   uuidString(row.ID),
			Code: row.Code,
			Name: row.Name,
		})
	}
	return items, nil
}

func (s *Service) CreateCategoryOption(ctx context.Context, actor auth.AuthContext, req CreateProductCategoryRequest, meta RequestMeta) (ProductCategoryOptionDTO, error) {
	name := strings.TrimSpace(req.Name)
	code := strings.TrimSpace(req.Code)
	if name == "" {
		return ProductCategoryOptionDTO{}, ErrInvalidProduct
	}
	if code == "" {
		code = unitCode(name)
	}
	row, err := s.q.CreateProductCategory(ctx, db.CreateProductCategoryParams{
		TenantID: pgconv.UUID(actor.TenantID),
		Code:     code,
		Name:     name,
	})
	if err != nil {
		return ProductCategoryOptionDTO{}, mapDBError(err)
	}
	dto := ProductCategoryOptionDTO{ID: uuidString(row.ID), Code: row.Code, Name: row.Name}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "products.category.create",
		ResourceType: "product_category",
		ResourceID:   pgconv.FromUUID(row.ID),
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
		AfterData:    mustJSON(dto),
	})
	return dto, nil
}

func (s *Service) ListManufacturerOptions(ctx context.Context, actor auth.AuthContext, search string, limit int32) ([]ManufacturerOptionDTO, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.q.ListManufacturersForProductForm(ctx, db.ListManufacturersForProductFormParams{
		TenantID:   pgconv.UUID(actor.TenantID),
		Search:     strings.TrimSpace(search),
		LimitCount: limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]ManufacturerOptionDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, ManufacturerOptionDTO{
			ID:      uuidString(row.ID),
			Code:    row.Code,
			Name:    row.Name,
			Country: textString(row.Country),
		})
	}
	return items, nil
}

func (s *Service) List(ctx context.Context, actor auth.AuthContext, req ListProductsRequest) (ProductListResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	categoryID, err := optionalUUID(req.CategoryID)
	if err != nil {
		return ProductListResponse{}, ErrInvalidProduct
	}
	rows, err := s.q.ListProducts(ctx, db.ListProductsParams{
		TenantID:    pgconv.UUID(actor.TenantID),
		Search:      pgconv.Text(strings.TrimSpace(req.Search)),
		ProductType: pgconv.Text(normalizeProductType(req.ProductType)),
		Status:      pgconv.Text(normalizeStatus(req.Status)),
		CategoryID:  categoryID,
		OffsetCount: (page - 1) * pageSize,
		LimitCount:  pageSize,
	})
	if err != nil {
		return ProductListResponse{}, err
	}
	items := make([]ProductSummaryDTO, 0, len(rows))
	var total int64
	for _, row := range rows {
		if total == 0 {
			total = row.TotalCount
		}
		items = append(items, summaryDTO(row))
	}
	totalPages := int32(0)
	if total > 0 {
		totalPages = int32((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return ProductListResponse{
		Data:       items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) QuickSearch(ctx context.Context, actor auth.AuthContext, req QuickSearchRequest) ([]QuickSearchItemDTO, error) {
	search := strings.TrimSpace(req.Search)
	if search == "" {
		return []QuickSearchItemDTO{}, nil
	}
	limit := req.Limit
	if limit <= 0 || limit > 30 {
		limit = 10
	}
	branchID, err := optionalUUID(req.BranchID)
	if err != nil {
		return nil, ErrInvalidProduct
	}
	rows, err := s.q.QuickSearchProducts(ctx, db.QuickSearchProductsParams{
		TenantID:   pgconv.UUID(actor.TenantID),
		Search:     search,
		BranchID:   branchID,
		LimitCount: limit,
	})
	if err != nil {
		return nil, err
	}
	items := make([]QuickSearchItemDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, QuickSearchItemDTO{
			ProductID:            uuidString(row.ProductID),
			ProductCode:          row.ProductCode,
			ProductName:          row.ProductName,
			ProductType:          row.ProductType,
			Status:               row.Status,
			UnitID:               uuidString(row.UnitID),
			UnitName:             row.UnitName,
			FactorToBase:         numericString(row.FactorToBase, 6),
			MatchedBarcode:       textString(row.MatchedBarcode),
			SalePrice:            numericString(row.SalePrice, 2),
			ActiveIngredient:     textString(row.ActiveIngredient),
			PrescriptionRequired: boolValue(row.PrescriptionRequired),
		})
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, actor auth.AuthContext, productID uuid.UUID) (ProductDetailDTO, error) {
	row, err := s.q.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProductDetailDTO{}, ErrProductNotFound
		}
		return ProductDetailDTO{}, err
	}
	return detailDTO(row), nil
}

func (s *Service) Create(ctx context.Context, actor auth.AuthContext, req UpsertProductRequest, meta RequestMeta) (ProductDetailDTO, error) {
	normalized, err := normalizeRequest(req)
	if err != nil {
		return ProductDetailDTO{}, err
	}
	exists, err := s.q.ProductCodeExists(ctx, db.ProductCodeExistsParams{
		TenantID: pgconv.UUID(actor.TenantID),
		Code:     normalized.Code,
	})
	if err != nil {
		return ProductDetailDTO{}, err
	}
	if exists {
		return ProductDetailDTO{}, ErrDuplicateProductCode
	}
	if err := s.resolveFreeTextReferences(ctx, actor, &normalized); err != nil {
		return ProductDetailDTO{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ProductDetailDTO{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.q.WithTx(tx)
	product, err := qtx.CreateProduct(ctx, createProductParams(actor, normalized))
	if err != nil {
		return ProductDetailDTO{}, mapDBError(err)
	}
	productID := pgconv.FromUUID(product.ID)
	if _, err := qtx.CreateProductUnit(ctx, db.CreateProductUnitParams{
		TenantID:       pgconv.UUID(actor.TenantID),
		ProductID:      pgconv.UUID(productID),
		Code:           "BASE",
		UnitName:       normalized.BaseUnitName,
		FactorToBase:   numericFromInt(1),
		IsBase:         true,
		IsPurchaseUnit: true,
		IsSaleUnit:     true,
		CreatedBy:      pgconv.UUID(actor.UserID),
		UpdatedBy:      pgconv.UUID(actor.UserID),
	}); err != nil {
		return ProductDetailDTO{}, mapDBError(err)
	}
	if normalized.ProductType == "drug" {
		if _, err := qtx.CreateDrugDetails(ctx, createDrugDetailsParams(actor, productID, *normalized.DrugDetails)); err != nil {
			return ProductDetailDTO{}, mapDBError(err)
		}
	}
	after, err := qtx.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		return ProductDetailDTO{}, err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "products.create",
		ResourceType: "product",
		ResourceID:   productID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
		AfterData:    mustJSON(detailDTO(after)),
	})
	if err := tx.Commit(ctx); err != nil {
		return ProductDetailDTO{}, err
	}
	return detailDTO(after), nil
}

func (s *Service) Update(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, req UpsertProductRequest, meta RequestMeta) (ProductDetailDTO, error) {
	normalized, err := normalizeRequest(req)
	if err != nil {
		return ProductDetailDTO{}, err
	}
	exists, err := s.q.ProductCodeExists(ctx, db.ProductCodeExistsParams{
		TenantID:  pgconv.UUID(actor.TenantID),
		Code:      normalized.Code,
		ExcludeID: pgconv.UUID(productID),
	})
	if err != nil {
		return ProductDetailDTO{}, err
	}
	if exists {
		return ProductDetailDTO{}, ErrDuplicateProductCode
	}
	if err := s.resolveFreeTextReferences(ctx, actor, &normalized); err != nil {
		return ProductDetailDTO{}, err
	}
	before, err := s.q.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProductDetailDTO{}, ErrProductNotFound
		}
		return ProductDetailDTO{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ProductDetailDTO{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.q.WithTx(tx)
	if _, err := qtx.UpdateProduct(ctx, updateProductParams(actor, productID, normalized)); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProductDetailDTO{}, ErrProductNotFound
		}
		return ProductDetailDTO{}, mapDBError(err)
	}
	if normalized.ProductType == "drug" {
		if _, err := qtx.UpsertDrugDetails(ctx, upsertDrugDetailsParams(actor, productID, *normalized.DrugDetails)); err != nil {
			return ProductDetailDTO{}, mapDBError(err)
		}
	} else if err := qtx.DeleteDrugDetails(ctx, db.DeleteDrugDetailsParams{
		TenantID:  pgconv.UUID(actor.TenantID),
		ProductID: pgconv.UUID(productID),
	}); err != nil {
		return ProductDetailDTO{}, err
	}
	after, err := qtx.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		return ProductDetailDTO{}, err
	}
	audit.NewWriter(qtx).Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "products.update",
		ResourceType: "product",
		ResourceID:   productID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
		BeforeData:   mustJSON(detailDTO(before)),
		AfterData:    mustJSON(detailDTO(after)),
	})
	if err := tx.Commit(ctx); err != nil {
		return ProductDetailDTO{}, err
	}
	return detailDTO(after), nil
}

func (s *Service) StopSelling(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, meta RequestMeta) (ProductDetailDTO, error) {
	before, err := s.q.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ProductDetailDTO{}, ErrProductNotFound
		}
		return ProductDetailDTO{}, err
	}
	_, err = s.q.StopSellingProduct(ctx, db.StopSellingProductParams{
		TenantID:  pgconv.UUID(actor.TenantID),
		ID:        pgconv.UUID(productID),
		StoppedBy: pgconv.UUID(actor.UserID),
	})
	if err != nil {
		return ProductDetailDTO{}, mapDBError(err)
	}
	after, err := s.q.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		return ProductDetailDTO{}, err
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "products.stop_selling",
		ResourceType: "product",
		ResourceID:   productID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
		BeforeData:   mustJSON(detailDTO(before)),
		AfterData:    mustJSON(detailDTO(after)),
	})
	return detailDTO(after), nil
}

func (s *Service) SoftDelete(ctx context.Context, actor auth.AuthContext, productID uuid.UUID, meta RequestMeta) error {
	before, err := s.q.GetProductDetail(ctx, db.GetProductDetailParams{
		TenantID: pgconv.UUID(actor.TenantID),
		ID:       pgconv.UUID(productID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProductNotFound
		}
		return err
	}
	hasHistory, err := s.q.ProductHasTransactions(ctx, db.ProductHasTransactionsParams{
		TenantID:  pgconv.UUID(actor.TenantID),
		ProductID: pgconv.UUID(productID),
	})
	if err != nil {
		return err
	}
	if hasHistory {
		return ErrProductHasHistory
	}
	after, err := s.q.SoftDeleteProduct(ctx, db.SoftDeleteProductParams{
		TenantID:  pgconv.UUID(actor.TenantID),
		ID:        pgconv.UUID(productID),
		DeletedBy: pgconv.UUID(actor.UserID),
	})
	if err != nil {
		return mapDBError(err)
	}
	s.audits.Write(ctx, audit.Entry{
		TenantID:     actor.TenantID,
		UserID:       actor.UserID,
		Action:       "products.delete",
		ResourceType: "product",
		ResourceID:   productID,
		IPAddress:    meta.IPAddress,
		UserAgent:    meta.UserAgent,
		BeforeData:   mustJSON(detailDTO(before)),
		AfterData:    mustJSON(productDTO(after)),
	})
	return nil
}

func (s *Service) resolveFreeTextReferences(ctx context.Context, actor auth.AuthContext, req *normalizedRequest) error {
	if req.ManufacturerID.Valid || req.ManufacturerName == "" {
		return nil
	}
	manufacturerID, err := s.resolveManufacturer(ctx, actor, req.ManufacturerName, req.CountryOfOrigin)
	if err != nil {
		return err
	}
	req.ManufacturerID = manufacturerID
	return nil
}

type normalizedRequest struct {
	Code             string
	Name             string
	ProductType      string
	CategoryID       pgtype.UUID
	ManufacturerID   pgtype.UUID
	ManufacturerName string
	PackageSpec      string
	CountryOfOrigin  string
	Weight           pgtype.Numeric
	Note             string
	NonDrugType      string
	StorageCondition string
	BaseUnitName     string
	DrugDetails      *normalizedDrugDetails
}

type normalizedDrugDetails struct {
	ActiveIngredient      string
	Strength              string
	DosageForm            string
	RouteOfAdministration string
	RegistrationNumber    string
	DrugGroupID           pgtype.UUID
	PrescriptionRequired  bool
	StorageCondition      string
	SpecialControlled     bool
}

func normalizeRequest(req UpsertProductRequest) (normalizedRequest, error) {
	productType := normalizeProductType(req.ProductType)
	if productType == "" {
		productType = "drug"
	}
	if productType != "drug" && productType != "non_drug" {
		return normalizedRequest{}, ErrInvalidProduct
	}
	code := strings.TrimSpace(req.Code)
	name := strings.TrimSpace(req.Name)
	baseUnitName := strings.TrimSpace(req.BaseUnitName)
	if code == "" || name == "" || baseUnitName == "" {
		return normalizedRequest{}, ErrInvalidProduct
	}
	categoryID, err := optionalUUID(req.CategoryID)
	if err != nil {
		return normalizedRequest{}, ErrInvalidProduct
	}
	manufacturerID, err := optionalUUID(req.ManufacturerID)
	if err != nil {
		return normalizedRequest{}, ErrInvalidProduct
	}
	weight, err := optionalNumeric(req.Weight, 6)
	if err != nil {
		return normalizedRequest{}, ErrInvalidProduct
	}
	normalized := normalizedRequest{
		Code:             code,
		Name:             name,
		ProductType:      productType,
		CategoryID:       categoryID,
		ManufacturerID:   manufacturerID,
		ManufacturerName: strings.TrimSpace(req.ManufacturerName),
		PackageSpec:      strings.TrimSpace(req.PackageSpec),
		CountryOfOrigin:  strings.TrimSpace(req.CountryOfOrigin),
		Weight:           weight,
		Note:             strings.TrimSpace(req.Note),
		StorageCondition: strings.TrimSpace(req.StorageCondition),
		BaseUnitName:     baseUnitName,
	}
	if productType == "drug" {
		if req.DrugDetails == nil {
			return normalizedRequest{}, ErrInvalidProduct
		}
		details, err := normalizeDrugDetails(*req.DrugDetails)
		if err != nil {
			return normalizedRequest{}, err
		}
		normalized.DrugDetails = &details
		return normalized, nil
	}
	nonDrugType := strings.TrimSpace(req.NonDrugType)
	if _, ok := validNonDrugTypes[nonDrugType]; !ok {
		return normalizedRequest{}, ErrInvalidProduct
	}
	normalized.NonDrugType = nonDrugType
	return normalized, nil
}

func normalizeDrugDetails(req DrugDetailsRequest) (normalizedDrugDetails, error) {
	activeIngredient := strings.TrimSpace(req.ActiveIngredient)
	if activeIngredient == "" {
		return normalizedDrugDetails{}, ErrInvalidProduct
	}
	drugGroupID, err := optionalUUID(req.DrugGroupID)
	if err != nil {
		return normalizedDrugDetails{}, ErrInvalidProduct
	}
	return normalizedDrugDetails{
		ActiveIngredient:      activeIngredient,
		Strength:              strings.TrimSpace(req.Strength),
		DosageForm:            strings.TrimSpace(req.DosageForm),
		RouteOfAdministration: strings.TrimSpace(req.RouteOfAdministration),
		RegistrationNumber:    strings.TrimSpace(req.RegistrationNumber),
		DrugGroupID:           drugGroupID,
		PrescriptionRequired:  req.PrescriptionRequired,
		StorageCondition:      strings.TrimSpace(req.StorageCondition),
		SpecialControlled:     req.SpecialControlled,
	}, nil
}

func createProductParams(actor auth.AuthContext, req normalizedRequest) db.CreateProductParams {
	return db.CreateProductParams{
		TenantID:         pgconv.UUID(actor.TenantID),
		Code:             req.Code,
		Name:             req.Name,
		ProductType:      req.ProductType,
		CategoryID:       req.CategoryID,
		ManufacturerID:   req.ManufacturerID,
		PackageSpec:      pgconv.Text(req.PackageSpec),
		CountryOfOrigin:  pgconv.Text(req.CountryOfOrigin),
		Weight:           req.Weight,
		Note:             pgconv.Text(req.Note),
		NonDrugType:      pgconv.Text(req.NonDrugType),
		StorageCondition: pgconv.Text(req.StorageCondition),
		BaseUnitName:     req.BaseUnitName,
		CreatedBy:        pgconv.UUID(actor.UserID),
		UpdatedBy:        pgconv.UUID(actor.UserID),
	}
}

func updateProductParams(actor auth.AuthContext, productID uuid.UUID, req normalizedRequest) db.UpdateProductParams {
	return db.UpdateProductParams{
		TenantID:         pgconv.UUID(actor.TenantID),
		ID:               pgconv.UUID(productID),
		Code:             req.Code,
		Name:             req.Name,
		ProductType:      req.ProductType,
		CategoryID:       req.CategoryID,
		ManufacturerID:   req.ManufacturerID,
		PackageSpec:      pgconv.Text(req.PackageSpec),
		CountryOfOrigin:  pgconv.Text(req.CountryOfOrigin),
		Weight:           req.Weight,
		Note:             pgconv.Text(req.Note),
		NonDrugType:      pgconv.Text(req.NonDrugType),
		StorageCondition: pgconv.Text(req.StorageCondition),
		BaseUnitName:     req.BaseUnitName,
		UpdatedBy:        pgconv.UUID(actor.UserID),
	}
}

func createDrugDetailsParams(actor auth.AuthContext, productID uuid.UUID, details normalizedDrugDetails) db.CreateDrugDetailsParams {
	return db.CreateDrugDetailsParams{
		TenantID:              pgconv.UUID(actor.TenantID),
		ProductID:             pgconv.UUID(productID),
		ActiveIngredient:      details.ActiveIngredient,
		Strength:              pgconv.Text(details.Strength),
		DosageForm:            pgconv.Text(details.DosageForm),
		RouteOfAdministration: pgconv.Text(details.RouteOfAdministration),
		RegistrationNumber:    pgconv.Text(details.RegistrationNumber),
		DrugGroupID:           details.DrugGroupID,
		PrescriptionRequired:  details.PrescriptionRequired,
		StorageCondition:      pgconv.Text(details.StorageCondition),
		SpecialControlled:     details.SpecialControlled,
		CreatedBy:             pgconv.UUID(actor.UserID),
		UpdatedBy:             pgconv.UUID(actor.UserID),
	}
}

func upsertDrugDetailsParams(actor auth.AuthContext, productID uuid.UUID, details normalizedDrugDetails) db.UpsertDrugDetailsParams {
	return db.UpsertDrugDetailsParams{
		TenantID:              pgconv.UUID(actor.TenantID),
		ProductID:             pgconv.UUID(productID),
		ActiveIngredient:      details.ActiveIngredient,
		Strength:              pgconv.Text(details.Strength),
		DosageForm:            pgconv.Text(details.DosageForm),
		RouteOfAdministration: pgconv.Text(details.RouteOfAdministration),
		RegistrationNumber:    pgconv.Text(details.RegistrationNumber),
		DrugGroupID:           details.DrugGroupID,
		PrescriptionRequired:  details.PrescriptionRequired,
		StorageCondition:      pgconv.Text(details.StorageCondition),
		SpecialControlled:     details.SpecialControlled,
		UpdatedBy:             pgconv.UUID(actor.UserID),
	}
}

func summaryDTO(row db.ListProductsRow) ProductSummaryDTO {
	return ProductSummaryDTO{
		ID:                   uuidString(row.ID),
		Code:                 row.Code,
		Name:                 row.Name,
		ProductType:          row.ProductType,
		Status:               row.Status,
		CategoryID:           uuidString(row.CategoryID),
		CategoryName:         textString(row.CategoryName),
		ManufacturerID:       uuidString(row.ManufacturerID),
		ManufacturerName:     textString(row.ManufacturerName),
		BaseUnitName:         row.BaseUnitName,
		ActiveIngredient:     textString(row.ActiveIngredient),
		Strength:             textString(row.Strength),
		DosageForm:           textString(row.DosageForm),
		RegistrationNumber:   textString(row.RegistrationNumber),
		PrescriptionRequired: boolValue(row.PrescriptionRequired),
		CreatedAt:            timeString(row.CreatedAt),
		UpdatedAt:            timeString(row.UpdatedAt),
	}
}

func detailDTO(row db.GetProductDetailRow) ProductDetailDTO {
	dto := ProductDetailDTO{
		ID:               uuidString(row.ID),
		Code:             row.Code,
		Name:             row.Name,
		ProductType:      row.ProductType,
		Status:           row.Status,
		CategoryID:       uuidString(row.CategoryID),
		CategoryName:     textString(row.CategoryName),
		ManufacturerID:   uuidString(row.ManufacturerID),
		ManufacturerName: textString(row.ManufacturerName),
		PackageSpec:      textString(row.PackageSpec),
		CountryOfOrigin:  textString(row.CountryOfOrigin),
		Weight:           numericString(row.Weight, 6),
		Note:             textString(row.Note),
		NonDrugType:      textString(row.NonDrugType),
		StorageCondition: textString(row.StorageCondition),
		BaseUnitName:     row.BaseUnitName,
		CreatedAt:        timeString(row.CreatedAt),
		CreatedBy:        uuidString(row.CreatedBy),
		UpdatedAt:        timeString(row.UpdatedAt),
		UpdatedBy:        uuidString(row.UpdatedBy),
		StoppedAt:        timeString(row.StoppedAt),
		StoppedBy:        uuidString(row.StoppedBy),
	}
	if row.ActiveIngredient.Valid {
		dto.DrugDetails = &DrugDetailsDTO{
			ActiveIngredient:      row.ActiveIngredient.String,
			Strength:              textString(row.Strength),
			DosageForm:            textString(row.DosageForm),
			RouteOfAdministration: textString(row.RouteOfAdministration),
			RegistrationNumber:    textString(row.RegistrationNumber),
			DrugGroupID:           uuidString(row.DrugGroupID),
			DrugGroupName:         textString(row.DrugGroupName),
			PrescriptionRequired:  boolValue(row.PrescriptionRequired),
			SpecialControlled:     boolValue(row.SpecialControlled),
		}
	}
	return dto
}

func productDTO(row db.Product) ProductDetailDTO {
	return ProductDetailDTO{
		ID:               uuidString(row.ID),
		Code:             row.Code,
		Name:             row.Name,
		ProductType:      row.ProductType,
		Status:           row.Status,
		CategoryID:       uuidString(row.CategoryID),
		ManufacturerID:   uuidString(row.ManufacturerID),
		PackageSpec:      textString(row.PackageSpec),
		CountryOfOrigin:  textString(row.CountryOfOrigin),
		Weight:           numericString(row.Weight, 6),
		Note:             textString(row.Note),
		NonDrugType:      textString(row.NonDrugType),
		StorageCondition: textString(row.StorageCondition),
		BaseUnitName:     row.BaseUnitName,
		CreatedAt:        timeString(row.CreatedAt),
		CreatedBy:        uuidString(row.CreatedBy),
		UpdatedAt:        timeString(row.UpdatedAt),
		UpdatedBy:        uuidString(row.UpdatedBy),
		StoppedAt:        timeString(row.StoppedAt),
		StoppedBy:        uuidString(row.StoppedBy),
	}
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

func uuidString(value pgtype.UUID) string {
	id := pgconv.FromUUID(value)
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

func textString(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func boolValue(value pgtype.Bool) bool {
	return value.Valid && value.Bool
}

func timeString(value pgtype.Timestamptz) string {
	if !value.Valid {
		return ""
	}
	return value.Time.UTC().Format(time.RFC3339)
}

func optionalNumeric(value string, scale int32) (pgtype.Numeric, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", ""))
	if value == "" {
		return pgtype.Numeric{}, nil
	}
	return numericFromString(value, scale)
}

func numericFromInt(value int64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(value), Exp: 0, Valid: true}
}

func numericFromString(value string, maxScale int32) (pgtype.Numeric, error) {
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
		return pgtype.Numeric{}, ErrInvalidProduct
	}
	for _, r := range whole + fraction {
		if r < '0' || r > '9' {
			return pgtype.Numeric{}, ErrInvalidProduct
		}
	}
	raw := strings.TrimLeft(whole+fraction, "0")
	if raw == "" {
		raw = "0"
	}
	intValue := new(big.Int)
	if _, ok := intValue.SetString(raw, 10); !ok {
		return pgtype.Numeric{}, ErrInvalidProduct
	}
	if negative {
		intValue.Neg(intValue)
	}
	return pgtype.Numeric{Int: intValue, Exp: -int32(len(fraction)), Valid: true}, nil
}

func numericString(value pgtype.Numeric, scale int) string {
	if !value.Valid || value.Int == nil {
		return ""
	}
	numerator := new(big.Int).Set(value.Int)
	denominator := big.NewInt(1)
	if value.Exp >= 0 {
		numerator.Mul(numerator, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(value.Exp)), nil))
	} else {
		denominator.Exp(big.NewInt(10), big.NewInt(int64(-value.Exp)), nil)
	}
	return new(big.Rat).SetFrac(numerator, denominator).FloatString(scale)
}

func normalizeProductType(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func normalizeStatus(value string) string {
	status := strings.ToLower(strings.TrimSpace(value))
	if status != "active" && status != "stopped" {
		return ""
	}
	return status
}

func mustJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return data
}

func mapDBError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrProductNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			if strings.Contains(pgErr.ConstraintName, "idx_products_tenant_code_active") {
				return ErrDuplicateProductCode
			}
			return ErrInvalidProduct
		case "23503", "23514":
			return ErrInvalidProduct
		}
	}
	return err
}
