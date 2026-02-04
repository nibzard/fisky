package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/as4"
	"fisky/src/pkg/ubl"
)

// mockAS4Client is a mock implementation of the AS4 client for testing
type mockAS4Client struct {
	sendFunc func(ctx context.Context, req *as4.SendRequest) (*as4.SendResponse, error)
}

func (m *mockAS4Client) Send(ctx context.Context, req *as4.SendRequest) (*as4.SendResponse, error) {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, req)
	}
	// Default: return success
	return &as4.SendResponse{
		Success:           true,
		MessageID:         "msg-test-123",
		TrackingIdentifier: req.TrackingIdentifier,
		Status:            models.DeliveryStatusSent,
		Timestamp:         time.Now(),
		Receipt:           []byte("<Receipt>OK</Receipt>"),
	}, nil
}

// mockUBLGenerator is a mock UBL generator for testing
type mockUBLGenerator struct {
	generateFunc func(invoice *models.Invoice) ([]byte, error)
}

func (m *mockUBLGenerator) GenerateInvoice(invoice *models.Invoice) ([]byte, error) {
	if m.generateFunc != nil {
		return m.generateFunc(invoice)
	}
	return []byte("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<Invoice>test</Invoice>"), nil
}

// mockInvoiceRepository is a mock invoice repository for testing
type outboundMockInvoiceRepository struct {
	invoices map[string]*models.Invoice
}

func newOutboundMockInvoiceRepository() *outboundMockInvoiceRepository {
	return &outboundMockInvoiceRepository{
		invoices: make(map[string]*models.Invoice),
	}
}

func (m *outboundMockInvoiceRepository) Create(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *outboundMockInvoiceRepository) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	inv, ok := m.invoices[invoiceID]
	if !ok {
		return nil, &ErrInvoiceNotFound{InvoiceID: invoiceID}
	}
	return inv, nil
}

