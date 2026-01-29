package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/storage"
)

// ArtifactService handles immutable artifact storage operations.
// This service ensures that artifacts are stored with hash verification
// and cannot be modified once stored (immutability).
type ArtifactService struct {
	artifactRepo  repo.ArtifactRepository
	storageBackend storage.Backend
	hasher        models.ContentHasher
	tenantService TenantValidator
}

// TenantValidator provides tenant validation for artifact operations.
type TenantValidator interface {
	Exists(ctx context.Context, tenantID string) (bool, error)
}

// NewArtifactService creates a new artifact service.
func NewArtifactService(
	artifactRepo repo.ArtifactRepository,
	storageBackend storage.Backend,
	hasher models.ContentHasher,
	tenantService TenantValidator,
) *ArtifactService {
	return &ArtifactService{
		artifactRepo:  artifactRepo,
		storageBackend: storageBackend,
		hasher:        hasher,
		tenantService: tenantService,
	}
}

// StoreOptions contains options for storing an artifact.
type StoreOptions struct {
	// TenantID is the tenant that owns this artifact.
	TenantID string

	// Type is the artifact type.
	Type models.ArtifactType

	// EntityID is the ID of the related entity (invoice, fiscalization, etc.).
	EntityID string

	// EntityType is the type of entity (invoice, fiscalization, etc.).
	EntityType string

	// ContentType is the MIME type of the content.
	ContentType string

	// Filename is the filename for the artifact (used in exports).
	Filename string

	// Metadata contains additional metadata to store with the artifact.
	Metadata *models.ArtifactMetadata
}

// Store stores content as an immutable artifact.
// The content is hashed before storage, and the hash is verified on retrieval.
func (s *ArtifactService) Store(ctx context.Context, opts StoreOptions, content []byte) (*models.Artifact, error) {
	// Validate tenant exists
	exists, err := s.tenantService.Exists(ctx, opts.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate tenant: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("tenant not found: %s", opts.TenantID)
	}

	// Validate content size
	if len(content) == 0 {
		return nil, errors.NewArtifactError(opts.TenantID, "validate", fmt.Errorf("content cannot be empty"))
	}

	// Calculate content hash
	hash, err := s.hasher.Hash(content)
	if err != nil {
		return nil, errors.NewArtifactError(opts.TenantID, "hash", fmt.Errorf("failed to hash content: %w", err))
	}

	// Generate artifact ID
	artifactID := s.generateArtifactID()

	// Get next version for this entity type+ID
	version, err := s.getNextVersion(ctx, opts.TenantID, opts.EntityType, opts.EntityID, opts.Type)
	if err != nil {
		return nil, errors.NewArtifactError(opts.TenantID, "get_version", err)
	}

	// Serialize metadata
	var metadataJSON string
	if opts.Metadata != nil {
		metadataBytes, err := json.Marshal(opts.Metadata)
		if err != nil {
			return nil, errors.NewArtifactError(opts.TenantID, "serialize_metadata", err)
		}
		metadataJSON = string(metadataBytes)
	}

	// Create storage location
	location := s.buildStorageLocation(opts.TenantID, opts.Type, opts.EntityID, artifactID, opts.Filename)

	// Store content in backend
	size, err := s.storageBackend.Store(ctx, location.Key(), content)
	if err != nil {
		if err == storage.ErrAlreadyExists {
			return nil, errors.NewArtifactError(opts.TenantID, "store", errors.ErrArtifactAlreadyExists)
		}
		return nil, errors.NewArtifactError(opts.TenantID, "store", fmt.Errorf("storage backend failed: %w", err))
	}

	// Create artifact record
	now := time.Now()
	artifact := &models.Artifact{
		ID:             artifactID,
		TenantID:       opts.TenantID,
		Type:           opts.Type,
		EntityID:       opts.EntityID,
		EntityType:     opts.EntityType,
		Version:        version,
		ContentType:    opts.ContentType,
		Filename:       opts.Filename,
		Size:           size,
		Location:       location.Key(),
		StorageBackend: s.storageBackend.BasePath(),
		Hash:           hash,
		HashAlgo:       string(models.HashAlgorithmSHA256),
		Metadata:       metadataJSON,
		CreatedAt:      now,
	}

	// Store artifact metadata
	if err := s.artifactRepo.Create(ctx, artifact); err != nil {
		// Attempt to clean up stored content on metadata failure
		_ = s.storageBackend.Delete(ctx, location.Key(), true)
		return nil, errors.NewArtifactError(opts.TenantID, "create_metadata", err)
	}

	return artifact, nil
}

// StoreReader stores content from a reader as an immutable artifact.
// This is useful for streaming large files without loading them entirely into memory.
func (s *ArtifactService) StoreReader(ctx context.Context, opts StoreOptions, r io.Reader) (*models.Artifact, error) {
	// Read content into buffer (in production, consider streaming hash+store)
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, errors.NewArtifactError(opts.TenantID, "read_content", err)
	}

	return s.Store(ctx, opts, content)
}

