package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/as4"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/ubl"
)

// InboundService handles AS4 inbound message processing.
// It validates, parses, and persists inbound eRačun messages.
type InboundService struct {
	inboundRepo    repo.InboundMessageRepository
	inboundStorage repo.InboundStorage
	invoiceRepo    repo.InvoiceRepository
	rejectionRepo  repo.RejectionRepository
	auditLogger    AuditLogger
	as4Client      *as4.Client
	ublGenerator   *ubl.ResponseGenerator
	ourOIBs        []string // List of our OIBs to identify messages for us
	ourOIB         string   // Our primary OIB for signing
	rbacService    *RBACService
}

// NewInboundService creates a new inbound service
func NewInboundService(
	inboundRepo repo.InboundMessageRepository,
	inboundStorage repo.InboundStorage,
	invoiceRepo repo.InvoiceRepository,
	rejectionRepo repo.RejectionRepository,
	auditLogger AuditLogger,
	as4Client *as4.Client,
	ourOIBs []string,
	ourOIB string,
	rbacService *RBACService,
) *InboundService {
	return &InboundService{
		inboundRepo:    inboundRepo,
		inboundStorage: inboundStorage,
		invoiceRepo:    invoiceRepo,
		rejectionRepo:  rejectionRepo,
		auditLogger:    auditLogger,
		as4Client:      as4Client,
		ublGenerator:   ubl.NewResponseGenerator(),
		ourOIBs:        ourOIBs,
		ourOIB:         ourOIB,
		rbacService:    rbacService,
	}
}

// NewInboundServiceLite creates a minimal inbound service for testing
func NewInboundServiceLite() *InboundService {
	return &InboundService{}
}

// ReceiveResult contains the result of receiving an AS4 message
type ReceiveResult struct {
	// Success indicates if the message was accepted
	Success bool

	// MessageID is the AS4 message ID
	MessageID string

	// Status is the processing status
	Status models.InboundStatus

	// InvoiceID is the created invoice record (if any)
	InvoiceID string

	// Error contains any error message
	Error string

	// Receipt is the AS4 receipt to return
	Receipt []byte

	// Timestamp is when the message was received
	Timestamp time.Time
}

