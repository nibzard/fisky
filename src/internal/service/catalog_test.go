package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// mockProductRepository is a mock implementation of ProductRepository for testing
type mockProductRepository struct {
	products map[string]map[string]*models.Product // tenantID -> productID -> product
}

func newMockProductRepository() *mockProductRepository {
	return &mockProductRepository{
		products: make(map[string]map[string]*models.Product),
	}
}

func (m *mockProductRepository) Create(ctx context.Context, product *models.Product) error {
	if product.TenantID == "" {
		return errors.ErrInvalidTenantID
	}
	if product.Name == "" {
		return errors.ErrProductNameRequired
	}
	if product.KPDCode == "" {
		return errors.ErrProductKPDRequired
	}
	if len(product.KPDCode) != 6 {
		return errors.ErrInvalidKPDCode
	}
	if product.VATRate < 0 || product.VATRate > 100 {
		return errors.ErrInvalidVATRate
	}
	if product.Type != models.ProductTypeProduct && product.Type != models.ProductTypeService {
		return errors.ErrInvalidProductType
	}

	if _, ok := m.products[product.TenantID]; !ok {
		m.products[product.TenantID] = make(map[string]*models.Product)
	}

	if product.Code != "" {
		for _, p := range m.products[product.TenantID] {
			if p.Code == product.Code {
				return errors.ErrProductExists
			}
		}
	}

	product.ID = "prod_" + time.Now().Format("20060102150405")
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	m.products[product.TenantID][product.ID] = product
	return nil
}

func (m *mockProductRepository) GetByID(ctx context.Context, tenantID, productID string) (*models.Product, error) {
	if tenantID == "" {
		return nil, errors.ErrInvalidTenantID
	}
	if productID == "" {
		return nil, errors.ErrInvalidProductID
	}

	if tenantantProducts, ok := m.products[tenantID]; ok {
		if product, ok := tenantantProducts[productID]; ok {
			return product, nil
		}
	}
	return nil, errors.ErrProductNotFound
}

func (m *mockProductRepository) GetByCode(ctx context.Context, tenantID, code string) (*models.Product, error) {
	if tenantID == "" {
		return nil, errors.ErrInvalidTenantID
	}
	if code == "" {
		return nil, errors.ErrInvalidProductID
	}

	if tenantantProducts, ok := m.products[tenantID]; ok {
		for _, p := range tenantantProducts {
			if p.Code == code {
				return p, nil
			}
		}
	}
	return nil, errors.ErrProductNotFound
}

func (m *mockProductRepository) Update(ctx context.Context, product *models.Product) error {
	existing, err := m.GetByID(product.TenantID, product.ID)
	if err != nil {
		return err
	}
	if existing.DeletedAt != nil {
		return errors.ErrProductDeleted
	}

	if product.KPDCode != "" && len(product.KPDCode) != 6 {
		return errors.ErrInvalidKPDCode
	}

	if product.VATRate < 0 || product.VATRate > 100 {
		return errors.ErrInvalidVATRate
	}

	if product.Code != "" && product.Code != existing.Code {
		for _, p := range m.products[product.TenantID] {
			if p.Code == product.Code && p.ID != product.ID {
				return errors.ErrProductExists
			}
		}
	}

	product.UpdatedAt = time.Now()
	m.products[product.TenantID][product.ID] = product
	return nil
}

func (m *mockProductRepository) Delete(ctx context.Context, tenantID, productID string) error {
	product, err := m.GetByID(ctx, tenantID, productID)
	if err != nil {
		return err
	}

	now := time.Now()
	product.DeletedAt = &now
	product.Status = models.ProductStatusDeleted
	product.UpdatedAt = now
	return nil
}

func (m *mockProductRepository) List(ctx context.Context, tenantID string, filter interface{}) ([]*models.Product, error) {
	var result []*models.Product
	if tenantantProducts, ok := m.products[tenantID]; ok {
		for _, p := range tenantantProducts {
			if p.DeletedAt == nil {
				result = append(result, p)
			}
		}
	}
	return result, nil
}