// Retrieve retrieves an artifact by ID, verifying the content hash.
func (s *ArtifactService) Retrieve(ctx context.Context, tenantID, artifactID string) (*models.Artifact, []byte, error) {
	// Get artifact metadata
	artifact, err := s.artifactRepo.GetByID(ctx, artifactID)
	if err != nil {
		return nil, nil, errors.NewArtifactError(tenantID, "retrieve", err)
	}

	// Verify tenant access
	if artifact.TenantID != tenantID {
		return nil, nil, errors.NewArtifactNotFoundErrorWithTenant(artifactID, tenantID)
	}

	// Retrieve content from storage
	content, err := s.storageBackend.Retrieve(ctx, artifact.Location)
	if err != nil {
		if err == storage.ErrNotFound {
			return nil, nil, errors.NewArtifactNotFoundError(artifactID)
		}
		return nil, nil, errors.NewArtifactError(tenantID, "retrieve_content", err)
	}

	// Verify hash
	if !s.hasher.Verify(content, artifact.Hash) {
		return nil, nil, errors.NewArtifactHashMismatchError(artifact.Hash, "")
	}

	return artifact, content, nil
}

// RetrieveReader retrieves a reader for artifact content, verifying the content hash.
// The caller must close the reader.
func (s *ArtifactService) RetrieveReader(ctx context.Context, tenantID, artifactID string) (*models.Artifact, io.ReadCloser, error) {
	// Get artifact metadata
	artifact, err := s.artifactRepo.GetByID(ctx, artifactID)
	if err != nil {
		return nil, nil, errors.NewArtifactError(tenantID, "retrieve", err)
	}

	// Verify tenant access
	if artifact.TenantID != tenantID {
		return nil, nil, errors.NewArtifactNotFoundErrorWithTenant(artifactID, tenantID)
	}

	// Retrieve reader from storage
	rc, err := s.storageBackend.RetrieveReader(ctx, artifact.Location)
	if err != nil {
		if err == storage.ErrNotFound {
			return nil, nil, errors.NewArtifactNotFoundError(artifactID)
		}
		return nil, nil, errors.NewArtifactError(tenantID, "retrieve_content", err)
	}

	// Wrap reader to verify hash on read
	verifyReader := &hashVerifyReader{
		ReadCloser: rc,
		hasher:     s.hasher,
		expected:   artifact.Hash,
		artifactID: artifactID,
	}

	return artifact, verifyReader, nil
}

// ListByEntity retrieves all artifacts for a specific entity.
func (s *ArtifactService) ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]*models.Artifact, error) {
	artifacts, err := s.artifactRepo.ListByEntity(ctx, tenantID, entityType, entityID)
	if err != nil {
		return nil, errors.NewArtifactError(tenantID, "list", err)
	}
	return artifacts, nil
}

// GetLatestByType retrieves the latest artifact of a specific type for an entity.
func (s *ArtifactService) GetLatestByType(ctx context.Context, tenantID, entityType, entityID string, artifactType models.ArtifactType) (*models.Artifact, error) {
	artifact, err := s.artifactRepo.GetLatestByType(ctx, tenantID, entityType, entityID, artifactType)
	if err != nil {
		return nil, errors.NewArtifactError(tenantID, "get_latest", err)
	}
	return artifact, nil
}

// VerifyIntegrity verifies that the stored content matches the expected hash.
func (s *ArtifactService) VerifyIntegrity(ctx context.Context, tenantID, artifactID string) (bool, error) {
	artifact, err := s.artifactRepo.GetByID(ctx, artifactID)
	if err != nil {
		return false, errors.NewArtifactError(tenantID, "verify", err)
	}

	if artifact.TenantID != tenantID {
		return false, errors.NewArtifactNotFoundErrorWithTenant(artifactID, tenantID)
	}

	content, err := s.storageBackend.Retrieve(ctx, artifact.Location)
	if err != nil {
		if err == storage.ErrNotFound {
			return false, nil
		}
		return false, errors.NewArtifactError(tenantID, "verify_retrieve", err)
	}

	return s.hasher.Verify(content, artifact.Hash), nil
}

// getNextVersion determines the next version number for an artifact.
func (s *ArtifactService) getNextVersion(ctx context.Context, tenantID, entityType, entityID string, artifactType models.ArtifactType) (int, error) {
	// Get existing artifacts for this entity
	artifacts, err := s.artifactRepo.ListByEntity(ctx, tenantID, entityType, entityID)
	if err != nil {
		return 1, err
	}

	// Find max version for this type
	maxVersion := 0
	for _, a := range artifacts {
		if a.Type == artifactType && a.Version > maxVersion {
			maxVersion = a.Version
		}
	}

	return maxVersion + 1, nil
}

// generateArtifactID generates a unique artifact ID.
func (s *ArtifactService) generateArtifactID() string {
	return fmt.Sprintf("art_%d", time.Now().UnixNano())
}

// buildStorageLocation creates a storage location for an artifact.
func (s *ArtifactService) buildStorageLocation(tenantID string, artifactType models.ArtifactType, entityID, artifactID, filename string) *models.ArtifactStorageLocation {
	return models.NewArtifactStorageLocation(
		s.storageBackend.BasePath(),
		tenantID,
		artifactType,
		entityID,
		artifactID,
		filename,
	)
}

// hashVerifyReader wraps a reader and verifies the hash after reading all content.
type hashVerifyReader struct {
	io.ReadCloser
	hasher     models.ContentHasher
	expected   string
	artifactID string
	content    []byte
	verifyHash bool
}

func (r *hashVerifyReader) Read(p []byte) (n int, err error) {
	n, err = r.ReadCloser.Read(p)
	if n > 0 {
		r.content = append(r.content, p[:n]...)
	}
	if err == io.EOF {
		r.verifyHash = true
	}
	return n, err
}

func (r *hashVerifyReader) Close() error {
	err := r.ReadCloser.Close()
	if r.verifyHash && len(r.content) > 0 {
		if !r.hasher.Verify(r.content, r.expected) {
			return errors.NewArtifactHashMismatchError(r.expected, "")
		}
	}
	return err
}