// ReceiveAS4Message receives and processes an inbound AS4 message.
// It performs the following steps:
// 1. Validates the AS4 message structure
// 2. Extracts metadata (originalSender, finalRecipient, trackingIdentifier)
// 3. Persists the raw AS4 message and extracted payload
// 4. Determines the target tenant by recipient OIB
// 5. Parses the UBL invoice into the canonical model
// 6. Creates an inbound invoice record
// 7. Returns an AS4 receipt
func (s *InboundService) ReceiveAS4Message(ctx context.Context, as4Body []byte) (*ReceiveResult, error) {
	result := &ReceiveResult{
		Timestamp: time.Now(),
	}

	// Parse the AS4 message
	parsed, err := s.parseAS4Message(as4Body)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("failed to parse AS4 message: %v", err)
		result.Status = models.InboundStatusFailed
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, err)
		return result, fmt.Errorf("failed to parse AS4 message: %w", err)
	}

	result.MessageID = parsed.MessageID

	// Check if this message is for us (we are the recipient)
	if !s.isRecipientUs(parsed.FinalRecipient) {
		result.Success = false
		result.Error = fmt.Sprintf("message not intended for this access point")
		result.Status = models.InboundStatusFailed
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, fmt.Errorf("recipient mismatch"))
		return result, fmt.Errorf("message not intended for this access point")
	}

	// Check for duplicate message ID
	existing, err := s.inboundRepo.GetByMessageID(ctx, parsed.MessageID)
	if err == nil && existing != nil {
		// Duplicate message - return success receipt (idempotent)
		result.Success = true
		result.Status = existing.Status
		result.InvoiceID = existing.InvoiceID
		result.Receipt = s.generateSuccessReceipt(parsed.MessageID)
		return result, nil
	}

	// Calculate hash of raw message
	hash := sha256.Sum256(as4Body)
	hashStr := hex.EncodeToString(hash[:])

	// Store raw AS4 message
	rawLocation, _, err := s.inboundStorage.StoreRawMessage(ctx, parsed.MessageID, as4Body)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("failed to store raw message: %v", err)
		result.Status = models.InboundStatusFailed
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, err)
		return result, fmt.Errorf("failed to store raw message: %w", err)
	}

	// Store extracted payload
	payloadLocation, _, err := s.inboundStorage.StorePayload(ctx, parsed.MessageID, parsed.Payload)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("failed to store payload: %v", err)
		result.Status = models.InboundStatusFailed
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, err)
		return result, fmt.Errorf("failed to store payload: %w", err)
	}

	// Create inbound message record
	inboundMsg := &models.InboundMessage{
		ID:                   generateInboundID(),
		MessageID:            parsed.MessageID,
		TrackingIdentifier:    parsed.TrackingIdentifier,
		OriginalSender:       parsed.OriginalSender,
		FinalRecipient:       parsed.FinalRecipient,
		SenderOIB:            extractOIB(parsed.OriginalSender),
		RecipientOIB:         extractOIB(parsed.FinalRecipient),
		ConversationID:       parsed.ConversationID,
		MessageType:          parsed.MessageType,
		Status:               models.InboundStatusReceived,
		RawAS4MessageLocation: rawLocation,
		PayloadLocation:      payloadLocation,
		Hash:                 hashStr,
		HashAlgo:             "SHA-256",
		ReceivedAt:           result.Timestamp,
		CreatedAt:            result.Timestamp,
		UpdatedAt:            result.Timestamp,
	}

	// Store inbound message record
	if err := s.inboundRepo.Create(ctx, inboundMsg); err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("failed to store inbound message: %v", err)
		result.Status = models.InboundStatusFailed
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, err)
		return result, fmt.Errorf("failed to store inbound message: %w", err)
	}

	// Validate the message
	if err := s.validateInboundMessage(inboundMsg, parsed); err != nil {
		_ = inboundMsg.TransitionInboundStatus(models.InboundStatusQuarantined)
		inboundMsg.ErrorMessage = err.Error()
		_ = s.inboundRepo.Update(ctx, inboundMsg)

		result.Success = false
		result.Error = fmt.Sprintf("validation failed: %v", err)
		result.Status = inboundMsg.Status
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, err)
		return result, fmt.Errorf("validation failed: %w", err)
	}

	// Update status to validated
	_ = inboundMsg.TransitionInboundStatus(models.InboundStatusValidated)
	_ = s.inboundRepo.Update(ctx, inboundMsg)

	// Process the message (create invoice)
	invoiceID, err := s.processInboundMessage(ctx, inboundMsg, parsed)
	if err != nil {
		_ = inboundMsg.TransitionInboundStatus(models.InboundStatusFailed)
		inboundMsg.ErrorMessage = err.Error()
		_ = s.inboundRepo.Update(ctx, inboundMsg)

		result.Success = false
		result.Error = fmt.Sprintf("processing failed: %v", err)
		result.Status = inboundMsg.Status
		result.Receipt = s.generateErrorReceipt(parsed.MessageID, err)
		return result, fmt.Errorf("processing failed: %w", err)
	}

	// Update to completed
	inboundMsg.InvoiceID = invoiceID
	_ = inboundMsg.TransitionInboundStatus(models.InboundStatusCompleted)
	_ = s.inboundRepo.Update(ctx, inboundMsg)

	// Generate success receipt
	result.Success = true
	result.Status = inboundMsg.Status
	result.InvoiceID = invoiceID
	result.Receipt = s.generateSuccessReceipt(parsed.MessageID)

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     "system",
			TenantID:    inboundMsg.TenantID,
			Action:      models.AuditActionInvoiceReceived,
			TargetType:  "inbound_message",
			TargetID:    inboundMsg.ID,
			Success:     true,
			Details: map[string]interface{}{
				"message_id":         inboundMsg.MessageID,
				"sender_oib":         inboundMsg.SenderOIB,
				"invoice_id":         invoiceID,
				"tracking_identifier": inboundMsg.TrackingIdentifier,
			},
		})
	}

	return result, nil
}

// parsedAS4Message represents a parsed AS4 message
type parsedAS4Message struct {
	MessageID          string
	TrackingIdentifier string
	OriginalSender     string
	FinalRecipient     string
	ConversationID     string
	MessageType        string
	Payload            []byte
	FromPartyID        string
	ToPartyID          string
	FromRole           string
	ToRole             string
	Service            string
	Action             string
}

