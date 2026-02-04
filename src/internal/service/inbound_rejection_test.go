package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

// Mock implementations for testing
type mockInvoiceRepositoryReject struct {
	invoices map[string]*models.Invoice
}

func (m *mockInvoiceRepositoryReject) GetByID(ctx context.Context, tenantID, id string) (*models.Invoice, error) {
	inv, ok := m.invoices[id]
	if !ok {
		return nil, &ErrInvoiceNotFound{InvoiceID: id}
	}
	return inv, nil
}

func (m *mockInvoiceRepositoryReject) Create(ctx context.Context, inv *models.Invoice) error {
	m.invoices[inv.ID] = inv
	return nil
}

func (m *mockInvoiceRepositoryReject) Update(ctx context.Context, inv *models.Invoice) error {
	m.invoices[inv.ID] = inv
	return nil
}

func (m *mockInvoiceRepositoryReject) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	return nil, nil
}

func (m *mockInvoiceRepositoryReject) Count(ctx context.Context, tenantID string, filter repo.InvoiceFilter) (int64, error) {
	return 0, nil
}

func (m *mockInvoiceRepositoryReject) GetByInvoiceNumber(ctx context.Context, tenantID string, number string) (*models.Invoice, error) {
	return nil, nil
}

func (m *mockInvoiceRepositoryReject) Delete(ctx context.Context, tenantID, invoiceID string) error {
	return nil
}

func (m *mockInvoiceRepositoryReject) ExistsByNumber(ctx context.Context, tenantID string, number string, excludeID string) (bool, error) {
	return false, nil
}

type rejectionMockRejectionRepository struct {
	rejections map[string]*models.Rejection
}

func (m *rejectionMockRejectionRepository) Create(ctx context.Context, rejection *models.Rejection) error {
	m.rejections[rejection.ID] = rejection
	return nil
}

func (m *rejectionMockRejectionRepository) GetByID(ctx context.Context, id string) (*models.Rejection, error) {
	rej, ok := m.rejections[id]
	if !ok {
		return nil, &ErrNotFound{Type: "rejection", ID: id}
	}
	return rej, nil
}

func (m *rejectionMockRejectionRepository) GetByInvoiceID(ctx context.Context, invoiceID string) (*models.Rejection, error) {
	for _, rej := range m.rejections {
		if rej.InvoiceID == invoiceID {
			return rej, nil
		}
	}
	return nil, &ErrNotFound{Type: "rejection", ID: invoiceID}
}

func (m *rejectionMockRejectionRepository) Update(ctx context.Context, rejection *models.Rejection) error {
	m.rejections[rejection.ID] = rejection
	return nil
}

func (m *rejectionMockRejectionRepository) List(ctx context.Context, filter RejectionFilter) ([]*models.Rejection, error) {
	return nil, nil
}

func (m *rejectionMockRejectionRepository) GetPendingForReporting(ctx context.Context, tenantID string, period string) ([]*models.Rejection, error) {
	return nil, nil
}

type rejectionMockInboundMessageRepository struct {
	messages map[string]*models.InboundMessage
}

func (m *rejectionMockInboundMessageRepository) Create(ctx context.Context, msg *models.InboundMessage) error {
	m.messages[msg.ID] = msg
	return nil
}

func (m *rejectionMockInboundMessageRepository) GetByID(ctx context.Context, id string) (*models.InboundMessage, error) {
	msg, ok := m.messages[id]
	if !ok {
		return nil, &ErrNotFound{Type: "inbound_message", ID: id}
	}
	return msg, nil
}

func (m *rejectionMockInboundMessageRepository) GetByMessageID(ctx context.Context, messageID string) (*models.InboundMessage, error) {
	for _, msg := range m.messages {
		if msg.MessageID == messageID {
			return msg, nil
		}
	}
	return nil, &ErrNotFound{Type: "inbound_message", ID: messageID}
}

