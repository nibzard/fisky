package repo

import (
	"context"
	stderrors "errors"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// TenantRepository defines the interface for tenant data access with isolation enforcement
type TenantRepository interface {
	// Create creates a new tenant
	Create(ctx context.Context, tenant *models.Tenant) error

	// GetByID retrieves a tenant by ID
	GetByID(ctx context.Context, tenantID string) (*models.Tenant, error)

	// GetByOIB retrieves a tenant by OIB (OIB is unique)
	GetByOIB(ctx context.Context, oib string) (*models.Tenant, error)

	// Update updates an existing tenant
	Update(ctx context.Context, tenant *models.Tenant) error

	// Delete soft-deletes a tenant
	Delete(ctx context.Context, tenantID string) error

	// List lists all tenants (admin only)
	List(ctx context.Context, filter TenantFilter) ([]*models.Tenant, error)

	// CheckActive verifies a tenant is active and not deleted
	CheckActive(ctx context.Context, tenantID string) error
}

// TenantFilter provides filtering options for listing tenants
type TenantFilter struct {
	Status     *models.TenantStatus
	Environment *models.Environment
	OIB        string // Search by OIB
	Name       string // Search by name (partial match)
	Limit      int
	Offset     int
}

// tenantRepository implements TenantRepository
type tenantRepository struct {
	// In a real implementation, this would contain a database connection
	// db *sql.DB or similar
}

// NewTenantRepository creates a new tenant repository
func NewTenantRepository() TenantRepository {
	return &tenantRepository{}
}

// Create creates a new tenant
func (r *tenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	// Validate OIB is unique
	_, err := r.GetByOIB(ctx, tenant.OIB)
	if err == nil {
		return stderrors.Join(apperrors.ErrTenantExists, stderrors.New("OIB must be unique"))
	}
	if !stderrors.Is(err, apperrors.ErrTenantNotFound) {
		return err
	}

	// Set default values if needed
	if tenant.InvoiceNumberingConfig.Prefix == "" &&
		tenant.InvoiceNumberingConfig.SequenceStart == 0 &&
		tenant.InvoiceNumberingConfig.Padding == 0 {
		tenant.InvoiceNumberingConfig = models.DefaultInvoiceNumberingConfig()
	}

	// In a real implementation, insert into database
	// INSERT INTO tenants (id, name, oib, ...) VALUES (?, ?, ?, ...)

	return nil
}

// GetByID retrieves a tenant by ID
func (r *tenantRepository) GetByID(ctx context.Context, tenantID string) (*models.Tenant, error) {
	// Validate tenant ID format
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}

	// In a real implementation, query from database
	// SELECT * FROM tenants WHERE id = ? AND deleted_at IS NULL

	// Placeholder return
	return nil, apperrors.ErrTenantNotFound
}

// GetByOIB retrieves a tenant by OIB
func (r *tenantRepository) GetByOIB(ctx context.Context, oib string) (*models.Tenant, error) {
	if oib == "" {
		return nil, apperrors.ErrInvalidTenantID
	}

	// In a real implementation, query from database
	// SELECT * FROM tenants WHERE oib = ? AND deleted_at IS NULL

	return nil, apperrors.ErrTenantNotFound
}

// Update updates an existing tenant
func (r *tenantRepository) Update(ctx context.Context, tenant *models.Tenant) error {
	// Verify tenant exists and is not deleted
	existing, err := r.GetByID(ctx, tenant.ID)
	if err != nil {
		return err
	}
	if existing.DeletedAt != nil {
		return apperrors.ErrTenantDeleted
	}

	// In a real implementation, update in database
	// UPDATE tenants SET name = ?, oib = ?, ... WHERE id = ?

	return nil
}

// Delete soft-deletes a tenant
func (r *tenantRepository) Delete(ctx context.Context, tenantID string) error {
	tenant, err := r.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	// Soft delete by setting deleted_at
	// UPDATE tenants SET deleted_at = NOW() WHERE id = ?
	_ = tenant

	return nil
}

// List lists all tenants with optional filtering
func (r *tenantRepository) List(ctx context.Context, filter TenantFilter) ([]*models.Tenant, error) {
	// In a real implementation, build dynamic query based on filter
	// SELECT * FROM tenants WHERE deleted_at IS NULL
	// AND (status = ? OR ? IS NULL)
	// AND (environment = ? OR ? IS NULL)
	// ... ORDER BY created_at DESC LIMIT ? OFFSET ?

	return []*models.Tenant{}, nil
}

// CheckActive verifies a tenant is active
func (r *tenantRepository) CheckActive(ctx context.Context, tenantID string) error {
	tenant, err := r.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	if !tenant.IsActive() {
		return apperrors.ErrTenantInactive
	}

	return nil
}
