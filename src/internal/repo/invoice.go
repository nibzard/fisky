package repo

import (
	"context"
	"fisky/src/internal/models"
)

// InvoiceRepository defines the database operations for invoices
type InvoiceRepository interface {
	// Create stores a new invoice
	Create(ctx context.Context, invoice *models.Invoice) error

	// GetByID retrieves an invoice by ID
	GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error)

	// GetByInvoiceNumber retrieves an invoice by tenant-specific invoice number
	GetByInvoiceNumber(ctx context.Context, tenantID, invoiceNumber string) (*models.Invoice, error)

	// Update updates an existing invoice
	Update(ctx context.Context, invoice *models.Invoice) error

	// Delete soft-deletes an invoice
	Delete(ctx context.Context, tenantID, invoiceID string) error

	// List retrieves invoices with filtering
	List(ctx context.Context, tenantID string, filter InvoiceFilter) ([]*models.Invoice, error)

	// Count returns the count of invoices matching the filter
	Count(ctx context.Context, tenantID string, filter InvoiceFilter) (int64, error)

	// ExistsByNumber checks if an invoice number exists for a tenant
	ExistsByNumber(ctx context.Context, tenantID, invoiceNumber string, excludeID string) (bool, error)
}

// InvoiceFilter defines filtering options for listing invoices
type InvoiceFilter struct {
	Direction       *models.InvoiceDirection
	StatusDelivery  *models.DeliveryStatus
	StatusFiscalization *models.FiscalizationStatus
	Type            *models.InvoiceType
	CustomerOIB     string
	SupplierOIB     string
	DateFrom        *string
	DateTo          *string
	Limit           int
	Offset          int
	SortBy          string
	SortOrder       string // "asc" or "desc"
}

// InvoiceNumberGenerator is an interface for generating invoice numbers
type InvoiceNumberGenerator interface {
	// GenerateNext generates the next invoice number for a tenant
	GenerateNext(ctx context.Context, tenantID string) (string, error)

	// Validate checks if a number is valid and available
	Validate(ctx context.Context, tenantID, number string) error
}
