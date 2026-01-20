package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
)

type mockReportRejectionRepo struct {
	rejections      map[string]*models.Rejection
	pendingByPeriod map[string][]*models.Rejection
}

func (m *mockReportRejectionRepo) Create(ctx context.Context, rejection *models.Rejection) error {
	m.rejections[rejection.ID] = rejection
	return nil
}

func (m *mockReportRejectionRepo) GetByID(ctx context.Context, id string) (*models.Rejection, error) {
	rejection, ok := m.rejections[id]
	if !ok {
		return nil, fmt.Errorf("rejection not found: %s", id)
	}
	return rejection, nil
}

func (m *mockReportRejectionRepo) GetByInvoiceID(ctx context.Context, invoiceID string) (*models.Rejection, error) {
	for _, rejection := range m.rejections {
		if rejection.InvoiceID == invoiceID {
			return rejection, nil
		}
	}
	return nil, fmt.Errorf("rejection not found for invoice: %s", invoiceID)
}

func (m *mockReportRejectionRepo) Update(ctx context.Context, rejection *models.Rejection) error {
	m.rejections[rejection.ID] = rejection
	return nil
}

func (m *mockReportRejectionRepo) List(ctx context.Context, filter repo.RejectionFilter) ([]*models.Rejection, error) {
	return nil, nil
}

func (m *mockReportRejectionRepo) GetPendingForReporting(ctx context.Context, tenantID string, period string) ([]*models.Rejection, error) {
	if m.pendingByPeriod == nil {
		return nil, nil
	}
	return m.pendingByPeriod[period], nil
}

type mockReportInvoiceRepo struct {
	invoices map[string]*models.Invoice
}

func (m *mockReportInvoiceRepo) Create(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockReportInvoiceRepo) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	invoice, ok := m.invoices[invoiceID]
	if !ok {
		return nil, fmt.Errorf("invoice not found: %s", invoiceID)
	}
	return invoice, nil
}

func (m *mockReportInvoiceRepo) GetByInvoiceNumber(ctx context.Context, tenantID, invoiceNumber string) (*models.Invoice, error) {
	for _, invoice := range m.invoices {
		if invoice.InvoiceNumber == invoiceNumber {
			return invoice, nil
		}
	}
	return nil, fmt.Errorf("invoice not found: %s", invoiceNumber)
}

func (m *mockReportInvoiceRepo) Update(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockReportInvoiceRepo) Delete(ctx context.Context, tenantID, invoiceID string) error {
	delete(m.invoices, invoiceID)
	return nil
}

func (m *mockReportInvoiceRepo) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	return nil, nil
}

func (m *mockReportInvoiceRepo) Count(ctx context.Context, tenantID string, filter repo.InvoiceFilter) (int64, error) {
	return 0, nil
}

func (m *mockReportInvoiceRepo) ExistsByNumber(ctx context.Context, tenantID, invoiceNumber string, excludeID string) (bool, error) {
	return false, nil
}

type mockReportStorage struct {
	stored map[string][]byte
}

func (m *mockReportStorage) StoreRejectionReport(ctx context.Context, reportID string, data []byte) (string, string, error) {
	if m.stored == nil {
		m.stored = make(map[string][]byte)
	}
	payload := make([]byte, len(data))
	copy(payload, data)
	m.stored[reportID] = payload

	sum := sha256.Sum256(payload)
	return "store://" + reportID, hex.EncodeToString(sum[:]), nil
}

type mockReportSubmitter struct {
	submissionID string
	payload      []byte
}

func (m *mockReportSubmitter) SubmitRejectionReport(ctx context.Context, payload []byte) (string, error) {
	m.payload = append([]byte(nil), payload...)
	return m.submissionID, nil
}

type mockReportAuditLogger struct {
	entries []*models.AuditLog
}

func (m *mockReportAuditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	m.entries = append(m.entries, entry)
	return nil
}

func (m *mockReportAuditLogger) LogAction(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) error {
	return m.Log(ctx, &models.AuditLog{
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Success:    success,
		Details:    details,
	})
}

func (m *mockReportAuditLogger) LogWithState(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details, beforeState, afterState map[string]interface{}) error {
	return m.Log(ctx, &models.AuditLog{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Success:     success,
		Details:     details,
		BeforeState: beforeState,
		AfterState:  afterState,
	})
}

