package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
)

type mockPaymentReportRepo struct {
	payments         map[string]*models.Payment
	pendingByPeriod  map[string][]*models.Payment
	totalPaidByInvoice map[string]float64
}

func (m *mockPaymentReportRepo) Create(ctx context.Context, payment *models.Payment) error {
	m.payments[payment.ID] = payment
	return nil
}

func (m *mockPaymentReportRepo) GetByID(ctx context.Context, tenantID, paymentID string) (*models.Payment, error) {
	payment, ok := m.payments[paymentID]
	if !ok {
		return nil, fmt.Errorf("payment not found: %s", paymentID)
	}
	return payment, nil
}

func (m *mockPaymentReportRepo) GetByInvoiceID(ctx context.Context, tenantID, invoiceID string) ([]*models.Payment, error) {
	var payments []*models.Payment
	for _, p := range m.payments {
		if p.InvoiceID == invoiceID {
			payments = append(payments, p)
		}
	}
	return payments, nil
}

func (m *mockPaymentReportRepo) Update(ctx context.Context, payment *models.Payment) error {
	m.payments[payment.ID] = payment
	return nil
}

func (m *mockPaymentReportRepo) Delete(ctx context.Context, tenantID, paymentID string) error {
	delete(m.payments, paymentID)
	return nil
}

func (m *mockPaymentReportRepo) List(ctx context.Context, tenantID string, filter repo.PaymentFilter) ([]*models.Payment, error) {
	return nil, nil
}

func (m *mockPaymentReportRepo) Count(ctx context.Context, tenantID string, filter repo.PaymentFilter) (int64, error) {
	return 0, nil
}

func (m *mockPaymentReportRepo) GetPendingForReporting(ctx context.Context, tenantID string, period string, paidBefore time.Time) ([]*models.Payment, error) {
	if m.pendingByPeriod == nil {
		return nil, nil
	}
	// Filter payments that are before the cutoff date and not yet reported
	var result []*models.Payment
	for _, p := range m.pendingByPeriod[period] {
		if (p.PaidAt.Before(paidBefore) || p.PaidAt.Equal(paidBefore)) && !p.Reported {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPaymentReportRepo) GetTotalPaidForInvoice(ctx context.Context, tenantID, invoiceID string) (float64, error) {
	if m.totalPaidByInvoice != nil {
		return m.totalPaidByInvoice[invoiceID], nil
	}
	total := 0.0
	for _, p := range m.payments {
		if p.InvoiceID == invoiceID {
			total += p.Amount
		}
	}
	return total, nil
}

type mockPaymentReportStorage struct {
	stored map[string][]byte
}

func (m *mockPaymentReportStorage) StorePaymentReport(ctx context.Context, reportID string, data []byte) (string, string, error) {
	if m.stored == nil {
		m.stored = make(map[string][]byte)
	}
	payload := make([]byte, len(data))
	copy(payload, data)
	m.stored[reportID] = payload

	sum := sha256.Sum256(payload)
	return "store://" + reportID, hex.EncodeToString(sum[:]), nil
}

type mockPaymentReportSubmitter struct {
	submissionID string
	payload      []byte
}

func (m *mockPaymentReportSubmitter) SubmitPaymentReport(ctx context.Context, payload []byte) (string, error) {
	m.payload = append([]byte(nil), payload...)
	return m.submissionID, nil
}

func TestPaymentReportServiceGenerateDraft(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 2, 5, 10, 0, 0, 0, time.UTC)
	period := "2026-01"

	paymentOne := &models.Payment{
		ID:         "pay-1",
		TenantID:   "tenant-1",
		InvoiceID:  "inv-1",
		Amount:     120.50,
		PaidAt:     now.AddDate(0, -1, -2),
		Method:     "bank_transfer",
		Reference:  "REF-001",
		BankAccount: "HR1234567890123456",
		PayerName:  "Customer One",
		PayerOIB:   "98765432109",
		RecordedBy: "user-1",
		CreatedAt:  now.AddDate(0, -1, -2),
	}
	paymentTwo := &models.Payment{
		ID:         "pay-2",
		TenantID:   "tenant-1",
		InvoiceID:  "inv-2",
		Amount:     88.25,
		PaidAt:     now.AddDate(0, -1, -1),
		Method:     "card",
		Reference:  "TXN-002",
		PayerName:  "Customer Two",
		RecordedBy: "user-1",
		CreatedAt:  now.AddDate(0, -1, -1),
	}

	paymentRepo := &mockPaymentReportRepo{
		payments: map[string]*models.Payment{
			paymentOne.ID: paymentOne,
			paymentTwo.ID: paymentTwo,
		},
		pendingByPeriod: map[string][]*models.Payment{
			period: []*models.Payment{paymentTwo, paymentOne},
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
					OIB:  "11111111111",
					Name: "Customer Two",
				},
			},
		},
	}

	storage := &mockPaymentReportStorage{}
	evidenceRepo := &mockReportEvidenceRepo{}
	auditLogger := &mockReportAuditLogger{}

	service := NewPaymentReportService(paymentRepo, invoiceRepo, storage, nil, nil, evidenceRepo, auditLogger)
	service.now = func() time.Time { return now }

	draft, err := service.GeneratePaymentReportDraft(ctx, "tenant-1", period, "user-1")
	if err != nil {
		t.Fatalf("GeneratePaymentReportDraft error: %v", err)
	}

	if draft.ReportID != "payment-report-tenant-1-2026-01" {
		t.Errorf("unexpected report ID: %s", draft.ReportID)
	}
	if draft.TotalPayments != 2 {
		t.Errorf("expected 2 payments, got %d", draft.TotalPayments)
	}
	if draft.TotalAmount != 208.75 {
		t.Errorf("expected total amount 208.75, got %.2f", draft.TotalAmount)
	}
	if len(draft.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(draft.Entries))
	}
	if draft.Entries[0].PaymentID != "pay-1" {
		t.Errorf("expected first entry to be pay-1, got %s", draft.Entries[0].PaymentID)
	}
	if draft.Evidence.Location != "store://payment-report-tenant-1-2026-01-draft" {
		t.Errorf("unexpected evidence location: %s", draft.Evidence.Location)
	}
	if len(evidenceRepo.entries) != 1 {
		t.Fatalf("expected 1 evidence record, got %d", len(evidenceRepo.entries))
	}
	entry := evidenceRepo.entries[0]
	if entry.ReportType != models.ReportTypePayment {
		t.Errorf("expected report type %s, got %s", models.ReportTypePayment, entry.ReportType)
	}
	if entry.Kind != models.ReportEvidenceDraft {
		t.Errorf("expected evidence kind %s, got %s", models.ReportEvidenceDraft, entry.Kind)
	}
	if entry.PayloadLocation != draft.Evidence.Location {
		t.Errorf("expected payload location %s, got %s", draft.Evidence.Location, entry.PayloadLocation)
	}
	if entry.PayloadHash != draft.Evidence.Hash {
		t.Errorf("expected payload hash to match draft evidence")
	}
	if entry.ResponseLocation != "" {
		t.Errorf("expected empty response location for draft, got %s", entry.ResponseLocation)
	}
	if len(storage.stored) != 1 {
		t.Fatalf("expected 1 stored payload, got %d", len(storage.stored))
	}
	if len(auditLogger.entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(auditLogger.entries))
	}
	if auditLogger.entries[0].Action != models.AuditActionReportPaymentGenerated {
		t.Errorf("unexpected audit action: %s", auditLogger.entries[0].Action)
	}
}

