package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/logging"
)

// mockCertRepo is a minimal mock for certificate repository
type mockCertRepo struct {
	cert *models.Certificate
}

func (m *mockCertRepo) GetByID(_ context.Context, _, _ string) (*models.Certificate, error) {
	return m.cert, nil
}

func (m *mockCertRepo) GetActiveByType(_ context.Context, _ string, _ models.CertificateType) (*models.Certificate, error) {
	return m.cert, nil
}

func (m *mockCertRepo) GetByType(_ context.Context, _ string, _ models.CertificateType) ([]*models.Certificate, error) {
	if m.cert == nil {
		return []*models.Certificate{}, nil
	}
	return []*models.Certificate{m.cert}, nil
}

func (m *mockCertRepo) Update(_ context.Context, cert *models.Certificate) error {
	m.cert = cert
	return nil
}

func (m *mockCertRepo) GetExpiringCertificates(_ context.Context, _ time.Time) ([]*models.Certificate, error) {
	if m.cert == nil {
		return []*models.Certificate{}, nil
	}
	return []*models.Certificate{m.cert}, nil
}

func (m *mockCertRepo) Revoke(_ context.Context, _, _, _, _ string) error {
	return nil
}

func (m *mockCertRepo) RecordUsage(_ context.Context, _ *models.CertificateUsageRecord) error {
	return nil
}

// mockAuditSvc is a minimal mock for audit logging
type mockAuditSvc struct{}

func (m *mockAuditSvc) Log(_ context.Context, _ *models.AuditLog) error {
	return nil
}

func (m *mockAuditSvc) LogAction(_ context.Context, _ models.AuditAction, _, _ string, _ bool, _ map[string]interface{}) error {
	return nil
}

func (m *mockAuditSvc) LogWithState(_ context.Context, _ models.AuditAction, _, _ string, _ bool, _, _ map[string]interface{}) error {
	return nil
}

