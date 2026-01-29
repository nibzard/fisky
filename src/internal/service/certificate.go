package service

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/logging"
)

type certificateRepository interface {
	GetByID(ctx context.Context, tenantID, id string) (*models.Certificate, error)
	GetActiveByType(ctx context.Context, tenantID string, certType models.CertificateType) (*models.Certificate, error)
	GetByType(ctx context.Context, tenantID string, certType models.CertificateType) ([]*models.Certificate, error)
	Update(ctx context.Context, cert *models.Certificate) error
	GetExpiringCertificates(ctx context.Context, before time.Time) ([]*models.Certificate, error)
	Revoke(ctx context.Context, tenantID, id, revokedBy, reason string) error
	RecordUsage(ctx context.Context, record *models.CertificateUsageRecord) error
}

// CertificateService handles certificate management operations
type CertificateService struct {
	certRepo    certificateRepository
	auditLogger AuditLogger
	config      *config.CertificateConfig
	logger      *logging.BaseLogger
}

// NewCertificateService creates a new certificate service
func NewCertificateService(
	certRepo certificateRepository,
	auditLogger AuditLogger,
	cfg *config.CertificateConfig,
	logger *logging.BaseLogger,
) *CertificateService {
	return &CertificateService{
		certRepo:    certRepo,
		auditLogger: auditLogger,
		config:      cfg,
		logger:      logger,
	}
}

// GetCertificate retrieves a certificate by ID, validating it's active and usable
func (s *CertificateService) GetCertificate(ctx context.Context, tenantID, id string) (*models.Certificate, error) {
	cert, err := s.certRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	// Check if revoked - must check before general status check
	if cert.Status == models.CertificateStatusRevoked {
		revokedAt := time.Time{}
		if cert.RevokedAt != nil {
			revokedAt = *cert.RevokedAt
		}
		return nil, &errors.ErrCertificateRevoked{
			ID:           id,
			RevokedAt:    revokedAt,
			RevokeReason: cert.RevokeReason,
		}
	}

	// Check expiry - update status before returning error
	if cert.IsExpired() {
		cert.Status = models.CertificateStatusExpired
		_ = s.certRepo.Update(ctx, cert) // Ignore update errors for error return
		return nil, &errors.ErrCertificateExpired{
			ID:        id,
			NotAfter:  cert.NotAfter,
			TimeUntil: cert.TimeUntilExpiry(),
		}
	}

	// Check if not yet valid
	if time.Now().Before(cert.NotBefore) {
		return nil, &errors.ErrCertificateNotYetValid{
			ID:        id,
			NotBefore: cert.NotBefore,
			ValidFrom: time.Until(cert.NotBefore),
		}
	}

	// Validate certificate status for other inactive states
	if cert.Status != models.CertificateStatusActive {
		return nil, &errors.ErrCertificateInactive{ID: id, Status: string(cert.Status)}
	}

	// Warn if near expiry
	if s.config.IsExpiryWarning(cert.TimeUntilExpiry()) {
		s.logger.Warn(ctx, "Certificate near expiry", map[string]interface{}{
			"certificate_id": id,
			"tenant_id":      tenantID,
			"not_after":      cert.NotAfter,
			"days_until":     int(cert.TimeUntilExpiry().Hours() / 24),
		})
	}

	return cert, nil
}

// GetActiveCertificateByType retrieves the active certificate for a specific type
func (s *CertificateService) GetActiveCertificateByType(ctx context.Context, tenantID string, certType models.CertificateType) (*models.Certificate, error) {
	cert, err := s.certRepo.GetActiveByType(ctx, tenantID, certType)
	if err != nil {
		return nil, err
	}

	// Additional validations
	if cert.IsExpired() {
		// Update status
		cert.Status = models.CertificateStatusExpired
		_ = s.certRepo.Update(ctx, cert)
		return nil, &errors.ErrCertificateExpired{
			ID:        cert.ID,
			NotAfter:  cert.NotAfter,
			TimeUntil: cert.TimeUntilExpiry(),
		}
	}

	return cert, nil
}

