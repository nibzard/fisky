package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// TestCertificateService_GetFiscalizationCertificate tests retrieving fiscalization certificates
func TestCertificateService_GetFiscalizationCertificate(t *testing.T) {
	// TODO: Set up test database and mock certificate repository
	// This is a placeholder for the test structure

	ctx := context.Background()
	cfg := config.DefaultCertificateConfig()

	tests := []struct {
		name        string
		tenantID    string
		setupCert   func() *models.Certificate
		expectError error
	}{
		{
			name:     "valid fiscalization certificate",
			tenantID: "tenant-1",
			setupCert: func() *models.Certificate {
				now := time.Now()
				return &models.Certificate{
					ID:              "cert-1",
					TenantID:        "tenant-1",
					Type:            models.CertificateTypeFiscalization,
					Status:          models.CertificateStatusActive,
					StorageType:     models.CertificateStorageFilesystem,
					CommonName:      "OIB:12345678901",
					OIB:             "12345678901",
					NotBefore:       now.Add(-24 * time.Hour),
					NotAfter:        now.Add(365 * 24 * time.Hour),
					KeyType:         "RSA",
					KeyBits:         2048,
					KeyUsage:        []string{"digital_signature"},
					CreatedAt:       now,
					UpdatedAt:       now,
					CreatedBy:       "system",
				}
			},
			expectError: nil,
		},
		{
			name:     "certificate missing OIB",
			tenantID: "tenant-1",
			setupCert: func() *models.Certificate {
				now := time.Now()
				return &models.Certificate{
					ID:              "cert-2",
					TenantID:        "tenant-1",
					Type:            models.CertificateTypeFiscalization,
					Status:          models.CertificateStatusActive,
					StorageType:     models.CertificateStorageFilesystem,
					CommonName:      "Test Certificate",
					OIB:             "", // Missing OIB
					NotBefore:       now.Add(-24 * time.Hour),
					NotAfter:        now.Add(365 * 24 * time.Hour),
					KeyType:         "RSA",
					KeyBits:         2048,
					CreatedAt:       now,
					UpdatedAt:       now,
					CreatedBy:       "system",
				}
			},
			expectError: &errors.ErrCertificateMissingOIB{},
		},
		{
			name:     "insufficient key bits",
			tenantID: "tenant-1",
			setupCert: func() *models.Certificate {
				now := time.Now()
				return &models.Certificate{
					ID:              "cert-3",
					TenantID:        "tenant-1",
					Type:            models.CertificateTypeFiscalization,
					Status:          models.CertificateStatusActive,
					StorageType:     models.CertificateStorageFilesystem,
					CommonName:      "OIB:12345678901",
					OIB:             "12345678901",
					NotBefore:       now.Add(-24 * time.Hour),
					NotAfter:        now.Add(365 * 24 * time.Hour),
					KeyType:         "RSA",
					KeyBits:         1024, // Too small
					CreatedAt:       now,
					UpdatedAt:       now,
					CreatedBy:       "system",
				}
			},
			expectError: &errors.ErrInsufficientKeyBits{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cert := tt.setupCert()

			// Validate OIB requirement
			if cfg.RequireOIBInDN && !cert.HasOIB() {
				if tt.expectError != nil {
					switch err := tt.expectError.(type) {
					case *errors.ErrCertificateMissingOIB:
						t.Logf("Expected ErrCertificateMissingOIB, got: cert.HasOIB()=%v", cert.HasOIB())
					default:
						t.Logf("Unexpected error type: %T", err)
					}
				}
			}

			// Validate key bits
			if cert.KeyBits < cfg.MinKeyBits {
				if tt.expectError != nil {
					switch tt.expectError.(type) {
					case *errors.ErrInsufficientKeyBits:
						t.Logf("Expected ErrInsufficientKeyBits, got: KeyBits=%d, MinKeyBits=%d", cert.KeyBits, cfg.MinKeyBits)
					}
				}
			}
		})
	}
}

