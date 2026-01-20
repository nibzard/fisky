package config

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"fisky/src/pkg/compliance"
	apperrors "fisky/src/pkg/errors"
)

// StorageBackendType represents the type of storage backend.
type StorageBackendType string

const (
	// StorageBackendFilesystem uses local filesystem storage.
	StorageBackendFilesystem StorageBackendType = "filesystem"
	// StorageBackendS3 uses AWS S3 or compatible object storage.
	StorageBackendS3 StorageBackendType = "s3"
	// StorageBackendGCS uses Google Cloud Storage.
	StorageBackendGCS StorageBackendType = "gcs"
	// StorageBackendAzure uses Azure Blob Storage.
	StorageBackendAzure StorageBackendType = "azure"
)

// StorageConfig contains configuration for artifact storage.
// This supports multiple backends for scalability and disaster recovery.
type StorageConfig struct {
	// Backend is the primary storage backend type.
	Backend StorageBackendType `json:"backend"`

	// Filesystem configuration (used when Backend is StorageBackendFilesystem)
	Filesystem *FilesystemStorageConfig `json:"filesystem,omitempty"`

	// S3 configuration (used when Backend is StorageBackendS3)
	S3 *S3StorageConfig `json:"s3,omitempty"`

	// GCS configuration (used when Backend is StorageBackendGCS)
	GCS *GCSStorageConfig `json:"gcs,omitempty"`

	// Azure configuration (used when Backend is StorageBackendAzure)
	Azure *AzureStorageConfig `json:"azure,omitempty"`

	// MaxArtifactSize is the maximum size for a single artifact in bytes.
	// Default: 100MB
	MaxArtifactSize int64 `json:"max_artifact_size"`

	// EnableCompression enables gzip compression for stored artifacts.
	EnableCompression bool `json:"enable_compression"`

	// EncryptionAtRest enables encryption for stored artifacts.
	EncryptionAtRest bool `json:"encryption_at_rest"`

	// RetentionYears is the number of years to retain artifacts.
	// Per Croatian eRačun requirements: 6 years after year of issuance.
	// Default: 7 years (to be safe)
	RetentionYears int `json:"retention_years"`

	// EnableIntegrityCheck enables periodic integrity verification of stored artifacts.
	EnableIntegrityCheck bool `json:"enable_integrity_check"`

	// IntegrityCheckInterval is how often to run integrity checks.
	// Default: 24 hours
	IntegrityCheckInterval time.Duration `json:"integrity_check_interval"`
}

// FilesystemStorageConfig contains configuration for filesystem storage backend.
type FilesystemStorageConfig struct {
	// BasePath is the root directory for artifact storage.
	BasePath string `json:"base_path"`

	// CreateDirectories controls whether directories are created automatically.
	CreateDirectories bool `json:"create_directories"`

	// DirectoryMode is the permission mode for directories (octal).
	// Default: 0750
	DirectoryMode int `json:"directory_mode"`

	// FileMode is the permission mode for files (octal).
	// Default: 0640
	FileMode int `json:"file_mode"`
}

// S3StorageConfig contains configuration for S3-compatible storage.
type S3StorageConfig struct {
	// Bucket is the S3 bucket name.
	Bucket string `json:"bucket"`

	// Region is the AWS region.
	Region string `json:"region"`

	// Endpoint is the custom endpoint URL (for S3-compatible services).
	Endpoint string `json:"endpoint,omitempty"`

	// AccessKeyID is the AWS access key ID.
	AccessKeyID string `json:"access_key_id"`

	// SecretAccessKey is the AWS secret access key.
	SecretAccessKey string `json:"secret_access_key"`

	// SessionToken is the temporary session token (if using STS).
	SessionToken string `json:"session_token,omitempty"`

	// Prefix is the key prefix for all stored objects.
	Prefix string `json:"prefix,omitempty"`

	// UseSSL controls whether to use HTTPS.
	UseSSL bool `json:"use_ssl"`

	// DisableSSL disables SSL (not recommended for production).
	DisableSSL bool `json:"disable_ssl"`
}

// GCSStorageConfig contains configuration for Google Cloud Storage.
type GCSStorageConfig struct {
	// Bucket is the GCS bucket name.
	Bucket string `json:"bucket"`

	// CredentialsPath is the path to the service account credentials JSON file.
	CredentialsPath string `json:"credentials_path"`

	// CredentialsJSON is the raw credentials JSON (alternative to CredentialsPath).
	CredentialsJSON string `json:"credentials_json,omitempty"`

	// Prefix is the object prefix for all stored artifacts.
	Prefix string `json:"prefix,omitempty"`

	// Location is the GCS bucket location (region or multi-region).
	Location string `json:"location,omitempty"`
}

