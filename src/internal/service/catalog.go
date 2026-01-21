package service

import (
	"context"
	stderrors "errors"
	"fmt"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// ProductRepository interface (defined here to avoid circular dependency)
type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	GetByID(ctx context.Context, tenantID, productID string) (*models.Product, error)
	GetByCode(ctx context.Context, tenantID, code string) (*models.Product, error)
	Update(ctx context.Context, product *models.Product) error
	Delete(ctx context.Context, tenantID, productID string) error
	List(ctx context.Context, tenantID string, filter ProductFilter) ([]*models.Product, error)
	CheckActive(ctx context.Context, tenantID, productID string) error
}

// ProductFilter is shared with repo package
type ProductFilter interface{}

// ProductService handles product catalog business logic with KPD mapping
type ProductService struct {
	productRepo ProductRepository
	isolation   *IsolationService
	auditLogger AuditLogger
}

// NewProductService creates a new product service
func NewProductService(
	productRepo ProductRepository,
	isolation *IsolationService,
	auditLogger AuditLogger,
) *ProductService {
	return &ProductService{
		productRepo: productRepo,
		isolation:   isolation,
		auditLogger: auditLogger,
	}
}

// Create creates a new catalog product
func (s *ProductService) Create(ctx context.Context, product *models.Product, creatorID string) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, product.TenantID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Validate required fields
	if product.Name == "" {
		return stderrors.New("product name is required")
	}

	// Validate KPD code (mandatory for catalog items)
	if err := s.validateKPDCode(product.KPDCode); err != nil {
		return fmt.Errorf("invalid KPD code: %w", err)
	}

	// Validate product type
	if product.Type != models.ProductTypeProduct && product.Type != models.ProductTypeService {
		return fmt.Errorf("invalid product type: must be 'product' or 'service'")
	}

	// Validate VAT rate
	if product.VATRate < 0 || product.VATRate > 100 {
		return fmt.Errorf("VAT rate must be between 0 and 100")
	}

	// Set default values
	if product.Status == "" {
		product.Status = models.ProductStatusActive
	}
	if product.Currency == "" {
		product.Currency = "EUR"
	}

	// Create product
	if err := s.productRepo.Create(ctx, product); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    creatorID,
		TenantID:   product.TenantID,
		Action:     models.AuditActionCatalogCreated,
		TargetType: "product",
		TargetID:   product.ID,
		Success:    true,
		Details: map[string]interface{}{
			"name":    product.Name,
			"kpd":     product.KPDCode,
			"type":    product.Type,
			"status":  product.Status,
		},
	})

	return nil
}

// GetByID retrieves a product by ID
func (s *ProductService) GetByID(ctx context.Context, tenantID, productID string) (*models.Product, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	return s.productRepo.GetByID(ctx, tenantID, productID)
}

// GetByCode retrieves a product by code within a tenant
func (s *ProductService) GetByCode(ctx context.Context, tenantID, code string) (*models.Product, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	return s.productRepo.GetByCode(ctx, tenantID, code)
}

// Update updates a product
func (s *ProductService) Update(
	ctx context.Context,
	product *models.Product,
	actorID string,
) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, product.TenantID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Validate KPD code if provided
	if product.KPDCode != "" {
		if err := s.validateKPDCode(product.KPDCode); err != nil {
			return fmt.Errorf("invalid KPD code: %w", err)
		}
	}

	// Get existing state for audit
	existing, err := s.productRepo.GetByID(ctx, product.TenantID, product.ID)
	if err != nil {
		return err
	}

	// Update product
	if err := s.productRepo.Update(ctx, product); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:     actorID,
		TenantID:    product.TenantID,
		Action:      models.AuditActionCatalogUpdated,
		TargetType:  "product",
		TargetID:    product.ID,
		BeforeState: map[string]interface{}{"name": existing.Name, "kpd": existing.KPDCode},
		AfterState:  map[string]interface{}{"name": product.Name, "kpd": product.KPDCode},
		Success:     true,
	})

	return nil
}

// Delete soft-deletes a product
func (s *ProductService) Delete(ctx context.Context, tenantID, productID, actorID string) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Delete product
	if err := s.productRepo.Delete(ctx, tenantID, productID); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    actorID,
		TenantID:   tenantID,
		Action:     models.AuditActionCatalogDeleted,
		TargetType: "product",
		TargetID:   productID,
		Success:    true,
	})

	return nil
}

// List lists all products for a tenant with optional filtering
func (s *ProductService) List(ctx context.Context, tenantID string, filter ProductFilter) ([]*models.Product, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	return s.productRepo.List(ctx, tenantID, filter)
}

// ToInvoiceLine converts a product to an invoice line
// This is used when a user selects a catalog item to add to an invoice
func (s *ProductService) ToInvoiceLine(ctx context.Context, tenantID, productID string) (*models.InvoiceLine, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	// Get product
	product, err := s.productRepo.GetByID(ctx, tenantID, productID)
	if err != nil {
		return nil, err
	}

	// Check if product is active
	if !product.IsActive() {
		return nil, apperrors.ErrProductInactive
	}

	// Convert to invoice line
	line := product.ToInvoiceLine()
	return &line, nil
}

// SearchProducts searches for products by name/description/KPD code
// This is used for autocomplete when adding lines to invoices
func (s *ProductService) SearchProducts(ctx context.Context, tenantID, query string, limit int) ([]*models.Product, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	// Build filter
	filter := struct{ Search string; Limit int; Status *models.ProductStatus }{
		Search: query,
		Limit:  limit,
	}
	activeStatus := models.ProductStatusActive
	filter.Status = &activeStatus

	if limit <= 0 {
		filter.Limit = 20 // Default limit
	}

	return s.productRepo.List(ctx, tenantID, filter)
}

// validateKPDCode validates that a KPD code is exactly 6 digits
func (s *ProductService) validateKPDCode(kpd string) error {
	if kpd == "" {
		return apperrors.ErrProductKPDRequired
	}
	if len(kpd) != 6 {
		return apperrors.ErrInvalidKPDCode
	}
	for _, c := range kpd {
		if c < '0' || c > '9' {
			return apperrors.ErrInvalidKPDCode
		}
	}
	return nil
}