// TestCertificate_IsActive tests the IsActive method
func TestCertificate_IsActive(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		cert     *models.Certificate
		expected bool
	}{
		{
			name: "active and valid",
			cert: &models.Certificate{
				Status:   models.CertificateStatusActive,
				NotBefore: now.Add(-24 * time.Hour),
				NotAfter:  now.Add(365 * 24 * time.Hour),
			},
			expected: true,
		},
		{
			name: "inactive status",
			cert: &models.Certificate{
				Status:   models.CertificateStatusPending,
				NotBefore: now.Add(-24 * time.Hour),
				NotAfter:  now.Add(365 * 24 * time.Hour),
			},
			expected: false,
		},
		{
			name: "expired",
			cert: &models.Certificate{
				Status:   models.CertificateStatusActive,
				NotBefore: now.Add(-365 * 24 * time.Hour),
				NotAfter:  now.Add(-24 * time.Hour),
			},
			expected: false,
		},
		{
			name: "not yet valid",
			cert: &models.Certificate{
				Status:   models.CertificateStatusActive,
				NotBefore: now.Add(24 * time.Hour),
				NotAfter:  now.Add(365 * 24 * time.Hour),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.cert.IsActive()
			if result != tt.expected {
				t.Errorf("IsActive() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

// TestCertificate_IsNearExpiry tests the IsNearExpiry method
func TestCertificate_IsNearExpiry(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		cert      *models.Certificate
		threshold time.Duration
		expected  bool
	}{
		{
			name: "within threshold",
			cert: &models.Certificate{
				NotAfter: now.Add(30 * 24 * time.Hour),
			},
			threshold: 60 * 24 * time.Hour,
			expected:  true,
		},
		{
			name: "outside threshold",
			cert: &models.Certificate{
				NotAfter: now.Add(90 * 24 * time.Hour),
			},
			threshold: 60 * 24 * time.Hour,
			expected:  false,
		},
		{
			name: "exactly at threshold",
			cert: &models.Certificate{
				NotAfter: now.Add(60 * 24 * time.Hour),
			},
			threshold: 60 * 24 * time.Hour,
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.cert.IsNearExpiry(tt.threshold)
			if result != tt.expected {
				t.Errorf("IsNearExpiry(%v) = %v, expected %v", tt.threshold, result, tt.expected)
			}
		})
	}
}

// TestCertificateConfig_ExpiryChecks tests the configuration expiry check methods
func TestCertificateConfig_ExpiryChecks(t *testing.T) {
	cfg := config.DefaultCertificateConfig()

	t.Run("IsExpiryCritical", func(t *testing.T) {
		tests := []struct {
			timeUntilExpiry time.Duration
			expected        bool
		}{
			{7 * 24 * time.Hour, true},   // 7 days - critical
			{20 * 24 * time.Hour, true},  // 20 days - critical (default is 14)
			{30 * 24 * time.Hour, false}, // 30 days - warning, not critical
		}

		for _, tt := range tests {
			result := cfg.IsExpiryCritical(tt.timeUntilExpiry)
			if result != tt.expected {
				t.Errorf("IsExpiryCritical(%v) = %v, expected %v", tt.timeUntilExpiry, result, tt.expected)
			}
		}
	})

	t.Run("IsExpiryWarning", func(t *testing.T) {
		tests := []struct {
			timeUntilExpiry time.Duration
			expected        bool
		}{
			{30 * 24 * time.Hour, true},   // 30 days - within warning (60 days)
			{90 * 24 * time.Hour, false},  // 90 days - outside warning
		}

		for _, tt := range tests {
			result := cfg.IsExpiryWarning(tt.timeUntilExpiry)
			if result != tt.expected {
				t.Errorf("IsExpiryWarning(%v) = %v, expected %v", tt.timeUntilExpiry, result, tt.expected)
			}
		}
	})

	t.Run("ShouldRotate", func(t *testing.T) {
		tests := []struct {
			timeUntilExpiry time.Duration
			expected        bool
		}{
			{20 * 24 * time.Hour, true},   // 20 days - within rotation window (30 days)
			{45 * 24 * time.Hour, false},  // 45 days - outside rotation window
		}

		for _, tt := range tests {
			result := cfg.ShouldRotate(tt.timeUntilExpiry)
			if result != tt.expected {
				t.Errorf("ShouldRotate(%v) = %v, expected %v", tt.timeUntilExpiry, result, tt.expected)
			}
		}
	})
}

// TestCertificateTypeMethods tests certificate type helper methods
func TestCertificateTypeMethods(t *testing.T) {
	cert := &models.Certificate{
		ID:     "cert-1",
		Type:   models.CertificateTypeFiscalization,
		Status: models.CertificateStatusActive,
		OIB:    "12345678901",
		KeyUsage: []string{"digital_signature"},
		NotBefore: time.Now().Add(-24 * time.Hour),
		NotAfter:  time.Now().Add(365 * 24 * time.Hour),
	}

	t.Run("HasOIB", func(t *testing.T) {
		if !cert.HasOIB() {
			t.Error("expected HasOIB() to return true")
		}

		cert.OIB = ""
		if cert.HasOIB() {
			t.Error("expected HasOIB() to return false when OIB is empty")
		}
	})

	t.Run("IsFiscalizationCertificate", func(t *testing.T) {
		if !cert.IsFiscalizationCertificate() {
			t.Error("expected IsFiscalizationCertificate() to return true")
		}

		cert.Type = models.CertificateTypeIntermediary
		if cert.IsFiscalizationCertificate() {
			t.Error("expected IsFiscalizationCertificate() to return false for intermediary type")
		}
	})

	t.Run("IsIntermediaryCertificate", func(t *testing.T) {
		cert.Type = models.CertificateTypeIntermediary
		if !cert.IsIntermediaryCertificate() {
			t.Error("expected IsIntermediaryCertificate() to return true")
		}

		cert.Type = models.CertificateTypeFiscalization
		if cert.IsIntermediaryCertificate() {
			t.Error("expected IsIntermediaryCertificate() to return false for fiscalization type")
		}
	})

	t.Run("CanBeUsedFor", func(t *testing.T) {
		cert.Type = models.CertificateTypeFiscalization
		cert.Status = models.CertificateStatusActive
		cert.KeyUsage = []string{"digital_signature", "key_encipherment"}

		if !cert.CanBeUsedFor("digital_signature") {
			t.Error("expected CanBeUsedFor(digital_signature) to return true")
		}

		if cert.CanBeUsedFor("data_encipherment") {
			t.Error("expected CanBeUsedFor(data_encipherment) to return false")
		}

		// Inactive certificate should return false
		cert.Status = models.CertificateStatusPending
		if cert.CanBeUsedFor("digital_signature") {
			t.Error("expected CanBeUsedFor to return false for inactive certificate")
		}
	})
}