func TestPaymentReportServiceGenerateDraftFromMatches(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 2, 5, 10, 0, 0, 0, time.UTC)
	period := "2026-01"

	matches := []*models.PaymentMatch{
		{
			ID:          "match-1",
			TenantID:    "tenant-1",
			InvoiceID:   "inv-1",
			Amount:      120.50,
			PaidAt:      now.AddDate(0, -1, -2),
			Method:      "bank_transfer",
			Reference:   "REF-001",
			BankAccount: "HR1234567890123456",
			PayerName:   "Customer One",
			PayerOIB:    "98765432109",
			MatchedBy:   "system",
		},
		{
			ID:            "match-2",
			TenantID:      "tenant-1",
			InvoiceID:     "inv-2",
			Amount:        88.25,
			PaidAt:        now.AddDate(0, -1, -1),
			Method:        "card",
			TransactionID: "TXN-002",
			PayerName:     "Customer Two",
		},
		{
			ID:        "match-3",
			TenantID:  "tenant-1",
			InvoiceID: "inv-3",
			Amount:    10.00,
			PaidAt:    now.AddDate(0, 0, -4),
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
				Customer: models.Party{
					OIB:  "11111111111",
					Name: "Customer Two",
				},
			},
		},
	}

	storage := &mockPaymentReportStorage{}
	evidenceRepo := &mockReportEvidenceRepo{}
	auditLogger := &mockReportAuditLogger{}

	service := NewPaymentReportService(nil, invoiceRepo, storage, nil, nil, evidenceRepo, auditLogger)
	service.now = func() time.Time { return now }

	draft, err := service.GeneratePaymentReportDraftFromMatches(ctx, "tenant-1", period, "user-1", matches)
	if err != nil {
		t.Fatalf("GeneratePaymentReportDraftFromMatches error: %v", err)
	}

	if draft.ReportID != "payment-report-tenant-1-2026-01" {
		t.Errorf("unexpected report ID: %s", draft.ReportID)
	}
	if draft.TotalPayments != 2 {
		t.Errorf("expected 2 payments, got %d", draft.TotalPayments)
	}
	if draft.TotalAmount != 208.75 {
		t.Errorf("expected total amount 208.75, got %.2f", draft.TotalAmount)
	}
	if len(draft.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(draft.Entries))
	}
	if draft.Entries[0].PaymentID != "match-1" {
		t.Errorf("expected first entry to be match-1, got %s", draft.Entries[0].PaymentID)
	}
	if draft.Entries[1].Reference != "TXN-002" {
		t.Errorf("expected fallback reference TXN-002, got %s", draft.Entries[1].Reference)
	}
	if draft.Evidence.Location != "store://payment-report-tenant-1-2026-01-draft" {
		t.Errorf("unexpected evidence location: %s", draft.Evidence.Location)
	}
	if len(storage.stored) != 1 {
		t.Fatalf("expected 1 stored payload, got %d", len(storage.stored))
	}
	if len(evidenceRepo.entries) != 1 {
		t.Fatalf("expected 1 evidence record, got %d", len(evidenceRepo.entries))
	}
	if len(auditLogger.entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(auditLogger.entries))
	}
	if auditLogger.entries[0].Action != models.AuditActionReportPaymentGenerated {
		t.Errorf("unexpected audit action: %s", auditLogger.entries[0].Action)
	}
}

