package repo

import (
	"context"
	"time"

	"fisky/src/internal/models"
)

// ExportRepository defines the interface for export persistence.
type ExportRepository interface {
	// Create creates a new export record.
	Create(ctx context.Context, export *models.Export) error

	// GetByID retrieves an export by ID.
	GetByID(ctx context.Context, exportID string) (*models.Export, error)

	// GetByTenantAndID retrieves an export for a specific tenant by ID.
	GetByTenantAndID(ctx context.Context, tenantID, exportID string) (*models.Export, error)

	// ListByTenant retrieves all exports for a tenant.
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*models.Export, error)

	// ListByTenantAndStatus retrieves exports for a tenant with a specific status.
	ListByTenantAndStatus(ctx context.Context, tenantID string, status models.ExportStatus) ([]*models.Export, error)

	// ListByTenantAndPeriod retrieves exports for a tenant for a specific period.
	ListByTenantAndPeriod(ctx context.Context, tenantID, period string) ([]*models.Export, error)

	// Update updates an export record.
	Update(ctx context.Context, export *models.Export) error

	// UpdateStatus updates the status of an export.
	UpdateStatus(ctx context.Context, exportID string, status models.ExportStatus) error

	// MarkCompleted marks an export as completed with file details.
	MarkCompleted(ctx context.Context, exportID string, fileName, fileLocation, fileHash string, fileSize int64, manifest string) error

	// MarkFailed marks an export as failed with an error message.
	MarkFailed(ctx context.Context, exportID, errMsg string) error

	// Delete deletes an export record.
	Delete(ctx context.Context, exportID string) error

	// DeleteExpired deletes all expired exports before the given time.
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}
