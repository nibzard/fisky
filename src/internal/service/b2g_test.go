package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	b2gmodels "fisky/src/internal/models/b2g"
	"fisky/src/internal/config"
	"fisky/src/pkg/errors"
	b2gerrors "fisky/src/pkg/errors/b2g"
)

// Mock implementations

type mockB2GRepository struct {
	invoices          map[string]*b2gmodels.B2GInvoice
	createError       error
	getError          error
	updateError       error
	updateFinaIDError error
	updateStatusError error
}

func newMockB2GRepository() *mockB2GRepository {
	return &mockB2GRepository{
		invoices: make(map[string]*b2gmodels.B2GInvoice),
	}
}

func (m *mockB2GRepository) CreateInvoice(ctx context.Context, invoice *b2gmodels.B2GInvoice) error {
	if m.createError != nil {
		return m.createError
	}
	if invoice.ID == "" {
		invoice.ID = "generated-" + invoice.SupplierInvoiceID
	}
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockB2GRepository) GetInvoiceByID(ctx context.Context, id string) (*b2gmodels.B2GInvoice, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.invoices[id], nil
}

func (m *mockB2GRepository) GetInvoiceBySupplierID(ctx context.Context, tenantID string, supplierInvoiceID string, invoiceYear int) (*b2gmodels.B2GInvoice, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	for _, inv := range m.invoices {
		if inv.SupplierInvoiceID == supplierInvoiceID {
			return inv, nil
		}
	}
	return nil, errors.New("invoice not found")
}

func (m *mockB2GRepository) UpdateInvoice(ctx context.Context, invoice *b2gmodels.B2GInvoice) error {
	if m.updateError != nil {
		return m.updateError
	}
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockB2GRepository) UpdateInvoiceWithFinaID(ctx context.Context, id, finaInvoiceID string, invoiceTimestamp time.Time) error {
	if m.updateFinaIDError != nil {
		return m.updateFinaIDError
	}
	if inv, ok := m.invoices[id]; ok {
		inv.FinaInvoiceID = finaInvoiceID
		inv.InvoiceTimestamp = &invoiceTimestamp
		inv.UpdatedAt = time.Now()
	}
	return nil
}

func (m *mockB2GRepository) UpdateInvoiceStatus(ctx context.Context, id string, status *b2gmodels.B2GDocumentStatus, lastError string) error {
	if m.updateStatusError != nil {
		return m.updateStatusError
	}
	if inv, ok := m.invoices[id]; ok {
		inv.DocumentStatus = status
		inv.LastError = lastError
		inv.UpdatedAt = time.Now()
	}
	return nil
}

type mockB2GRegistrationRepository struct {
	registrations map[string]*b2gmodels.B2GRegistration
	createError   error
	getError      error
	updateError   error
}

func newMockB2GRegistrationRepository() *mockB2GRegistrationRepository {
	return &mockB2GRegistrationRepository{
		registrations: make(map[string]*b2gmodels.B2GRegistration),
	}
}

func (m *mockB2GRegistrationRepository) GetRegistration(ctx context.Context, tenantID string) (*b2gmodels.B2GRegistration, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.registrations[tenantID], nil
}

func (m *mockB2GRegistrationRepository) CreateRegistration(ctx context.Context, registration *b2gmodels.B2GRegistration) error {
	if m.createError != nil {
		return m.createError
	}
	m.registrations[registration.TenantID] = registration
	return nil
}

func (m *mockB2GRegistrationRepository) UpdateRegistration(ctx context.Context, registration *b2gmodels.B2GRegistration) error {
	if m.updateError != nil {
		return m.updateError
	}
	m.registrations[registration.TenantID] = registration
	return nil
}

func (m *mockB2GRegistrationRepository) SetRegistered(ctx context.Context, tenantID, certificateSerial string) error {
	if reg, ok := m.registrations[tenantID]; ok {
		reg.IsRegistered = true
		reg.CertificateSerial = certificateSerial
		now := time.Now()
		reg.RegistrationDate = &now
		reg.UpdatedAt = now
	}
	return nil
}

func (m *mockB2GRegistrationRepository) UpdateTestConnection(ctx context.Context, tenantID string, timestamp time.Time) error {
	if reg, ok := m.registrations[tenantID]; ok {
		reg.LastTestDate = &timestamp
		reg.UpdatedAt = timestamp
	}
	return nil
}

type mockAuditService struct {
	logError error
}

func (m *mockAuditService) LogAction(ctx context.Context, entry *AuditEntry) error {
	return m.logError
}

