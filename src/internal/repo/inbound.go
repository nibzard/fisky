package repo

import (
	"context"
	"fisky/src/internal/models"
)

// InboundMessageRepository defines the database operations for inbound AS4 messages
type InboundMessageRepository interface {
	// Create stores a new inbound message
	Create(ctx context.Context, msg *models.InboundMessage) error

	// GetByID retrieves an inbound message by ID
	GetByID(ctx context.Context, id string) (*models.InboundMessage, error)

	// GetByMessageID retrieves an inbound message by AS4 message ID
	GetByMessageID(ctx context.Context, messageID string) (*models.InboundMessage, error)

	// GetByTrackingID retrieves an inbound message by tracking identifier
	GetByTrackingID(ctx context.Context, trackingID string) (*models.InboundMessage, error)

	// Update updates an existing inbound message
	Update(ctx context.Context, msg *models.InboundMessage) error

	// List retrieves inbound messages with filtering
	List(ctx context.Context, filter InboundMessageFilter) ([]*models.InboundMessage, error)

	// Count returns the count of inbound messages matching the filter
	Count(ctx context.Context, filter InboundMessageFilter) (int64, error)

	// GetByTenantOIB retrieves messages where recipient OIB matches the tenant
	GetByTenantOIB(ctx context.Context, tenantOIB string, filter InboundMessageFilter) ([]*models.InboundMessage, error)
}

// InboundMessageFilter defines filtering options for listing inbound messages
type InboundMessageFilter struct {
	TenantID       *string
	Status         *models.InboundStatus
	SenderOIB      string
	RecipientOIB   string
	MessageType    string
	DateFrom       *string
	DateTo         *string
	Limit          int
	Offset         int
	SortBy         string
	SortOrder      string // "asc" or "desc"
}

// InboundStorage handles storage of inbound AS4 message payloads
type InboundStorage interface {
	// StoreRawMessage stores the raw AS4 MIME message
	StoreRawMessage(ctx context.Context, messageID string, data []byte) (location string, hash string, err error)

	// StorePayload stores the extracted UBL XML payload
	StorePayload(ctx context.Context, messageID string, data []byte) (location string, hash string, err error)

	// StoreReceipt stores the AS4 receipt/response
	StoreReceipt(ctx context.Context, messageID string, data []byte) (location string, hash string, err error)

	// GetRawMessage retrieves the raw AS4 message
	GetRawMessage(ctx context.Context, location string) ([]byte, error)

	// GetPayload retrieves the UBL XML payload
	GetPayload(ctx context.Context, location string) ([]byte, error)

	// GetReceipt retrieves the AS4 receipt
	GetReceipt(ctx context.Context, location string) ([]byte, error)

	// Delete removes all stored data for a message
	Delete(ctx context.Context, messageID string) error
}

// RejectionRepository defines the database operations for invoice rejections
type RejectionRepository interface {
	// Create stores a new rejection
	Create(ctx context.Context, rejection *models.Rejection) error

	// GetByID retrieves a rejection by ID
	GetByID(ctx context.Context, id string) (*models.Rejection, error)

	// GetByInvoiceID retrieves the rejection for an invoice
	GetByInvoiceID(ctx context.Context, invoiceID string) (*models.Rejection, error)

	// Update updates an existing rejection
	Update(ctx context.Context, rejection *models.Rejection) error

	// List retrieves rejections with filtering
	List(ctx context.Context, filter RejectionFilter) ([]*models.Rejection, error)

	// GetPendingForReporting retrieves rejections that need to be included in monthly reports
	GetPendingForReporting(ctx context.Context, tenantID string, period string) ([]*models.Rejection, error)
}

// RejectionFilter defines filtering options for listing rejections
type RejectionFilter struct {
	TenantID        *string
	InvoiceID       string
	Reason          *models.RejectionReason
	QueuedForReporting *bool
	ReportingPeriod string
	DateFrom        *string
	DateTo          *string
	Limit           int
	Offset          int
	SortBy          string
	SortOrder       string // "asc" or "desc"
}
