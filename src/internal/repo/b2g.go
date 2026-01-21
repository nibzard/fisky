package repo

import (
	"context"
	"time"

	b2gmodels "fisky/src/internal/models/b2g"
)

// B2GRepository defines the interface for B2G (Business-to-Government) invoice persistence
type B2GRepository interface {
	// CreateInvoice creates a new B2G invoice record
	CreateInvoice(ctx context.Context, invoice *b2gmodels.B2GInvoice) error

	// GetInvoiceByID retrieves a B2G invoice by internal ID
	GetInvoiceByID(ctx context.Context, id string) (*b2gmodels.B2GInvoice, error)

	// GetInvoiceBySupplierID retrieves a B2G invoice by supplier invoice ID and year
	GetInvoiceBySupplierID(ctx context.Context, tenantID string, supplierInvoiceID string, invoiceYear int) (*b2gmodels.B2GInvoice, error)

	// GetInvoiceByFinaID retrieves a B2G invoice by FINA invoice ID
	GetInvoiceByFinaID(ctx context.Context, tenantID string, finaInvoiceID string) (*b2gmodels.B2GInvoice, error)

	// ListInvoices retrieves B2G invoices for a tenant with optional filters
	ListInvoices(ctx context.Context, tenantID string, filter *B2GInvoiceFilter) ([]*b2gmodels.B2GInvoice, error)

	// UpdateInvoice updates a B2G invoice
	UpdateInvoice(ctx context.Context, invoice *b2gmodels.B2GInvoice) error

	// UpdateInvoiceStatus updates the status of a B2G invoice
	UpdateInvoiceStatus(ctx context.Context, id string, status *b2gmodels.B2GDocumentStatus, lastError string) error

	// UpdateInvoiceWithFinaID updates the invoice with FINA-assigned invoice ID and timestamp
	UpdateInvoiceWithFinaID(ctx context.Context, id, finaInvoiceID string, invoiceTimestamp time.Time) error

	// DeleteInvoice soft-deletes a B2G invoice
	DeleteInvoice(ctx context.Context, id string) error
}

// B2GRegistrationRepository defines the interface for B2G registration persistence
type B2GRegistrationRepository interface {
	// GetRegistration retrieves the B2G registration for a tenant
	GetRegistration(ctx context.Context, tenantID string) (*b2gmodels.B2GRegistration, error)

	// CreateRegistration creates a new B2G registration
	CreateRegistration(ctx context.Context, registration *b2gmodels.B2GRegistration) error

	// UpdateRegistration updates a B2G registration
	UpdateRegistration(ctx context.Context, registration *b2gmodels.B2GRegistration) error

	// SetRegistered sets the tenant as registered with the given certificate
	SetRegistered(ctx context.Context, tenantID, certificateSerial string) error

	// UpdateTestConnection updates the last successful test connection timestamp
	UpdateTestConnection(ctx context.Context, tenantID string, timestamp time.Time) error
}

// B2GInvoiceFilter defines filters for listing B2G invoices
type B2GInvoiceFilter struct {
	SupplierInvoiceID string     // Filter by supplier invoice ID
	FinaInvoiceID     string     // Filter by FINA invoice ID
	BuyerID           string     // Filter by buyer ID
	StatusCode        string     // Filter by document status code
	StartDate         *time.Time // Filter by start date
	EndDate           *time.Time // Filter by end date
	Limit             int        // Limit number of results
	Offset            int        // Offset for pagination
}