// AzureStorageConfig contains configuration for Azure Blob Storage.
type AzureStorageConfig struct {
	// AccountName is the Azure Storage account name.
	AccountName string `json:"account_name"`

	// AccountKey is the Azure Storage account key.
	AccountKey string `json:"account_key"`

	// Container is the blob container name.
	Container string `json:"container"`

	// Prefix is the blob prefix for all stored artifacts.
	Prefix string `json:"prefix,omitempty"`

	// Region is the Azure region for the storage account.
	Region string `json:"region,omitempty"`

	// EndpointSuffix is the storage endpoint suffix (default: core.windows.net).
	EndpointSuffix string `json:"endpoint_suffix,omitempty"`
}

// DefaultStorageConfig returns the default storage configuration for production.
func DefaultStorageConfig() *StorageConfig {
	return &StorageConfig{
		Backend:               StorageBackendFilesystem,
		Filesystem:            DefaultFilesystemStorageConfig(),
		MaxArtifactSize:       100 * 1024 * 1024, // 100MB
		EnableCompression:     false,
		EncryptionAtRest:      false, // Should be enabled in production
		RetentionYears:        7,
		EnableIntegrityCheck:  true,
		IntegrityCheckInterval: 24 * time.Hour,
	}
}

// DemoStorageConfig returns storage configuration for demo environment.
func DemoStorageConfig() *StorageConfig {
	return &StorageConfig{
		Backend:               StorageBackendFilesystem,
		Filesystem:            DemoFilesystemStorageConfig(),
		MaxArtifactSize:       50 * 1024 * 1024, // 50MB for demo
		EnableCompression:     false,
		EncryptionAtRest:      false,
		RetentionYears:        1, // Shorter retention for demo
		EnableIntegrityCheck:  true,
		IntegrityCheckInterval: 1 * time.Hour,
	}
}

// DefaultFilesystemStorageConfig returns default filesystem storage configuration.
func DefaultFilesystemStorageConfig() *FilesystemStorageConfig {
	return &FilesystemStorageConfig{
		BasePath:          "/var/lib/fisky/artifacts",
		CreateDirectories: true,
		DirectoryMode:     0750,
		FileMode:          0640,
	}
}

// DemoFilesystemStorageConfig returns filesystem storage configuration for demo.
func DemoFilesystemStorageConfig() *FilesystemStorageConfig {
	return &FilesystemStorageConfig{
		BasePath:          "./data/artifacts",
		CreateDirectories: true,
		DirectoryMode:     0750,
		FileMode:          0640,
	}
}

// Validate validates the storage configuration.
func (c *StorageConfig) Validate() error {
	if c.MaxArtifactSize <= 0 {
		return fmt.Errorf("max_artifact_size must be positive")
	}

	if c.RetentionYears < 6 {
		return fmt.Errorf("retention_years must be at least 6 per Croatian eRačun requirements")
	}

	if c.IntegrityCheckInterval <= 0 {
		return fmt.Errorf("integrity_check_interval must be positive")
	}

	switch c.Backend {
	case StorageBackendFilesystem:
		if c.Filesystem == nil {
			return fmt.Errorf("filesystem config required when backend is 'filesystem'")
		}
		if err := c.Filesystem.Validate(); err != nil {
			return fmt.Errorf("filesystem config invalid: %w", err)
		}

	case StorageBackendS3:
		if c.S3 == nil {
			return fmt.Errorf("s3 config required when backend is 's3'")
		}
		if err := c.S3.Validate(); err != nil {
			return fmt.Errorf("s3 config invalid: %w", err)
		}

	case StorageBackendGCS:
		if c.GCS == nil {
			return fmt.Errorf("gcs config required when backend is 'gcs'")
		}
		if err := c.GCS.Validate(); err != nil {
			return fmt.Errorf("gcs config invalid: %w", err)
		}

	case StorageBackendAzure:
		if c.Azure == nil {
			return fmt.Errorf("azure config required when backend is 'azure'")
		}
		if err := c.Azure.Validate(); err != nil {
			return fmt.Errorf("azure config invalid: %w", err)
		}

	default:
		return fmt.Errorf("invalid storage backend: %s", c.Backend)
	}

	return nil
}