// GetFiscalizationCertificate retrieves the active fiscalization certificate for a tenant
func (s *CertificateService) GetFiscalizationCertificate(ctx context.Context, tenantID string) (*models.Certificate, error) {
	cert, err := s.GetActiveCertificateByType(ctx, tenantID, models.CertificateTypeFiscalization)
	if err != nil {
		return nil, err
	}

	// Fiscalization-specific validations
	if s.config.RequireOIBInDN && !cert.HasOIB() {
		return nil, &errors.ErrCertificateMissingOIB{ID: cert.ID}
	}

	// Check key size meets minimum
	if cert.KeyBits < s.config.MinKeyBits {
		return nil, &errors.ErrInsufficientKeyBits{
			KeyBits:    cert.KeyBits,
			MinKeyBits: s.config.MinKeyBits,
			KeyType:    cert.KeyType,
		}
	}

	return cert, nil
}

// LoadCertificatePEM loads the PEM-encoded certificate from storage
func (s *CertificateService) LoadCertificatePEM(ctx context.Context, cert *models.Certificate) ([]byte, error) {
	// Validate storage type is supported before attempting load
	switch cert.StorageType {
	case models.CertificateStorageFilesystem:
		return s.loadFromFilesystem(cert.StoragePath)
	case models.CertificateStorageHSM, models.CertificateStorageKMS, models.CertificateStorageVault:
		// HSM/KMS/Vault storage is not yet supported
		return nil, &errors.ErrCertificateStorageNotSupported{
			StorageType: string(cert.StorageType),
			Supported:   []string{"filesystem"},
		}
	default:
		return nil, &errors.ErrCertificateStorageFailed{
			Operation:   "load",
			StorageType: string(cert.StorageType),
			Reason:      "unknown storage type",
		}
	}
}

// LoadPrivateKey loads the private key associated with a certificate
func (s *CertificateService) LoadPrivateKey(ctx context.Context, cert *models.Certificate) (crypto.PrivateKey, error) {
	// Validate storage type is supported before attempting load
	switch cert.StorageType {
	case models.CertificateStorageFilesystem:
		return s.loadKeyFromFilesystem(cert.KeyStorage)
	case models.CertificateStorageHSM, models.CertificateStorageKMS, models.CertificateStorageVault:
		// HSM/KMS/Vault storage is not yet supported
		return nil, &errors.ErrCertificateStorageNotSupported{
			StorageType: string(cert.StorageType),
			Supported:   []string{"filesystem"},
		}
	default:
		return nil, &errors.ErrCertificateStorageFailed{
			Operation:   "load_key",
			StorageType: string(cert.StorageType),
			Reason:      "unknown storage type",
		}
	}
}

// ParseCertificate parses a PEM-encoded certificate and extracts metadata
func (s *CertificateService) ParseCertificate(pemData []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate: %w", err)
	}

	return cert, nil
}

// ValidateCertificate validates a certificate against configuration requirements
func (s *CertificateService) ValidateCertificate(cert *x509.Certificate, certType models.CertificateType) error {
	// Check key type is allowed
	keyType := cert.PublicKeyAlgorithm.String()
	allowed := false
	for _, allowedType := range s.config.AllowedKeyTypes {
		if keyType == allowedType || (keyType == "RSA" && allowedType == "RSA") || (keyType == "ECDSA" && allowedType == "ECDSA") {
			allowed = true
			break
		}
	}
	if !allowed {
		return &errors.ErrInvalidKeyType{
			KeyType:      keyType,
			AllowedTypes: s.config.AllowedKeyTypes,
		}
	}

	// Check key size
	switch pubKey := cert.PublicKey.(type) {
	case *rsa.PublicKey:
		if pubKey.N.BitLen() < s.config.MinKeyBits {
			return &errors.ErrInsufficientKeyBits{
				KeyBits:    pubKey.N.BitLen(),
				MinKeyBits: s.config.MinKeyBits,
				KeyType:    "RSA",
			}
		}
	case *ecdsa.PublicKey:
		bits := pubKey.Curve.Params().BitSize
		if bits < s.config.MinKeyBits {
			return &errors.ErrInsufficientKeyBits{
				KeyBits:    bits,
				MinKeyBits: s.config.MinKeyBits,
				KeyType:    "ECDSA",
			}
		}
	}

	// Check certificate lifetime
	certLifetime := cert.NotAfter.Sub(cert.NotBefore)
	if certLifetime > s.config.MaxCertLifetime {
		return fmt.Errorf("certificate lifetime %v exceeds maximum %v", certLifetime, s.config.MaxCertLifetime)
	}

	// For fiscalization certificates, check OIB requirement
	if certType == models.CertificateTypeFiscalization && s.config.RequireOIBInDN {
		// OIB should be in subject DN or subject alternative name
		// The exact format depends on Croatian CA requirements
		oibFound := false
		for _, name := range cert.Subject.Names {
			// Check for OID that typically contains OIB
			// This is a placeholder - actual OID depends on Croatian specification
			if name.Value != nil {
				oibFound = true
				break
			}
		}
		if !oibFound {
			return &errors.ErrCertificateMissingOIB{}
		}
	}

	// Check against trusted issuers list if configured
	if len(s.config.TrustedIssuers) > 0 {
		trusted := false
		issuerName := cert.Issuer.CommonName
		for _, trustedIssuer := range s.config.TrustedIssuers {
			if issuerName == trustedIssuer {
				trusted = true
				break
			}
		}
		if !trusted && !cert.IsCA {
			return &errors.ErrCertificateUntrustedIssuer{
				Issuer:      issuerName,
				TrustedList: s.config.TrustedIssuers,
			}
		}
	}

	return nil
}

