package service

import (
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"

	"fisky/src/internal/models"
)

// mockExportRepository is a mock implementation of ExportRepository.
type mockExportRepository struct {
	exports      map[string]*models.Export
	createCalled bool
}

func newMockExportRepository() *mockExportRepository {
	return &mockExportRepository{
		exports: make(map[string]*models.Export),
	}
}

func (m *mockExportRepository) Create(ctx context.Context, export *models.Export) error {
	m.exports[export.ID] = export
	m.createCalled = true
	return nil
}

func (m *mockExportRepository) GetByID(ctx context.Context, exportID string) (*models.Export, error) {
	return m.exports[exportID], nil
}

func (m *mockExportRepository) GetByTenantAndID(ctx context.Context, tenantID, exportID string) (*models.Export, error) {
	return m.exports[exportID], nil
}

func (m *mockExportRepository) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*models.Export, error) {
	result := make([]*models.Export, 0)
	for _, e := range m.exports {
		if e.TenantID == tenantID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockExportRepository) Update(ctx context.Context, export *models.Export) error {
	m.exports[export.ID] = export
	return nil
}

func (m *mockExportRepository) UpdateStatus(ctx context.Context, exportID string, status models.ExportStatus) error {
	if e, ok := m.exports[exportID]; ok {
		e.Status = status
	}
	return nil
}

func (m *mockExportRepository) MarkCompleted(ctx context.Context, exportID string, fileName, fileLocation, fileHash string, fileSize int64, manifest string) error {
	if e, ok := m.exports[exportID]; ok {
		e.Status = models.ExportStatusCompleted
		e.FileName = fileName
		e.FileLocation = fileLocation
		e.FileHash = fileHash
		e.FileSize = fileSize
		e.Manifest = manifest
		now := time.Now()
		e.CompletedAt = &now
	}
	return nil
}

func (m *mockExportRepository) MarkFailed(ctx context.Context, exportID, errMsg string) error {
	if e, ok := m.exports[exportID]; ok {
		e.Status = models.ExportStatusFailed
		e.Error = errMsg
	}
	return nil
}

func (m *mockExportRepository) Delete(ctx context.Context, exportID string) error {
	delete(m.exports, exportID)
	return nil
}

func (m *mockExportRepository) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	count := int64(0)
	for id, e := range m.exports {
		if e.ExpiresAt != nil && e.ExpiresAt.Before(before) {
			delete(m.exports, id)
			count++
		}
	}
	return count, nil
}

// exportMockArtifactRepository is a mock implementation of ArtifactRepository.
type exportMockArtifactRepository struct {
	artifacts map[string][]*models.Artifact
}

func newExportMockArtifactRepository() *exportMockArtifactRepository {
	return &exportMockArtifactRepository{
		artifacts: make(map[string][]*models.Artifact),
	}
}

func (m *exportMockArtifactRepository) ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]*models.Artifact, error) {
	key := tenantID + ":" + entityType + ":" + entityID
	return m.artifacts[key], nil
}

func (m *exportMockArtifactRepository) GetByID(ctx context.Context, artifactID string) (*models.Artifact, error) {
	return &models.Artifact{
		ID:       artifactID,
		Location: artifactID,
		Hash:     "abc123",
		Size:     1024,
	}, nil
}

// mockInboundInvoiceRepository is a mock implementation of InboundInvoiceRepository.
type mockInboundInvoiceRepository struct {
	invoices map[string][]*models.InboundInvoice
}

func newMockInboundInvoiceRepository() *mockInboundInvoiceRepository {
	return &mockInboundInvoiceRepository{
		invoices: make(map[string][]*models.InboundInvoice),
	}
}

func (m *mockInboundInvoiceRepository) ListByDateRange(ctx context.Context, tenantID string, start, end time.Time) ([]*models.InboundInvoice, error) {
	return m.invoices[tenantID], nil
}

func (m *mockInboundInvoiceRepository) GetByID(ctx context.Context, tenantID, inboundID string) (*models.InboundInvoice, error) {
	for _, ib := range m.invoices[tenantID] {
		if ib.ID == inboundID {
			return ib, nil
		}
	}
	return nil, nil
}

// mockReportEvidenceRepository is a mock implementation of ReportEvidenceRepository.
type mockReportEvidenceRepository struct {
	evidence map[string][]*models.ReportEvidence
}

