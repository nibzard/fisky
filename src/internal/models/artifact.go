package models

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"time"
)

// ArtifactType identifies the type of artifact being stored.
// These are the key artifacts required for Croatian eRačun compliance.
type ArtifactType string

const (
	// ArtifactTypeInvoiceXML is the UBL/CII XML invoice document
	ArtifactTypeInvoiceXML ArtifactType = "invoice_xml"
	// ArtifactTypeAS4Receipt is the AS4 delivery receipt
	ArtifactTypeAS4Receipt ArtifactType = "as4_receipt"
	// ArtifactTypeAS4Message is the raw AS4 message payload
	ArtifactTypeAS4Message ArtifactType = "as4_message"
	// ArtifactTypeFiscalizationRequest is the fiscalization web service request
	ArtifactTypeFiscalizationRequest ArtifactType = "fiscalization_request"
	// ArtifactTypeFiscalizationResponse is the fiscalization web service response
	ArtifactTypeFiscalizationResponse ArtifactType = "fiscalization_response"
	// ArtifactTypeReportPayload is a monthly report submission payload
	ArtifactTypeReportPayload ArtifactType = "report_payload"
	// ArtifactTypeReportResponse is the monthly report submission response
	ArtifactTypeReportResponse ArtifactType = "report_response"
	// ArtifactTypeApplicationResponse is the UBL ApplicationResponse (rejection)
	ArtifactTypeApplicationResponse ArtifactType = "application_response"
	// ArtifactTypeAttachment is an invoice attachment
	ArtifactTypeAttachment ArtifactType = "attachment"
	// ArtifactTypePDF is a generated PDF representation
	ArtifactTypePDF ArtifactType = "pdf"
)