// RecordUsage records a certificate usage event for auditing
func (s *CertificateService) RecordUsage(ctx context.Context, tenantID, certID, usedBy, purpose string, success bool, errMsg string) error {
	record := &models.CertificateUsageRecord{
		ID:            generateID(),
		CertificateID: certID,
		TenantID:      tenantID,
		UsedAt:        time.Now(),
		UsedBy:        usedBy,
		Purpose:       purpose,
		Success:       success,
		Error:         errMsg,
	}

	return s.certRepo.RecordUsage(ctx, record)
}

// CheckExpiry retrieves certificates that need attention (near expiry or expired)
func (s *CertificateService) CheckExpiry(ctx context.Context) ([]*models.Certificate, []*models.Certificate, error) {
	now := time.Now()

	// Critical expiry window
	criticalBefore := now.Add(s.config.GetCriticalThreshold())
	criticalCerts, err := s.certRepo.GetExpiringCertificates(ctx, criticalBefore)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get critical certificates: %w", err)
	}

	// Warning expiry window (beyond critical)
	var warningCerts []*models.Certificate
	for _, cert := range criticalCerts {
		if cert.NotAfter.After(criticalBefore) {
			warningCerts = append(warningCerts, cert)
		}
	}

	return criticalCerts, warningCerts, nil
}

// RevokeCertificate revokes a certificate with the given reason
func (s *CertificateService) RevokeCertificate(ctx context.Context, tenantID, id, revokedBy, reason string) error {
	cert, err := s.certRepo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}

	if cert.Status == models.CertificateStatusRevoked {
		return fmt.Errorf("certificate already revoked")
	}

	err = s.certRepo.Revoke(ctx, tenantID, id, revokedBy, reason)
	if err != nil {
		return err
	}

	// Audit log
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    revokedBy,
			TenantID:   tenantID,
			Action:     models.AuditAction("certificate.revoked"),
			TargetType: "certificate",
			TargetID:   id,
			Success:    true,
			Details: map[string]interface{}{
				"reason":    reason,
				"not_after": cert.NotAfter,
				"type":      cert.Type,
			},
		})
	}

	s.logger.Info(ctx, "Certificate revoked", map[string]interface{}{
		"certificate_id": id,
		"tenant_id":      tenantID,
		"revoked_by":     revokedBy,
		"reason":         reason,
	})

	return nil
}

// ValidateCertificateForUsage validates that a certificate can be used for a specific purpose
func (s *CertificateService) ValidateCertificateForUsage(ctx context.Context, cert *models.Certificate, purpose string) error {
	// Check status
	if !cert.IsActive() {
		return &errors.ErrCertificateInactive{ID: cert.ID, Status: string(cert.Status)}
	}

	// Check expiry
	if cert.IsExpired() {
		return &errors.ErrCertificateExpired{ID: cert.ID, NotAfter: cert.NotAfter}
	}

	// Check not yet valid
	if time.Now().Before(cert.NotBefore) {
		return &errors.ErrCertificateNotYetValid{ID: cert.ID, NotBefore: cert.NotBefore}
	}

	// Check key usage
	if !cert.CanBeUsedFor(purpose) {
		return &errors.ErrCertificateUsageNotPermitted{
			ID:       cert.ID,
			Purpose:  purpose,
			KeyUsage: cert.KeyUsage,
		}
	}

	return nil
}