// parseAS4Message parses an inbound AS4 message and extracts metadata and payload
func (s *InboundService) parseAS4Message(body []byte) (*parsedAS4Message, error) {
	parsed := &parsedAS4Message{}

	// Parse multipart message
	reader := multipart.NewReader(strings.NewReader(string(body)), "")

	// Read parts to find SOAP envelope and payload
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read MIME part: %w", err)
		}

		contentType := part.Header.Get("Content-Type")
		data, err := io.ReadAll(part)
		if err != nil {
			return nil, fmt.Errorf("failed to read part data: %w", err)
		}

		if strings.Contains(contentType, "soap") {
			// Parse SOAP envelope for AS4 headers
			if err := s.parseSOAPEnvelope(data, parsed); err != nil {
				return nil, fmt.Errorf("failed to parse SOAP envelope: %w", err)
			}
		} else if strings.Contains(contentType, "application/xml") {
			// This is the business payload (UBL invoice)
			parsed.Payload = data
			if parsed.MessageType == "" {
				parsed.MessageType = detectMessageType(data)
			}
		}
	}

	if parsed.MessageID == "" {
		return nil, &as4.ErrAS4InvalidPayload{Reason: "missing message ID"}
	}

	return parsed, nil
}

// parseSOAPEnvelope extracts AS4 messaging headers from the SOAP envelope
func (s *InboundService) parseSOAPEnvelope(soapData []byte, parsed *parsedAS4Message) error {
	// Simplified SOAP parsing - in production, use proper XML parser
	soapStr := string(soapData)

	// Extract MessageId
	if msg := extractXMLTag(soapStr, "<eb:MessageId>", "</eb:MessageId>"); msg != "" {
		parsed.MessageID = msg
	}

	// Extract trackingIdentifier from MessageProperties
	if id := extractXMLAttribute(soapStr, `name="trackingIdentifier"`); id != "" {
		parsed.TrackingIdentifier = id
	}

	// Extract originalSender
	if sender := extractXMLAttribute(soapStr, `name="originalSender"`); sender != "" {
		parsed.OriginalSender = sender
	}

	// Extract finalRecipient
	if recipient := extractXMLAttribute(soapStr, `name="finalRecipient"`); recipient != "" {
		parsed.FinalRecipient = recipient
	}

	// Extract ConversationId
	if convID := extractXMLTag(soapStr, "<eb:ConversationId>", "</eb:ConversationId>"); convID != "" {
		parsed.ConversationID = convID
	}

	// Extract party IDs
	fromIdx := strings.Index(soapStr, "<eb:From>")
	if fromIdx >= 0 {
		fromBlock := soapStr[fromIdx:]
		parsed.FromPartyID = extractXMLTag(fromBlock, "<eb:PartyId>", "</eb:PartyId>")
	}

	toIdx := strings.Index(soapStr, "<eb:To>")
	if toIdx >= 0 {
		toBlock := soapStr[toIdx:]
		parsed.ToPartyID = extractXMLTag(toBlock, "<eb:PartyId>", "</eb:PartyId>")
	}

	// Extract Service and Action
	if svc := extractXMLTag(soapStr, "<eb:Service>", "</eb:Service>"); svc != "" {
		parsed.Service = svc
	}
	if act := extractXMLTag(soapStr, "<eb:Action>", "</eb:Action>"); act != "" {
		parsed.Action = act
	}

	return nil
}

// extractXMLTag safely extracts content between an opening and closing XML tag.
// Returns empty string if tags are not found or bounds are invalid.
func extractXMLTag(content, openTag, closeTag string) string {
	openIdx := strings.Index(content, openTag)
	if openIdx < 0 {
		return ""
	}
	startIdx := openIdx + len(openTag)
	if startIdx >= len(content) {
		return ""
	}

	closeIdx := strings.Index(content[startIdx:], closeTag)
	if closeIdx < 0 {
		return ""
	}
	endIdx := startIdx + closeIdx
	if endIdx > len(content) {
		return ""
	}

	return strings.TrimSpace(content[startIdx:endIdx])
}

// extractXMLAttribute extracts the value of an XML attribute after the specified pattern.
// Looks for pattern followed by ">" and extracts content until the next "<".
// Returns empty string if pattern is not found or bounds are invalid.
func extractXMLAttribute(content, pattern string) string {
	patternIdx := strings.Index(content, pattern)
	if patternIdx < 0 {
		return ""
	}

	searchStart := patternIdx + len(pattern)
	if searchStart >= len(content) {
		return ""
	}

	startIdx := strings.Index(content[searchStart:], ">")
	if startIdx < 0 {
		return ""
	}
	valueStart := searchStart + startIdx + 1
	if valueStart >= len(content) {
		return ""
	}

	endIdx := strings.Index(content[valueStart:], "<")
	if endIdx < 0 {
		return ""
	}
	valueEnd := valueStart + endIdx
	if valueEnd > len(content) {
		return ""
	}

	return strings.TrimSpace(content[valueStart:valueEnd])
}