func (m *mockProductRepository) CheckActive(ctx context.Context, tenantID, productID string) error {
	product, err := m.GetByID(ctx, tenantID, productID)
	if err != nil {
		return err
	}
	if !product.IsActive() {
		if product.Status == models.ProductStatusInactive {
			return errors.ErrProductInactive
		}
		return errors.ErrProductDeleted
	}
	return nil
}

// mockIsolationService is a mock implementation for testing
type mockIsolationService struct {
	validateTenantAccessErr error
	requireWriteAccessErr   error
	isAdmin                 bool
}

func (m *mockIsolationService) ValidateTenantAccess(ctx context.Context, tenantID string) error {
	return m.validateTenantAccessErr
}

func (m *mockIsolationService) RequireWriteAccess(ctx context.Context) error {
	return m.requireWriteAccessErr
}

func (m *mockIsolationService) IsAdmin(ctx context.Context) bool {
	return m.isAdmin
}

// mockAuditLogger is a mock implementation for testing
type catalogMockAuditLogger struct {
	entries []*models.AuditLog
}

func (m *catalogMockAuditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	m.entries = append(m.entries, entry)
	return nil
}

func TestProductService_Create(t *testing.T) {
	ctx := context.Background()
	productRepo := newMockProductRepository()
	isolation := &mockIsolationService{}
	auditLogger := &catalogMockAuditLogger{}

	service := NewProductService(productRepo, isolation, auditLogger)

	tests := []struct {
		name        string
		product     *models.Product
		creatorID   string
		wantErr     error
		checkAudit  bool
	}{
		{
			name: "valid product",
			product: &models.Product{
				TenantID:    "tenant1",
				Type:        models.ProductTypeService,
				Code:        "SVC001",
				Name:        "Web Development",
				Description: "Custom web development services",
				KPDCode:     "620000",
				Unit:        "HUR",
				UnitPrice:   50.00,
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				Currency:    "EUR",
				Status:      models.ProductStatusActive,
			},
			creatorID:  "user1",
			wantErr:    nil,
			checkAudit: true,
		},
		{
			name: "product without code",
			product: &models.Product{
				TenantID:    "tenant1",
				Type:        models.ProductTypeProduct,
				Name:        "Office Chair",
				KPDCode:     "391000",
				Unit:        "EA",
				UnitPrice:   150.00,
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
			creatorID:  "user1",
			wantErr:    nil,
			checkAudit: true,
		},
		{
			name: "missing name",
			product: &models.Product{
				TenantID:  "tenant1",
				Type:      models.ProductTypeService,
				KPDCode:   "620000",
				UnitPrice: 50.00,
				VATRate:   25.0,
			},
			creatorID: "user1",
			wantErr:   errors.New("product name is required"),
		},
		{
			name: "invalid KPD code - too short",
			product: &models.Product{
				TenantID:  "tenant1",
				Type:      models.ProductTypeService,
				Name:      "Service",
				KPDCode:   "62000",
				UnitPrice: 50.00,
				VATRate:   25.0,
			},
			creatorID: "user1",
			wantErr:   errors.ErrInvalidKPDCode,
		},
		{
			name: "invalid KPD code - contains letters",
			product: &models.Product{
				TenantID:  "tenant1",
				Type:      models.ProductTypeService,
				Name:      "Service",
				KPDCode:   "62000A",
				UnitPrice: 50.00,
				VATRate:   25.0,
			},
			creatorID: "user1",
			wantErr:   errors.ErrInvalidKPDCode,
		},
		{
			name: "invalid VAT rate - negative",
			product: &models.Product{
				TenantID:  "tenant1",
				Type:      models.ProductTypeService,
				Name:      "Service",
				KPDCode:   "620000",
				UnitPrice: 50.00,
				VATRate:   -5.0,
			},
			creatorID: "user1",
			wantErr:   errors.New("VAT rate must be between 0 and 100"),
		},
		{
			name: "invalid VAT rate - too high",
			product: &models.Product{
				TenantID:  "tenant1",
				Type:      models.ProductTypeService,
				Name:      "Service",
				KPDCode:   "620000",
				UnitPrice: 50.00,
				VATRate:   105.0,
			},
			creatorID: "user1",
			wantErr:   errors.New("VAT rate must be between 0 and 100"),
		},
		{
			name: "invalid product type",
			product: &models.Product{
				TenantID:  "tenant1",
				Type:      "invalid",
				Name:      "Service",
				KPDCode:   "620000",
				UnitPrice: 50.00,
				VATRate:   25.0,
			},
			creatorID: "user1",
			wantErr:   errors.New("invalid product type: must be 'product' or 'service'"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auditLogger.entries = nil // Clear audit log
			err := service.Create(ctx, tt.product, tt.creatorID)

			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Create() unexpected error = %v", err)
				return
			}

			if tt.product.ID == "" {
				t.Error("Create() did not set product ID")
			}

			if tt.checkAudit && len(auditLogger.entries) != 1 {
				t.Errorf("Create() expected 1 audit entry, got %d", len(auditLogger.entries))
			}

			if tt.checkAudit && len(auditLogger.entries) > 0 {
				entry := auditLogger.entries[0]
				if entry.Action != models.AuditActionCatalogCreated {
					t.Errorf("Create() audit action = %v, want %v", entry.Action, models.AuditActionCatalogCreated)
				}
			}
		})
	}
}