func (m *outboundMockInvoiceRepository) Update(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

// mockAuditLogger is a mock audit logger for testing
type outboundMockAuditLogger struct {
	logs []*models.AuditLog
}

func newOutboundMockAuditLogger() *outboundMockAuditLogger {
	return &outboundMockAuditLogger{
		logs: make([]*models.AuditLog, 0),
	}
}

func (m *outboundMockAuditLogger) Log(ctx context.Context, log *models.AuditLog) error {
	m.logs = append(m.logs, log)
	return nil
}

// ErrInvoiceNotFound is returned when invoice is not found
type ErrInvoiceNotFound struct {
	InvoiceID string
}

func (e *ErrInvoiceNotFound) Error() string {
	return "invoice not found: " + e.InvoiceID
}

func TestNewOutboundService(t *testing.T) {
	as4Client := &mockAS4Client{}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	if svc == nil {
		t.Error("NewOutboundService() returned nil")
	}
	if svc.gatewayOIB != "12345678901" {
		t.Errorf("NewOutboundService() gatewayOIB = %s, want %s", svc.gatewayOIB, "12345678901")
	}
}

func TestOutboundServicePrepareToSend(t *testing.T) {
	as4Client := &mockAS4Client{}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	invoice := createValidOutboundInvoice()
	repo.Create(context.Background(), invoice)

	readiness, err := svc.PrepareToSend(context.Background(), invoice)

	if err != nil {
		t.Fatalf("PrepareToSend() failed: %v", err)
	}

	if readiness == nil {
		t.Fatal("PrepareToSend() returned nil readiness")
	}

	// Since delivery service is lite (no AMS), it should be ready for international
	if !readiness.Ready && invoice.CustomerIsDomestic() {
		t.Errorf("PrepareToSend() Ready = %v, want true for lite mode", readiness.Ready)
	}

	// Tracking identifier should be generated
	if invoice.TrackingIdentifier == "" {
		t.Error("PrepareToSend() did not generate tracking identifier")
	}
}

func TestOutboundServiceSendInvoiceSuccess(t *testing.T) {
	as4Client := &mockAS4Client{}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	invoice := createValidOutboundInvoice()
	invoice.StatusDelivery = models.DeliveryStatusReadyToSend
	repo.Create(context.Background(), invoice)

	result, err := svc.SendInvoice(context.Background(), invoice, "user-123")

	if err != nil {
		t.Fatalf("SendInvoice() failed: %v", err)
	}

	if result == nil {
		t.Fatal("SendInvoice() returned nil result")
	}

	if !result.Success {
		t.Errorf("SendInvoice() Success = %v, want true", result.Success)
	}

	if result.InvoiceID != invoice.ID {
		t.Errorf("SendInvoice() InvoiceID = %s, want %s", result.InvoiceID, invoice.ID)
	}

	if result.Status != models.DeliveryStatusSent {
		t.Errorf("SendInvoice() Status = %s, want %s", result.Status, models.DeliveryStatusSent)
	}

	if result.TrackingIdentifier == "" {
		t.Error("SendInvoice() TrackingIdentifier is empty")
	}

	if result.MessageID == "" {
		t.Error("SendInvoice() MessageID is empty")
	}

	// Check audit log was written
	if len(auditLog.logs) != 1 {
		t.Errorf("SendInvoice() audit log count = %d, want 1", len(auditLog.logs))
	} else if auditLog.logs[0].Action != models.AuditActionInvoiceSent {
		t.Errorf("SendInvoice() audit action = %s, want %s", auditLog.logs[0].Action, models.AuditActionInvoiceSent)
	}
}

func TestOutboundServiceSendInvoiceValidationError(t *testing.T) {
	as4Client := &mockAS4Client{}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	// Create invalid invoice (missing due date)
	invoice := createValidOutboundInvoice()
	invoice.DueDate = nil
	invoice.StatusDelivery = models.DeliveryStatusReadyToSend
	repo.Create(context.Background(), invoice)

	result, err := svc.SendInvoice(context.Background(), invoice, "user-123")

	// Should not return error for validation failures, but result should indicate failure
	if result == nil {
		t.Fatal("SendInvoice() returned nil result")
	}

	if result.Success {
		t.Error("SendInvoice() Success = true, want false for validation error")
	}

	if result.Status != models.DeliveryStatusDraft {
		t.Errorf("SendInvoice() Status = %s, want %s for validation error", result.Status, models.DeliveryStatusDraft)
	}

	if err == nil {
		t.Error("SendInvoice() returned nil error for validation failure")
	}
}

func TestOutboundServiceSendInvoiceAS4Failure(t *testing.T) {
	as4Client := &mockAS4Client{
		sendFunc: func(ctx context.Context, req *as4.SendRequest) (*as4.SendResponse, error) {
			return &as4.SendResponse{
				Success:           false,
				TrackingIdentifier: req.TrackingIdentifier,
				Status:            models.DeliveryStatusFailed,
				Timestamp:         time.Now(),
				Error:             "Connection refused",
			}, nil
		},
	}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	invoice := createValidOutboundInvoice()
	invoice.StatusDelivery = models.DeliveryStatusReadyToSend
	repo.Create(context.Background(), invoice)

	result, err := svc.SendInvoice(context.Background(), invoice, "user-123")

	if err != nil {
		t.Fatalf("SendInvoice() failed with error: %v", err)
	}

	if result == nil {
		t.Fatal("SendInvoice() returned nil result")
	}

	if result.Success {
		t.Error("SendInvoice() Success = true, want false for AS4 failure")
	}

	if result.Status != models.DeliveryStatusFailed {
		t.Errorf("SendInvoice() Status = %s, want %s", result.Status, models.DeliveryStatusFailed)
	}

	if result.Error == "" {
		t.Error("SendInvoice() Error is empty for AS4 failure")
	}

	// Check audit log was written with failure
	if len(auditLog.logs) != 1 {
		t.Errorf("SendInvoice() audit log count = %d, want 1", len(auditLog.logs))
	} else if auditLog.logs[0].Success {
		t.Error("SendInvoice() audit log Success = true, want false for AS4 failure")
	}
}

func TestOutboundServiceSendBulk(t *testing.T) {
	as4Client := &mockAS4Client{}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	invoices := []*models.Invoice{
		createValidOutboundInvoice(),
		createValidOutboundInvoice(),
		createValidOutboundInvoice(),
	}

	for _, inv := range invoices {
		inv.StatusDelivery = models.DeliveryStatusReadyToSend
		repo.Create(context.Background(), inv)
	}

	results, err := svc.SendBulk(context.Background(), invoices, "user-123")

	if err != nil {
		t.Fatalf("SendBulk() failed: %v", err)
	}

	if len(results) != len(invoices) {
		t.Errorf("SendBulk() results count = %d, want %d", len(results), len(invoices))
	}

	for i, result := range results {
		if result == nil {
			t.Errorf("SendBulk() result[%d] is nil", i)
			continue
		}
		if result.InvoiceID != invoices[i].ID {
			t.Errorf("SendBulk() result[%d] InvoiceID = %s, want %s", i, result.InvoiceID, invoices[i].ID)
		}
	}
}

func TestOutboundServiceGetTrackingInfo(t *testing.T) {
	as4Client := &mockAS4Client{}
	ublGen := &mockUBLGenerator{}
	deliverySvc := NewDeliveryServiceLite()
	repo := newOutboundMockInvoiceRepository()
	auditLog := newOutboundMockAuditLogger()

	svc := NewOutboundService(as4Client, ublGen, deliverySvc, repo, auditLog, "12345678901")

	invoice := createValidOutboundInvoice()
	invoice.TrackingIdentifier = "test-tracking-123"
	repo.Create(context.Background(), invoice)

	info := svc.GetTrackingInfo(invoice)

	if info == nil {
		t.Fatal("GetTrackingInfo() returned nil")
	}

	if info.InvoiceID != invoice.ID {
		t.Errorf("GetTrackingInfo() InvoiceID = %s, want %s", info.InvoiceID, invoice.ID)
	}

	if info.TrackingIdentifier != invoice.TrackingIdentifier {
		t.Errorf("GetTrackingInfo() TrackingIdentifier = %s, want %s", info.TrackingIdentifier, invoice.TrackingIdentifier)
	}

	if info.Status != invoice.StatusDelivery {
		t.Errorf("GetTrackingInfo() Status = %s, want %s", info.Status, invoice.StatusDelivery)
	}
}

func TestFormatParticipantID(t *testing.T) {
	oib := "12345678901"
	result := formatParticipantID(oib)
	expected := "iso6523-actorid-upis::9934:12345678901"

	if result != expected {
		t.Errorf("formatParticipantID() = %s, want %s", result, expected)
	}
}

func TestValidationErrorsToFields(t *testing.T) {
	errors := []error{
		&ErrInvoiceValidationError{field: "customer.name", message: "is required"},
		&ErrInvoiceValidationError{field: "customer.oib", message: "is required"},
	}

	fields := validationErrorsToFields(errors)

	if len(fields) != 2 {
		t.Errorf("validationErrorsToFields() returned %d fields, want 2", len(fields))
	}

	expectedFields := []string{"customer.name", "customer.oib"}
	for i, field := range fields {
		if i < len(expectedFields) && field != expectedFields[i] {
			t.Errorf("validationErrorsToFields()[%d] = %s, want %s", i, field, expectedFields[i])
		}
	}
}

// Helper test types

type ErrInvoiceValidationError struct {
	field   string
	message string
}

func (e *ErrInvoiceValidationError) Error() string {
	return e.field + ": " + e.message
}

// Helper function to create a valid outbound invoice for testing
func createValidOutboundInvoice() *models.Invoice {
	now := time.Now()
	dueDate := now.AddDate(0, 0, 30)

	return &models.Invoice{
		ID:            "inv-test-" + time.Now().Format("20060102150405"),
		TenantID:      "tenant-test-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2026-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Test Supplier d.o.o.",
			Address: models.Address{
				Street:     "Ilica 1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			OIB:  "98765432199",
			Name: "Test Customer d.o.o.",
			Address: models.Address{
				Street:     "Vukovarska 1",
				City:       "Split",
				PostalCode: "21000",
				Country:    "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Consulting Services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   1000.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   1000.00,
			NetAmount:   1000.00,
			TaxTotal:    250.00,
			GrossAmount: 1250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1000.00,
				TaxAmount:     250.00,
			},
		},
		StatusDelivery:            models.DeliveryStatusDraft,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		StatusReporting:           models.ReportingStatusNone,
		CreatedAt:                 now,
		UpdatedAt:                 now,
		CreatedBy:                 "user-123",
	}
}