// ValidateDataResidency validates storage configuration against a residency policy.
func (c *StorageConfig) ValidateDataResidency(policy *compliance.ResidencyPolicy) error {
	if policy == nil || policy.Mode == compliance.ResidencyModeDisabled {
		return nil
	}

	switch c.Backend {
	case StorageBackendFilesystem:
		return nil
	case StorageBackendS3:
		if c.S3 == nil {
			return fmt.Errorf("s3 config required when backend is 's3'")
		}
		if c.S3.Region != "" && !policy.IsRegionAllowed(c.S3.Region) {
			return apperrors.NewDataResidencyViolation("s3 region", fmt.Sprintf("region %q is not allowed", c.S3.Region))
		}
		if c.S3.Region == "" && c.S3.Endpoint == "" {
			return apperrors.NewDataResidencyViolation("s3 region", "region or endpoint is required for residency enforcement")
		}
		if c.S3.Endpoint != "" {
			if err := policy.CheckEndpoint(c.S3.Endpoint); err != nil {
				return err
			}
		}
	case StorageBackendGCS:
		if c.GCS == nil {
			return fmt.Errorf("gcs config required when backend is 'gcs'")
		}
		location := strings.TrimSpace(c.GCS.Location)
		if location == "" {
			return apperrors.NewDataResidencyViolation("gcs location", "location is required for residency enforcement")
		}
		if !policy.IsRegionAllowed(location) {
			return apperrors.NewDataResidencyViolation("gcs location", fmt.Sprintf("location %q is not allowed", location))
		}
	case StorageBackendAzure:
		if c.Azure == nil {
			return fmt.Errorf("azure config required when backend is 'azure'")
		}
		region := strings.TrimSpace(c.Azure.Region)
		if region == "" {
			return apperrors.NewDataResidencyViolation("azure region", "region is required for residency enforcement")
		}
		if !policy.IsRegionAllowed(region) {
			return apperrors.NewDataResidencyViolation("azure region", fmt.Sprintf("region %q is not allowed", region))
		}
	}

	return nil
}

// Validate validates the filesystem storage configuration.
func (c *FilesystemStorageConfig) Validate() error {
	if c.BasePath == "" {
		return fmt.Errorf("base_path cannot be empty")
	}

	// Ensure path is absolute
	if !filepath.IsAbs(c.BasePath) {
		return fmt.Errorf("base_path must be an absolute path: %s", c.BasePath)
	}

	if c.DirectoryMode <= 0 || c.DirectoryMode > 0777 {
		return fmt.Errorf("invalid directory_mode: %o", c.DirectoryMode)
	}

	if c.FileMode <= 0 || c.FileMode > 0777 {
		return fmt.Errorf("invalid file_mode: %o", c.FileMode)
	}

	return nil
}

// Validate validates the S3 storage configuration.
func (c *S3StorageConfig) Validate() error {
	if c.Bucket == "" {
		return fmt.Errorf("bucket cannot be empty")
	}

	if c.Region == "" && c.Endpoint == "" {
		return fmt.Errorf("either region or endpoint must be specified")
	}

	return nil
}

// Validate validates the GCS storage configuration.
func (c *GCSStorageConfig) Validate() error {
	if c.Bucket == "" {
		return fmt.Errorf("bucket cannot be empty")
	}

	if c.CredentialsPath == "" && c.CredentialsJSON == "" {
		return fmt.Errorf("either credentials_path or credentials_json must be specified")
	}

	return nil
}

// Validate validates the Azure storage configuration.
func (c *AzureStorageConfig) Validate() error {
	if c.AccountName == "" {
		return fmt.Errorf("account_name cannot be empty")
	}

	if c.AccountKey == "" {
		return fmt.Errorf("account_key cannot be empty")
	}

	if c.Container == "" {
		return fmt.Errorf("container cannot be empty")
	}

	return nil
}

// Clone creates a deep copy of the storage configuration.
func (c *StorageConfig) Clone() *StorageConfig {
	clone := *c
	if c.Filesystem != nil {
		fs := *c.Filesystem
		clone.Filesystem = &fs
	}
	if c.S3 != nil {
		s3 := *c.S3
		clone.S3 = &s3
	}
	if c.GCS != nil {
		gcs := *c.GCS
		clone.GCS = &gcs
	}
	if c.Azure != nil {
		azure := *c.Azure
		clone.Azure = &azure
	}
	return &clone
}