func (m *rejectionMockInboundMessageRepository) GetByTrackingID(ctx context.Context, trackingID string) (*models.InboundMessage, error) {
	for _, msg := range m.messages {
		if msg.TrackingIdentifier == trackingID {
			return msg, nil
		}
	}
	return nil, &ErrNotFound{Type: "inbound_message", ID: trackingID}
}

func (m *rejectionMockInboundMessageRepository) Update(ctx context.Context, msg *models.InboundMessage) error {
	m.messages[msg.ID] = msg
	return nil
}

func (m *rejectionMockInboundMessageRepository) List(ctx context.Context, filter repo.InboundMessageFilter) ([]*models.InboundMessage, error) {
	return nil, nil
}

func (m *rejectionMockInboundMessageRepository) Count(ctx context.Context, filter repo.InboundMessageFilter) (int64, error) {
	return 0, nil
}

func (m *rejectionMockInboundMessageRepository) GetByTenantOIB(ctx context.Context, tenantOIB string, filter repo.InboundMessageFilter) ([]*models.InboundMessage, error) {
	return nil, nil
}

// RejectionFilter is a placeholder for the actual filter type
type RejectionFilter struct{}

// TestRejectInvoice_Success tests successful invoice rejection
func TestRejectInvoice_Success(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Create test invoice
	invoice := &models.Invoice{
		ID:               "inv_test_001",
		TenantID:         "tenant_123",
		Direction:        models.InvoiceDirectionInbound,
		InvoiceNumber:    "INV-2024-001",
		IssueDate:        now,
		Currency:         "EUR",
		StatusDelivery:   models.DeliveryStatusReceived,
		StatusReporting:  models.ReportingStatusNone,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name:  "Test Supplier d.o.o.",
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name:  "Our Company d.o.o.",
		},
		TrackingIdentifier: "track_123",
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	// Create test inbound message
	inboundMsg := &models.InboundMessage{
		ID:                "inb_test_001",
		MessageID:         "msg_test_001",
		TrackingIdentifier: "track_123",
		OriginalSender:    "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:    "iso6523-actorid-upis::9934:98765432109",
		SenderOIB:         "12345678901",
		RecipientOIB:      "98765432109",
		Status:            models.InboundStatusCompleted,
		InvoiceID:         "inv_test_001",
		ConversationID:    "conv_123",
		ReceivedAt:        now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Setup mocks
	invoiceRepo := &mockInvoiceRepositoryReject{
		invoices: map[string]*models.Invoice{
			invoice.ID: invoice,
		},
	}
	rejectionRepo := &rejectionMockRejectionRepository{
		rejections: make(map[string]*models.Rejection),
	}
	inboundRepo := &rejectionMockInboundMessageRepository{
		messages: map[string]*models.InboundMessage{
			inboundMsg.ID: inboundMsg,
		},
	}
	auditLogger := &mockAuditLogger{}

	// Create service (without AS4 client for this test)
	service := &InboundService{
		invoiceRepo:   invoiceRepo,
		rejectionRepo: rejectionRepo,
		inboundRepo:   inboundRepo,
		auditLogger:   auditLogger,
		ublGenerator:  nil, // Will use NewResponseGenerator in NewInboundService
		ourOIBs:       []string{"98765432109"},
		ourOIB:        "98765432109",
	}

	// Test rejection
	result, err := service.RejectInvoice(ctx, "tenant_123", invoice.ID, models.RejectionReasonUnrecognizedInvoice, "Never ordered this", "user_123")

	if err != nil {
		t.Fatalf("RejectInvoice failed: %v", err)
	}

	if !result.Success {
		t.Errorf("Expected success, got error: %s", result.Error)
	}

	if result.RejectionID == "" {
		t.Error("Expected rejection ID to be set")
	}

	if result.InvoiceID != invoice.ID {
		t.Errorf("Expected invoice ID %s, got %s", invoice.ID, result.InvoiceID)
	}

	// Verify invoice status was updated
	updatedInvoice, _ := invoiceRepo.GetByID(ctx, "tenant_123", invoice.ID)
	if updatedInvoice.StatusDelivery != models.DeliveryStatusRejected {
		t.Errorf("Expected status rejected, got %s", updatedInvoice.StatusDelivery)
	}

	// Verify rejection was created
	rejection, err := rejectionRepo.GetByInvoiceID(ctx, invoice.ID)
	if err != nil {
		t.Fatalf("Failed to get rejection: %v", err)
	}

	if rejection.Reason != models.RejectionReasonUnrecognizedInvoice {
		t.Errorf("Expected reason %s, got %s", models.RejectionReasonUnrecognizedInvoice, rejection.Reason)
	}

	if rejection.Notes != "Never ordered this" {
		t.Errorf("Expected notes 'Never ordered this', got '%s'", rejection.Notes)
	}

	if rejection.RejectedBy != "user_123" {
		t.Errorf("Expected rejected by 'user_123', got '%s'", rejection.RejectedBy)
	}

	if rejection.OriginalMessageID != inboundMsg.MessageID {
		t.Errorf("Expected original message ID %s, got %s", inboundMsg.MessageID, rejection.OriginalMessageID)
	}

	if rejection.ResponseMessageID == "" {
		t.Error("Expected response message ID to be set")
	}

	if rejection.ResponseTrackingIdentifier == "" {
		t.Error("Expected response tracking identifier to be set")
	}

	if rejection.ResponseHash == "" {
		t.Error("Expected response hash to be set")
	}

	if rejection.ResponseHashAlgo != "SHA-256" {
		t.Errorf("Expected response hash algo SHA-256, got %s", rejection.ResponseHashAlgo)
	}

	// Verify reporting status was updated
	if updatedInvoice.StatusReporting != models.ReportingStatusQueuedRejection {
		t.Errorf("Expected reporting status queued_rejection, got %s", updatedInvoice.StatusReporting)
	}
}

// TestRejectInvoice_InvalidReason tests rejection with invalid reason
func TestRejectInvoice_InvalidReason(t *testing.T) {
	ctx := context.Background()

	service := &InboundService{}

	// Test with invalid reason
	result, err := service.RejectInvoice(ctx, "tenant_123", "inv_001", "INVALID_REASON", "test", "user_123")

	if err == nil {
		t.Error("Expected error for invalid reason, got nil")
	}

	if result.Success {
		t.Error("Expected failure for invalid reason")
	}
}

// TestRejectInvoice_RequiresNotes tests that certain reasons require notes
func TestRejectInvoice_RequiresNotes(t *testing.T) {
	ctx := context.Background()

	service := &InboundService{}

	// Test with reason that requires notes but no notes provided
	result, err := service.RejectInvoice(ctx, "tenant_123", "inv_001", models.RejectionReasonOther, "", "user_123")

	if err == nil {
		t.Error("Expected error for missing notes, got nil")
	}

	if result.Success {
		t.Error("Expected failure for missing notes")
	}
}

// TestRejectInvoice_NotInbound tests that only inbound invoices can be rejected
func TestRejectInvoice_NotInbound(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Create outbound invoice
	invoice := &models.Invoice{
		ID:             "inv_test_002",
		TenantID:       "tenant_123",
		Direction:      models.InvoiceDirectionOutbound,
		InvoiceNumber:  "INV-2024-002",
		IssueDate:      now,
		Currency:       "EUR",
		StatusDelivery: models.DeliveryStatusDraft,
		Supplier: models.Party{
			OIB: "98765432109",
			Name: "Our Company d.o.o.",
		},
		Customer: models.Party{
			OIB: "12345678901",
			Name: "Test Customer d.o.o.",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	invoiceRepo := &mockInvoiceRepositoryReject{
		invoices: map[string]*models.Invoice{
			invoice.ID: invoice,
		},
	}
	rejectionRepo := &rejectionMockRejectionRepository{
		rejections: make(map[string]*models.Rejection),
	}

	service := &InboundService{
		invoiceRepo:   invoiceRepo,
		rejectionRepo: rejectionRepo,
		ourOIBs:       []string{"98765432109"},
	}

	result, err := service.RejectInvoice(ctx, "tenant_123", invoice.ID, models.RejectionReasonUnrecognizedInvoice, "test", "user_123")

	if err == nil {
		t.Error("Expected error for outbound invoice, got nil")
	}

	var notRejectableErr *errors.ErrInvoiceNotRejectable
	if err != nil && !isRejectionNotRejectable(err) {
		t.Errorf("Expected ErrInvoiceNotRejectable, got %T", err)
	}

	if result.Success {
		t.Error("Expected failure for outbound invoice")
	}
}

func isRejectionNotRejectable(err error) bool {
	_, ok := err.(*errors.ErrInvoiceNotRejectable)
	return ok
}

// TestRejectInvoice_InvalidStatus tests that invoice must be in received/processing status
func TestRejectInvoice_InvalidStatus(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Create invoice already accepted
	invoice := &models.Invoice{
		ID:               "inv_test_003",
		TenantID:         "tenant_123",
		Direction:        models.InvoiceDirectionInbound,
		InvoiceNumber:    "INV-2024-003",
		IssueDate:        now,
		Currency:         "EUR",
		StatusDelivery:   models.DeliveryStatusAccepted,
		StatusReporting:  models.ReportingStatusNone,
		Supplier: models.Party{
			OIB: "12345678901",
			Name: "Test Supplier d.o.o.",
		},
		Customer: models.Party{
			OIB: "98765432109",
			Name: "Our Company d.o.o.",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	invoiceRepo := &mockInvoiceRepositoryReject{
		invoices: map[string]*models.Invoice{
			invoice.ID: invoice,
		},
	}
	rejectionRepo := &rejectionMockRejectionRepository{
		rejections: make(map[string]*models.Rejection),
	}

	service := &InboundService{
		invoiceRepo:   invoiceRepo,
		rejectionRepo: rejectionRepo,
		ourOIBs:       []string{"98765432109"},
	}

	result, err := service.RejectInvoice(ctx, "tenant_123", invoice.ID, models.RejectionReasonUnrecognizedInvoice, "test", "user_123")

	if err == nil {
		t.Error("Expected error for already accepted invoice, got nil")
	}

	var notRejectableErr *errors.ErrInvoiceNotRejectable
	if err != nil && !isRejectionNotRejectable(err) {
		t.Errorf("Expected ErrInvoiceNotRejectable, got %T", err)
	}

	if result.Success {
		t.Error("Expected failure for already accepted invoice")
	}
}

// TestRejectInvoice_DuplicateRejection tests that duplicate rejections are prevented
func TestRejectInvoice_DuplicateRejection(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Create test invoice
	invoice := &models.Invoice{
		ID:               "inv_test_004",
		TenantID:         "tenant_123",
		Direction:        models.InvoiceDirectionInbound,
		InvoiceNumber:    "INV-2024-004",
		IssueDate:        now,
		Currency:         "EUR",
		StatusDelivery:   models.DeliveryStatusReceived,
		StatusReporting:  models.ReportingStatusNone,
		Supplier: models.Party{
			OIB: "12345678901",
			Name: "Test Supplier d.o.o.",
		},
		Customer: models.Party{
			OIB: "98765432109",
			Name: "Our Company d.o.o.",
		},
		TrackingIdentifier: "track_456",
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	// Create existing rejection
	existingRejection := &models.Rejection{
		ID:               "rej_existing",
		TenantID:         "tenant_123",
		InvoiceID:        invoice.ID,
		Reason:           models.RejectionReasonDuplicate,
		Notes:            "Already rejected",
		ResponseSent:     false,
		QueuedForReporting: false,
		RejectedBy:       "user_123",
		RejectedAt:       now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	invoiceRepo := &mockInvoiceRepositoryReject{
		invoices: map[string]*models.Invoice{
			invoice.ID: invoice,
		},
	}
	rejectionRepo := &rejectionMockRejectionRepository{
		rejections: map[string]*models.Rejection{
			existingRejection.ID: existingRejection,
		},
	}
	auditLogger := &mockAuditLogger{}

	service := &InboundService{
		invoiceRepo:   invoiceRepo,
		rejectionRepo: rejectionRepo,
		auditLogger:   auditLogger,
		ourOIBs:       []string{"98765432109"},
	}

	// Mock the GetByInvoiceID to return existing rejection
	// We need to update our mock to handle this case
	// For this test, we'll use a special mock

	result, err := service.RejectInvoice(ctx, "tenant_123", invoice.ID, models.RejectionReasonDuplicate, "Duplicate invoice", "user_456")

	if err == nil {
		t.Error("Expected error for duplicate rejection, got nil")
	}

	var duplicateErr *errors.ErrRejectionAlreadyExists
	if err != nil && !isDuplicateRejection(err) {
		t.Errorf("Expected ErrRejectionAlreadyExists, got %T", err)
	}

	if result.Success {
		t.Error("Expected failure for duplicate rejection")
	}
}

func isDuplicateRejection(err error) bool {
	_, ok := err.(*errors.ErrRejectionAlreadyExists)
	return ok
}

// TestAcceptInvoice_Success tests successful invoice acceptance
func TestAcceptInvoice_Success(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Create test invoice
	invoice := &models.Invoice{
		ID:               "inv_test_005",
		TenantID:         "tenant_123",
		Direction:        models.InvoiceDirectionInbound,
		InvoiceNumber:    "INV-2024-005",
		IssueDate:        now,
		Currency:         "EUR",
		StatusDelivery:   models.DeliveryStatusReceived,
		Supplier: models.Party{
			OIB: "12345678901",
			Name: "Test Supplier d.o.o.",
		},
		Customer: models.Party{
			OIB: "98765432109",
			Name: "Our Company d.o.o.",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	invoiceRepo := &mockInvoiceRepositoryReject{
		invoices: map[string]*models.Invoice{
			invoice.ID: invoice,
		},
	}
	auditLogger := &mockAuditLogger{}

	service := &InboundService{
		invoiceRepo: invoiceRepo,
		auditLogger: auditLogger,
	}

	// Test acceptance
	err := service.AcceptInvoice(ctx, "tenant_123", invoice.ID, "user_123")

	if err != nil {
		t.Fatalf("AcceptInvoice failed: %v", err)
	}

	// Verify invoice status was updated
	updatedInvoice, _ := invoiceRepo.GetByID(ctx, "tenant_123", invoice.ID)
	if updatedInvoice.StatusDelivery != models.DeliveryStatusAccepted {
		t.Errorf("Expected status accepted, got %s", updatedInvoice.StatusDelivery)
	}
}

// TestAcceptInvoice_OutboundFails tests that outbound invoices cannot be accepted
func TestAcceptInvoice_OutboundFails(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Create outbound invoice
	invoice := &models.Invoice{
		ID:             "inv_test_006",
		TenantID:       "tenant_123",
		Direction:      models.InvoiceDirectionOutbound,
		InvoiceNumber:  "INV-2024-006",
		IssueDate:      now,
		Currency:       "EUR",
		StatusDelivery: models.DeliveryStatusDraft,
		Supplier: models.Party{
			OIB: "98765432109",
			Name: "Our Company d.o.o.",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	invoiceRepo := &mockInvoiceRepositoryReject{
		invoices: map[string]*models.Invoice{
			invoice.ID: invoice,
		},
	}

	service := &InboundService{
		invoiceRepo: invoiceRepo,
	}

	err := service.AcceptInvoice(ctx, "tenant_123", invoice.ID, "user_123")

	if err == nil {
		t.Error("Expected error for outbound invoice, got nil")
	}
}

// TestValidateRejectionReasons tests the rejection reason validation
func TestValidateRejectionReasons(t *testing.T) {
	tests := []struct {
		name        string
		reason      models.RejectionReason
		notes       string
		expectError bool
	}{
		{
			name:        "Valid reason without notes",
			reason:      models.RejectionReasonGoodsNotReceived,
			notes:       "",
			expectError: false,
		},
		{
			name:        "Valid reason with notes",
			reason:      models.RejectionReasonUnrecognizedInvoice,
			notes:       "Never ordered this",
			expectError: false,
		},
		{
			name:        "Other reason requires notes",
			reason:      models.RejectionReasonOther,
			notes:       "",
			expectError: true,
		},
		{
			name:        "Other reason with notes",
			reason:      models.RejectionReasonOther,
			notes:       "Custom explanation",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := models.ValidateRejection(tt.reason, tt.notes)
			if tt.expectError && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}
		})
	}
}

// TestRejectionReasonDescription tests the rejection reason descriptions
func TestRejectionReasonDescription(t *testing.T) {
	tests := []struct {
		reason              models.RejectionReason
		expectedDescription string
	}{
		{
			reason:              models.RejectionReasonUnrecognizedInvoice,
			expectedDescription: "Invoice is not recognized - no corresponding order or agreement",
		},
		{
			reason:              models.RejectionReasonGoodsNotReceived,
			expectedDescription: "Goods or services have not been received",
		},
		{
			reason:              models.RejectionReasonDuplicate,
			expectedDescription: "This is a duplicate of a previously received invoice",
		},
		{
			reason:              models.RejectionReasonWrongQuantity,
			expectedDescription: "Quantity or amount billed is incorrect",
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.reason), func(t *testing.T) {
			desc := tt.reason.Description()
			if desc != tt.expectedDescription {
				t.Errorf("Expected description '%s', got '%s'", tt.expectedDescription, desc)
			}
		})
	}
}

// TestRejectionReasonResponseCode tests the UNCL 4343 response codes
func TestRejectionReasonResponseCode(t *testing.T) {
	tests := []struct {
		reason            models.RejectionReason
		expectedCode      string
	}{
		{
			reason:            models.RejectionReasonUnrecognizedInvoice,
			expectedCode:      "RE",
		},
		{
			reason:            models.RejectionReasonWrongQuantity,
			expectedCode:      "AM",
		},
		{
			reason:            models.RejectionReasonMissingDocuments,
			expectedCode:      "AQ",
		},
		{
			reason:            models.RejectionReasonOther,
			expectedCode:      "RE",
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.reason), func(t *testing.T) {
			code := tt.reason.ResponseCode()
			if code != tt.expectedCode {
				t.Errorf("Expected response code '%s', got '%s'", tt.expectedCode, code)
			}
		})
	}
}

// TestRejectionReasonRequiresText tests which reasons require additional text
func TestRejectionReasonRequiresText(t *testing.T) {
	tests := []struct {
		reason        models.RejectionReason
		expectedNeed  bool
	}{
		{
			reason:        models.RejectionReasonUnrecognizedInvoice,
			expectedNeed:  true,
		},
		{
			reason:        models.RejectionReasonOther,
			expectedNeed:  true,
		},
		{
			reason:        models.RejectionReasonGoodsNotReceived,
			expectedNeed:  false,
		},
		{
			reason:        models.RejectionReasonDuplicate,
			expectedNeed:  false,
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.reason), func(t *testing.T) {
			needsText := tt.reason.RequiresText()
			if needsText != tt.expectedNeed {
				t.Errorf("Reason %s: expected needsText=%v, got %v", tt.reason, tt.expectedNeed, needsText)
			}
		})
	}
}

// mockAuditLogger is a simple mock for testing