func TestProductService_GetByID(t *testing.T) {
	ctx := context.Background()
	productRepo := newMockProductRepository()
	isolation := &mockIsolationService{}
	auditLogger := &catalogMockAuditLogger{}

	service := NewProductService(productRepo, isolation, auditLogger)

	// Create a test product first
	product := &models.Product{
		TenantID:    "tenant1",
		Type:        models.ProductTypeService,
		Name:        "Test Service",
		KPDCode:     "620000",
		UnitPrice:   100.00,
		VATCategory: models.VATCategoryStandard,
		VATRate:     25.0,
	}
	_ = productRepo.Create(ctx, product)

	// Test isolation error
	isolation.validateTenantAccessErr = errors.ErrUnauthorized

	_, err := service.GetByID(ctx, "tenant1", product.ID)
	if err != errors.ErrUnauthorized {
		t.Errorf("GetByID() expected unauthorized error, got %v", err)
	}

	// Reset isolation
	isolation.validateTenantAccessErr = nil

	// Test successful get
	found, err := service.GetByID(ctx, "tenant1", product.ID)
	if err != nil {
		t.Errorf("GetByID() unexpected error = %v", err)
	}
	if found.Name != "Test Service" {
		t.Errorf("GetByID() name = %v, want %v", found.Name, "Test Service")
	}
}

func TestProductService_Delete(t *testing.T) {
	ctx := context.Background()
	productRepo := newMockProductRepository()
	isolation := &mockIsolationService{}
	auditLogger := &catalogMockAuditLogger{}

	service := NewProductService(productRepo, isolation, auditLogger)

	// Create a test product first
	product := &models.Product{
		TenantID:    "tenant1",
		Type:        models.ProductTypeService,
		Name:        "Test Service",
		KPDCode:     "620000",
		UnitPrice:   100.00,
		VATCategory: models.VATCategoryStandard,
		VATRate:     25.0,
	}
	_ = productRepo.Create(ctx, product)

	// Delete the product
	err := service.Delete(ctx, "tenant1", product.ID, "user1")
	if err != nil {
		t.Errorf("Delete() unexpected error = %v", err)
	}

	// Verify product is soft-deleted
	found, _ := productRepo.GetByID(ctx, "tenant1", product.ID)
	if found.DeletedAt == nil {
		t.Error("Delete() did not soft-delete the product")
	}

	// Check audit log
	if len(auditLogger.entries) != 1 {
		t.Errorf("Delete() expected 1 audit entry, got %d", len(auditLogger.entries))
	}
	if len(auditLogger.entries) > 0 {
		entry := auditLogger.entries[0]
		if entry.Action != models.AuditActionCatalogDeleted {
			t.Errorf("Delete() audit action = %v, want %v", entry.Action, models.AuditActionCatalogDeleted)
		}
	}
}