// detectMessageType detects the UBL message type from XML content
func detectMessageType(data []byte) string {
	str := string(data)
	if strings.Contains(str, "<Invoice ") || strings.Contains(str, "<Invoice>") {
		return "Invoice"
	}
	if strings.Contains(str, "<ApplicationResponse ") || strings.Contains(str, "<ApplicationResponse>") {
		return "ApplicationResponse"
	}
	if strings.Contains(str, "<CreditNote ") || strings.Contains(str, "<CreditNote>") {
		return "CreditNote"
	}
	return "Unknown"
}

// isRecipientUs checks if the final recipient is one of our OIBs
func (s *InboundService) isRecipientUs(finalRecipient string) bool {
	recipientOIB := extractOIB(finalRecipient)
	for _, ourOIB := range s.ourOIBs {
		if recipientOIB == ourOIB {
			return true
		}
	}
	return false
}

// validateInboundMessage validates the inbound message
func (s *InboundService) validateInboundMessage(msg *models.InboundMessage, parsed *parsedAS4Message) error {
	// Validate required fields
	if msg.OriginalSender == "" {
		return fmt.Errorf("missing original sender")
	}
	if msg.FinalRecipient == "" {
		return fmt.Errorf("missing final recipient")
	}
	if msg.SenderOIB == "" {
		return fmt.Errorf("missing sender OIB")
	}
	if msg.RecipientOIB == "" {
		return fmt.Errorf("missing recipient OIB")
	}

	// Validate payload
	if len(parsed.Payload) == 0 {
		return fmt.Errorf("missing payload")
	}

	// For Invoice messages, validate UBL structure
	if parsed.MessageType == "Invoice" {
		var ublInvoice ubl.UBLInvoice
		if err := xml.Unmarshal(parsed.Payload, &ublInvoice); err != nil {
			return fmt.Errorf("failed to parse UBL invoice: %w", err)
		}
	}

	return nil
}

// processInboundMessage processes the validated inbound message and creates an invoice
// It uses the UBL parser to convert the inbound UBL to the canonical model while preserving originals.
func (s *InboundService) processInboundMessage(ctx context.Context, inboundMsg *models.InboundMessage, parsed *parsedAS4Message) (string, error) {
	// Determine message type and use appropriate parser
	switch parsed.MessageType {
	case "Invoice":
		return s.processInvoiceMessage(ctx, inboundMsg, parsed)
	case "CreditNote":
		return s.processCreditNoteMessage(ctx, inboundMsg, parsed)
	default:
		return "", fmt.Errorf("unsupported message type: %s", parsed.MessageType)
	}
}

// processInvoiceMessage processes an inbound UBL Invoice message.
func (s *InboundService) processInvoiceMessage(ctx context.Context, inboundMsg *models.InboundMessage, parsed *parsedAS4Message) (string, error) {
	// Use UBL parser to convert to canonical model (preserves original XML)
	parser := ubl.NewParser()
	parseResult, err := parser.ParseInvoice(parsed.Payload)
	if err != nil {
		return "", fmt.Errorf("failed to parse UBL invoice: %w", err)
	}

	// Get the parsed canonical invoice
	invoice := parseResult.Invoice
	invoice.ID = generateInvoiceID()

	// Set tracking identifier from AS4 metadata
	invoice.TrackingIdentifier = inboundMsg.TrackingIdentifier

	// Set initial status (overrides parser defaults)
	invoice.StatusDelivery = models.DeliveryStatusReceived
	invoice.StatusFiscalizationRecipient = models.FiscalizationStatusPending

	// Determine tenant by recipient OIB
	// In a real implementation, you'd look up the tenant by OIB
	// For now, we'll set a placeholder tenant ID
	invoice.TenantID = "tenant_" + inboundMsg.RecipientOIB

	// Store the invoice
	if err := s.invoiceRepo.Create(ctx, invoice); err != nil {
		return "", fmt.Errorf("failed to create invoice: %w", err)
	}

	return invoice.ID, nil
}

// processCreditNoteMessage processes an inbound UBL CreditNote message.
func (s *InboundService) processCreditNoteMessage(ctx context.Context, inboundMsg *models.InboundMessage, parsed *parsedAS4Message) (string, error) {
	// Use UBL parser to convert to canonical model
	parser := ubl.NewParser()
	parseResult, err := parser.ParseCreditNote(parsed.Payload)
	if err != nil {
		return "", fmt.Errorf("failed to parse UBL credit note: %w", err)
	}

	// Get the parsed canonical invoice
	invoice := parseResult.Invoice
	invoice.ID = generateInvoiceID()

	// Set tracking identifier from AS4 metadata
	invoice.TrackingIdentifier = inboundMsg.TrackingIdentifier

	// Set initial status
	invoice.StatusDelivery = models.DeliveryStatusReceived
	invoice.StatusFiscalizationRecipient = models.FiscalizationStatusPending

	// Determine tenant by recipient OIB
	invoice.TenantID = "tenant_" + inboundMsg.RecipientOIB

	// Store the invoice
	if err := s.invoiceRepo.Create(ctx, invoice); err != nil {
		return "", fmt.Errorf("failed to create invoice: %w", err)
	}

	return invoice.ID, nil
}

