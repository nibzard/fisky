package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
)

// mockInboundMessageRepository is a mock implementation of InboundMessageRepository
type mockInboundMessageRepository struct {
	messages map[string]*models.InboundMessage
}

func newMockInboundMessageRepository() *mockInboundMessageRepository {
	return &mockInboundMessageRepository{
		messages: make(map[string]*models.InboundMessage),
	}
}

func (m *mockInboundMessageRepository) Create(ctx context.Context, msg *models.InboundMessage) error {
	m.messages[msg.ID] = msg
	return nil
}

func (m *mockInboundMessageRepository) GetByID(ctx context.Context, id string) (*models.InboundMessage, error) {
	return m.messages[id], nil
}

func (m *mockInboundMessageRepository) GetByMessageID(ctx context.Context, messageID string) (*models.InboundMessage, error) {
	for _, msg := range m.messages {
		if msg.MessageID == messageID {
			return msg, nil
		}
	}
	return nil, nil
}

func (m *mockInboundMessageRepository) GetByTrackingID(ctx context.Context, trackingID string) (*models.InboundMessage, error) {
	for _, msg := range m.messages {
		if msg.TrackingIdentifier == trackingID {
			return msg, nil
		}
	}
	return nil, nil
}

func (m *mockInboundMessageRepository) Update(ctx context.Context, msg *models.InboundMessage) error {
	m.messages[msg.ID] = msg
	return nil
}

func (m *mockInboundMessageRepository) List(ctx context.Context, filter repo.InboundMessageFilter) ([]*models.InboundMessage, error) {
	result := make([]*models.InboundMessage, 0, len(m.messages))
	for _, msg := range m.messages {
		result = append(result, msg)
	}
	return result, nil
}

func (m *mockInboundMessageRepository) Count(ctx context.Context, filter repo.InboundMessageFilter) (int64, error) {
	return int64(len(m.messages)), nil
}

func (m *mockInboundMessageRepository) GetByTenantOIB(ctx context.Context, tenantOIB string, filter repo.InboundMessageFilter) ([]*models.InboundMessage, error) {
	result := make([]*models.InboundMessage, 0)
	for _, msg := range m.messages {
		if msg.RecipientOIB == tenantOIB {
			result = append(result, msg)
		}
	}
	return result, nil
}

// mockInboundStorage is a mock implementation of InboundStorage
type mockInboundStorage struct {
	data map[string][]byte
}

func newMockInboundStorage() *mockInboundStorage {
	return &mockInboundStorage{
		data: make(map[string][]byte),
	}
}

func (m *mockInboundStorage) StoreRawMessage(ctx context.Context, messageID string, data []byte) (location string, hash string, err error) {
	location = "raw://" + messageID
	m.data[location] = data
	return location, "sha256:" + messageID, nil
}

func (m *mockInboundStorage) StorePayload(ctx context.Context, messageID string, data []byte) (location string, hash string, err error) {
	location = "payload://" + messageID
	m.data[location] = data
	return location, "sha256:" + messageID, nil
}

func (m *mockInboundStorage) StoreReceipt(ctx context.Context, messageID string, data []byte) (location string, hash string, err error) {
	location = "receipt://" + messageID
	m.data[location] = data
	return location, "sha256:" + messageID, nil
}

func (m *mockInboundStorage) GetRawMessage(ctx context.Context, location string) ([]byte, error) {
	return m.data[location], nil
}

func (m *mockInboundStorage) GetPayload(ctx context.Context, location string) ([]byte, error) {
	return m.data[location], nil
}

func (m *mockInboundStorage) GetReceipt(ctx context.Context, location string) ([]byte, error) {
	return m.data[location], nil
}

func (m *mockInboundStorage) Delete(ctx context.Context, messageID string) error {
	delete(m.data, "raw://"+messageID)
	delete(m.data, "payload://"+messageID)
	delete(m.data, "receipt://"+messageID)
	return nil
}

// mockInvoiceRepository is a mock implementation of InvoiceRepository
type mockInvoiceRepository struct {
	invoices map[string]*models.Invoice
}

func newMockInvoiceRepository() *mockInvoiceRepository {
	return &mockInvoiceRepository{
		invoices: make(map[string]*models.Invoice),
	}
}

func (m *mockInvoiceRepository) Create(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockInvoiceRepository) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	return m.invoices[invoiceID], nil
}

