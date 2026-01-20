package repo

import (
	"context"

	"fisky/src/internal/models"
)

// ArtifactRepository defines storage operations for artifact metadata.
// The actual artifact content is stored by the storage backend, but this
// repository tracks the metadata for each stored artifact.
type ArtifactRepository interface {
	// Create stores a new artifact record.
	// The artifact should already be stored in the backend before calling this.
	Create(ctx context.Context, artifact *models.Artifact) error

	// GetByID retrieves an artifact by ID.
	GetByID(ctx context.Context, id string) (*models.Artifact, error)

	// GetByLocation retrieves an artifact by its storage location.
	GetByLocation(ctx context.Context, tenantID string, location string) (*models.Artifact, error)

	// List retrieves artifacts with filtering.
	List(ctx context.Context, filter ArtifactFilter) ([]*models.Artifact, error)

	// ListByEntity retrieves all artifacts for a specific entity.
	ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]*models.Artifact, error)

	// GetLatestByType retrieves the latest artifact of a specific type for an entity.
	GetLatestByType(ctx context.Context, tenantID, entityType, entityID string, artifactType models.ArtifactType) (*models.Artifact, error)
}

// ArtifactFilter defines filtering options for artifact records.
type ArtifactFilter struct {
	TenantID   *string
	Type       *models.ArtifactType
	EntityType string
	EntityID   string
	Hash       string
	Limit      int
	Offset     int
	SortBy     string // "created_at", "size", etc.
	SortOrder  string // "asc" or "desc"
}