// extractOIB extracts OIB from ISO6523 participant identifier
// Format: iso6523-actorid-upis::9934:<OIB>
func extractOIB(identifier string) string {
	parts := strings.Split(identifier, "::")
	if len(parts) >= 2 {
		oibParts := strings.Split(parts[1], ":")
		if len(oibParts) >= 2 {
			return oibParts[1]
		}
	}
	return identifier
}

func generateInboundID() string {
	return fmt.Sprintf("inb_%d", time.Now().UnixNano())
}

func generateInvoiceID() string {
	return fmt.Sprintf("inv_%d", time.Now().UnixNano())
}

// generateSuccessReceipt generates an AS4 success receipt
func (s *InboundService) generateSuccessReceipt(messageID string) []byte {
	// This is a simplified receipt - full implementation would create proper AS4 receipt
	receipt := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Header>
    <eb:Messaging xmlns:eb="http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/">
      <eb:SignalMessage>
        <eb:MessageInfo>
          <eb:Timestamp>%s</eb:Timestamp>
          <eb:MessageId>%s-receipt</eb:MessageId>
          <eb:RefToMessageId>%s</eb:RefToMessageId>
        </eb:MessageInfo>
        <eb:Receipt>
          <eb:IncludePayload/>
        </eb:Receipt>
      </eb:SignalMessage>
    </eb:Messaging>
  </soap:Header>
  <soap:Body/>
</soap:Envelope>`,
		time.Now().Format(time.RFC3339Nano),
		messageID,
		messageID,
	)
	return []byte(receipt)
}

// generateErrorReceipt generates an AS4 error receipt
func (s *InboundService) generateErrorReceipt(messageID string, err error) []byte {
	// This is a simplified error receipt - full implementation would create proper AS4 error
	receipt := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Header>
    <eb:Messaging xmlns:eb="http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/">
      <eb:SignalMessage>
        <eb:MessageInfo>
          <eb:Timestamp>%s</eb:Timestamp>
          <eb:MessageId>%s-error</eb:MessageId>
          <eb:RefToMessageId>%s</eb:RefToMessageId>
        </eb:MessageInfo>
        <eb:Error>
          <eb:ErrorCode>EBMS:0001</eb:ErrorCode>
          <eb:Severity>error</eb:Severity>
          <eb:Description>%s</eb:Description>
        </eb:Error>
      </eb:SignalMessage>
    </eb:Messaging>
  </soap:Header>
  <soap:Body/>
</soap:Envelope>`,
		time.Now().Format(time.RFC3339Nano),
		messageID,
		messageID,
		err.Error(),
	)
	return []byte(receipt)
}

// RejectResult contains the result of a rejection operation
type RejectResult struct {
	// Success indicates if the rejection was successful
	Success bool

	// RejectionID is the ID of the created rejection record
	RejectionID string

	// InvoiceID is the rejected invoice
	InvoiceID string

	// ResponseMessageID is the AS4 message ID of the ApplicationResponse
	ResponseMessageID string

	// ResponseSent indicates if the ApplicationResponse was sent
	ResponseSent bool

	// Error contains any error message
	Error string

	// Timestamp is when the rejection was created
	Timestamp time.Time
}

type responseEvidence struct {
	MessageID  string
	TrackingID string
	Location   string
	Hash       string
	HashAlgo   string
	Sent       bool
}