func (m *mockInvoiceRepository) GetByInvoiceNumber(ctx context.Context, tenantID, invoiceNumber string) (*models.Invoice, error) {
	for _, inv := range m.invoices {
		if inv.InvoiceNumber == invoiceNumber {
			return inv, nil
		}
	}
	return nil, nil
}

func (m *mockInvoiceRepository) Update(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *mockInvoiceRepository) Delete(ctx context.Context, tenantID, invoiceID string) error {
	delete(m.invoices, invoiceID)
	return nil
}

func (m *mockInvoiceRepository) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	result := make([]*models.Invoice, 0, len(m.invoices))
	for _, inv := range m.invoices {
		result = append(result, inv)
	}
	return result, nil
}

func (m *mockInvoiceRepository) Count(ctx context.Context, tenantID string, filter repo.InvoiceFilter) (int64, error) {
	return int64(len(m.invoices)), nil
}

func (m *mockInvoiceRepository) ExistsByNumber(ctx context.Context, tenantID, invoiceNumber string, excludeID string) (bool, error) {
	for _, inv := range m.invoices {
		if inv.InvoiceNumber == invoiceNumber && inv.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

// mockAuditLogger is a mock implementation of AuditLogger
type mockAuditLogger struct {
	logs []*models.AuditLog
}

func newMockAuditLogger() *mockAuditLogger {
	return &mockAuditLogger{
		logs: make([]*models.AuditLog, 0),
	}
}

func (m *mockAuditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	m.logs = append(m.logs, entry)
	return nil
}

func (m *mockAuditLogger) Query(ctx context.Context, tenantID string, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	return m.logs, nil
}

// TestInboundService_ReceiveValidMessage tests receiving a valid AS4 message
func TestInboundService_ReceiveValidMessage(t *testing.T) {
	// Setup
	inboundRepo := newMockInboundMessageRepository()
	inboundStorage := newMockInboundStorage()
	invoiceRepo := newMockInvoiceRepository()
	auditLogger := newMockAuditLogger()

	service := NewInboundService(
		inboundRepo,
		inboundStorage,
		invoiceRepo,
		auditLogger,
		[]string{"12345678901"}, // Our OIB
	)

	// Create a sample AS4 message with UBL invoice payload
	as4Message := createSampleAS4Message("msg-001", "iso6523-actorid-upis::9934:99999999999", "iso6523-actorid-upis::9934:12345678901")

	// Execute
	ctx := context.Background()
	result, err := service.ReceiveAS4Message(ctx, as4Message)

	// Assert
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !result.Success {
		t.Errorf("Expected success=true, got: %v", result.Success)
	}

	if result.MessageID != "msg-001" {
		t.Errorf("Expected MessageID=msg-001, got: %s", result.MessageID)
	}

	if result.Status != models.InboundStatusCompleted {
		t.Errorf("Expected status=%s, got: %s", models.InboundStatusCompleted, result.Status)
	}

	if result.InvoiceID == "" {
		t.Error("Expected InvoiceID to be set")
	}

	if len(result.Receipt) == 0 {
		t.Error("Expected receipt to be generated")
	}

	// Verify inbound message was stored
	if len(inboundRepo.messages) == 0 {
		t.Error("Expected inbound message to be stored")
	}

	// Verify invoice was created
	if len(invoiceRepo.invoices) == 0 {
		t.Error("Expected invoice to be created")
	}

	// Verify audit log was written
	if len(auditLogger.logs) == 0 {
		t.Error("Expected audit log entry")
	}
}

// TestInboundService_DuplicateMessage tests idempotency with duplicate message ID
func TestInboundService_DuplicateMessage(t *testing.T) {
	// Setup
	inboundRepo := newMockInboundMessageRepository()
	inboundStorage := newMockInboundStorage()
	invoiceRepo := newMockInvoiceRepository()
	auditLogger := newMockAuditLogger()

	service := NewInboundService(
		inboundRepo,
		inboundStorage,
		invoiceRepo,
		auditLogger,
		[]string{"12345678901"},
	)

	// Create sample message
	as4Message := createSampleAS4Message("msg-duplicate", "iso6523-actorid-upis::9934:99999999999", "iso6523-actorid-upis::9934:12345678901")

	// Execute twice
	ctx := context.Background()
	result1, err1 := service.ReceiveAS4Message(ctx, as4Message)
	result2, err2 := service.ReceiveAS4Message(ctx, as4Message)

	// Assert first message
	if err1 != nil {
		t.Fatalf("First message: Expected no error, got: %v", err1)
	}
	if !result1.Success {
		t.Errorf("First message: Expected success=true")
	}

	// Assert second message (duplicate)
	if err2 != nil {
		t.Fatalf("Second message: Expected no error, got: %v", err2)
	}
	if !result2.Success {
		t.Errorf("Second message: Expected success=true (idempotent)")
	}

	// Should have only one invoice despite two receives
	if len(invoiceRepo.invoices) != 1 {
		t.Errorf("Expected 1 invoice, got: %d", len(invoiceRepo.invoices))
	}
}

// TestInboundService_WrongRecipient tests rejecting messages not for us
func TestInboundService_WrongRecipient(t *testing.T) {
	// Setup
	inboundRepo := newMockInboundMessageRepository()
	inboundStorage := newMockInboundStorage()
	invoiceRepo := newMockInvoiceRepository()
	auditLogger := newMockAuditLogger()

	service := NewInboundService(
		inboundRepo,
		inboundStorage,
		invoiceRepo,
		auditLogger,
		[]string{"12345678901"},
	)

	// Create message for different recipient
	as4Message := createSampleAS4Message("msg-wrong", "iso6523-actorid-upis::9934:99999999999", "iso6523-actorid-upis::9934:99999999988")

	// Execute
	ctx := context.Background()
	result, err := service.ReceiveAS4Message(ctx, as4Message)

	// Assert - should fail but not return error (graceful rejection)
	if !result.Success {
		// Expected
	} else {
		t.Error("Expected success=false for wrong recipient")
	}

	if result.Status != models.InboundStatusFailed {
		t.Errorf("Expected status=%s, got: %s", models.InboundStatusFailed, result.Status)
	}

	// No invoice should be created
	if len(invoiceRepo.invoices) != 0 {
		t.Error("Expected no invoice to be created for wrong recipient")
	}
}

// TestInboundService_InboundStatusTransitions tests inbound status transitions
func TestInboundService_InboundStatusTransitions(t *testing.T) {
	tests := []struct {
		name     string
		from     models.InboundStatus
		to       models.InboundStatus
		expected bool
	}{
		{"Received to Validated", models.InboundStatusReceived, models.InboundStatusValidated, true},
		{"Received to Processing", models.InboundStatusReceived, models.InboundStatusProcessing, false},
		{"Validated to Processing", models.InboundStatusValidated, models.InboundStatusProcessing, true},
		{"Processing to Completed", models.InboundStatusProcessing, models.InboundStatusCompleted, true},
		{"Completed to Processing", models.InboundStatusCompleted, models.InboundStatusProcessing, false},
		{"Quarantined to Processing", models.InboundStatusQuarantined, models.InboundStatusProcessing, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.CanTransitionInbound(tt.from, tt.to)
			if result != tt.expected {
				t.Errorf("CanTransitionInbound(%s, %s) = %v, expected %v", tt.from, tt.to, result, tt.expected)
			}
		})
	}
}

// TestInboundService_InboundMessageHelpers tests InboundMessage helper methods
func TestInboundService_InboundMessageHelpers(t *testing.T) {
	msg := &models.InboundMessage{
		OriginalSender:  "iso6523-actorid-upis::9934:99999999999",
		FinalRecipient:  "iso6523-actorid-upis::9934:12345678901",
		Status:          models.InboundStatusCompleted,
		SenderOIB:       "99999999999",
		RecipientOIB:    "12345678901",
	}

	// Test GetSenderOIB
	if msg.GetSenderOIB() != "99999999999" {
		t.Errorf("GetSenderOIB() = %s, expected 99999999999", msg.GetSenderOIB())
	}

	// Test GetRecipientOIB
	if msg.GetRecipientOIB() != "12345678901" {
		t.Errorf("GetRecipientOIB() = %s, expected 12345678901", msg.GetRecipientOIB())
	}

	// Test IsCompleted
	if !msg.IsCompleted() {
		t.Error("IsCompleted() = false, expected true")
	}

	// Test IsFailed
	if msg.IsFailed() {
		t.Error("IsFailed() = true, expected false")
	}

	// Test IsQuarantined
	if msg.IsQuarantined() {
		t.Error("IsQuarantined() = true, expected false")
	}

	// Test transition
	err := msg.TransitionInboundStatus(models.InboundStatusFailed)
	if err == nil {
		t.Error("Expected error for invalid transition, got nil")
	}

	msg.Status = models.InboundStatusReceived
	err = msg.TransitionInboundStatus(models.InboundStatusValidated)
	if err != nil {
		t.Errorf("Expected no error for valid transition, got: %v", err)
	}
	if msg.Status != models.InboundStatusValidated {
		t.Errorf("Status = %s, expected %s", msg.Status, models.InboundStatusValidated)
	}
}

// createSampleAS4Message creates a sample AS4 message for testing
func createSampleAS4Message(messageID, sender, recipient string) []byte {
	return []byte(`Content-Type: multipart/related; boundary="boundary123"; type="application/soap+xml"

--boundary123
Content-Type: application/soap+xml; charset=utf-8

<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Header>
    <eb:Messaging xmlns:eb="http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/">
      <eb:UserMessage>
        <eb:MessageInfo>
          <eb:Timestamp>` + time.Now().Format(time.RFC3339Nano) + `</eb:Timestamp>
          <eb:MessageId>` + messageID + `</eb:MessageId>
        </eb:MessageInfo>
        <eb:PartyInfo>
          <eb:From>
            <eb:PartyId type="iso6523-actorid-upis">` + extractOIB(sender) + `</eb:PartyId>
            <eb:Role>http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/sender</eb:Role>
          </eb:From>
          <eb:To>
            <eb:PartyId type="iso6523-actorid-upis">` + extractOIB(recipient) + `</eb:PartyId>
            <eb:Role>http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/recipient</eb:Role>
          </eb:To>
        </eb:PartyInfo>
        <eb:CollaborationInfo>
          <eb:AgreementRef>urn:fisky:eracun:agreement</eb:AgreementRef>
          <eb:Service>urn:fisky:eracun:service</eb:Service>
          <eb:Action>Croatia_eRačun</eb:Action>
        </eb:CollaborationInfo>
        <eb:MessageProperties>
          <eb:Property name="originalSender">` + sender + `</eb:Property>
          <eb:Property name="finalRecipient">` + recipient + `</eb:Property>
          <eb:Property name="trackingIdentifier">` + recipient + `-` + time.Now().Format("20060102150405") + `-abc123</eb:Property>
        </eb:MessageProperties>
        <eb:PayloadInfo>
          <eb:PartInfo>
            <eb:PartProperties>
              <eb:Property name="MimeType">application/xml</eb:Property>
            </eb:PartProperties>
          </eb:PartInfo>
        </eb:PayloadInfo>
      </eb:UserMessage>
    </eb:Messaging>
  </soap:Header>
  <soap:Body/>
</soap:Envelope>
--boundary123
Content-Type: application/xml
Content-ID: <payload>

<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-2024-001</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:DueDate>2024-02-15</cbc:DueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Test Supplier d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cbc:StreetName>Ilica 1</cbc:StreetName>
        <cbc:CityName>Zagreb</cbc:CityName>
        <cbc:PostalZone>10000</cbc:PostalZone>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Test Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cbc:StreetName>Vlaška 1</cbc:StreetName>
        <cbc:CityName>Zagreb</cbc:CityName>
        <cbc:PostalZone>10000</cbc:PostalZone>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:PaymentMeans>
    <cbc:PaymentMeansCode>30</cbc:PaymentMeansCode>
    <cac:PayeeFinancialAccount>
      <cbc:ID>HR1723400009111111111</cbc:ID>
    </cac:PayeeFinancialAccount>
  </cac:PaymentMeans>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">100.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:TaxCategory>
    </cac:TaxSubtotal>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">100.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">125.00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">125.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Test Service</cbc:Description>
      <cbc:Name>Test Service</cbc:Name>
      <cac:ClassifiedTaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>
--boundary123--
`)
}

func extractOIB(identifier string) string {
	parts := splitString(identifier, "::")
	if len(parts) >= 2 {
		oibParts := splitString(parts[1], ":")
		if len(oibParts) >= 2 {
			return oibParts[1]
		}
	}
	return identifier
}

func splitString(s, sep string) []string {
	if s == "" {
		return []string{}
	}

	var parts []string
	start := 0

	for {
		idx := indexOfStringHelper(s, sep, start)
		if idx == -1 {
			parts = append(parts, s[start:])
			break
		}
		parts = append(parts, s[idx:idx+len(sep)])
		start = idx + len(sep)
	}

	return parts
}

func indexOfStringHelper(s, substr string, start int) int {
	if start >= len(s) {
		return -1
	}

	for i := start; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}

	return -1
}
