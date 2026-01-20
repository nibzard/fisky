package errors

import (
	"fmt"
)

var (
	// ErrArtifactAlreadyExists is returned when attempting to store a duplicate artifact.
	ErrArtifactAlreadyExists = fmt.Errorf("artifact already exists")

	// ErrArtifactImmutable is returned when attempting to modify an immutable artifact.
	ErrArtifactImmutable = fmt.Errorf("artifact is immutable and cannot be modified")

	// ErrInvalidArtifactType is returned when an invalid artifact type is provided.
	ErrInvalidArtifactType = fmt.Errorf("invalid artifact type")

	// ErrArtifactContentTooLarge is returned when content exceeds size limits.
	ErrArtifactContentTooLarge = fmt.Errorf("artifact content exceeds maximum size")

	// ErrArtifactStorageFailed is returned when storage backend operation fails.
	ErrArtifactStorageFailed = fmt.Errorf("artifact storage operation failed")
)

// ErrArtifactNotFound represents an error when an artifact cannot be found.
type ErrArtifactNotFound struct {
	ArtifactID string
	TenantID   string
}

func (e *ErrArtifactNotFound) Error() string {
	if e.ArtifactID != "" {
		return fmt.Sprintf("artifact with ID %q not found", e.ArtifactID)
	}
	return "artifact not found"
}

// NewArtifactNotFoundError creates an error for a specific artifact ID.
func NewArtifactNotFoundError(id string) *ErrArtifactNotFound {
	return &ErrArtifactNotFound{
		ArtifactID: id,
	}
}

// NewArtifactNotFoundErrorWithTenant creates an error with tenant context.
func NewArtifactNotFoundErrorWithTenant(id, tenantID string) *ErrArtifactNotFound {
	return &ErrArtifactNotFound{
		ArtifactID: id,
		TenantID:   tenantID,
	}
}

// ErrArtifactHashMismatch represents an error when content hash doesn't match expected.
type ErrArtifactHashMismatch struct {
	ExpectedHash string
	ActualHash   string
}

func (e *ErrArtifactHashMismatch) Error() string {
	return fmt.Sprintf("hash mismatch: expected %s, got %s", e.ExpectedHash, e.ActualHash)
}

// NewArtifactHashMismatchError creates an error for hash verification failure.
func NewArtifactHashMismatchError(expected, actual string) *ErrArtifactHashMismatch {
	return &ErrArtifactHashMismatch{
		ExpectedHash: expected,
		ActualHash:   actual,
	}
}

// ArtifactError wraps an error with artifact context.
type ArtifactError struct {
	Err        error
	ArtifactID string
	TenantID   string
	Type       string
	Context    string
}

func (e *ArtifactError) Error() string {
	if e.ArtifactID != "" {
		return fmt.Sprintf("artifact %s (tenant %s, type %s): %s: %v", e.ArtifactID, e.TenantID, e.Type, e.Context, e.Err)
	}
	return fmt.Sprintf("artifact (tenant %s, type %s): %s: %v", e.TenantID, e.Type, e.Context, e.Err)
}

func (e *ArtifactError) Unwrap() error {
	return e.Err
}

// NewArtifactError creates a new artifact-scoped error.
func NewArtifactError(tenantID, context string, err error) *ArtifactError {
	return &ArtifactError{
		Err:      err,
		TenantID: tenantID,
		Context:  context,
	}
}

// NewArtifactErrorWithType creates a new artifact-scoped error with type.
func NewArtifactErrorWithType(tenantID, artifactType, context string, err error) *ArtifactError {
	return &ArtifactError{
		Err:      err,
		TenantID: tenantID,
		Type:     artifactType,
		Context:  context,
	}
}

// IsArtifactError checks if an error is an ArtifactError.
func IsArtifactError(err error) bool {
	_, ok := err.(*ArtifactError)
	return ok
}