func TestRejectionReportServiceGenerateDraft(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 2, 5, 10, 0, 0, 0, time.UTC)
	period := "2026-01"

	rejectionOne := &models.Rejection{
		ID:         "rej-1",
		TenantID:   "tenant-1",
		InvoiceID:  "inv-1",
		Reason:     models.RejectionReasonWrongPrice,
		Notes:      "unit price mismatch",
		RejectedAt: now.AddDate(0, -1, -2),
	}
	rejectionTwo := &models.Rejection{
		ID:         "rej-2",
		TenantID:   "tenant-1",
		InvoiceID:  "inv-2",
		Reason:     models.RejectionReasonDuplicate,
		RejectedAt: now.AddDate(0, -1, -1),
	}

	rejectionRepo := &mockReportRejectionRepo{
		rejections: map[string]*models.Rejection{
			rejectionOne.ID: rejectionOne,
			rejectionTwo.ID: rejectionTwo,
		},
		pendingByPeriod: map[string][]*models.Rejection{
			period: []*models.Rejection{rejectionTwo, rejectionOne},
		},
	}

	invoiceRepo := &mockReportInvoiceRepo{
		invoices: map[string]*models.Invoice{
			"inv-1": {
				ID:            "inv-1",
				TenantID:      "tenant-1",
				InvoiceNumber: "INV-001",
				IssueDate:     now.AddDate(0, -1, -5),
				Currency:      "EUR",
				Totals: models.InvoiceTotals{
					GrossAmount: 120.5,
				},
				Supplier: models.Party{
					OIB:  "12345678901",
					Name: "Supplier One",
				},
				Customer: models.Party{
					OIB:  "98765432109",
					Name: "Customer One",
				},
			},
			"inv-2": {
				ID:            "inv-2",
				TenantID:      "tenant-1",
				InvoiceNumber: "INV-002",
				IssueDate:     now.AddDate(0, -1, -4),
				Currency:      "EUR",
				Totals: models.InvoiceTotals{
					GrossAmount: 88.25,
				},
				Supplier: models.Party{
					OIB:  "12345678901",
					Name: "Supplier Two",
				},
				Customer: models.Party{
					OIB:  "98765432109",
					Name: "Customer Two",
				},
			},
		},
	}

	storage := &mockReportStorage{}
	auditLogger := &mockReportAuditLogger{}

	service := NewRejectionReportService(rejectionRepo, invoiceRepo, storage, nil, nil, auditLogger)
	service.now = func() time.Time { return now }

	draft, err := service.GenerateRejectionReportDraft(ctx, "tenant-1", period, "user-1")
	if err != nil {
		t.Fatalf("GenerateRejectionReportDraft error: %v", err)
	}

	if draft.ReportID != "rejection-report-tenant-1-2026-01" {
		t.Errorf("unexpected report ID: %s", draft.ReportID)
	}
	if draft.TotalRejections != 2 {
		t.Errorf("expected 2 rejections, got %d", draft.TotalRejections)
	}
	if len(draft.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(draft.Entries))
	}
	if draft.Entries[0].RejectionID != "rej-1" {
		t.Errorf("expected first entry to be rej-1, got %s", draft.Entries[0].RejectionID)
	}
	if draft.Evidence.Location != "store://rejection-report-tenant-1-2026-01-draft" {
		t.Errorf("unexpected evidence location: %s", draft.Evidence.Location)
	}
	if len(storage.stored) != 1 {
		t.Fatalf("expected 1 stored payload, got %d", len(storage.stored))
	}
	if len(auditLogger.entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(auditLogger.entries))
	}
	if auditLogger.entries[0].Action != models.AuditActionReportRejectionGenerated {
		t.Errorf("unexpected audit action: %s", auditLogger.entries[0].Action)
	}
}

func TestRejectionReportServiceSubmitRejectionReport(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 2, 5, 12, 0, 0, 0, time.UTC)
	period := "2026-01"

	rejectionOne := &models.Rejection{
		ID:         "rej-1",
		TenantID:   "tenant-1",
		InvoiceID:  "inv-1",
		Reason:     models.RejectionReasonWrongQuantity,
		RejectedAt: now.AddDate(0, -1, -2),
	}
	rejectionRepo := &mockReportRejectionRepo{
		rejections: map[string]*models.Rejection{
			rejectionOne.ID: rejectionOne,
		},
		pendingByPeriod: map[string][]*models.Rejection{
			period: []*models.Rejection{rejectionOne},
		},
	}

	invoice := &models.Invoice{
		ID:            "inv-1",
		TenantID:      "tenant-1",
		InvoiceNumber: "INV-003",
		StatusReporting: models.ReportingStatusQueuedRejection,
		IssueDate:     now.AddDate(0, -1, -5),
		Currency:      "EUR",
		Totals: models.InvoiceTotals{
			GrossAmount: 50,
		},
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier Three",
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer Three",
		},
	}
	invoiceRepo := &mockReportInvoiceRepo{
		invoices: map[string]*models.Invoice{
			"inv-1": invoice,
		},
	}

	storage := &mockReportStorage{}
	submitter := &mockReportSubmitter{submissionID: "submission-123"}
	auditLogger := &mockReportAuditLogger{}

	service := NewRejectionReportService(rejectionRepo, invoiceRepo, storage, submitter, nil, auditLogger)
	service.now = func() time.Time { return now }

	submission, err := service.SubmitRejectionReport(ctx, "tenant-1", period, "user-2")
	if err != nil {
		t.Fatalf("SubmitRejectionReport error: %v", err)
	}

	if submission.SubmissionID != "submission-123" {
		t.Errorf("unexpected submission ID: %s", submission.SubmissionID)
	}
	if rejectionOne.ReportingPeriod != period {
		t.Errorf("expected reporting period %s, got %s", period, rejectionOne.ReportingPeriod)
	}
	if !rejectionOne.QueuedForReporting {
		t.Error("expected rejection to be marked reported")
	}
	if invoice.StatusReporting != models.ReportingStatusReportedRejection {
		t.Errorf("expected invoice reporting status reported_rejection, got %s", invoice.StatusReporting)
	}
	if len(storage.stored) != 1 {
		t.Fatalf("expected stored submission payload, got %d", len(storage.stored))
	}
	if len(submitter.payload) == 0 {
		t.Fatal("expected submitter payload to be captured")
	}
	if len(auditLogger.entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(auditLogger.entries))
	}
	if auditLogger.entries[0].Action != models.AuditActionReportSubmitted {
		t.Errorf("unexpected audit action: %s", auditLogger.entries[0].Action)
	}
}
