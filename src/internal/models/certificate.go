package models

import (
	"time"
)

// CertificateType represents the type/purpose of a certificate
type CertificateType string

const (
	CertificateTypeFiscalization CertificateType = "fiscalization" // For fiscalization signing
	CertificateTypeIntermediary  CertificateType = "intermediary"  // For AS4/PT operations
	CertificateTypeTLS           CertificateType = "tls"           // For TLS termination
	CertificateTypeClientAuth    CertificateType = "client_auth"   // For client authentication
)

// CertificateStatus represents the current status of a certificate
type CertificateStatus string

const (
	CertificateStatusActive    CertificateStatus = "active"
	CertificateStatusExpired   CertificateStatus = "expired"
	CertificateStatusRevoked   CertificateStatus = "revoked"
	CertificateStatusRotating  CertificateStatus = "rotating" // Rotation in progress
	CertificateStatusPending   CertificateStatus = "pending"  // Awaiting activation
)

// CertificateStorageType represents where the certificate is stored
type CertificateStorageType string

const (
	CertificateStorageFilesystem CertificateStorageType = "filesystem"
	CertificateStorageHSM        CertificateStorageType = "hsm"
	CertificateStorageKMS        CertificateStorageType = "kms"
	CertificateStorageVault      CertificateStorageType = "vault"
)

// Certificate represents a digital certificate managed by the system
// This model stores metadata only; actual certificate data and private keys
// are stored securely in configured backends (filesystem with restricted perms,
// HSM, KMS, or Vault).
type Certificate struct {
	// Primary key
	ID        string    `json:"id" db:"id"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// Certificate metadata
	Type           CertificateType       `json:"type" db:"type"`
	Status         CertificateStatus     `json:"status" db:"status"`
	StorageType    CertificateStorageType `json:"storage_type" db:"storage_type"`
	StoragePath    string                `json:"storage_path" db:"storage_path"` // Path or key reference

	// Certificate details
	CommonName         string    `json:"common_name" db:"common_name"`
	Organization       string    `json:"organization" db:"organization"`
	OrganizationalUnit string    `json:"organizational_unit" db:"organizational_unit"`
	Country            string    `json:"country" db:"country"`
	OIB                string    `json:"oib,omitempty" db:"oib"` // Croatian OIB, required for fiscalization

	// Validity period
	NotBefore time.Time `json:"not_before" db:"not_before"`
	NotAfter  time.Time `json:"not_after" db:"not_after"`

	// Key details
	KeyType     string    `json:"key_type" db:"key_type"`     // RSA, ECDSA
	KeyBits     int       `json:"key_bits" db:"key_bits"`     // 2048, 4096 for RSA; 256, 384 for ECDSA
	KeyID       string    `json:"key_id,omitempty" db:"key_id"` // Reference to stored private key
	KeyStorage  string    `json:"key_storage,omitempty" db:"key_storage"` // Storage location for key

	// Issuer details
	IssuerCommonName string `json:"issuer_common_name,omitempty" db:"issuer_common_name"`
	IssuerOrganization string `json:"issuer_organization,omitempty" db:"issuer_organization"`
	IsSelfSigned     bool   `json:"is_self_signed" db:"is_self_signed"`

	// Certificate fingerprint
	SerialNumber string `json:"serial_number,omitempty" db:"serial_number"`
	SHA256Fingerprint string `json:"sha256_fingerprint,omitempty" db:"sha256_fingerprint"`
	PEMHash      string    `json:"pem_hash,omitempty" db:"pem_hash"` // Hash of the PEM-encoded cert for integrity

	// Usage constraints
	KeyUsage    []string `json:"key_usage,omitempty" db:"key_usage"`     // digital_signature, key_encipherment, etc.
	ExtKeyUsage []string `json:"ext_key_usage,omitempty" db:"ext_key_usage"` // server_auth, client_auth, etc.

	// Rotation tracking
	RotationOfID     *string   `json:"rotation_of_id,omitempty" db:"rotation_of_id"`     // ID of cert this replaces
	RotatedByID      *string   `json:"rotated_by_id,omitempty" db:"rotated_by_id"`      // ID of cert that replaced this
	RotationStartedAt *time.Time `json:"rotation_started_at,omitempty" db:"rotation_started_at"`
	RotationCompletedAt *time.Time `json:"rotation_completed_at,omitempty" db:"rotation_completed_at"`

	// Audit fields
	CreatedBy   string `json:"created_by" db:"created_by"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	RevokedBy   *string   `json:"revoked_by,omitempty" db:"revoked_by"`
	RevokeReason *string  `json:"revoke_reason,omitempty" db:"revoke_reason"`

	// Notes for operators
	Description string `json:"description,omitempty" db:"description"`
	Tags        []string `json:"tags,omitempty" db:"tags"`
}

// IsActive returns true if the certificate is currently active and valid
func (c *Certificate) IsActive() bool {
	if c.Status != CertificateStatusActive {
		return false
	}
	now := time.Now()
	return now.After(c.NotBefore) && now.Before(c.NotAfter)
}

// IsExpired returns true if the certificate has passed its expiry date
func (c *Certificate) IsExpired() bool {
	return time.Now().After(c.NotAfter)
}

// IsNearExpiry returns true if the certificate will expire within the given duration
func (c *Certificate) IsNearExpiry(threshold time.Duration) bool {
	return time.Until(c.NotAfter) <= threshold
}

// TimeUntilExpiry returns the duration until the certificate expires
func (c *Certificate) TimeUntilExpiry() time.Duration {
	return time.Until(c.NotAfter)
}

// CanBeUsedFor returns true if the certificate can be used for the given purpose
func (c *Certificate) CanBeUsedFor(usage string) bool {
	if !c.IsActive() {
		return false
	}
	for _, u := range c.KeyUsage {
		if u == usage {
			return true
		}
	}
	return false
}

// HasOIB returns true if the certificate has an OIB in the subject DN
func (c *Certificate) HasOIB() bool {
	return c.OIB != ""
}

// IsFiscalizationCertificate returns true if this is a fiscalization certificate
func (c *Certificate) IsFiscalizationCertificate() bool {
	return c.Type == CertificateTypeFiscalization
}

// IsIntermediaryCertificate returns true if this is an intermediary/PT certificate
func (c *Certificate) IsIntermediaryCertificate() bool {
	return c.Type == CertificateTypeIntermediary
}

// CertificateUsageRecord tracks when certificates are used for auditing
type CertificateUsageRecord struct {
	ID          string    `json:"id" db:"id"`
	CertificateID string  `json:"certificate_id" db:"certificate_id"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	UsedAt      time.Time `json:"used_at" db:"used_at"`
	UsedBy      string    `json:"used_by" db:"used_by"` // User or system component
	Purpose     string    `json:"purpose" db:"purpose"`  // e.g., "fiscalization_sign", "as4_sign"
	Success     bool      `json:"success" db:"success"`
	Error       string    `json:"error,omitempty" db:"error"`
	Metadata    string    `json:"metadata,omitempty" db:"metadata"` // JSON with additional context
}

// CertificateRotationEvent tracks certificate rotation operations
type CertificateRotationEvent struct {
	ID          string    `json:"id" db:"id"`
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	OldCertID   string    `json:"old_cert_id" db:"old_cert_id"`
	NewCertID   string    `json:"new_cert_id" db:"new_cert_id"`
	StartedAt   time.Time `json:"started_at" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	Status      string    `json:"status" db:"status"` // "in_progress", "completed", "failed"
	InitiatedBy string    `json:"initiated_by" db:"initiated_by"`
	Error       string    `json:"error,omitempty" db:"error"`
}
