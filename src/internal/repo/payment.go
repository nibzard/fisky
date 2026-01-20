package repo

import (
	"context"
	"fisky/src/internal/models"
	"time"
)

// PaymentRepository defines database operations for payment records
type PaymentRepository interface {
	// Create stores a new payment record
	Create(ctx context.Context, payment *models.Payment) error

	// GetByID retrieves a payment by ID
	GetByID(ctx context.Context, tenantID, paymentID string) (*models.Payment, error)

	// GetByInvoiceID retrieves all payments for an invoice
	GetByInvoiceID(ctx context.Context, tenantID, invoiceID string) ([]*models.Payment, error)

	// Update updates an existing payment
	Update(ctx context.Context, payment *models.Payment) error

	// Delete soft-deletes a payment
	Delete(ctx context.Context, tenantID, paymentID string) error

	// List retrieves payments with filtering
	List(ctx context.Context, tenantID string, filter PaymentFilter) ([]*models.Payment, error)

	// Count returns the count of payments matching the filter
	Count(ctx context.Context, tenantID string, filter PaymentFilter) (int64, error)

	// GetPendingForReporting retrieves payments pending reporting for a period
	GetPendingForReporting(ctx context.Context, tenantID string, period string, paidBefore time.Time) ([]*models.Payment, error)

	// GetTotalPaidForInvoice returns the total paid amount for an invoice
	GetTotalPaidForInvoice(ctx context.Context, tenantID, invoiceID string) (float64, error)
}

// PaymentFilter defines filtering options for listing payments
type PaymentFilter struct {
	InvoiceID       string
	Reported        *bool
	ReportingPeriod string
	PaidFrom        *time.Time
	PaidTo          *time.Time
	IncludeDeleted  bool
	Limit           int
	Offset          int
	SortBy          string
	SortOrder       string
}