func TestPaymentReportServiceGenerateDraftFromMatchesRejectsTenantMismatch(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 2, 5, 10, 0, 0, 0, time.UTC)

	matches := []*models.PaymentMatch{
		{
			ID:        "match-1",
			TenantID:  "tenant-2",
			InvoiceID: "inv-1",
			Amount:    12.50,
			PaidAt:    now.AddDate(0, -1, -2),
		},
	}

	service := NewPaymentReportService(nil, nil, nil, nil, nil, nil, nil)
	service.now = func() time.Time { return now }

	_, err := service.GeneratePaymentReportDraftFromMatches(ctx, "tenant-1", "2026-01", "user-1", matches)
	if err == nil {
		t.Fatal("expected tenant mismatch error, got nil")
	}
	if !strings.Contains(err.Error(), "tenant mismatch") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPaymentReportServiceSubmitPaymentReport(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 2, 5, 12, 0, 0, 0, time.UTC)
	period := "2026-01"

	paymentOne := &models.Payment{
		ID:         "pay-1",
		TenantID:   "tenant-1",
		InvoiceID:  "inv-1",
		Amount:     50.00,
		PaidAt:     now.AddDate(0, -1, -2),
		Method:     "bank_transfer",
		Reference:  "REF-001",
		RecordedBy: "user-1",
		CreatedAt:  now.AddDate(0, -1, -2),
	}
	paymentRepo := &mockPaymentReportRepo{
		payments: map[string]*models.Payment{
			paymentOne.ID: paymentOne,
		},
		pendingByPeriod: map[string][]*models.Payment{
			period: []*models.Payment{paymentOne},
		},
	}

	invoice := &models.Invoice{
		ID:              "inv-1",
		TenantID:        "tenant-1",
		InvoiceNumber:   "INV-003",
		StatusReporting: models.ReportingStatusQueuedPayment,
		IssueDate:       now.AddDate(0, -1, -5),
		Currency:        "EUR",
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

	storage := &mockPaymentReportStorage{}
	submitter := &mockPaymentReportSubmitter{submissionID: "submission-456"}
	evidenceRepo := &mockReportEvidenceRepo{}
	auditLogger := &mockReportAuditLogger{}

	service := NewPaymentReportService(paymentRepo, invoiceRepo, storage, submitter, nil, evidenceRepo, auditLogger)
	service.now = func() time.Time { return now }

	submission, err := service.SubmitPaymentReport(ctx, "tenant-1", period, "user-2")
	if err != nil {
		t.Fatalf("SubmitPaymentReport error: %v", err)
	}

	if submission.SubmissionID != "submission-456" {
		t.Errorf("unexpected submission ID: %s", submission.SubmissionID)
	}
	if paymentOne.ReportingPeriod != period {
		t.Errorf("expected reporting period %s, got %s", period, paymentOne.ReportingPeriod)
	}
	if !paymentOne.Reported {
		t.Error("expected payment to be marked reported")
	}
	if len(storage.stored) != 2 {
		t.Fatalf("expected stored submission payload and receipt, got %d", len(storage.stored))
	}
	if submission.Evidence.ResponseLocation == "" {
		t.Fatal("expected response evidence location")
	}
	if len(evidenceRepo.entries) != 1 {
		t.Fatalf("expected 1 evidence record, got %d", len(evidenceRepo.entries))
	}
	entry := evidenceRepo.entries[0]
	if entry.Kind != models.ReportEvidenceSubmission {
		t.Errorf("expected evidence kind %s, got %s", models.ReportEvidenceSubmission, entry.Kind)
	}
	if entry.SubmissionID != submission.SubmissionID {
		t.Errorf("expected submission ID %s, got %s", submission.SubmissionID, entry.SubmissionID)
	}
	if entry.ResponseLocation != submission.Evidence.ResponseLocation {
		t.Errorf("expected response location %s, got %s", submission.Evidence.ResponseLocation, entry.ResponseLocation)
	}
	if entry.ResponseHash != submission.Evidence.ResponseHash {
		t.Errorf("expected response hash to match submission evidence")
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