// RejectInvoice rejects an inbound invoice with a specified reason and sends an ApplicationResponse.
// This method:
// 1. Validates the invoice can be rejected (must be inbound and in received status)
// 2. Validates the rejection reason and notes
// 3. Creates a rejection record
// 4. Generates UBL ApplicationResponse
// 5. Sends the ApplicationResponse via AS4 back to the sender
// 6. Updates the invoice status to Rejected
// 7. Queues the rejection for monthly reporting
func (s *InboundService) RejectInvoice(ctx context.Context, tenantID, invoiceID string, reason models.RejectionReason, notes string, actorID string) (*RejectResult, error) {
	result := &RejectResult{
		InvoiceID: invoiceID,
		Timestamp: time.Now(),
	}

	// Validate rejection reason and notes
	if err := models.ValidateRejection(reason, notes); err != nil {
		result.Error = fmt.Sprintf("validation failed: %v", err)
		return result, fmt.Errorf("rejection validation failed: %w", err)
	}

	// Get the invoice
	invoice, err := s.invoiceRepo.GetByID(ctx, tenantID, invoiceID)
	if err != nil {
		result.Error = fmt.Sprintf("invoice not found: %v", err)
		return result, fmt.Errorf("invoice not found: %w", err)
	}

	// Validate invoice is rejectable
	if !invoice.IsInbound() {
		result.Error = "only inbound invoices can be rejected"
		return result, &errors.ErrInvoiceNotRejectable{
			InvoiceID: invoiceID,
			Status:    invoice.StatusDelivery,
			Direction: invoice.Direction,
		}
	}

	// Check if invoice is in a valid state for rejection
	validStatuses := []models.DeliveryStatus{
		models.DeliveryStatusReceived,
		models.DeliveryStatusProcessing,
	}
	canReject := false
	for _, status := range validStatuses {
		if invoice.StatusDelivery == status {
			canReject = true
			break
		}
	}
	if !canReject {
		result.Error = fmt.Sprintf("invoice status %s cannot be rejected", invoice.StatusDelivery)
		return result, &errors.ErrInvoiceNotRejectable{
			InvoiceID: invoiceID,
			Status:    invoice.StatusDelivery,
			Direction: invoice.Direction,
		}
	}

	// Check for existing rejection
	if s.rejectionRepo != nil {
		existing, err := s.rejectionRepo.GetByInvoiceID(ctx, invoiceID)
		if err == nil && existing != nil {
			result.Error = fmt.Sprintf("rejection already exists: %s", existing.ID)
			return result, &errors.ErrRejectionAlreadyExists{
				InvoiceID:  invoiceID,
				RejectionID: existing.ID,
			}
		}
	}

	// Get inbound message for AS4 details
	var inboundMsg *models.InboundMessage
	if s.inboundRepo != nil {
		// Try to find by tracking identifier
		if invoice.TrackingIdentifier != "" {
			inboundMsg, _ = s.inboundRepo.GetByTrackingID(ctx, invoice.TrackingIdentifier)
		}
	}

	// Create rejection record
	rejectionID := generateRejectionID()
	rejection := &models.Rejection{
		ID:               rejectionID,
		TenantID:         invoice.TenantID,
		InvoiceID:        invoiceID,
		Reason:           reason,
		Notes:            notes,
		ResponseSent:     false,
		QueuedForReporting: false,
		RejectedBy:       actorID,
		RejectedAt:       result.Timestamp,
		CreatedAt:        result.Timestamp,
		UpdatedAt:        result.Timestamp,
	}

	if inboundMsg != nil {
		rejection.InboundMessageID = inboundMsg.ID
		rejection.OriginalMessageID = inboundMsg.MessageID
	}

	// Store rejection record
	if s.rejectionRepo != nil {
		if err := s.rejectionRepo.Create(ctx, rejection); err != nil {
			result.Error = fmt.Sprintf("failed to create rejection: %v", err)
			return result, fmt.Errorf("failed to create rejection record: %w", err)
		}
	}
	result.RejectionID = rejectionID

	// Generate and store ApplicationResponse evidence
	if inboundMsg != nil {
		if s.ublGenerator == nil {
			s.ublGenerator = ubl.NewResponseGenerator()
		}

		evidence, err := s.sendApplicationResponse(ctx, invoice, inboundMsg, reason, notes, actorID)
		if evidence != nil {
			rejection.MarkResponsePrepared(
				evidence.MessageID,
				evidence.TrackingID,
				evidence.Location,
				evidence.Hash,
				evidence.HashAlgo,
			)
			if evidence.Sent {
				rejection.MarkResponseSent()
			}
			if s.rejectionRepo != nil {
				_ = s.rejectionRepo.Update(ctx, rejection)
			}

			result.ResponseMessageID = evidence.MessageID
			result.ResponseSent = evidence.Sent
		}
		if err != nil {
			result.Error = fmt.Sprintf("failed to send ApplicationResponse: %v", err)
			return result, &errors.ErrResponseSendFailed{
				InvoiceID: invoiceID,
				Err:       err,
			}
		}
	}

	// Update invoice status to rejected
	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusRejected); err != nil {
		result.Error = fmt.Sprintf("failed to update invoice status: %v", err)
		return result, fmt.Errorf("failed to update invoice status: %w", err)
	}
	invoice.UpdatedAt = result.Timestamp
	if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
		result.Error = fmt.Sprintf("failed to save invoice: %v", err)
		return result, fmt.Errorf("failed to save invoice: %w", err)
	}

	// Update invoice reporting status to queue for monthly report
	if err := invoice.TransitionReportingStatus(models.ReportingStatusQueuedRejection); err != nil {
		// Log but don't fail - reporting status may not support this transition
		_ = err
	} else {
		_ = s.invoiceRepo.Update(ctx, invoice)
	}

	result.Success = true

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"reason":             string(reason),
			"response_sent":      result.ResponseSent,
			"response_message_id": result.ResponseMessageID,
			"supplier_oib":       invoice.Supplier.OIB,
			"invoice_number":     invoice.InvoiceNumber,
		}
		if notes != "" {
			details["notes"] = notes
		}

		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     actorID,
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionInvoiceRejected,
			TargetType:  "invoice",
			TargetID:    invoiceID,
			Success:     true,
			Details:     details,
		})
	}

	return result, nil
}