// TestCertificateService_GetFiscalizationCertificate tests retrieving fiscalization certificates
func TestCertificateService_GetFiscalizationCertificate(t *testing.T) {
	ctx := context.Background()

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
					ID:          "cert-1",
					TenantID:    "tenant-1",
					Type:        models.CertificateTypeFiscalization,
					Status:      models.CertificateStatusActive,
					StorageType: models.CertificateStorageFilesystem,
					CommonName:  "OIB:12345678901",
					OIB:         "12345678901",
					NotBefore:   now.Add(-24 * time.Hour),
					NotAfter:    now.Add(365 * 24 * time.Hour),
					KeyType:     "RSA",
					KeyBits:     2048,
					KeyUsage:    []string{"digital_signature"},
					CreatedAt:   now,
					UpdatedAt:   now,
					CreatedBy:   "system",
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
					ID:          "cert-2",
					TenantID:    "tenant-1",
					Type:        models.CertificateTypeFiscalization,
					Status:      models.CertificateStatusActive,
					StorageType: models.CertificateStorageFilesystem,
					CommonName:  "Test Certificate",
					OIB:         "", // Missing OIB
					NotBefore:   now.Add(-24 * time.Hour),
					NotAfter:    now.Add(365 * 24 * time.Hour),
					KeyType:     "RSA",
					KeyBits:     2048,
					CreatedAt:   now,
					UpdatedAt:   now,
					CreatedBy:   "system",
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
					ID:          "cert-3",
					TenantID:    "tenant-1",
					Type:        models.CertificateTypeFiscalization,
					Status:      models.CertificateStatusActive,
					StorageType: models.CertificateStorageFilesystem,
					CommonName:  "OIB:12345678901",
					OIB:         "12345678901",
					NotBefore:   now.Add(-24 * time.Hour),
					NotAfter:    now.Add(365 * 24 * time.Hour),
					KeyType:     "RSA",
					KeyBits:     1024, // Too small
					CreatedAt:   now,
					UpdatedAt:   now,
					CreatedBy:   "system",
				}
			},
			expectError: &errors.ErrInsufficientKeyBits{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cert := tt.setupCert()
			repo := &mockCertRepo{cert: cert}
			auditSvc := &mockAuditSvc{}
			logger := logging.NewNoOpLogger()
			cfg := config.DefaultCertificateConfig()

			svc := NewCertificateService(repo, auditSvc, cfg, logger)

			gotCert, err := svc.GetFiscalizationCertificate(ctx, tt.tenantID)

			if tt.expectError != nil {
				if err == nil {
					t.Errorf("expected error %T, got nil", tt.expectError)
					return
				}
				// Check error type matches
				switch tt.expectError.(type) {
				case *errors.ErrCertificateMissingOIB:
					if _, ok := err.(*errors.ErrCertificateMissingOIB); !ok {
						t.Errorf("expected ErrCertificateMissingOIB, got %T: %v", err, err)
					}
				case *errors.ErrInsufficientKeyBits:
					if _, ok := err.(*errors.ErrInsufficientKeyBits); !ok {
						t.Errorf("expected ErrInsufficientKeyBits, got %T: %v", err, err)
					}
				default:
					t.Errorf("unexpected error type: %T", tt.expectError)
				}
				if gotCert != nil {
					t.Errorf("expected nil certificate on error, got %v", gotCert)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %T: %v", err, err)
					return
				}
				if gotCert == nil {
					t.Errorf("expected certificate, got nil")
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
				Status:    models.CertificateStatusActive,
				NotBefore: now.Add(-24 * time.Hour),
				NotAfter:  now.Add(365 * 24 * time.Hour),
			},
			expected: true,
		},
		{
			name: "inactive status",
			cert: &models.Certificate{
				Status:    models.CertificateStatusPending,
				NotBefore: now.Add(-24 * time.Hour),
				NotAfter:  now.Add(365 * 24 * time.Hour),
			},
			expected: false,
		},
		{
			name: "expired",
			cert: &models.Certificate{
				Status:    models.CertificateStatusActive,
				NotBefore: now.Add(-365 * 24 * time.Hour),
				NotAfter:  now.Add(-24 * time.Hour),
			},
			expected: false,
		},
		{
			name: "not yet valid",
			cert: &models.Certificate{
				Status:    models.CertificateStatusActive,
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
			{30 * 24 * time.Hour, true},  // 30 days - within warning (60 days)
			{90 * 24 * time.Hour, false}, // 90 days - outside warning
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
			{20 * 24 * time.Hour, true},  // 20 days - within rotation window (30 days)
			{45 * 24 * time.Hour, false}, // 45 days - outside rotation window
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
		ID:        "cert-1",
		Type:      models.CertificateTypeFiscalization,
		Status:    models.CertificateStatusActive,
		OIB:       "12345678901",
		KeyUsage:  []string{"digital_signature"},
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

// TestCertificateService_GetCertificate_StatusHandling tests GetCertificate with various status scenarios
func TestCertificateService_GetCertificate_StatusHandling(t *testing.T) {
	now := time.Now()
	revokedAt := now.Add(-24 * time.Hour)
	revokeReason := "key compromise"

	tests := []struct {
		name        string
		setupCert   func() *models.Certificate
		expectError error
		validate    func(t *testing.T, cert *models.Certificate, repo *mockCertRepo)
	}{
		{
			name: "valid active certificate",
			setupCert: func() *models.Certificate {
				return &models.Certificate{
					ID:        "cert-active",
					TenantID:  "tenant-1",
					Status:    models.CertificateStatusActive,
					NotBefore: now.Add(-24 * time.Hour),
					NotAfter:  now.Add(365 * 24 * time.Hour),
				}
			},
			expectError: nil,
		},
		{
			name: "expired certificate - status updated to expired",
			setupCert: func() *models.Certificate {
				return &models.Certificate{
					ID:        "cert-expired",
					TenantID:  "tenant-1",
					Status:    models.CertificateStatusActive, // Initially active
					NotBefore: now.Add(-365 * 24 * time.Hour),
					NotAfter:  now.Add(-24 * time.Hour), // Expired yesterday
				}
			},
			expectError: &errors.ErrCertificateExpired{},
			validate: func(t *testing.T, cert *models.Certificate, repo *mockCertRepo) {
				// After expired check, status should be updated to expired
				if repo.cert.Status != models.CertificateStatusExpired {
					t.Errorf("expected status to be updated to expired, got %s", repo.cert.Status)
				}
			},
		},
		{
			name: "revoked certificate - returns revoked error",
			setupCert: func() *models.Certificate {
				return &models.Certificate{
					ID:           "cert-revoked",
					TenantID:     "tenant-1",
					Status:       models.CertificateStatusRevoked,
					NotBefore:    now.Add(-24 * time.Hour),
					NotAfter:     now.Add(365 * 24 * time.Hour),
					RevokedAt:    &revokedAt,
					RevokeReason: revokeReason,
				}
			},
			expectError: &errors.ErrCertificateRevoked{},
		},
		{
			name: "pending certificate - returns inactive error",
			setupCert: func() *models.Certificate {
				return &models.Certificate{
					ID:        "cert-pending",
					TenantID:  "tenant-1",
					Status:    models.CertificateStatusPending,
					NotBefore: now.Add(-24 * time.Hour),
					NotAfter:  now.Add(365 * 24 * time.Hour),
				}
			},
			expectError: &errors.ErrCertificateInactive{},
		},
		{
			name: "not yet valid certificate",
			setupCert: func() *models.Certificate {
				return &models.Certificate{
					ID:        "cert-future",
					TenantID:  "tenant-1",
					Status:    models.CertificateStatusActive,
					NotBefore: now.Add(24 * time.Hour), // Valid tomorrow
					NotAfter:  now.Add(365 * 24 * time.Hour),
				}
			},
			expectError: &errors.ErrCertificateNotYetValid{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockCertRepo{cert: tt.setupCert()}
			auditSvc := &mockAuditSvc{}
			logger := logging.NewNoOpLogger()
			cfg := config.DefaultCertificateConfig()

			svc := NewCertificateService(repo, auditSvc, cfg, logger)

			ctx := context.Background()
			cert, err := svc.GetCertificate(ctx, "tenant-1", repo.cert.ID)

			if tt.expectError != nil {
				if err == nil {
					t.Errorf("expected error %T, got nil", tt.expectError)
					return
				}
				// Check error type matches
				switch tt.expectError.(type) {
				case *errors.ErrCertificateExpired:
					if _, ok := err.(*errors.ErrCertificateExpired); !ok {
						t.Errorf("expected ErrCertificateExpired, got %T", err)
					}
				case *errors.ErrCertificateRevoked:
					if _, ok := err.(*errors.ErrCertificateRevoked); !ok {
						t.Errorf("expected ErrCertificateRevoked, got %T", err)
					}
				case *errors.ErrCertificateInactive:
					if _, ok := err.(*errors.ErrCertificateInactive); !ok {
						t.Errorf("expected ErrCertificateInactive, got %T", err)
					}
				case *errors.ErrCertificateNotYetValid:
					if _, ok := err.(*errors.ErrCertificateNotYetValid); !ok {
						t.Errorf("expected ErrCertificateNotYetValid, got %T", err)
					}
				default:
					t.Errorf("unexpected error type: %T", tt.expectError)
				}
				if cert != nil {
					t.Errorf("expected nil certificate on error, got %v", cert)
				}
			} else {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
					return
				}
				if cert == nil {
					t.Errorf("expected certificate, got nil")
				}
			}

			if tt.validate != nil {
				tt.validate(t, cert, repo)
			}
		})
	}
}

// TestCertificateService_LoadCertificatePEM_UnsupportedStorage tests that HSM/KMS/Vault storage returns appropriate error
func TestCertificateService_LoadCertificatePEM_UnsupportedStorage(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name        string
		storageType models.CertificateStorageType
		expectError error
	}{
		{
			name:        "hsm storage not supported",
			storageType: models.CertificateStorageHSM,
			expectError: &errors.ErrCertificateStorageNotSupported{},
		},
		{
			name:        "kms storage not supported",
			storageType: models.CertificateStorageKMS,
			expectError: &errors.ErrCertificateStorageNotSupported{},
		},
		{
			name:        "vault storage not supported",
			storageType: models.CertificateStorageVault,
			expectError: &errors.ErrCertificateStorageNotSupported{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockCertRepo{}
			auditSvc := &mockAuditSvc{}
			logger := logging.NewNoOpLogger()
			cfg := config.DefaultCertificateConfig()

			svc := NewCertificateService(repo, auditSvc, cfg, logger)

			cert := &models.Certificate{
				ID:          "cert-1",
				TenantID:    "tenant-1",
				Status:      models.CertificateStatusActive,
				StorageType: tt.storageType,
				StoragePath: "/fake/path",
				KeyStorage:  "/fake/key",
				NotBefore:   now.Add(-24 * time.Hour),
				NotAfter:    now.Add(365 * 24 * time.Hour),
			}

			ctx := context.Background()
			_, err := svc.LoadCertificatePEM(ctx, cert)

			if err == nil {
				t.Errorf("expected error for storage type %s, got nil", tt.storageType)
				return
			}

			if _, ok := err.(*errors.ErrCertificateStorageNotSupported); !ok {
				t.Errorf("expected ErrCertificateStorageNotSupported, got %T", err)
			}
		})
	}
}

// TestCertificateService_LoadPrivateKey_UnsupportedStorage tests that HSM/KMS/Vault storage returns appropriate error
func TestCertificateService_LoadPrivateKey_UnsupportedStorage(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name        string
		storageType models.CertificateStorageType
		expectError error
	}{
		{
			name:        "hsm storage not supported",
			storageType: models.CertificateStorageHSM,
			expectError: &errors.ErrCertificateStorageNotSupported{},
		},
		{
			name:        "kms storage not supported",
			storageType: models.CertificateStorageKMS,
			expectError: &errors.ErrCertificateStorageNotSupported{},
		},
		{
			name:        "vault storage not supported",
			storageType: models.CertificateStorageVault,
			expectError: &errors.ErrCertificateStorageNotSupported{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockCertRepo{}
			auditSvc := &mockAuditSvc{}
			logger := logging.NewNoOpLogger()
			cfg := config.DefaultCertificateConfig()

			svc := NewCertificateService(repo, auditSvc, cfg, logger)

			cert := &models.Certificate{
				ID:          "cert-1",
				TenantID:    "tenant-1",
				Status:      models.CertificateStatusActive,
				StorageType: tt.storageType,
				StoragePath: "/fake/path",
				KeyStorage:  "/fake/key",
				NotBefore:   now.Add(-24 * time.Hour),
				NotAfter:    now.Add(365 * 24 * time.Hour),
			}

			ctx := context.Background()
			_, err := svc.LoadPrivateKey(ctx, cert)

			if err == nil {
				t.Errorf("expected error for storage type %s, got nil", tt.storageType)
				return
			}

			if _, ok := err.(*errors.ErrCertificateStorageNotSupported); !ok {
				t.Errorf("expected ErrCertificateStorageNotSupported, got %T", err)
			}
		})
	}
}
