package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/pkg/logging"
)

// mockAlertRepository is a mock implementation of AlertRepository for testing
type mockAlertRepository struct {
	alerts        []*models.CertificateAlert
	createCalled  int
	updateCalled  int
	getByIDCalled int
	getActiveCert map[string]*models.CertificateAlert // certificate_id -> alert
}

func newMockAlertRepository() *mockAlertRepository {
	return &mockAlertRepository{
		alerts:        make([]*models.CertificateAlert, 0),
		getActiveCert: make(map[string]*models.CertificateAlert),
	}
}

func (m *mockAlertRepository) Create(ctx context.Context, alert *models.CertificateAlert) error {
	m.createCalled++
	m.alerts = append(m.alerts, alert)
	m.getActiveCert[alert.CertificateID] = alert
	return nil
}

func (m *mockAlertRepository) Update(ctx context.Context, alert *models.CertificateAlert) error {
	m.updateCalled++
	for i, a := range m.alerts {
		if a.ID == alert.ID {
			m.alerts[i] = alert
			m.getActiveCert[alert.CertificateID] = alert
			break
		}
	}
	return nil
}

func (m *mockAlertRepository) GetByID(ctx context.Context, id string) (*models.CertificateAlert, error) {
	m.getByIDCalled++
	for _, alert := range m.alerts {
		if alert.ID == id {
			return alert, nil
		}
	}
	return nil, nil
}

func (m *mockAlertRepository) GetActiveByTenant(ctx context.Context, tenantID string) ([]*models.CertificateAlert, error) {
	result := make([]*models.CertificateAlert, 0)
	for _, alert := range m.alerts {
		if alert.TenantID == tenantID && alert.Status == models.AlertStatusActive {
			result = append(result, alert)
		}
	}
	return result, nil
}

func (m *mockAlertRepository) GetByTenant(ctx context.Context, tenantID string, limit int) ([]*models.CertificateAlert, error) {
	result := make([]*models.CertificateAlert, 0)
	count := 0
	for _, alert := range m.alerts {
		if alert.TenantID == tenantID && count < limit {
			result = append(result, alert)
			count++
		}
	}
	return result, nil
}

func (m *mockAlertRepository) GetActiveByCertificate(ctx context.Context, certID string) (*models.CertificateAlert, error) {
	alert, exists := m.getActiveCert[certID]
	if !exists {
		return nil, nil
	}
	if alert.Status != models.AlertStatusActive {
		return nil, nil
	}
	return alert, nil
}

func (m *mockAlertRepository) GetAllActive(ctx context.Context) ([]*models.CertificateAlert, error) {
	result := make([]*models.CertificateAlert, 0)
	for _, alert := range m.alerts {
		if alert.Status == models.AlertStatusActive {
			result = append(result, alert)
		}
	}
	return result, nil
}

func (m *mockAlertRepository) Query(ctx context.Context, opts *models.AlertReportOptions) ([]*models.CertificateAlert, error) {
	// Simple implementation - return all alerts
	return m.alerts, nil
}

