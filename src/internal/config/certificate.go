package config

import (
	"fmt"
	"time"
)

// CertificateConfig contains configuration for certificate management
type CertificateConfig struct {
	// Storage backend type
	StorageType string `json:"storage_type" mapstructure:"certificate_storage_type"` // "filesystem", "hsm", "kms", "vault"

	// Filesystem storage paths (used when storage_type = "filesystem")
	CertDirectory string `json:"cert_directory" mapstructure:"certificate_directory"`
	KeyDirectory  string `json:"key_directory" mapstructure:"private_key_directory"`

	// HSM/KMS configuration
	HSMModulePath    string `json:"hsm_module_path" mapstructure:"hsm_module_path"`
	HSMSlotID        int    `json:"hsm_slot_id" mapstructure:"hsm_slot_id"`
	HSMPIN           string `json:"hsm_pin" mapstructure:"hsm_pin"` // Secret, load from env
	KMSKeyID         string `json:"kms_key_id" mapstructure:"kms_key_id"`
	VaultAddress     string `json:"vault_address" mapstructure:"vault_address"`
	VaultToken       string `json:"vault_token" mapstructure:"vault_token"` // Secret, load from env
	VaultMountPath   string `json:"vault_mount_path" mapstructure:"vault_mount_path"`
	VaultSecretPath  string `json:"vault_secret_path" mapstructure:"vault_secret_path"`

	// Certificate validation
	MinKeyBits         int           `json:"min_key_bits" mapstructure:"certificate_min_key_bits"`
	AllowedKeyTypes    []string      `json:"allowed_key_types" mapstructure:"certificate_allowed_key_types"`
	MaxCertLifetime    time.Duration `json:"max_cert_lifetime" mapstructure:"certificate_max_lifetime"`
	RequireOIBInDN     bool          `json:"require_oib_in_dn" mapstructure:"certificate_require_oib_in_dn"`
	TrustedIssuers     []string      `json:"trusted_issuers" mapstructure:"certificate_trusted_issuers"`

	// Expiry monitoring
	ExpiryWarningDays  int    `json:"expiry_warning_days" mapstructure:"certificate_expiry_warning_days"`
	ExpiryCriticalDays int    `json:"expiry_critical_days" mapstructure:"certificate_expiry_critical_days"`
	ExpiryCheckHour    int    `json:"expiry_check_hour" mapstructure:"certificate_expiry_check_hour"` // Hour of day to run checks (0-23)

	// Rotation
	RotationEnabled        bool          `json:"rotation_enabled" mapstructure:"certificate_rotation_enabled"`
	RotationAdvanceDays    int           `json:"rotation_advance_days" mapstructure:"certificate_rotation_advance_days"`
	RotationGracePeriod    time.Duration `json:"rotation_grace_period" mapstructure:"certificate_rotation_grace_period"`

	// Fiscalization specific
	FiscalizationCertID string `json:"fiscalization_cert_id" mapstructure:"fiscalization_certificate_id"`
	FiscalizationKeyID  string `json:"fiscalization_key_id" mapstructure:"fiscalization_key_id"`

	// Intermediary certificate (for PT operations)
	IntermediaryCertID string `json:"intermediary_cert_id" mapstructure:"intermediary_certificate_id"`
	IntermediaryKeyID  string `json:"intermediary_key_id" mapstructure:"intermediary_key_id"`
}

// DefaultCertificateConfig returns default certificate configuration
func DefaultCertificateConfig() *CertificateConfig {
	return &CertificateConfig{
		StorageType:       "filesystem",
		CertDirectory:     "/var/lib/fisky/certs",
		KeyDirectory:      "/var/lib/fisky/private",
		MinKeyBits:        2048,
		AllowedKeyTypes:   []string{"RSA", "ECDSA"},
		MaxCertLifetime:   365 * 24 * time.Hour, // 1 year
		RequireOIBInDN:    true,
		TrustedIssuers:    []string{}, // Configured per environment
		ExpiryWarningDays: 60,
		ExpiryCriticalDays: 14,
		ExpiryCheckHour:   2, // 2 AM
		RotationEnabled:   true,
		RotationAdvanceDays: 30,
		RotationGracePeriod: 7 * 24 * time.Hour, // 7 days
		VaultMountPath:    "secret",
		VaultSecretPath:   "fisky/certificates",
	}
}