// Artifact represents an immutable stored artifact.
// Once stored, artifacts cannot be modified - only new versions can be created.
type Artifact struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Type identifies what kind of artifact this is
	Type ArtifactType `json:"type" db:"type"`

	// EntityID references the related entity (invoice ID, fiscalization ID, etc.)
	EntityID string `json:"entity_id" db:"entity_id"`

	// EntityType identifies the type of entity (invoice, fiscalization, etc.)
	EntityType string `json:"entity_type" db:"entity_type"`

	// Version allows multiple artifacts of the same type per entity
	Version int `json:"version" db:"version"`

	// Content-Type of the artifact
	ContentType string `json:"content_type" db:"content_type"`

	// Filename (for exports/download)
	Filename string `json:"filename" db:"filename"`

	// Size in bytes
	Size int64 `json:"size" db:"size"`

	// Storage location (path or key)
	Location string `json:"location" db:"location"`

	// Storage backend identifier (filesystem, s3, etc.)
	StorageBackend string `json:"storage_backend" db:"storage_backend"`

	// Hash of the content for integrity verification
	Hash     string `json:"hash" db:"hash"`
	HashAlgo string `json:"hash_algo" db:"hash_algo"` // e.g., "SHA-256"

	// Metadata (JSON-serialized key-value pairs)
	Metadata string `json:"metadata,omitempty" db:"metadata"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ArtifactMetadata represents additional metadata for an artifact.
// This is serialized to JSON and stored in the Metadata field.
type ArtifactMetadata struct {
	// Invoice-specific fields
	InvoiceNumber string `json:"invoice_number,omitempty"`
	Direction     string `json:"direction,omitempty"`      // outbound/inbound

	// Fiscalization-specific fields
	FiscalizationID string `json:"fiscalization_id,omitempty"`
	JIR             string `json:"jir,omitempty"` // Jir unique identifier

	// AS4-specific fields
	TrackingIdentifier string `json:"tracking_identifier,omitempty"`
	MessageID          string `json:"message_id,omitempty"`

	// Report-specific fields
	ReportType   string `json:"report_type,omitempty"`   // rejection, payment, fallback_eracun
	ReportPeriod string `json:"report_period,omitempty"` // YYYY-MM format

	// Rejection-specific fields
	RejectionReason string `json:"rejection_reason,omitempty"`
}

// StorageBackend represents a storage backend type.
type StorageBackend string

const (
	StorageBackendFilesystem StorageBackend = "filesystem"
	StorageBackendS3         StorageBackend = "s3"
	StorageBackendGCS        StorageBackend = "gcs"
	StorageBackendAzure      StorageBackend = "azure"
)

// HashAlgorithm represents a hash algorithm.
type HashAlgorithm string

const (
	HashAlgorithmSHA256 HashAlgorithm = "SHA-256"
	HashAlgorithmSHA512 HashAlgorithm = "SHA-512"
)

// ContentHasher computes the hash of content.
type ContentHasher interface {
	// Hash computes the hash of the provided content.
	Hash(content []byte) (string, error)

	// HashReader computes the hash of content from a reader.
	HashReader(r io.Reader) (string, error)

	// Verify verifies that content matches the expected hash.
	Verify(content []byte, expectedHash string) bool

	// VerifyReader verifies that content from reader matches the expected hash.
	VerifyReader(r io.Reader, expectedHash string) (bool, error)
}

// SHA256Hasher implements ContentHasher using SHA-256.
type SHA256Hasher struct{}

// Hash computes the SHA-256 hash of content.
func (h *SHA256Hasher) Hash(content []byte) (string, error) {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:]), nil
}

// HashReader computes the SHA-256 hash of content from a reader.
func (h *SHA256Hasher) HashReader(r io.Reader) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, r); err != nil {
		return "", fmt.Errorf("failed to read content for hashing: %w", err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// Verify verifies that content matches the expected SHA-256 hash.
func (h *SHA256Hasher) Verify(content []byte, expectedHash string) bool {
	computed, err := h.Hash(content)
	if err != nil {
		return false
	}
	return computed == expectedHash
}

// VerifyReader verifies that content from reader matches the expected SHA-256 hash.
func (h *SHA256Hasher) VerifyReader(r io.Reader, expectedHash string) (bool, error) {
	computed, err := h.HashReader(r)
	if err != nil {
		return false, err
	}
	return computed == expectedHash, nil
}

// ArtifactStorageLocation represents the storage location for an artifact.
// This is used to construct the full storage path/key.
type ArtifactStorageLocation struct {
	// Base path for the storage backend
	BasePath string

	// Tenant ID for multi-tenancy isolation
	TenantID string

	// Artifact type directory
	Type ArtifactType

	// Entity ID for grouping
	EntityID string

	// Artifact ID for uniqueness
	ArtifactID string

	// Optional filename
	Filename string
}

// Path returns the full storage path for the artifact.
// The path structure is: BasePath/TenantID/Type/EntityID/ArtifactID[-Filename]
func (l *ArtifactStorageLocation) Path() string {
	path := fmt.Sprintf("%s/%s/%s/%s/%s",
		l.BasePath,
		l.TenantID,
		l.Type,
		l.EntityID,
		l.ArtifactID,
	)
	if l.Filename != "" {
		return path + "-" + l.Filename
	}
	return path
}

// Key returns a storage key suitable for object storage (with forward slashes).
func (l *ArtifactStorageLocation) Key() string {
	key := fmt.Sprintf("%s/%s/%s/%s",
		l.TenantID,
		l.Type,
		l.EntityID,
		l.ArtifactID,
	)
	if l.Filename != "" {
		return key + "-" + l.Filename
	}
	return key
}

// NewArtifactStorageLocation creates a new ArtifactStorageLocation.
func NewArtifactStorageLocation(
	basePath, tenantID string,
	artifactType ArtifactType,
	entityID, artifactID, filename string,
) *ArtifactStorageLocation {
	return &ArtifactStorageLocation{
		BasePath:   basePath,
		TenantID:   tenantID,
		Type:       artifactType,
		EntityID:   entityID,
		ArtifactID: artifactID,
		Filename:   filename,
	}
}
