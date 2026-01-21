package repo

import (
	"context"
	stderrors "errors"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// CustomerRepository defines the interface for customer directory data access with isolation enforcement
type CustomerRepository interface {
	// Create creates a new customer
	Create(ctx context.Context, customer *models.Customer) error

	// GetByID retrieves a customer by ID
	GetByID(ctx context.Context, tenantID, customerID string) (*models.Customer, error)

	// GetByOIB retrieves a customer by OIB within a tenant
	GetByOIB(ctx context.Context, tenantID, oib string) (*models.Customer, error)

	// Update updates an existing customer
	Update(ctx context.Context, customer *models.Customer) error

	// Delete soft-deletes a customer
	Delete(ctx context.Context, tenantID, customerID string) error

	// List retrieves customers with filtering
	List(ctx context.Context, tenantID string, filter CustomerFilter) ([]*models.Customer, error)

	// CheckActive verifies a customer is active and not deleted
	CheckActive(ctx context.Context, tenantID, customerID string) error
}

// CustomerFilter provides filtering options for listing customers
type CustomerFilter struct {
	OIB           string                   // Filter by OIB (exact match)
	Name          string                   // Search in customer name
	Status        *models.CustomerStatus   // Filter by status
	CustomerType  *models.CustomerType     // Filter by customer type
	IsDomestic    *bool                    // Filter by domestic vs foreign
	Search        string                   // Search in name, OIB, email
	VATStatus     *models.VATStatus        // Filter by VAT status
	SortBy        string                   // Sort field (name, created_at, etc.)
	SortDirection string                   // ASC or DESC
	Limit         int
	Offset        int
}

// customerRepository implements CustomerRepository
type customerRepository struct {
	// In a real implementation, this would contain a database connection
	// db *sql.DB or similar
}

// NewCustomerRepository creates a new customer repository
func NewCustomerRepository() CustomerRepository {
	return &customerRepository{}
}

// Create creates a new customer
func (r *customerRepository) Create(ctx context.Context, customer *models.Customer) error {
	// Validate required fields
	if customer.Name == "" {
		return stderrors.Join(apperrors.ErrCustomerNameRequired, stderrors.New("name is required"))
	}

	// Validate OIB for domestic customers
	if customer.RequiresOIB() && customer.OIB == "" {
		return stderrors.Join(apperrors.ErrOIBRequired, stderrors.New("OIB is required for domestic customers"))
	}

	// Validate OIB format if provided
	if customer.OIB != "" && !models.IsOIBFormatValid(customer.OIB) {
		return stderrors.Join(apperrors.ErrOIBFormat, stderrors.New("OIB must be 11 digits"))
	}

	// Validate OIB checksum if provided
	if customer.OIB != "" && !customer.HasValidOIB() {
		return stderrors.Join(apperrors.ErrOIBChecksum, stderrors.New("OIB checksum validation failed"))
	}

	// Validate customer type
	if customer.CustomerType != models.CustomerTypeBusiness && customer.CustomerType != models.CustomerTypeIndividual {
		return stderrors.Join(apperrors.ErrInvalidCustomerType, stderrors.New("customer type must be 'business' or 'individual'"))
	}

	// Check if OIB is unique within tenant (if OIB is provided)
	if customer.OIB != "" {
		_, err := r.GetByOIB(ctx, customer.TenantID, customer.OIB)
		if err == nil {
			return stderrors.Join(apperrors.ErrCustomerExists, stderrors.New("customer with this OIB already exists in tenant"))
		}
		if !stderrors.Is(err, apperrors.ErrCustomerNotFound) {
			return err
		}
	}

	// Validate address has at least city for domestic customers
	if customer.RequiresOIB() && customer.Address.City == "" {
		return stderrors.Join(apperrors.ErrAddressRequired, stderrors.New("city is required for domestic customers"))
	}

	// Set default status if needed
	if customer.Status == "" {
		customer.Status = models.CustomerStatusActive
	}

	// Set default currency if needed
	if customer.DefaultCurrency == "" {
		customer.DefaultCurrency = "EUR"
	}

	// In a real implementation, insert into database
	// INSERT INTO customers (id, tenant_id, oib, name, address, contact, ...)
	// VALUES (?, ?, ?, ?, ?, ?, ...)

	return nil
}

// GetByID retrieves a customer by ID
func (r *customerRepository) GetByID(ctx context.Context, tenantID, customerID string) (*models.Customer, error) {
	// Validate IDs
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}
	if customerID == "" {
		return nil, apperrors.ErrInvalidCustomerID
	}

	// In a real implementation, query from database
	// SELECT * FROM customers WHERE id = ? AND tenant_id = ? AND deleted_at IS NULL

	// Placeholder return
	return nil, apperrors.ErrCustomerNotFound
}