type mockArtifactService struct {
	storeError error
	artifactID string
}

func (m *mockArtifactService) StoreArtifact(ctx context.Context, tenantID, invoiceID, artifactType string, content []byte) (string, error) {
	if m.storeError != nil {
		return "", m.storeError
	}
	if m.artifactID == "" {
		return "artifact-" + invoiceID, nil
	}
	return m.artifactID, nil
}

// Tests

func TestNewB2GService(t *testing.T) {
	cfg := &config.B2GConfig{
		Environment:   "demo",
		BaseURL:       "https://demo.fina.hr/eracun/b2g",
		Timeout:       30 * time.Second,
		TLSSkipVerify: true,
		SupplierID:    "9934:12345678901",
	}

	b2gRepo := newMockB2GRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	auditService := &mockAuditService{}
	artifactService := &mockArtifactService{}

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, auditService, artifactService)
	if err != nil {
		t.Fatalf("NewB2GService() error = %v", err)
	}

	if service == nil {
		t.Error("NewB2GService() returned nil service")
	}

	if service.config != cfg {
		t.Error("service config not set correctly")
	}
}

func TestB2GService_RegisterTenant(t *testing.T) {
	tests := []struct {
		name            string
		tenantID        string
		supplierID      string
		additionalID    string
		certificateSerial string
		existingReg     *b2gmodels.B2GRegistration
		wantErr         bool
	}{
		{
			name:              "new registration",
			tenantID:          "tenant-001",
			supplierID:        "9934:12345678901",
			additionalID:      "0088:38545468711",
			certificateSerial: "CERT-001",
			wantErr:           false,
		},
		{
			name:              "update existing registration",
			tenantID:          "tenant-001",
			supplierID:        "9934:12345678901",
			additionalID:      "0088:38545468711",
			certificateSerial: "CERT-002",
			existingReg: &b2gmodels.B2GRegistration{
				ID:           "reg-001",
				TenantID:     "tenant-001",
				SupplierID:   "9934:00000000000",
				IsRegistered: false,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.B2GConfig{
				Environment:   "demo",
				BaseURL:       "https://demo.fina.hr/eracun/b2g",
				Timeout:       30 * time.Second,
				TLSSkipVerify: true,
				SupplierID:    "9934:12345678901",
			}

			b2gRepo := newMockB2GRepository()
			registrationRepo := newMockB2GRegistrationRepository()
			auditService := &mockAuditService{}
			artifactService := &mockArtifactService{}

			if tt.existingReg != nil {
				registrationRepo.registrations[tt.tenantID] = tt.existingReg
			}

			service, err := NewB2GService(cfg, b2gRepo, registrationRepo, auditService, artifactService)
			if err != nil {
				t.Fatalf("NewB2GService() error = %v", err)
			}

			ctx := context.Background()
			err = service.RegisterTenant(ctx, tt.tenantID, "user-001", tt.supplierID, tt.additionalID, tt.certificateSerial)

			if (err != nil) != tt.wantErr {
				t.Errorf("RegisterTenant() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				reg, _ := registrationRepo.GetRegistration(ctx, tt.tenantID)
				if reg == nil {
					t.Error("registration not created")
					return
				}
				if !reg.IsRegistered {
					t.Error("registration not marked as registered")
				}
				if reg.SupplierID != tt.supplierID {
					t.Errorf("SupplierID = %s, want %s", reg.SupplierID, tt.supplierID)
				}
				if reg.CertificateSerial != tt.certificateSerial {
					t.Errorf("CertificateSerial = %s, want %s", reg.CertificateSerial, tt.certificateSerial)
				}
			}
		})
	}
}

func TestB2GService_IsRegistered(t *testing.T) {
	tests := []struct {
		name        string
		tenantID    string
		registration *b2gmodels.B2GRegistration
		want        bool
		wantErr     bool
	}{
		{
			name: "registered tenant",
			tenantID: "tenant-001",
			registration: &b2gmodels.B2GRegistration{
				TenantID:     "tenant-001",
				SupplierID:   "9934:12345678901",
				IsRegistered: true,
			},
			want:    true,
			wantErr: false,
		},
		{
			name:     "unregistered tenant",
			tenantID: "tenant-002",
			registration: &b2gmodels.B2GRegistration{
				TenantID:     "tenant-002",
				SupplierID:   "9934:12345678901",
				IsRegistered: false,
			},
			want:    false,
			wantErr: false,
		},
		{
			name:        "no registration",
			tenantID:    "tenant-003",
			registration: nil,
			want:        false,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.B2GConfig{
				Environment:   "demo",
				BaseURL:       "https://demo.fina.hr/eracun/b2g",
				Timeout:       30 * time.Second,
				TLSSkipVerify: true,
				SupplierID:    "9934:12345678901",
			}

			b2gRepo := newMockB2GRepository()
			registrationRepo := newMockB2GRegistrationRepository()
			auditService := &mockAuditService{}
			artifactService := &mockArtifactService{}

			if tt.registration != nil {
				registrationRepo.registrations[tt.tenantID] = tt.registration
			}

			service, err := NewB2GService(cfg, b2gRepo, registrationRepo, auditService, artifactService)
			if err != nil {
				t.Fatalf("NewB2GService() error = %v", err)
			}

			ctx := context.Background()
			got, err := service.IsRegistered(ctx, tt.tenantID)

			if (err != nil) != tt.wantErr {
				t.Errorf("IsRegistered() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("IsRegistered() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestB2GService_GetRegistration(t *testing.T) {
	tenantID := "tenant-001"
	expectedReg := &b2gmodels.B2GRegistration{
		ID:           "reg-001",
		TenantID:     tenantID,
		SupplierID:   "9934:12345678901",
		AdditionalID: "0088:38545468711",
		IsRegistered: true,
	}

	cfg := &config.B2GConfig{
		Environment:   "demo",
		BaseURL:       "https://demo.fina.hr/eracun/b2g",
		Timeout:       30 * time.Second,
		TLSSkipVerify: true,
		SupplierID:    "9934:12345678901",
	}

	b2gRepo := newMockB2GRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	auditService := &mockAuditService{}
	artifactService := &mockArtifactService{}

	registrationRepo.registrations[tenantID] = expectedReg

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, auditService, artifactService)
	if err != nil {
		t.Fatalf("NewB2GService() error = %v", err)
	}

	ctx := context.Background()
	got, err := service.GetRegistration(ctx, tenantID)

	if err != nil {
		t.Errorf("GetRegistration() error = %v", err)
		return
	}

	if got == nil {
		t.Error("GetRegistration() returned nil")
		return
	}

	if got.TenantID != expectedReg.TenantID {
		t.Errorf("TenantID = %s, want %s", got.TenantID, expectedReg.TenantID)
	}

	if got.SupplierID != expectedReg.SupplierID {
		t.Errorf("SupplierID = %s, want %s", got.SupplierID, expectedReg.SupplierID)
	}
}

func TestB2GService_SendInvoice_NotRegistered(t *testing.T) {
	cfg := &config.B2GConfig{
		Environment:   "demo",
		BaseURL:       "https://demo.fina.hr/eracun/b2g",
		Timeout:       30 * time.Second,
		TLSSkipVerify: true,
		SupplierID:    "9934:12345678901",
	}

	b2gRepo := newMockB2GRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	auditService := &mockAuditService{}
	artifactService := &mockArtifactService{}

	// Create an unregistered registration
	registrationRepo.registrations["tenant-001"] = &b2gmodels.B2GRegistration{
		TenantID:     "tenant-001",
		SupplierID:   "9934:12345678901",
		IsRegistered: false,
	}

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, auditService, artifactService)
	if err != nil {
		t.Fatalf("NewB2GService() error = %v", err)
	}

	req := &SendB2GInvoiceRequest{
		SupplierInvoiceID: "INV-2024-001",
		BuyerID:           "9934:99999999999",
		UBLXML:            []byte("<Invoice></Invoice>"),
	}

	ctx := context.Background()
	_, err = service.SendInvoice(ctx, "tenant-001", "user-001", req)

	if err == nil {
		t.Error("expected error when tenant is not registered")
	}

	if !b2gerrors.IsErrB2GNotRegistered(err) {
		t.Errorf("expected ErrB2GNotRegistered, got: %T", err)
	}
}

func TestValidateSupplierID(t *testing.T) {
	tests := []struct {
		name       string
		supplierID string
		wantErr    bool
	}{
		{"valid OIB", "9934:12345678901", false},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSupplierID(tt.supplierID)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSupplierID() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGenerateMessageID(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateMessageID()
		if ids[id] {
			t.Errorf("generated duplicate message ID: %s", id)
		}
		ids[id] = true
		if !strings.HasPrefix(id, "B2G-") {
			t.Errorf("message ID should start with B2G-, got: %s", id)
		}
	}
}

// Benchmark tests

func BenchmarkGenerateMessageID(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		generateMessageID()
	}
}

func BenchmarkValidateSupplierID(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validateSupplierID("9934:12345678901")
	}
}