func newMockReportEvidenceRepository() *mockReportEvidenceRepository {
	return &mockReportEvidenceRepository{
		evidence: make(map[string][]*models.ReportEvidence),
	}
}

func (m *mockReportEvidenceRepository) ListByTenantAndPeriod(ctx context.Context, tenantID, period string) ([]*models.ReportEvidence, error) {
	return m.evidence[tenantID+":"+period], nil
}

// exportMockAuditRepository is a mock implementation of AuditRepository.
type exportMockAuditRepository struct {
	logs map[string][]*models.AuditLog
}

func newExportMockAuditRepository() *exportMockAuditRepository {
	return &exportMockAuditRepository{
		logs: make(map[string][]*models.AuditLog),
	}
}

func (m *exportMockAuditRepository) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*models.AuditLog, error) {
	return m.logs[tenantID], nil
}

func (m *exportMockAuditRepository) ListByTenantDateRange(ctx context.Context, tenantID string, start, end time.Time) ([]*models.AuditLog, error) {
	return m.logs[tenantID], nil
}

// exportMockInvoiceRepository is a mock implementation of InvoiceRepository.
type exportMockInvoiceRepository struct {
	invoices map[string][]*models.Invoice
}

func newExportMockInvoiceRepository() *exportMockInvoiceRepository {
	return &exportMockInvoiceRepository{
		invoices: make(map[string][]*models.Invoice),
	}
}

func (m *exportMockInvoiceRepository) ListByDateRange(ctx context.Context, tenantID string, start, end time.Time) ([]*models.Invoice, error) {
	return m.invoices[tenantID], nil
}

// mockStorage is a mock implementation of storage.Backend.
type mockStorage struct {
	files map[string][]byte
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		files: make(map[string][]byte),
	}
}

func (m *mockStorage) Store(ctx context.Context, key string, data []byte) (string, error) {
	m.files[key] = data
	return "storage:" + key, nil
}

func (m *mockStorage) Retrieve(ctx context.Context, location string) ([]byte, error) {
	key := location
	if len(location) > 8 && location[:8] == "storage:" {
		key = location[8:]
	}
	return m.files[key], nil
}

func (m *mockStorage) Delete(ctx context.Context, location string, recursive bool) error {
	key := location
	if len(location) > 8 && location[:8] == "storage:" {
		key = location[8:]
	}
	delete(m.files, key)
	return nil
}

func (m *mockStorage) RetrieveReader(ctx context.Context, location string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *mockStorage) BasePath() string {
	return "/exports"
}

func (m *mockStorage) Exists(ctx context.Context, location string) bool {
	return false
}

func TestAccountantPackOptions_Defaults(t *testing.T) {
	opts := models.DefaultAccountantPackOptions("tenant-123", models.AccountantPackOptions{
		Period:     "2026-01",
		StartDate:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:    time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		RequestedBy: "user-123",
	})

	if !opts.IncludeXML {
		t.Error("IncludeXML should be true by default")
	}
	if !opts.IncludeFiscalization {
		t.Error("IncludeFiscalization should be true by default")
	}
	if !opts.IncludeAuditLog {
		t.Error("IncludeAuditLog should be true by default")
	}
	if opts.ExpiresIn != 30*24*time.Hour {
		t.Errorf("ExpiresIn should default to 30 days, got %v", opts.ExpiresIn)
	}
}

func TestExportManifest_Serialization(t *testing.T) {
	manifest := &models.ExportManifest{
		ExportID:      "export-123",
		TenantID:      "tenant-123",
		TenantName:    "Test Company d.o.o.",
		Period:        "2026-01",
		StartDate:     "2026-01-01T00:00:00Z",
		EndDate:       "2026-02-01T00:00:00Z",
		GeneratedAt:   time.Now().UTC(),
		GeneratedBy:   "user-123",
		HashAlgorithm: "SHA-256",
		Summary: models.ExportSummary{
			TotalInvoices:     10,
			OutboundInvoices:  7,
			InboundInvoices:   3,
			TotalAttachments:  5,
			Fiscalizations:    10,
			Rejections:        1,
			Reports:           2,
			AuditEvents:       150,
			TotalFileSize:     1024000,
		},
		Files: []models.ExportFileEntry{
			{
				Path:     "invoices/outbound/INV-001-abc123.xml",
				Name:     "outbound/INV-001-abc123.xml",
				Category: models.ExportFileCategoryInvoiceXML,
				Size:     10240,
				Hash:     "a1b2c3d4e5f6",
				InvoiceID: "inv-123",
				Description: "Invoice INV-001",
			},
		},
	}

	// Test JSON serialization
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal manifest: %v", err)
	}

	// Verify it can be unmarshaled back
	var unmarshaled models.ExportManifest
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal manifest: %v", err)
	}

	if unmarshaled.ExportID != manifest.ExportID {
		t.Errorf("ExportID mismatch: got %s, want %s", unmarshaled.ExportID, manifest.ExportID)
	}

	if unmarshaled.Summary.TotalInvoices != manifest.Summary.TotalInvoices {
		t.Errorf("TotalInvoices mismatch: got %d, want %d", unmarshaled.Summary.TotalInvoices, manifest.Summary.TotalInvoices)
	}

	if len(unmarshaled.Files) != len(manifest.Files) {
		t.Errorf("Files count mismatch: got %d, want %d", len(unmarshaled.Files), len(manifest.Files))
	}
}