// GetByOIB retrieves a customer by OIB within a tenant
func (r *customerRepository) GetByOIB(ctx context.Context, tenantID, oib string) (*models.Customer, error) {
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}
	if oib == "" {
		return nil, stderrors.New("OIB is required for lookup")
	}

	// In a real implementation, query from database
	// SELECT * FROM customers WHERE oib = ? AND tenant_id = ? AND deleted_at IS NULL

	return nil, apperrors.ErrCustomerNotFound
}

// Update updates an existing customer
func (r *customerRepository) Update(ctx context.Context, customer *models.Customer) error {
	// Verify customer exists and is not deleted
	existing, err := r.GetByID(ctx, customer.TenantID, customer.ID)
	if err != nil {
		return err
	}
	if existing.DeletedAt != nil {
		return apperrors.ErrCustomerDeleted
	}

	// Validate name is provided
	if customer.Name == "" {
		return stderrors.Join(apperrors.ErrCustomerNameRequired, stderrors.New("name is required"))
	}

	// Validate OIB format if provided and changed
	if customer.OIB != "" && customer.OIB != existing.OIB {
		if !models.IsOIBFormatValid(customer.OIB) {
			return stderrors.Join(apperrors.ErrOIBFormat, stderrors.New("OIB must be 11 digits"))
		}
		if !customer.HasValidOIB() {
			return stderrors.Join(apperrors.ErrOIBChecksum, stderrors.New("OIB checksum validation failed"))
		}
	}

	// Check OIB uniqueness if OIB changed
	if customer.OIB != "" && customer.OIB != existing.OIB {
		byOIB, err := r.GetByOIB(ctx, customer.TenantID, customer.OIB)
		if err == nil && byOIB.ID != customer.ID {
			return apperrors.ErrCustomerExists
		}
		if !stderrors.Is(err, apperrors.ErrCustomerNotFound) {
			return err
		}
	}

	// Validate customer type
	if customer.CustomerType != models.CustomerTypeBusiness && customer.CustomerType != models.CustomerTypeIndividual {
		return stderrors.Join(apperrors.ErrInvalidCustomerType, stderrors.New("customer type must be 'business' or 'individual'"))
	}

	// Validate address for domestic customers
	if customer.RequiresOIB() && customer.Address.City == "" {
		return stderrors.Join(apperrors.ErrAddressRequired, stderrors.New("city is required for domestic customers"))
	}

	// In a real implementation, update in database
	// UPDATE customers SET oib = ?, name = ?, address = ?, contact = ?, ...
	// WHERE id = ? AND tenant_id = ?

	return nil
}

// Delete soft-deletes a customer
func (r *customerRepository) Delete(ctx context.Context, tenantID, customerID string) error {
	customer, err := r.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return err
	}

	// Check if customer has associated invoices
	// In a real implementation, check invoices table
	// SELECT COUNT(*) FROM invoices WHERE customer_oib = ? AND tenant_id = ?
	// if count > 0, return ErrCustomerHasInvoices

	// Soft delete by setting deleted_at
	// UPDATE customers SET deleted_at = NOW() WHERE id = ? AND tenant_id = ?
	_ = customer

	return nil
}

// List retrieves customers with filtering
func (r *customerRepository) List(ctx context.Context, tenantID string, filter CustomerFilter) ([]*models.Customer, error) {
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}

	// Set default sort if not provided
	if filter.SortBy == "" {
		filter.SortBy = "name"
	}
	if filter.SortDirection == "" {
		filter.SortDirection = "ASC"
	}

	// Set default limit
	if filter.Limit == 0 {
		filter.Limit = 100
	}

	// In a real implementation, build dynamic query based on filter
	// SELECT * FROM customers WHERE tenant_id = ? AND deleted_at IS NULL
	// AND (oib = ? OR ? IS NULL)
	// AND (name LIKE ? OR ? IS NULL)
	// AND (status = ? OR ? IS NULL)
	// AND (customer_type = ? OR ? IS NULL)
	// AND (address_country = 'HR' OR ? IS NULL)
	// AND (name LIKE ? OR oib LIKE ? OR contact_email LIKE ? OR ? IS NULL)
	// ... ORDER BY ? ? LIMIT ? OFFSET ?

	return []*models.Customer{}, nil
}

// CheckActive verifies a customer is active
func (r *customerRepository) CheckActive(ctx context.Context, tenantID, customerID string) error {
	customer, err := r.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return err
	}

	if !customer.IsActive() {
		if customer.Status == models.CustomerStatusBlocked {
			return apperrors.ErrCustomerBlocked
		}
		return apperrors.ErrCustomerInactive
	}

	return nil
}
