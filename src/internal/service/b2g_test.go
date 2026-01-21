package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/config"
	b2gerrors "fisky/src/pkg/errors/b2g"
)

// Mock implementations

type mockB2GRepository struct {
	invoices          map[string]*models.B2GInvoice
	createError       error
	getError          error
	updateError       error
	updateFinaIDError error
	updateStatusError error
}

func newMockB2GRepository() *mockB2GRepository {
	return &mockB2GRepository{
		invoices: make(map[string]*models.B2GInvoice),
	}
}

func (m *mockB2GRepository) CreateInvoice(ctx context.Context, invoice *models.B2GInvoice) error {
	if m.createError != nil {
		return m.createError
	}
	if invoice.ID == "" {
		invoice.ID = "generated-" + invoice.SupplierInvoiceID
	}
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockB2GRepository) GetInvoiceByID(ctx context.Context, id string) (*models.B2GInvoice, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.invoices[id], nil
}

func (m *mockB2GRepository) GetInvoiceBySupplierID(ctx context.Context, tenantID string, supplierInvoiceID string, invoiceYear int) (*models.B2GInvoice, error) {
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

func (m *mockB2GRepository) UpdateInvoice(ctx context.Context, invoice *models.B2GInvoice) error {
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

func (m *mockB2GRepository) UpdateInvoiceStatus(ctx context.Context, id string, status *models.B2GDocumentStatus, lastError string) error {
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
	registrations map[string]*models.B2GRegistration
	createError   error
	getError      error
	updateError   error
}

func newMockB2GRegistrationRepository() *mockB2GRegistrationRepository {
	return &mockB2GRegistrationRepository{
		registrations: make(map[string]*models.B2GRegistration),
	}
}

func (m *mockB2GRegistrationRepository) GetRegistration(ctx context.Context, tenantID string) (*models.B2GRegistration, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.registrations[tenantID], nil
}

func (m *mockB2GRegistrationRepository) CreateRegistration(ctx context.Context, registration *models.B2GRegistration) error {
	if m.createError != nil {
		return m.createError
	}
	m.registrations[registration.TenantID] = registration
	return nil
}

func (m *mockB2GRegistrationRepository) UpdateRegistration(ctx context.Context, registration *models.B2GRegistration) error {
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

type mockAuditLogger struct {
	logError error
}

func (m *mockAuditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	return m.logError
}

func (m *mockAuditLogger) LogAction(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) error {
	return m.logError
}

func (m *mockAuditLogger) LogWithState(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details, beforeState, afterState map[string]interface{}) error {
	return m.logError
}

type mockArtifactService struct {
	storeError error
	artifactID string
}

func (m *mockArtifactService) Store(ctx context.Context, opts StoreOptions, content []byte) (*models.Artifact, error) {
	if m.storeError != nil {
		return nil, m.storeError
	}
	id := m.artifactID
	if id == "" {
		id = "artifact-" + opts.EntityID
	}
	return &models.Artifact{
		ID:       id,
		TenantID: opts.TenantID,
		Type:     opts.Type,
	}, nil
}

// Mock workflow repository

type mockB2GWorkflowRepository struct {
	workflows     map[string]*models.B2GRegistrationWorkflow
	createError   error
	getError      error
	updateError   error
}

func newMockB2GWorkflowRepository() *mockB2GWorkflowRepository {
	return &mockB2GWorkflowRepository{
		workflows: make(map[string]*models.B2GRegistrationWorkflow),
	}
}

func (m *mockB2GWorkflowRepository) GetWorkflow(ctx context.Context, tenantID string) (*models.B2GRegistrationWorkflow, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.workflows[tenantID], nil
}

func (m *mockB2GWorkflowRepository) CreateWorkflow(ctx context.Context, workflow *models.B2GRegistrationWorkflow) error {
	if m.createError != nil {
		return m.createError
	}
	m.workflows[workflow.TenantID] = workflow
	return nil
}

func (m *mockB2GWorkflowRepository) UpdateWorkflow(ctx context.Context, workflow *models.B2GRegistrationWorkflow) error {
	if m.updateError != nil {
		return m.updateError
	}
	m.workflows[workflow.TenantID] = workflow
	return nil
}

func (m *mockB2GWorkflowRepository) UpdateWorkflowStep(ctx context.Context, tenantID string, step models.B2GRegistrationStep, errorMsg string) error {
	if workflow, ok := m.workflows[tenantID]; ok {
		workflow.CurrentStep = step
		if errorMsg != "" {
			workflow.LastError = errorMsg
		}
		workflow.UpdatedAt = time.Now()
	}
	return nil
}

func (m *mockB2GWorkflowRepository) SetWorkflowComplete(ctx context.Context, tenantID string) error {
	if workflow, ok := m.workflows[tenantID]; ok {
		workflow.CurrentStep = models.B2GStepRegistered
		workflow.IsComplete = true
		now := time.Now()
		workflow.CompletedAt = &now
		workflow.UpdatedAt = now
	}
	return nil
}

func (m *mockB2GWorkflowRepository) SetWorkflowFailed(ctx context.Context, tenantID string, step models.B2GRegistrationStep, errorMsg string) error {
	if workflow, ok := m.workflows[tenantID]; ok {
		workflow.CurrentStep = models.B2GStepFailed
		workflow.FailedAtStep = &step
		workflow.LastError = errorMsg
		workflow.UpdatedAt = time.Now()
	}
	return nil
}

// Mock document repository

type mockB2GDocumentRepository struct {
	documents   map[string]*models.B2GSignedDocument
	createError error
	getError    error
}

func newMockB2GDocumentRepository() *mockB2GDocumentRepository {
	return &mockB2GDocumentRepository{
		documents: make(map[string]*models.B2GSignedDocument),
	}
}

func (m *mockB2GDocumentRepository) GetDocument(ctx context.Context, id string) (*models.B2GSignedDocument, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	return m.documents[id], nil
}

func (m *mockB2GDocumentRepository) GetDocumentByType(ctx context.Context, tenantID string, docType models.B2GDocumentType) (*models.B2GSignedDocument, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	for _, doc := range m.documents {
		if doc.TenantID == tenantID && doc.DocumentType == docType {
			return doc, nil
		}
	}
	return nil, errors.New("document not found")
}

func (m *mockB2GDocumentRepository) ListDocuments(ctx context.Context, tenantID string) ([]*models.B2GSignedDocument, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	var result []*models.B2GSignedDocument
	for _, doc := range m.documents {
		if doc.TenantID == tenantID {
			result = append(result, doc)
		}
	}
	return result, nil
}

func (m *mockB2GDocumentRepository) CreateDocument(ctx context.Context, document *models.B2GSignedDocument) error {
	if m.createError != nil {
		return m.createError
	}
	if document.ID == "" {
		document.ID = "doc-" + document.DocumentType
	}
	m.documents[document.ID] = document
	return nil
}

func (m *mockB2GDocumentRepository) UpdateDocument(ctx context.Context, document *models.B2GSignedDocument) error {
	m.documents[document.ID] = document
	return nil
}

func (m *mockB2GDocumentRepository) MarkUploadedToOSPD(ctx context.Context, id string, uploadDate time.Time) error {
	if doc, ok := m.documents[id]; ok {
		doc.UploadedToOSPD = true
		doc.OSPDUploadDate = &uploadDate
	}
	return nil
}

func (m *mockB2GDocumentRepository) DeleteDocument(ctx context.Context, id string) error {
	delete(m.documents, id)
	return nil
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
	workflowRepo := newMockB2GWorkflowRepository()
	documentRepo := newMockB2GDocumentRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	auditLogger := &mockAuditLogger{}
	artifactService := &mockArtifactService{}

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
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
		existingReg     *models.B2GRegistration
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
			existingReg: &models.B2GRegistration{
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
		workflowRepo := newMockB2GWorkflowRepository()
		documentRepo := newMockB2GDocumentRepository()
		auditLogger := &mockAuditLogger{}
		artifactService := &mockArtifactService{}

		if tt.existingReg != nil {
			registrationRepo.registrations[tt.tenantID] = tt.existingReg
		}

		service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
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
		registration *models.B2GRegistration
		want        bool
		wantErr     bool
	}{
		{
			name: "registered tenant",
			tenantID: "tenant-001",
			registration: &models.B2GRegistration{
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
			registration: &models.B2GRegistration{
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
		workflowRepo := newMockB2GWorkflowRepository()
		documentRepo := newMockB2GDocumentRepository()
		auditLogger := &mockAuditLogger{}
		artifactService := &mockArtifactService{}

		if tt.registration != nil {
			registrationRepo.registrations[tt.tenantID] = tt.registration
		}

		service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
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
	expectedReg := &models.B2GRegistration{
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
	workflowRepo := newMockB2GWorkflowRepository()
	documentRepo := newMockB2GDocumentRepository()
	auditLogger := &mockAuditLogger{}
	artifactService := &mockArtifactService{}

	registrationRepo.registrations[tenantID] = expectedReg

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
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
	workflowRepo := newMockB2GWorkflowRepository()
	documentRepo := newMockB2GDocumentRepository()
	auditLogger := &mockAuditLogger{}
	artifactService := &mockArtifactService{}

	// Create an unregistered registration
	registrationRepo.registrations["tenant-001"] = &models.B2GRegistration{
		TenantID:     "tenant-001",
		SupplierID:   "9934:12345678901",
		IsRegistered: false,
	}

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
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

// Workflow tests

func TestB2GService_StartRegistrationWorkflow(t *testing.T) {
	tenantID := "tenant-001"

	cfg := &config.B2GConfig{
		Environment:   "demo",
		BaseURL:       "https://demo.fina.hr/eracun/b2g",
		Timeout:       30 * time.Second,
		TLSSkipVerify: true,
		SupplierID:    "9934:12345678901",
	}

	b2gRepo := newMockB2GRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	workflowRepo := newMockB2GWorkflowRepository()
	documentRepo := newMockB2GDocumentRepository()
	auditLogger := &mockAuditLogger{}
	artifactService := &mockArtifactService{}

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
	if err != nil {
		t.Fatalf("NewB2GService() error = %v", err)
	}

	ctx := context.Background()
	workflow, err := service.StartRegistrationWorkflow(ctx, tenantID, "user-001")

	if err != nil {
		t.Fatalf("StartRegistrationWorkflow() error = %v", err)
	}

	if workflow == nil {
		t.Fatal("StartRegistrationWorkflow() returned nil workflow")
	}

	if workflow.TenantID != tenantID {
		t.Errorf("TenantID = %s, want %s", workflow.TenantID, tenantID)
	}

	if workflow.CurrentStep != models.B2GStepInitial {
		t.Errorf("CurrentStep = %s, want %s", workflow.CurrentStep, models.B2GStepInitial)
	}

	if len(workflow.RequiredDocuments) == 0 {
		t.Error("RequiredDocuments is empty")
	}
}

func TestB2GService_UploadDocument(t *testing.T) {
	tenantID := "tenant-001"

	cfg := &config.B2GConfig{
		Environment:   "demo",
		BaseURL:       "https://demo.fina.hr/eracun/b2g",
		Timeout:       30 * time.Second,
		TLSSkipVerify: true,
		SupplierID:    "9934:12345678901",
	}

	b2gRepo := newMockB2GRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	workflowRepo := newMockB2GWorkflowRepository()
	documentRepo := newMockB2GDocumentRepository()
	auditLogger := &mockAuditLogger{}
	artifactService := &mockArtifactService{}

	// Start a workflow first
	workflowRepo.CreateWorkflow(context.Background(), &models.B2GRegistrationWorkflow{
		ID:                "wf-001",
		TenantID:          tenantID,
		CurrentStep:       models.B2GStepConnectionTest,
		RequiredDocuments: getRequiredDocuments(),
		DocumentStatuses:  make(map[models.B2GDocumentType]bool),
		ConnectionTested:  true,
	})

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
	if err != nil {
		t.Fatalf("NewB2GService() error = %v", err)
	}

	ctx := context.Background()

	// Test uploading a document
	req := &UploadDocumentRequest{
		DocumentType: models.B2GDocScopeStatement,
		FileName:     "scope-statement.pdf",
		Content:      []byte("mock pdf content"),
	}

	document, err := service.UploadDocument(ctx, tenantID, "user-001", req)
	if err != nil {
		t.Fatalf("UploadDocument() error = %v", err)
	}

	if document == nil {
		t.Fatal("UploadDocument() returned nil document")
	}

	if document.DocumentType != models.B2GDocScopeStatement {
		t.Errorf("DocumentType = %s, want %s", document.DocumentType, models.B2GDocScopeStatement)
	}

	if document.TenantID != tenantID {
		t.Errorf("TenantID = %s, want %s", document.TenantID, tenantID)
	}

	// Test uploading duplicate document should fail
	req2 := &UploadDocumentRequest{
		DocumentType: models.B2GDocScopeStatement,
		FileName:     "scope-statement-2.pdf",
		Content:      []byte("mock pdf content 2"),
	}

	_, err = service.UploadDocument(ctx, tenantID, "user-001", req2)
	if err == nil {
		t.Error("expected error when uploading duplicate document type")
	}

	if !b2gerrors.IsErrB2GDocumentAlreadyExists(err) {
		t.Errorf("expected ErrB2GDocumentAlreadyExists, got: %T", err)
	}
}

func TestB2GService_GetWorkflowStatus(t *testing.T) {
	tenantID := "tenant-001"
	now := time.Now()

	cfg := &config.B2GConfig{
		Environment:   "demo",
		BaseURL:       "https://demo.fina.hr/eracun/b2g",
		Timeout:       30 * time.Second,
		TLSSkipVerify: true,
		SupplierID:    "9934:12345678901",
	}

	b2gRepo := newMockB2GRepository()
	registrationRepo := newMockB2GRegistrationRepository()
	workflowRepo := newMockB2GWorkflowRepository()
	documentRepo := newMockB2GDocumentRepository()
	auditLogger := &mockAuditLogger{}
	artifactService := &mockArtifactService{}

	// Create a workflow in progress
	workflow := &models.B2GRegistrationWorkflow{
		ID:                "wf-001",
		TenantID:          tenantID,
		CurrentStep:       models.B2GStepConnectionTest,
		SupplierID:        "9934:12345678901",
		ConnectionTested:  true,
		ConnectionTestDate: &now,
		RequiredDocuments: getRequiredDocuments(),
		DocumentStatuses:  make(map[models.B2GDocumentType]bool),
		IsComplete:        false,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	workflowRepo.CreateWorkflow(context.Background(), workflow)

	service, err := NewB2GService(cfg, b2gRepo, registrationRepo, workflowRepo, documentRepo, auditLogger, artifactService)
	if err != nil {
		t.Fatalf("NewB2GService() error = %v", err)
	}

	ctx := context.Background()
	status, err := service.GetWorkflowStatus(ctx, tenantID)

	if err != nil {
		t.Fatalf("GetWorkflowStatus() error = %v", err)
	}

	if status == nil {
		t.Fatal("GetWorkflowStatus() returned nil status")
	}

	if status.CurrentStep != string(models.B2GStepConnectionTest) {
		t.Errorf("CurrentStep = %s, want %s", status.CurrentStep, models.B2GStepConnectionTest)
	}

	if !status.ConnectionTested {
		t.Error("ConnectionTested = false, want true")
	}

	if status.TotalDocuments != 5 {
		t.Errorf("TotalDocuments = %d, want 5", status.TotalDocuments)
	}
}
