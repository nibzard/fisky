package repo

import (
	"context"
	"errors"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// ProductRepository defines the interface for product catalog data access with isolation enforcement
type ProductRepository interface {
	// Create creates a new catalog product
	Create(ctx context.Context, product *models.Product) error

	// GetByID retrieves a product by ID
	GetByID(ctx context.Context, tenantID, productID string) (*models.Product, error)

	// GetByCode retrieves a product by code within a tenant
	GetByCode(ctx context.Context, tenantID, code string) (*models.Product, error)

	// Update updates an existing product
	Update(ctx context.Context, product *models.Product) error

	// Delete soft-deletes a product
	Delete(ctx context.Context, tenantID, productID string) error

	// List lists all products for a tenant with optional filtering
	List(ctx context.Context, tenantID string, filter ProductFilter) ([]*models.Product, error)

	// CheckActive verifies a product is active and not deleted
	CheckActive(ctx context.Context, tenantID, productID string) error
}

// ProductFilter provides filtering options for listing products
type ProductFilter struct {
	Type    *models.ProductType
	Status  *models.ProductStatus
	KPDCode string // Filter by KPD code
	Search  string // Search in name/description
	Limit   int
	Offset  int
}

// productRepository implements ProductRepository
type productRepository struct {
	// In a real implementation, this would contain a database connection
	// db *sql.DB or similar
}

// NewProductRepository creates a new product repository
func NewProductRepository() ProductRepository {
	return &productRepository{}
}

// Create creates a new product
func (r *productRepository) Create(ctx context.Context, product *models.Product) error {
	// Validate required fields
	if product.Name == "" {
		return errors.Join(errors.ErrProductNameRequired, errors.New("name is required"))
	}
	if product.KPDCode == "" {
		return errors.Join(errors.ErrProductKPDRequired, errors.New("KPD code is required"))
	}

	// Validate KPD code format
	if len(product.KPDCode) != 6 {
		return errors.Join(errors.ErrInvalidKPDCode, errors.New("KPD code must be 6 digits"))
	}
	for _, c := range product.KPDCode {
		if c < '0' || c > '9' {
			return errors.Join(errors.ErrInvalidKPDCode, errors.New("KPD code must be numeric"))
		}
	}

	// Validate VAT rate
	if product.VATRate < 0 || product.VATRate > 100 {
		return errors.Join(errors.ErrInvalidVATRate, errors.New("VAT rate must be between 0 and 100"))
	}

	// Validate product type
	if product.Type != models.ProductTypeProduct && product.Type != models.ProductTypeService {
		return errors.Join(errors.ErrInvalidProductType, errors.New("product type must be 'product' or 'service'"))
	}

	// Check if code is unique within tenant (if code is provided)
	if product.Code != "" {
		_, err := r.GetByCode(ctx, product.TenantID, product.Code)
		if err == nil {
			return errors.Join(errors.ErrProductExists, errors.New("product code must be unique within tenant"))
		}
		if !errors.Is(err, errors.ErrProductNotFound) {
			return err
		}
	}

	// Set default status if needed
	if product.Status == "" {
		product.Status = models.ProductStatusActive
	}

	// Set default currency if needed
	if product.Currency == "" {
		product.Currency = "EUR"
	}

	// In a real implementation, insert into database
	// INSERT INTO products (id, tenant_id, type, code, name, description, kpd_code, ...)
	// VALUES (?, ?, ?, ?, ?, ?, ?, ...)

	return nil
}

// GetByID retrieves a product by ID
func (r *productRepository) GetByID(ctx context.Context, tenantID, productID string) (*models.Product, error) {
	// Validate IDs
	if tenantID == "" {
		return nil, errors.ErrInvalidTenantID
	}
	if productID == "" {
		return nil, errors.ErrInvalidProductID
	}

	// In a real implementation, query from database
	// SELECT * FROM products WHERE id = ? AND tenant_id = ? AND deleted_at IS NULL

	// Placeholder return
	return nil, errors.ErrProductNotFound
}

// GetByCode retrieves a product by code within a tenant
func (r *productRepository) GetByCode(ctx context.Context, tenantID, code string) (*models.Product, error) {
	if tenantID == "" {
		return nil, errors.ErrInvalidTenantID
	}
	if code == "" {
		return nil, errors.ErrInvalidProductID
	}

	// In a real implementation, query from database
	// SELECT * FROM products WHERE code = ? AND tenant_id = ? AND deleted_at IS NULL

	return nil, errors.ErrProductNotFound
}

// Update updates an existing product
func (r *productRepository) Update(ctx context.Context, product *models.Product) error {
	// Verify product exists and is not deleted
	existing, err := r.GetByID(product.TenantID, product.ID)
	if err != nil {
		return err
	}
	if existing.DeletedAt != nil {
		return errors.ErrProductDeleted
	}

	// Validate KPD code if changed
	if product.KPDCode != "" && len(product.KPDCode) != 6 {
		return errors.Join(errors.ErrInvalidKPDCode, errors.New("KPD code must be 6 digits"))
	}

	// Validate VAT rate
	if product.VATRate < 0 || product.VATRate > 100 {
		return errors.Join(errors.ErrInvalidVATRate, errors.New("VAT rate must be between 0 and 100"))
	}

	// Check code uniqueness if code changed
	if product.Code != "" && product.Code != existing.Code {
		byCode, err := r.GetByCode(ctx, product.TenantID, product.Code)
		if err == nil && byCode.ID != product.ID {
			return errors.ErrProductExists
		}
		if !errors.Is(err, errors.ErrProductNotFound) {
			return err
		}
	}

	// In a real implementation, update in database
	// UPDATE products SET name = ?, description = ?, kpd_code = ?, unit_price = ?, ...
	// WHERE id = ? AND tenant_id = ?

	return nil
}

// Delete soft-deletes a product
func (r *productRepository) Delete(ctx context.Context, tenantID, productID string) error {
	product, err := r.GetByID(ctx, tenantID, productID)
	if err != nil {
		return err
	}

	// Soft delete by setting deleted_at
	// UPDATE products SET deleted_at = NOW() WHERE id = ? AND tenant_id = ?
	_ = product

	return nil
}

// List lists all products for a tenant with optional filtering
func (r *productRepository) List(ctx context.Context, tenantID string, filter ProductFilter) ([]*models.Product, error) {
	// In a real implementation, build dynamic query based on filter
	// SELECT * FROM products WHERE tenant_id = ? AND deleted_at IS NULL
	// AND (type = ? OR ? IS NULL)
	// AND (status = ? OR ? IS NULL)
	// AND (kpd_code = ? OR ? IS NULL)
	// AND (name LIKE ? OR description LIKE ? OR ? IS NULL)
	// ... ORDER BY name ASC LIMIT ? OFFSET ?

	return []*models.Product{}, nil
}

// CheckActive verifies a product is active
func (r *productRepository) CheckActive(ctx context.Context, tenantID, productID string) error {
	product, err := r.GetByID(ctx, tenantID, productID)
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
