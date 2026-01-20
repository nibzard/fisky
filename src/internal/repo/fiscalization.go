package repo

import (
	"context"
	"fisky/src/internal/models"
)

// FiscalizationRepository defines persistence operations for fiscalization records.
type FiscalizationRepository interface {
	CreateIssuer(ctx context.Context, fiscalization *models.IssuerFiscalization) error
	UpdateIssuer(ctx context.Context, fiscalization *models.IssuerFiscalization) error
	GetIssuerByID(ctx context.Context, tenantID, id string) (*models.IssuerFiscalization, error)
	GetIssuerByInvoiceID(ctx context.Context, tenantID, invoiceID string) (*models.IssuerFiscalization, error)
}