// Helper methods

func (s *CertificateService) loadFromFilesystem(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &errors.ErrCertificateStorageFailed{
			Operation:   "load",
			StorageType: "filesystem",
			Reason:      err.Error(),
		}
	}
	return data, nil
}

func (s *CertificateService) loadKeyFromFilesystem(path string) (crypto.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &errors.ErrCertificateStorageFailed{
			Operation:   "load_key",
			StorageType: "filesystem",
			Reason:      err.Error(),
		}
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block from key file")
	}

	// Try different key formats
	if block.Type == "RSA PRIVATE KEY" {
		return x509.ParsePKCS1PrivateKey(block.Bytes)
	}
	if block.Type == "EC PRIVATE KEY" {
		return x509.ParseECPrivateKey(block.Bytes)
	}
	if block.Type == "PRIVATE KEY" {
		return x509.ParsePKCS8PrivateKey(block.Bytes)
	}

	return nil, fmt.Errorf("unsupported key type: %s", block.Type)
}

// GetCertificateDirectory returns the configured certificate directory
func (s *CertificateService) GetCertificateDirectory() string {
	if s.config.CertDirectory != "" {
		return s.config.CertDirectory
	}
	return "/var/lib/fisky/certs"
}

// GetKeyDirectory returns the configured private key directory
func (s *CertificateService) GetKeyDirectory() string {
	if s.config.KeyDirectory != "" {
		return s.config.KeyDirectory
	}
	return "/var/lib/fisky/private"
}

// EnsureDirectoriesExist creates certificate and key directories if they don't exist
func (s *CertificateService) EnsureDirectoriesExist() error {
	certDir := s.GetCertificateDirectory()
	keyDir := s.GetKeyDirectory()

	if err := os.MkdirAll(certDir, 0755); err != nil {
		return fmt.Errorf("failed to create certificate directory: %w", err)
	}

	if err := os.MkdirAll(keyDir, 0700); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	return nil
}

// GetCertificatePath returns the filesystem path for a certificate file
func (s *CertificateService) GetCertificatePath(certID string) string {
	return filepath.Join(s.GetCertificateDirectory(), certID+".pem")
}

// GetKeyPath returns the filesystem path for a private key file
func (s *CertificateService) GetKeyPath(keyID string) string {
	return filepath.Join(s.GetKeyDirectory(), keyID+".key")
}

// CertificateHealth represents the health status of certificates
type CertificateHealth struct {
	TenantID         string
	ActiveCerts      int
	ExpiringWarning  int
	ExpiringCritical int
	Expired          int
	Revoked          int
	NeedsRotation    bool
}

// GetTenantCertificateHealth returns certificate health summary for a tenant
func (s *CertificateService) GetTenantCertificateHealth(ctx context.Context, tenantID string) (*CertificateHealth, error) {
	certs, err := s.certRepo.GetByType(ctx, tenantID, models.CertificateTypeFiscalization)
	if err != nil {
		return nil, err
	}

	health := &CertificateHealth{
		TenantID: tenantID,
	}

	for _, cert := range certs {
		switch cert.Status {
		case models.CertificateStatusActive:
			health.ActiveCerts++
			if cert.IsExpired() {
				health.Expired++
			} else if s.config.IsExpiryCritical(cert.TimeUntilExpiry()) {
				health.ExpiringCritical++
				health.NeedsRotation = true
			} else if s.config.IsExpiryWarning(cert.TimeUntilExpiry()) {
				health.ExpiringWarning++
				if s.config.ShouldRotate(cert.TimeUntilExpiry()) {
					health.NeedsRotation = true
				}
			}
		case models.CertificateStatusExpired:
			health.Expired++
		case models.CertificateStatusRevoked:
			health.Revoked++
		}
	}

	return health, nil
}
