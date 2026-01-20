package repo

import (
	"context"
	"time"

	"fisky/src/internal/models"
)

// FiscalizationRepository defines persistence operations for fiscalization records.
type FiscalizationRepository interface {
	// Issuer fiscalization
	CreateIssuer(ctx context.Context, fiscalization *models.IssuerFiscalization) error
	UpdateIssuer(ctx context.Context, fiscalization *models.IssuerFiscalization) error
	GetIssuerByID(ctx context.Context, tenantID, id string) (*models.IssuerFiscalization, error)
	GetIssuerByInvoiceID(ctx context.Context, tenantID, invoiceID string) (*models.IssuerFiscalization, error)

	// Recipient fiscalization
	CreateRecipient(ctx context.Context, fiscalization *models.RecipientFiscalization) error
	UpdateRecipient(ctx context.Context, fiscalization *models.RecipientFiscalization) error
	GetRecipientByID(ctx context.Context, tenantID, id string) (*models.RecipientFiscalization, error)
	GetRecipientByInvoiceID(ctx context.Context, tenantID, invoiceID string) (*models.RecipientFiscalization, error)

	// SLA monitoring
	GetPendingRecipientFiscalizations(ctx context.Context, deadlineBefore time.Time) ([]*models.RecipientFiscalization, error)
	GetSLARiskFiscalizations(ctx context.Context, tenantID string, threshold time.Duration) ([]*models.RecipientFiscalization, error)
	GetOverdueFiscalizations(ctx context.Context, tenantID string) ([]*models.RecipientFiscalization, error)
}