func TestExportFileEntry_Categories(t *testing.T) {
	categories := []models.ExportFileCategory{
		models.ExportFileCategoryInvoiceXML,
		models.ExportFileCategoryInvoicePDF,
		models.ExportFileCategoryAttachment,
		models.ExportFileCategoryFiscalizationReq,
		models.ExportFileCategoryFiscalizationRes,
		models.ExportFileCategoryAS4Receipt,
		models.ExportFileCategoryAS4Message,
		models.ExportFileCategoryRejection,
		models.ExportFileCategoryReport,
		models.ExportFileCategoryAuditLog,
		models.ExportFileCategoryManifest,
	}

	for _, cat := range categories {
		if cat == "" {
			t.Errorf("Category should not be empty")
		}
	}
}

func TestExport_IsExpired(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		export   *models.Export
		expired  bool
	}{
		{
			name: "not expired (no expiry set)",
			export: &models.Export{
				ExpiresAt: nil,
			},
			expired: false,
		},
		{
			name: "not expired (future)",
			export: &models.Export{
				ExpiresAt: func() *time.Time { t := now.Add(24 * time.Hour); return &t }(),
			},
			expired: false,
		},
		{
			name: "expired (past)",
			export: &models.Export{
				ExpiresAt: func() *time.Time { t := now.Add(-24 * time.Hour); return &t }(),
			},
			expired: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.export.IsExpired()
			if got != tt.expired {
				t.Errorf("IsExpired() = %v, want %v", got, tt.expired)
			}
		})
	}
}

func TestExport_StatusHelpers(t *testing.T) {
	tests := []struct {
		name   string
		status models.ExportStatus
		isComplete bool
		isFailed bool
		isPending bool
	}{
		{
			name: "completed",
			status: models.ExportStatusCompleted,
			isComplete: true,
			isFailed: false,
			isPending: false,
		},
		{
			name: "failed",
			status: models.ExportStatusFailed,
			isComplete: false,
			isFailed: true,
			isPending: false,
		},
		{
			name: "pending",
			status: models.ExportStatusPending,
			isComplete: false,
			isFailed: false,
			isPending: true,
		},
		{
			name: "generating",
			status: models.ExportStatusGenerating,
			isComplete: false,
			isFailed: false,
			isPending: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			export := &models.Export{Status: tt.status}
			if got := export.IsComplete(); got != tt.isComplete {
				t.Errorf("IsComplete() = %v, want %v", got, tt.isComplete)
			}
			if got := export.IsFailed(); got != tt.isFailed {
				t.Errorf("IsFailed() = %v, want %v", got, tt.isFailed)
			}
			if got := export.IsPending(); got != tt.isPending {
				t.Errorf("IsPending() = %v, want %v", got, tt.isPending)
			}
		})
	}
}