// sendApplicationResponse generates and sends a UBL ApplicationResponse via AS4
func (s *InboundService) sendApplicationResponse(ctx context.Context, invoice *models.Invoice, inboundMsg *models.InboundMessage, reason models.RejectionReason, notes, actorID string) (*responseEvidence, error) {
	evidence := &responseEvidence{
		HashAlgo: "SHA-256",
	}

	// Generate response ID
	responseID := fmt.Sprintf("response-%s-%d", invoice.ID, time.Now().UnixNano())
	evidence.MessageID = responseID

	// Format issue date for the original invoice
	invoiceIssueDate := invoice.IssueDate.Format("2006-01-02")

	// Build recipient party (us - the recipient of the original invoice)
	recipientParty := s.partyFromCanonical(invoice.Customer)

	// Build supplier party (the sender of the original invoice)
	supplierParty := s.partyFromCanonical(invoice.Supplier)

	// Generate ApplicationResponse XML
	responseXML, err := s.ublGenerator.GenerateApplicationResponse(&ubl.ResponseParams{
		ResponseID:        responseID,
		InvoiceID:         invoice.InvoiceNumber,
		InvoiceIssueDate:  invoiceIssueDate,
		RecipientParty:    recipientParty,
		SupplierParty:     supplierParty,
		RejectionReason:   reason,
		RejectionNotes:    notes,
		TrackingIdentifier: invoice.TrackingIdentifier,
		OriginalMessageID: inboundMsg.MessageID,
		Timestamp:         time.Now(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate ApplicationResponse: %w", err)
	}

	// Store the ApplicationResponse XML
	if s.inboundStorage != nil {
		location, _, err := s.inboundStorage.StoreReceipt(ctx, responseID, responseXML)
		if err != nil {
			return nil, fmt.Errorf("failed to store ApplicationResponse: %w", err)
		}
		evidence.Location = location
	}

	hash := sha256.Sum256(responseXML)
	evidence.Hash = hex.EncodeToString(hash[:])

	// Send via AS4 back to the sender
	// The original sender becomes the final recipient for the response
	originalSender := inboundMsg.OriginalSender
	finalRecipient := inboundMsg.FinalRecipient

	// For the response, we swap: we are now the original sender, and the original sender is the final recipient
	trackingID := as4.GenerateTrackingIdentifier(s.ourOIB)
	evidence.TrackingID = trackingID

	req := &as4.SendRequest{
		TrackingIdentifier:  trackingID,
		OriginalSender:      finalRecipient,    // We (the recipient) are now the sender
		FinalRecipient:      originalSender,   // The original sender is now the recipient
		RecipientAS4Endpoint: "", // Would need to be discovered via MPS for the sender
		Payload:             responseXML,
		PayloadID:           responseID,
		ConversationID:      inboundMsg.ConversationID,
	}

	// Note: In a full implementation, we would discover the sender's AS4 endpoint via MPS.
	// For now, only attempt send if an endpoint is configured.
	if s.as4Client != nil && req.RecipientAS4Endpoint != "" {
		resp, err := s.as4Client.Send(ctx, req)
		if err != nil {
			return evidence, fmt.Errorf("AS4 send failed: %w", err)
		}
		evidence.MessageID = resp.MessageID
		evidence.Sent = true
	}

	return evidence, nil
}

// partyFromCanonical converts a canonical Party to UBL Party
func (s *InboundService) partyFromCanonical(party models.Party) ubl.Party {
	ublParty := ubl.Party{
		PartyName: []ubl.PartyName{
			{Name: party.Name},
		},
		PostalAddress: ubl.Address{
			Country: ubl.Country{
				IdentificationCode: party.Address.Country,
			},
		},
		Contact: []ubl.Contact{
			{
				ElectronicMail: party.Contact.Email,
				Telephone:      party.Contact.Phone,
			},
		},
	}

	if party.Address.City != "" {
		ublParty.PostalAddress.CityName = party.Address.City
	}
	if party.Address.PostalCode != "" {
		ublParty.PostalAddress.PostalZone = party.Address.PostalCode
	}
	if party.Address.Street != "" {
		ublParty.PostalAddress.StreetName = party.Address.Street
	}

	// Add OIB identification
	if party.OIB != "" {
		ublParty.PartyIdentification = []ubl.PartyIdentification{
			{
				ID: ubl.ID{
					Value:    party.OIB,
					SchemeID: "9934",
				},
			},
		}
	}

	// Add legal entity
	ublParty.PartyLegalEntity = []ubl.PartyLegalEntity{
		{
			RegistrationName: party.Name,
			CompanyID:        party.OIB,
		},
	}

	return ublParty
}

// AcceptInvoice accepts an inbound invoice with permission checks.
// This method:
// 1. Validates the invoice can be accepted (must be inbound and in received/processing status)
// 2. Checks the user has permission to accept invoices for the tenant
// 3. Updates the invoice status to Accepted
// 4. Records the acceptance in the audit log
//
// Per RBAC requirements, only users (not accountants) with can_accept_invoices permission
// can accept inbound invoices. Accountants are read-only by default.
func (s *InboundService) AcceptInvoice(ctx context.Context, tenantID, invoiceID string, actorID string) error {
	// Get the invoice
	invoice, err := s.invoiceRepo.GetByID(ctx, tenantID, invoiceID)
	if err != nil {
		return &errors.ErrInvoiceNotFound{
			InvoiceID: invoiceID,
			Err:       err,
		}
	}

	// Validate invoice is acceptable (must be inbound)
	if !invoice.IsInbound() {
		return &errors.ErrInvoiceNotAcceptable{
			InvoiceID: invoiceID,
			Reason:    "only inbound invoices can be accepted",
		}
	}

	// Check if invoice is in a valid state for acceptance
	validStatuses := []models.DeliveryStatus{
		models.DeliveryStatusReceived,
		models.DeliveryStatusProcessing,
	}
	canAccept := false
	for _, status := range validStatuses {
		if invoice.StatusDelivery == status {
			canAccept = true
			break
		}
	}
	if !canAccept {
		return &errors.ErrInvoiceNotAcceptable{
			InvoiceID: invoiceID,
			Status:    string(invoice.StatusDelivery),
			Reason:    fmt.Sprintf("invoice status %s cannot be accepted", invoice.StatusDelivery),
		}
	}

	// Check permission using RBAC service
	if s.rbacService != nil {
		err := s.rbacService.RequirePermission(ctx, AccessRequest{
			TenantID:   invoice.TenantID,
			UserID:     actorID,
			Permission: PermissionAcceptInvoices,
		})
		if err != nil {
			return &errors.ErrAccessDenied{
				Action:   "accept_invoice",
				Resource: "invoice",
				Reason:   "user does not have permission to accept invoices",
			}
		}
	}

	// Store previous state for audit
	beforeState := map[string]interface{}{
		"status_delivery": string(invoice.StatusDelivery),
	}

	// Update invoice status to accepted
	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusAccepted); err != nil {
		return &errors.ErrInvoiceNotAcceptable{
			InvoiceID: invoiceID,
			Reason:    fmt.Sprintf("status transition failed: %v", err),
		}
	}
	now := time.Now()
	invoice.UpdatedAt = now

	if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
		return fmt.Errorf("failed to save invoice: %w", err)
	}

	// Log audit event with state tracking
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     actorID,
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionInvoiceAccepted,
			TargetType:  "invoice",
			TargetID:    invoiceID,
			Success:     true,
			BeforeState: beforeState,
			AfterState: map[string]interface{}{
				"status_delivery": string(invoice.StatusDelivery),
			},
			Details: map[string]interface{}{
				"supplier_oib":    invoice.Supplier.OIB,
				"invoice_number":  invoice.InvoiceNumber,
				"accepted_at":     now.UTC().Format(time.RFC3339),
				"issue_date":      invoice.IssueDate.UTC().Format(time.RFC3339),
				"due_date":        invoice.DueDate,
				"currency":        invoice.Currency,
				"gross_amount":    invoice.Totals.GrossAmount,
				"tracking_id":     invoice.TrackingIdentifier,
			},
		})
	}

	return nil
}

func generateRejectionID() string {
	return fmt.Sprintf("rej_%d", time.Now().UnixNano())
}
