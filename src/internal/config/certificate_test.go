package config

import (
	"testing"
	"time"
)

func TestCertificateConfig_Validate_Success(t *testing.T) {
	tests := []struct {
		name    string
		config  *CertificateConfig
		wantErr bool
	}{
		{
			name:    "default config is valid",
			config:  DefaultCertificateConfig(),
			wantErr: false,
		},
		{
			name: "demo config is valid",
			config: DemoCertificateConfig(),
			wantErr: false,
		},
		{
			name: "filesystem with all required fields",
			config: &CertificateConfig{
				StorageType:       "filesystem",
				CertDirectory:     "/var/lib/fisky/certs",
				KeyDirectory:      "/var/lib/fisky/private",
				MinKeyBits:        2048,
				AllowedKeyTypes:   []string{"RSA", "ECDSA"},
				MaxCertLifetime:   365 * 24 * time.Hour,
				ExpiryWarningDays: 60,
				ExpiryCriticalDays: 14,
				ExpiryCheckHour:   2,
				RotationEnabled:   true,
				RotationAdvanceDays: 30,
				RotationGracePeriod: 7 * 24 * time.Hour,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("CertificateConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCertificateConfig_Validate_UnsupportedStorage(t *testing.T) {
	tests := []struct {
		name        string
		storageType string
	}{
		{"hsm storage", "hsm"},
		{"kms storage", "kms"},
		{"vault storage", "vault"},
		{"unknown storage", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &CertificateConfig{
				StorageType:       tt.storageType,
				CertDirectory:     "/var/lib/fisky/certs",
				KeyDirectory:      "/var/lib/fisky/private",
				MinKeyBits:        2048,
				AllowedKeyTypes:   []string{"RSA"},
				MaxCertLifetime:   365 * 24 * time.Hour,
				ExpiryWarningDays: 60,
				ExpiryCriticalDays: 14,
				ExpiryCheckHour:   2,
			}
			err := cfg.Validate()
			if err == nil {
				t.Errorf("CertificateConfig.Validate() expected error for storage type '%s', got nil", tt.storageType)
			}
			expectedMsg := "is not supported"
			if err.Error()[:len(expectedMsg)] != expectedMsg[:len(expectedMsg)] && err.Error()[len(err.Error())-len(expectedMsg):] != expectedMsg {
				t.Logf("Error message: %v", err)
			}
		})
	}
}

func TestCertificateConfig_Validate_FilesystemPathsRequired(t *testing.T) {
	tests := []struct {
		name          string
		certDirectory string
		keyDirectory  string
		wantErr       bool
		errContains   string
	}{
		{
			name:          "missing cert directory",
			certDirectory: "",
			keyDirectory:  "/var/lib/fisky/private",
			wantErr:       true,
			errContains:   "certificate_directory",
		},
		{
			name:          "missing key directory",
			certDirectory: "/var/lib/fisky/certs",
			keyDirectory:  "",
			wantErr:       true,
			errContains:   "private_key_directory",
		},
		{
			name:          "both directories missing",
			certDirectory: "",
			keyDirectory:  "",
			wantErr:       true,
			errContains:   "certificate_directory",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &CertificateConfig{
				StorageType:       "filesystem",
				CertDirectory:     tt.certDirectory,
				KeyDirectory:      tt.keyDirectory,
				MinKeyBits:        2048,
				AllowedKeyTypes:   []string{"RSA"},
				MaxCertLifetime:   365 * 24 * time.Hour,
				ExpiryWarningDays: 60,
				ExpiryCriticalDays: 14,
				ExpiryCheckHour:   2,
			}
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CertificateConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
				}
			}
		})
	}
}

func TestCertificateConfig_Validate_KeySettings(t *testing.T) {
	tests := []struct {
		name          string
		minKeyBits    int
		allowedKeyTypes []string
		wantErr       bool
		errContains   string
	}{
		{
			name:          "min key bits too small",
			minKeyBits:    512,
			allowedKeyTypes: []string{"RSA"},
			wantErr:       true,
			errContains:   "min_key_bits",
		},
		{
			name:          "empty allowed key types",
			minKeyBits:    2048,
			allowedKeyTypes: []string{},
			wantErr:       true,
			errContains:   "allowed_key_types",
		},
		{
			name:          "nil allowed key types",
			minKeyBits:    2048,
			allowedKeyTypes: nil,
			wantErr:       true,
			errContains:   "allowed_key_types",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &CertificateConfig{
				StorageType:       "filesystem",
				CertDirectory:     "/var/lib/fisky/certs",
				KeyDirectory:      "/var/lib/fisky/private",
				MinKeyBits:        tt.minKeyBits,
				AllowedKeyTypes:   tt.allowedKeyTypes,
				MaxCertLifetime:   365 * 24 * time.Hour,
				ExpiryWarningDays: 60,
				ExpiryCriticalDays: 14,
				ExpiryCheckHour:   2,
			}
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CertificateConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
				}
			}
		})
	}
}