func (m *mockAlertRepository) Delete(ctx context.Context, id string) error {
	for i, alert := range m.alerts {
		if alert.ID == id {
			m.alerts = append(m.alerts[:i], m.alerts[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *mockAlertRepository) DeleteOld(ctx context.Context, olderThan time.Time) error {
	return nil
}

// mockCertificateRepository is a mock implementation for testing
type mockCertificateRepository struct {
	certificates []*models.Certificate
}

func newMockCertificateRepository() *mockCertificateRepository {
	return &mockCertificateRepository{
		certificates: make([]*models.Certificate, 0),
	}
}

func (m *mockCertificateRepository) addCert(cert *models.Certificate) {
	m.certificates = append(m.certificates, cert)
}

func (m *mockCertificateRepository) GetAllActive(ctx context.Context) ([]*models.Certificate, error) {
	return m.certificates, nil
}

func (m *mockCertificateRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Certificate, error) {
	for _, cert := range m.certificates {
		if cert.ID == id {
			return cert, nil
		}
	}
	return nil, nil
}

// mockAuditService is a mock implementation for testing
type mockAuditService struct{}

func (m *mockAuditService) Log(_ context.Context, _ *models.AuditLog) error {
	return nil
}

func (m *mockAuditService) LogAction(_ context.Context, _ models.AuditAction, _, _ string, _ bool, _ map[string]interface{}) error {
	return nil
}

func (m *mockAuditService) LogWithState(_ context.Context, _ models.AuditAction, _, _ string, _ bool, _, _ map[string]interface{}) error {
	return nil
}

// Helper function to create a test certificate
func createTestCert(id, tenantID string, daysUntilExpiry int, certType models.CertificateType) *models.Certificate {
	notAfter := time.Now().Add(time.Duration(daysUntilExpiry) * 24 * time.Hour)
	return &models.Certificate{
		ID:               id,
		TenantID:         tenantID,
		Type:             certType,
		Status:           models.CertificateStatusActive,
		CommonName:       "Test Certificate " + id,
		NotBefore:        time.Now().Add(-24 * time.Hour),
		NotAfter:         notAfter,
		CreatedAt:        time.Now().Add(-48 * time.Hour),
		UpdatedAt:        time.Now().Add(-48 * time.Hour),
		KeyType:          "RSA",
		KeyBits:          2048,
		IssuerCommonName: "Test CA",
	}
}

// TestRunExpiryCheck_NoCertificates verifies behavior with no certificates
func TestRunExpiryCheck_NoCertificates(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if result.TotalChecked != 0 {
		t.Errorf("Expected 0 certificates checked, got %d", result.TotalChecked)
	}

	if len(result.AlertsCreated) != 0 {
		t.Errorf("Expected 0 alerts created, got %d", len(result.AlertsCreated))
	}
}

// TestRunExpiryCheck_CriticalExpiry verifies critical alerts are created
func TestRunExpiryCheck_CriticalExpiry(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add certificate expiring in 7 days (critical)
	cert := createTestCert("cert1", "tenant1", 7, models.CertificateTypeFiscalization)
	mockCertRepo.addCert(cert)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if result.TotalChecked != 1 {
		t.Errorf("Expected 1 certificate checked, got %d", result.TotalChecked)
	}

	if len(result.AlertsCreated) != 1 {
		t.Errorf("Expected 1 alert created, got %d", len(result.AlertsCreated))
	}

	if mockAlertRepo.createCalled != 1 {
		t.Errorf("Expected Create called once, got %d", mockAlertRepo.createCalled)
	}

	// Verify alert properties
	alerts, _ := mockAlertRepo.GetAllActive(ctx)
	if len(alerts) != 1 {
		t.Fatalf("Expected 1 active alert, got %d", len(alerts))
	}

	alert := alerts[0]
	if alert.Severity != models.AlertSeverityCritical {
		t.Errorf("Expected severity 'critical', got '%s'", alert.Severity)
	}

	if alert.DaysUntilExpiry != 7 {
		t.Errorf("Expected 7 days until expiry, got %d", alert.DaysUntilExpiry)
	}

	if alert.CertificateID != "cert1" {
		t.Errorf("Expected certificate_id 'cert1', got '%s'", alert.CertificateID)
	}
}

// TestRunExpiryCheck_WarningExpiry verifies warning alerts are created
func TestRunExpiryCheck_WarningExpiry(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add certificate expiring in 20 days (warning)
	cert := createTestCert("cert1", "tenant1", 20, models.CertificateTypeFiscalization)
	mockCertRepo.addCert(cert)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if len(result.AlertsCreated) != 1 {
		t.Errorf("Expected 1 alert created, got %d", len(result.AlertsCreated))
	}

	alerts, _ := mockAlertRepo.GetAllActive(ctx)
	if len(alerts) != 1 {
		t.Fatalf("Expected 1 active alert, got %d", len(alerts))
	}

	alert := alerts[0]
	if alert.Severity != models.AlertSeverityWarning {
		t.Errorf("Expected severity 'warning', got '%s'", alert.Severity)
	}
}

// TestRunExpiryCheck_NoticeExpiry verifies notice alerts are created
func TestRunExpiryCheck_NoticeExpiry(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add certificate expiring in 45 days (notice)
	cert := createTestCert("cert1", "tenant1", 45, models.CertificateTypeFiscalization)
	mockCertRepo.addCert(cert)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if len(result.AlertsCreated) != 1 {
		t.Errorf("Expected 1 alert created, got %d", len(result.AlertsCreated))
	}

	alerts, _ := mockAlertRepo.GetAllActive(ctx)
	if len(alerts) != 1 {
		t.Fatalf("Expected 1 active alert, got %d", len(alerts))
	}

	alert := alerts[0]
	if alert.Severity != models.AlertSeverityNotice {
		t.Errorf("Expected severity 'notice', got '%s'", alert.Severity)
	}
}

// TestRunExpiryCheck_NoAlertNeeded verifies no alert for certificates far from expiry
func TestRunExpiryCheck_NoAlertNeeded(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add certificate expiring in 90 days (no alert needed)
	cert := createTestCert("cert1", "tenant1", 90, models.CertificateTypeFiscalization)
	mockCertRepo.addCert(cert)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if len(result.AlertsCreated) != 0 {
		t.Errorf("Expected 0 alerts created, got %d", len(result.AlertsCreated))
	}

	alerts, _ := mockAlertRepo.GetAllActive(ctx)
	if len(alerts) != 0 {
		t.Errorf("Expected 0 active alerts, got %d", len(alerts))
	}
}

// TestRunExpiryCheck_ExpiredCertificate verifies alerts for expired certificates
func TestRunExpiryCheck_ExpiredCertificate(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add expired certificate
	cert := createTestCert("cert1", "tenant1", -5, models.CertificateTypeFiscalization)
	cert.NotAfter = time.Now().Add(-5 * 24 * time.Hour)
	mockCertRepo.addCert(cert)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if len(result.AlertsCreated) != 1 {
		t.Errorf("Expected 1 alert created, got %d", len(result.AlertsCreated))
	}

	alerts, _ := mockAlertRepo.GetAllActive(ctx)
	if len(alerts) != 1 {
		t.Fatalf("Expected 1 active alert, got %d", len(alerts))
	}

	alert := alerts[0]
	if alert.Severity != models.AlertSeverityCritical {
		t.Errorf("Expected severity 'critical' for expired cert, got '%s'", alert.Severity)
	}
}

// TestRunExpiryCheck_UpdateExistingAlert verifies existing alerts are updated
func TestRunExpiryCheck_UpdateExistingAlert(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add certificate and pre-existing alert
	cert := createTestCert("cert1", "tenant1", 20, models.CertificateTypeFiscalization)
	mockCertRepo.addCert(cert)

	existingAlert := &models.CertificateAlert{
		ID:              "existing-alert",
		TenantID:        "tenant1",
		CertificateID:   "cert1",
		CertificateType: string(models.CertificateTypeFiscalization),
		Severity:        models.AlertSeverityNotice,
		Status:          models.AlertStatusActive,
		NotAfter:        cert.NotAfter,
		DaysUntilExpiry: 45,
		Message:         "Old message",
		ActionRequired:  "Old action",
		CreatedAt:       time.Now().Add(-24 * time.Hour),
		UpdatedAt:       time.Now().Add(-24 * time.Hour),
		CommonName:      cert.CommonName,
		Issuer:          cert.IssuerCommonName,
	}
	mockAlertRepo.Create(ctx, existingAlert)

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if len(result.AlertsCreated) != 0 {
		t.Errorf("Expected 0 new alerts created, got %d", len(result.AlertsCreated))
	}

	if len(result.AlertsUpdated) != 1 {
		t.Errorf("Expected 1 alert updated, got %d", len(result.AlertsUpdated))
	}

	// Verify the alert was updated
	updatedAlert, _ := mockAlertRepo.GetByID(ctx, "existing-alert")
	if updatedAlert.Severity != models.AlertSeverityWarning {
		t.Errorf("Expected severity updated to 'warning', got '%s'", updatedAlert.Severity)
	}

	if updatedAlert.DaysUntilExpiry != 20 {
		t.Errorf("Expected days_until_expiry updated to 20, got %d", updatedAlert.DaysUntilExpiry)
	}
}

// TestRunExpiryCheck_MultipleCertificates verifies handling of multiple certificates
func TestRunExpiryCheck_MultipleCertificates(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Add certificates with different expiry times
	mockCertRepo.addCert(createTestCert("cert1", "tenant1", 5, models.CertificateTypeFiscalization))
	mockCertRepo.addCert(createTestCert("cert2", "tenant1", 15, models.CertificateTypeFiscalization))
	mockCertRepo.addCert(createTestCert("cert3", "tenant1", 25, models.CertificateTypeFiscalization))
	mockCertRepo.addCert(createTestCert("cert4", "tenant1", 50, models.CertificateTypeFiscalization))
	mockCertRepo.addCert(createTestCert("cert5", "tenant1", 100, models.CertificateTypeFiscalization))

	result, err := service.RunExpiryCheck(ctx)

	if err != nil {
		t.Fatalf("RunExpiryCheck failed: %v", err)
	}

	if result.TotalChecked != 5 {
		t.Errorf("Expected 5 certificates checked, got %d", result.TotalChecked)
	}

	// Should create alerts for first 4 certificates (5, 15, 25, 50 days)
	// but not for the 100-day certificate
	if len(result.AlertsCreated) != 4 {
		t.Errorf("Expected 4 alerts created, got %d", len(result.AlertsCreated))
	}

	alerts, _ := mockAlertRepo.GetAllActive(ctx)
	if len(alerts) != 4 {
		t.Errorf("Expected 4 active alerts, got %d", len(alerts))
	}
}

// TestAcknowledgeAlert verifies alert acknowledgment
func TestAcknowledgeAlert(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Create an active alert
	alert := &models.CertificateAlert{
		ID:              "alert1",
		TenantID:        "tenant1",
		CertificateID:   "cert1",
		CertificateType: string(models.CertificateTypeFiscalization),
		Severity:        models.AlertSeverityCritical,
		Status:          models.AlertStatusActive,
		NotAfter:        time.Now().Add(7 * 24 * time.Hour),
		DaysUntilExpiry: 7,
		Message:         "Test message",
		ActionRequired:  "Test action",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		CommonName:      "Test Cert",
		Issuer:          "Test CA",
	}
	mockAlertRepo.Create(ctx, alert)

	err := service.AcknowledgeAlert(ctx, "tenant1", "alert1", "user1")

	if err != nil {
		t.Fatalf("AcknowledgeAlert failed: %v", err)
	}

	updatedAlert, _ := mockAlertRepo.GetByID(ctx, "alert1")
	if updatedAlert.Status != models.AlertStatusAcked {
		t.Errorf("Expected status 'acked', got '%s'", updatedAlert.Status)
	}

	if updatedAlert.AckedBy == nil || *updatedAlert.AckedBy != "user1" {
		t.Errorf("Expected acked_by 'user1'")
	}

	if updatedAlert.AckedAt == nil {
		t.Errorf("Expected acked_at to be set")
	}
}

// TestResolveAlert verifies alert resolution
func TestResolveAlert(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Create an active alert
	alert := &models.CertificateAlert{
		ID:              "alert1",
		TenantID:        "tenant1",
		CertificateID:   "cert1",
		CertificateType: string(models.CertificateTypeFiscalization),
		Severity:        models.AlertSeverityCritical,
		Status:          models.AlertStatusActive,
		NotAfter:        time.Now().Add(7 * 24 * time.Hour),
		DaysUntilExpiry: 7,
		Message:         "Test message",
		ActionRequired:  "Test action",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		CommonName:      "Test Cert",
		Issuer:          "Test CA",
	}
	mockAlertRepo.Create(ctx, alert)

	err := service.ResolveAlert(ctx, "tenant1", "alert1", "user1")

	if err != nil {
		t.Fatalf("ResolveAlert failed: %v", err)
	}

	updatedAlert, _ := mockAlertRepo.GetByID(ctx, "alert1")
	if updatedAlert.Status != models.AlertStatusResolved {
		t.Errorf("Expected status 'resolved', got '%s'", updatedAlert.Status)
	}

	if updatedAlert.ResolvedBy == nil || *updatedAlert.ResolvedBy != "user1" {
		t.Errorf("Expected resolved_by 'user1'")
	}

	if updatedAlert.ResolvedAt == nil {
		t.Errorf("Expected resolved_at to be set")
	}
}

// TestGetAlertSummary verifies tenant alert summary
func TestGetAlertSummary(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Create alerts for tenant1
	mockAlertRepo.Create(ctx, &models.CertificateAlert{
		ID:              "alert1",
		TenantID:        "tenant1",
		CertificateID:   "cert1",
		CertificateType: string(models.CertificateTypeFiscalization),
		Severity:        models.AlertSeverityCritical,
		Status:          models.AlertStatusActive,
		NotAfter:        time.Now().Add(7 * 24 * time.Hour),
		DaysUntilExpiry: 7,
		Message:         "Test",
		ActionRequired:  "Test",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		CommonName:      "Test",
		Issuer:          "Test",
	})

	mockAlertRepo.Create(ctx, &models.CertificateAlert{
		ID:              "alert2",
		TenantID:        "tenant1",
		CertificateID:   "cert2",
		CertificateType: string(models.CertificateTypeFiscalization),
		Severity:        models.AlertSeverityWarning,
		Status:          models.AlertStatusActive,
		NotAfter:        time.Now().Add(20 * 24 * time.Hour),
		DaysUntilExpiry: 20,
		Message:         "Test",
		ActionRequired:  "Test",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		CommonName:      "Test",
		Issuer:          "Test",
	})

	summary, err := service.GetAlertSummary(ctx, "tenant1")

	if err != nil {
		t.Fatalf("GetAlertSummary failed: %v", err)
	}

	if summary.Critical != 1 {
		t.Errorf("Expected 1 critical alert, got %d", summary.Critical)
	}

	if summary.Warning != 1 {
		t.Errorf("Expected 1 warning alert, got %d", summary.Warning)
	}

	if summary.TotalActive != 2 {
		t.Errorf("Expected 2 total active alerts, got %d", summary.TotalActive)
	}
}

// TestGetPlatformAlertSummary verifies platform-wide alert summary
func TestGetPlatformAlertSummary(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	// Create alerts across multiple tenants
	mockAlertRepo.Create(ctx, &models.CertificateAlert{
		ID:              "alert1",
		TenantID:        "tenant1",
		CertificateID:   "cert1",
		CertificateType: string(models.CertificateTypeFiscalization),
		Severity:        models.AlertSeverityCritical,
		Status:          models.AlertStatusActive,
		NotAfter:        time.Now().Add(7 * 24 * time.Hour),
		DaysUntilExpiry: 7,
		Message:         "Test",
		ActionRequired:  "Test",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		CommonName:      "Test",
		Issuer:          "Test",
	})

	mockAlertRepo.Create(ctx, &models.CertificateAlert{
		ID:              "alert2",
		TenantID:        "tenant2",
		CertificateID:   "cert2",
		CertificateType: string(models.CertificateTypeIntermediary),
		Severity:        models.AlertSeverityCritical,
		Status:          models.AlertStatusActive,
		NotAfter:        time.Now().Add(10 * 24 * time.Hour),
		DaysUntilExpiry: 10,
		Message:         "Test",
		ActionRequired:  "Test",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		CommonName:      "Test",
		Issuer:          "Test",
	})

	summary, err := service.GetPlatformAlertSummary(ctx)

	if err != nil {
		t.Fatalf("GetPlatformAlertSummary failed: %v", err)
	}

	if summary.Critical != 2 {
		t.Errorf("Expected 2 critical alerts, got %d", summary.Critical)
	}

	if len(summary.ByTenant) != 2 {
		t.Errorf("Expected 2 tenants in summary, got %d", len(summary.ByTenant))
	}

	if len(summary.ByType) != 2 {
		t.Errorf("Expected 2 certificate types in summary, got %d", len(summary.ByType))
	}
}

// TestGetActionRequired verifies action required text generation
func TestGetActionRequired(t *testing.T) {
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	tests := []struct {
		name           string
		severity       models.AlertSeverity
		certType       models.CertificateType
		expectedSubstr string
	}{
		{
			name:           "Critical fiscalization",
			severity:       models.AlertSeverityCritical,
			certType:       models.CertificateTypeFiscalization,
			expectedSubstr: "URGENT",
		},
		{
			name:           "Warning intermediary",
			severity:       models.AlertSeverityWarning,
			certType:       models.CertificateTypeIntermediary,
			expectedSubstr: "intermediary/PT",
		},
		{
			name:           "Notice TLS",
			severity:       models.AlertSeverityNotice,
			certType:       models.CertificateTypeTLS,
			expectedSubstr: "TLS",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actionText := service.getActionRequired(tt.severity, tt.certType)
			if len(actionText) == 0 {
				t.Error("Expected non-empty action text")
			}
			// Verify it contains expected substring
			found := false
			for i := 0; i <= len(actionText)-len(tt.expectedSubstr); i++ {
				if actionText[i:i+len(tt.expectedSubstr)] == tt.expectedSubstr {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Expected action text to contain '%s', got '%s'", tt.expectedSubstr, actionText)
			}
		})
	}
}

// TestAlertThresholds verifies the 60/30/14/7 day thresholds
func TestAlertThresholds(t *testing.T) {
	ctx := context.Background()
	mockCertRepo := newMockCertificateRepository()
	mockAlertRepo := newMockAlertRepository()
	mockAuditSvc := &mockAuditService{}
	cfg := config.DefaultCertificateConfig()
	logger := logging.NewBaseLogger(nil)

	service := NewCertificateMonitorService(
		mockCertRepo,
		mockAlertRepo,
		mockAuditSvc,
		cfg,
		logger,
	)

	tests := []struct {
		name        string
		daysUntil   int
		expectedSev models.AlertSeverity
	}{
		{"7 days - critical", 7, models.AlertSeverityCritical},
		{"14 days - critical", 14, models.AlertSeverityCritical},
		{"15 days - warning", 15, models.AlertSeverityWarning},
		{"30 days - warning", 30, models.AlertSeverityWarning},
		{"31 days - notice", 31, models.AlertSeverityNotice},
		{"60 days - notice", 60, models.AlertSeverityNotice},
		{"61 days - no alert", 61, ""},
		{"90 days - no alert", 90, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAlertRepo.alerts = make([]*models.CertificateAlert, 0)
			mockAlertRepo.getActiveCert = make(map[string]*models.CertificateAlert)

			cert := createTestCert("cert1", "tenant1", tt.daysUntil, models.CertificateTypeFiscalization)
			mockCertRepo.certificates = []*models.Certificate{cert}

			result, err := service.RunExpiryCheck(ctx)

			if err != nil {
				t.Fatalf("RunExpiryCheck failed: %v", err)
			}

			if tt.expectedSev == "" {
				if len(result.AlertsCreated) != 0 {
					t.Errorf("Expected no alert, got %d created", len(result.AlertsCreated))
				}
			} else {
				if len(result.AlertsCreated) != 1 {
					t.Errorf("Expected 1 alert created, got %d", len(result.AlertsCreated))
				} else {
					alerts, _ := mockAlertRepo.GetAllActive(ctx)
					if alerts[0].Severity != tt.expectedSev {
						t.Errorf("Expected severity '%s', got '%s'", tt.expectedSev, alerts[0].Severity)
					}
				}
			}
		})
	}
}