func TestProductService_ToInvoiceLine(t *testing.T) {
	ctx := context.Background()
	productRepo := newMockProductRepository()
	isolation := &mockIsolationService{}
	auditLogger := &catalogMockAuditLogger{}

	service := NewProductService(productRepo, isolation, auditLogger)

	// Create a test product
	product := &models.Product{
		TenantID:    "tenant1",
		Type:        models.ProductTypeService,
		Name:        "Web Development",
		KPDCode:     "620000",
		Unit:        "HUR",
		UnitPrice:   50.00,
		VATCategory: models.VATCategoryStandard,
		VATRate:     25.0,
	}
	_ = productRepo.Create(ctx, product)

	// Test conversion to invoice line
	line, err := service.ToInvoiceLine(ctx, "tenant1", product.ID)
	if err != nil {
		t.Errorf("ToInvoiceLine() unexpected error = %v", err)
	}

	if line.Description != "Web Development" {
		t.Errorf("ToInvoiceLine() description = %v, want %v", line.Description, "Web Development")
	}
	if line.KPDCode != "620000" {
		t.Errorf("ToInvoiceLine() KPD code = %v, want %v", line.KPDCode, "620000")
	}
	if line.Unit != "HUR" {
		t.Errorf("ToInvoiceLine() unit = %v, want %v", line.Unit, "HUR")
	}
	if line.UnitPrice != 50.00 {
		t.Errorf("ToInvoiceLine() unit price = %v, want %v", line.UnitPrice, 50.00)
	}
	if line.VATRate != 25.0 {
		t.Errorf("ToInvoiceLine() VAT rate = %v, want %v", line.VATRate, 25.0)
	}
	if line.ItemID != product.ID {
		t.Errorf("ToInvoiceLine() item ID = %v, want %v", line.ItemID, product.ID)
	}

	// Test with inactive product
	product.Status = models.ProductStatusInactive
	_ = productRepo.Update(ctx, product)

	_, err = service.ToInvoiceLine(ctx, "tenant1", product.ID)
	if err != errors.ErrProductInactive {
		t.Errorf("ToInvoiceLine() expected ErrProductInactive, got %v", err)
	}
}

func TestProductService_SearchProducts(t *testing.T) {
	ctx := context.Background()
	productRepo := newMockProductRepository()
	isolation := &mockIsolationService{}
	auditLogger := &catalogMockAuditLogger{}

	service := NewProductService(productRepo, isolation, auditLogger)

	// Create test products
	products := []*models.Product{
		{
			TenantID:    "tenant1",
			Type:        models.ProductTypeService,
			Name:        "Web Development",
			KPDCode:     "620000",
			UnitPrice:   50.00,
			VATCategory: models.VATCategoryStandard,
			VATRate:     25.0,
			Status:      models.ProductStatusActive,
		},
		{
			TenantID:    "tenant1",
			Type:        models.ProductTypeService,
			Name:        "Mobile App Development",
			KPDCode:     "620000",
			UnitPrice:   60.00,
			VATCategory: models.VATCategoryStandard,
			VATRate:     25.0,
			Status:      models.ProductStatusActive,
		},
		{
			TenantID:    "tenant1",
			Type:        models.ProductTypeProduct,
			Name:        "Office Chair",
			KPDCode:     "391000",
			UnitPrice:   150.00,
			VATCategory: models.VATCategoryStandard,
			VATRate:     25.0,
			Status:      models.ProductStatusInactive, // Inactive, should not appear
		},
	}

	for _, p := range products {
		_ = productRepo.Create(ctx, p)
	}

	// Search for "Development"
	results, err := service.SearchProducts(ctx, "tenant1", "Development", 10)
	if err != nil {
		t.Errorf("SearchProducts() unexpected error = %v", err)
	}

	// Should return 2 active products with "Development" in name
	if len(results) != 2 {
		t.Errorf("SearchProducts() returned %d results, want 2", len(results))
	}
}