// DemoCertificateConfig returns relaxed configuration for demo environments
func DemoCertificateConfig() *CertificateConfig {
	cfg := DefaultCertificateConfig()
	cfg.ExpiryWarningDays = 90
	cfg.ExpiryCriticalDays = 30
	cfg.RotationEnabled = false // Simplified for demo
	return cfg
}

// GetWarningThreshold returns the warning threshold duration
func (c *CertificateConfig) GetWarningThreshold() time.Duration {
	return time.Duration(c.ExpiryWarningDays) * 24 * time.Hour
}

// GetCriticalThreshold returns the critical threshold duration
func (c *CertificateConfig) GetCriticalThreshold() time.Duration {
	return time.Duration(c.ExpiryCriticalDays) * 24 * time.Hour
}

// GetRotationThreshold returns when rotation should start
func (c *CertificateConfig) GetRotationThreshold() time.Duration {
	return time.Duration(c.RotationAdvanceDays) * 24 * time.Hour
}

// IsExpiryCritical returns true if cert is within critical expiry window
func (c *CertificateConfig) IsExpiryCritical(timeUntilExpiry time.Duration) bool {
	return timeUntilExpiry <= c.GetCriticalThreshold()
}

// IsExpiryWarning returns true if cert is within warning expiry window
func (c *CertificateConfig) IsExpiryWarning(timeUntilExpiry time.Duration) bool {
	return timeUntilExpiry <= c.GetWarningThreshold()
}

// ShouldRotate returns true if cert should be rotated
func (c *CertificateConfig) ShouldRotate(timeUntilExpiry time.Duration) bool {
	return c.RotationEnabled && timeUntilExpiry <= c.GetRotationThreshold()
}

// Validate validates the certificate configuration.
func (c *CertificateConfig) Validate() error {
	// Validate storage type - only filesystem is currently supported
	supportedTypes := []string{"filesystem"}
	supported := false
	for _, t := range supportedTypes {
		if c.StorageType == t {
			supported = true
			break
		}
	}
	if !supported {
		return fmt.Errorf("certificate storage type '%s' is not supported (supported types: %v)", c.StorageType, supportedTypes)
	}

	// Validate filesystem-specific settings when filesystem storage is selected
	if c.StorageType == "filesystem" {
		if c.CertDirectory == "" {
			return fmt.Errorf("certificate_directory must be set when storage_type is 'filesystem'")
		}
		if c.KeyDirectory == "" {
			return fmt.Errorf("private_key_directory must be set when storage_type is 'filesystem'")
		}
	}

	// Validate key size settings
	if c.MinKeyBits < 1024 {
		return fmt.Errorf("min_key_bits must be at least 1024")
	}

	if len(c.AllowedKeyTypes) == 0 {
		return fmt.Errorf("allowed_key_types must be specified")
	}

	// Validate lifetime
	if c.MaxCertLifetime <= 0 {
		return fmt.Errorf("max_cert_lifetime must be positive")
	}

	// Validate expiry settings
	if c.ExpiryWarningDays <= 0 {
		return fmt.Errorf("expiry_warning_days must be positive")
	}

	if c.ExpiryCriticalDays <= 0 {
		return fmt.Errorf("expiry_critical_days must be positive")
	}

	if c.ExpiryCriticalDays >= c.ExpiryWarningDays {
		return fmt.Errorf("expiry_critical_days must be less than expiry_warning_days")
	}

	// Validate check hour
	if c.ExpiryCheckHour < 0 || c.ExpiryCheckHour > 23 {
		return fmt.Errorf("expiry_check_hour must be between 0 and 23")
	}

	// Validate rotation settings
	if c.RotationEnabled {
		if c.RotationAdvanceDays <= 0 {
			return fmt.Errorf("rotation_advance_days must be positive when rotation is enabled")
		}
		if c.RotationGracePeriod <= 0 {
			return fmt.Errorf("rotation_grace_period must be positive when rotation is enabled")
		}
	}

	return nil
}