func TestCertificateConfig_Validate_ExpirySettings(t *testing.T) {
	tests := []struct {
		name               string
		warningDays        int
		criticalDays       int
		checkHour          int
		wantErr            bool
		errContains        string
	}{
		{
			name:         "warning days zero",
			warningDays:  0,
			criticalDays: 14,
			checkHour:    2,
			wantErr:      true,
			errContains:  "expiry_warning_days",
		},
		{
			name:         "critical days zero",
			warningDays:  60,
			criticalDays: 0,
			checkHour:    2,
			wantErr:      true,
			errContains:  "expiry_critical_days",
		},
		{
			name:         "critical greater than warning",
			warningDays:  14,
			criticalDays: 60,
			checkHour:    2,
			wantErr:      true,
			errContains:  "less than",
		},
		{
			name:         "critical equals warning",
			warningDays:  30,
			criticalDays: 30,
			checkHour:    2,
			wantErr:      true,
			errContains:  "less than",
		},
		{
			name:         "check hour negative",
			warningDays:  60,
			criticalDays: 14,
			checkHour:    -1,
			wantErr:      true,
			errContains:  "check_hour",
		},
		{
			name:         "check hour too high",
			warningDays:  60,
			criticalDays: 14,
			checkHour:    24,
			wantErr:      true,
			errContains:  "check_hour",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &CertificateConfig{
				StorageType:       "filesystem",
				CertDirectory:     "/var/lib/fisky/certs",
				KeyDirectory:      "/var/lib/fisky/private",
				MinKeyBits:        2048,
				AllowedKeyTypes:   []string{"RSA"},
				MaxCertLifetime:   365 * 24 * time.Hour,
				ExpiryWarningDays: tt.warningDays,
				ExpiryCriticalDays: tt.criticalDays,
				ExpiryCheckHour:   tt.checkHour,
			}
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CertificateConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
				}
			}
		})
	}
}

func TestCertificateConfig_Validate_RotationSettings(t *testing.T) {
	tests := []struct {
		name            string
		rotationEnabled bool
		advanceDays     int
		gracePeriod     time.Duration
		wantErr         bool
		errContains     string
	}{
		{
			name:            "rotation enabled but advance days zero",
			rotationEnabled: true,
			advanceDays:     0,
			gracePeriod:     7 * 24 * time.Hour,
			wantErr:         true,
			errContains:     "rotation_advance_days",
		},
		{
			name:            "rotation enabled but grace period zero",
			rotationEnabled: true,
			advanceDays:     30,
			gracePeriod:     0,
			wantErr:         true,
			errContains:     "rotation_grace_period",
		},
		{
			name:            "rotation disabled - no validation required",
			rotationEnabled: false,
			advanceDays:     0,
			gracePeriod:     0,
			wantErr:         false,
			errContains:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &CertificateConfig{
				StorageType:       "filesystem",
				CertDirectory:     "/var/lib/fisky/certs",
				KeyDirectory:      "/var/lib/fisky/private",
				MinKeyBits:        2048,
				AllowedKeyTypes:   []string{"RSA"},
				MaxCertLifetime:   365 * 24 * time.Hour,
				ExpiryWarningDays: 60,
				ExpiryCriticalDays: 14,
				ExpiryCheckHour:   2,
				RotationEnabled:   tt.rotationEnabled,
				RotationAdvanceDays: tt.advanceDays,
				RotationGracePeriod: tt.gracePeriod,
			}
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CertificateConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
				}
			}
		})
	}
}

func TestCertificateConfig_Validate_MaxCertLifetime(t *testing.T) {
	tests := []struct {
		name          string
		maxCertLifetime time.Duration
		wantErr       bool
		errContains   string
	}{
		{
			name:          "zero lifetime",
			maxCertLifetime: 0,
			wantErr:       true,
			errContains:   "max_cert_lifetime",
		},
		{
			name:          "negative lifetime",
			maxCertLifetime: -24 * time.Hour,
			wantErr:       true,
			errContains:   "max_cert_lifetime",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &CertificateConfig{
				StorageType:       "filesystem",
				CertDirectory:     "/var/lib/fisky/certs",
				KeyDirectory:      "/var/lib/fisky/private",
				MinKeyBits:        2048,
				AllowedKeyTypes:   []string{"RSA"},
				MaxCertLifetime:   tt.maxCertLifetime,
				ExpiryWarningDays: 60,
				ExpiryCriticalDays: 14,
				ExpiryCheckHour:   2,
			}
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CertificateConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errContains, err.Error())
				}
			}
		})
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > len(substr) && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