func TestCalculateSummary(t *testing.T) {
	svc := &ExportService{}

	files := []models.ExportFileEntry{
		{Category: models.ExportFileCategoryInvoiceXML, Size: 1024},
		{Category: models.ExportFileCategoryInvoiceXML, Size: 2048},
		{Category: models.ExportFileCategoryInvoicePDF, Size: 5120},
		{Category: models.ExportFileCategoryAttachment, Size: 3072},
		{Category: models.ExportFileCategoryFiscalizationReq, Size: 4096},
		{Category: models.ExportFileCategoryFiscalizationRes, Size: 2048},
		{Category: models.ExportFileCategoryRejection, Size: 1024},
		{Category: models.ExportFileCategoryReport, Size: 8192},
	}

	summary := svc.calculateSummary(files)

	if summary.TotalInvoices != 3 {
		t.Errorf("TotalInvoices = %d, want 3", summary.TotalInvoices)
	}
	if summary.TotalAttachments != 1 {
		t.Errorf("TotalAttachments = %d, want 1", summary.TotalAttachments)
	}
	if summary.Fiscalizations != 2 {
		t.Errorf("Fiscalizations = %d, want 2", summary.Fiscalizations)
	}
	if summary.Rejections != 1 {
		t.Errorf("Rejections = %d, want 1", summary.Rejections)
	}
	if summary.Reports != 1 {
		t.Errorf("Reports = %d, want 1", summary.Reports)
	}
	if summary.TotalFileSize != 26624 {
		t.Errorf("TotalFileSize = %d, want 26624", summary.TotalFileSize)
	}
}

func TestArtifactTypeToCategory(t *testing.T) {
	svc := &ExportService{}

	tests := []struct {
		artifactType models.ArtifactType
		expected    models.ExportFileCategory
	}{
		{models.ArtifactTypeInvoiceXML, models.ExportFileCategoryInvoiceXML},
		{models.ArtifactTypePDF, models.ExportFileCategoryInvoicePDF},
		{models.ArtifactTypeAttachment, models.ExportFileCategoryAttachment},
		{models.ArtifactTypeFiscalizationRequest, models.ExportFileCategoryFiscalizationReq},
		{models.ArtifactTypeFiscalizationResponse, models.ExportFileCategoryFiscalizationRes},
		{models.ArtifactTypeAS4Receipt, models.ExportFileCategoryAS4Receipt},
		{models.ArtifactTypeAS4Message, models.ExportFileCategoryAS4Message},
		{models.ArtifactTypeApplicationResponse, models.ExportFileCategoryRejection},
		{models.ArtifactTypeReportPayload, models.ExportFileCategoryReport},
		{models.ArtifactTypeReportResponse, models.ExportFileCategoryReport},
	}

	for _, tt := range tests {
		t.Run(string(tt.artifactType), func(t *testing.T) {
			got := svc.artifactTypeToCategory(tt.artifactType)
			if got != tt.expected {
				t.Errorf("artifactTypeToCategory(%s) = %s, want %s", tt.artifactType, got, tt.expected)
			}
		})
	}
}

func TestBuildExportFileName(t *testing.T) {
	svc := &ExportService{}

	tests := []struct {
		name     string
		export   *models.Export
		expected string
	}{
		{
			name: "with period",
			export: &models.Export{
				ID:       "export-abc123def456",
				TenantID: "tenant-123",
				Period:   "2026-01",
			},
			expected: "accountant-pack-tenant-123-202601-export-abc123de.zip",
		},
		{
			name: "without period",
			export: &models.Export{
				ID:       "export-xyz789",
				TenantID: "tenant-456",
				Period:   "",
			},
			expected: "accountant-pack-tenant-456-export-xyz78.zip",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := svc.buildExportFileName(tt.export)
			if got != tt.expected {
				t.Errorf("buildExportFileName() = %s, want %s", got, tt.expected)
			}
		})
	}
}

func TestFileExtensionForType(t *testing.T) {
	svc := &ExportService{}

	tests := []struct {
		artifactType models.ArtifactType
		expected     string
	}{
		{models.ArtifactTypeInvoiceXML, ".xml"},
		{models.ArtifactTypePDF, ".pdf"},
		{models.ArtifactTypeFiscalizationRequest, ".json"},
		{models.ArtifactTypeReportPayload, ".json"},
		{models.ArtifactTypeAttachment, ".bin"},
	}

	for _, tt := range tests {
		t.Run(string(tt.artifactType), func(t *testing.T) {
			got := svc.fileExtensionForType(tt.artifactType)
			if got != tt.expected {
				t.Errorf("fileExtensionForType(%s) = %s, want %s", tt.artifactType, got, tt.expected)
			}
		})
	}
}

func TestGenerateExportID(t *testing.T) {
	svc := &ExportService{}

	id1 := svc.generateExportID()
	id2 := svc.generateExportID()

	if id1 == id2 {
		t.Error("generateExportID() should produce unique IDs")
	}

	if len(id1) < 5 {
		t.Error("generateExportID() should produce IDs with reasonable length")
	}

	if id1[:4] != "exp_" {
		t.Errorf("generateExportID() should start with 'exp_', got %s", id1)
	}
}
