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
	"fisky/src/pkg/ubl"
)

// InboundService handles AS4 inbound message processing.
// It validates, parses, and persists inbound eRačun messages.
type InboundService struct {
	inboundRepo    repo.InboundMessageRepository
	inboundStorage repo.InboundStorage
	invoiceRepo    repo.InvoiceRepository
	auditLogger    AuditLogger
	ourOIBs        []string // List of our OIBs to identify messages for us
}

// NewInboundService creates a new inbound service
func NewInboundService(
	inboundRepo repo.InboundMessageRepository,
	inboundStorage repo.InboundStorage,
	invoiceRepo repo.InvoiceRepository,
	auditLogger AuditLogger,
	ourOIBs []string,
) *InboundService {
	return &InboundService{
		inboundRepo:    inboundRepo,
		inboundStorage: inboundStorage,
		invoiceRepo:    invoiceRepo,
		auditLogger:    auditLogger,
		ourOIBs:        ourOIBs,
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
	payloadLocation, payloadHash, err := s.inboundStorage.StorePayload(ctx, parsed.MessageID, parsed.Payload)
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
		return nil, as4.ErrAS4InvalidPayload{Reason: "missing message ID"}
	}

	return parsed, nil
}

// parseSOAPEnvelope extracts AS4 messaging headers from the SOAP envelope
func (s *InboundService) parseSOAPEnvelope(soapData []byte, parsed *parsedAS4Message) error {
	// Simplified SOAP parsing - in production, use proper XML parser
	soapStr := string(soapData)

	// Extract MessageId
	if idx := strings.Index(soapStr, "<eb:MessageId>"); idx > 0 {
		endIdx := strings.Index(soapStr[idx:], "</eb:MessageId>")
		if endIdx > 0 {
			parsed.MessageID = strings.TrimSpace(soapStr[idx+15 : idx+endIdx])
		}
	}

	// Extract trackingIdentifier from MessageProperties
	if idx := strings.Index(soapStr, `name="trackingIdentifier"`); idx > 0 {
		startIdx := strings.Index(soapStr[idx:], ">")
		if startIdx > 0 {
			endIdx := strings.Index(soapStr[idx+startIdx+1:], "<")
			if endIdx > 0 {
				parsed.TrackingIdentifier = strings.TrimSpace(soapStr[idx+startIdx+1 : idx+startIdx+1+endIdx])
			}
		}
	}

	// Extract originalSender
	if idx := strings.Index(soapStr, `name="originalSender"`); idx > 0 {
		startIdx := strings.Index(soapStr[idx:], ">")
		if startIdx > 0 {
			endIdx := strings.Index(soapStr[idx+startIdx+1:], "<")
			if endIdx > 0 {
				parsed.OriginalSender = strings.TrimSpace(soapStr[idx+startIdx+1 : idx+startIdx+1+endIdx])
			}
		}
	}

	// Extract finalRecipient
	if idx := strings.Index(soapStr, `name="finalRecipient"`); idx > 0 {
		startIdx := strings.Index(soapStr[idx:], ">")
		if startIdx > 0 {
			endIdx := strings.Index(soapStr[idx+startIdx+1:], "<")
			if endIdx > 0 {
				parsed.FinalRecipient = strings.TrimSpace(soapStr[idx+startIdx+1 : idx+startIdx+1+endIdx])
			}
		}
	}

	// Extract ConversationId
	if idx := strings.Index(soapStr, "<eb:ConversationId>"); idx > 0 {
		endIdx := strings.Index(soapStr[idx:], "</eb:ConversationId>")
		if endIdx > 0 {
			parsed.ConversationID = strings.TrimSpace(soapStr[idx+20 : idx+endIdx])
		}
	}

	// Extract party IDs
	if idx := strings.Index(soapStr, "<eb:From>"); idx > 0 {
		fromBlock := soapStr[idx:]
		if partyIdx := strings.Index(fromBlock, "<eb:PartyId>"); partyIdx > 0 {
			endIdx := strings.Index(fromBlock[partyIdx:], "</eb:PartyId>")
			if endIdx > 0 {
				parsed.FromPartyID = strings.TrimSpace(fromBlock[partyIdx+12 : partyIdx+endIdx])
			}
		}
	}

	if idx := strings.Index(soapStr, "<eb:To>"); idx > 0 {
		toBlock := soapStr[idx:]
		if partyIdx := strings.Index(toBlock, "<eb:PartyId>"); partyIdx > 0 {
			endIdx := strings.Index(toBlock[partyIdx:], "</eb:PartyId>")
			if endIdx > 0 {
				parsed.ToPartyID = strings.TrimSpace(toBlock[partyIdx+12 : partyIdx+endIdx])
			}
		}
	}

	// Extract Service and Action
	if idx := strings.Index(soapStr, "<eb:Service>"); idx > 0 {
		endIdx := strings.Index(soapStr[idx:], "</eb:Service>")
		if endIdx > 0 {
			parsed.Service = strings.TrimSpace(soapStr[idx+12 : idx+endIdx])
		}
	}

	if idx := strings.Index(soapStr, "<eb:Action>"); idx > 0 {
		endIdx := strings.Index(soapStr[idx:], "</eb:Action>")
		if endIdx > 0 {
			parsed.Action = strings.TrimSpace(soapStr[idx+11 : idx+endIdx])
		}
	}

	return nil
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
func (s *InboundService) processInboundMessage(ctx context.Context, inboundMsg *models.InboundMessage, parsed *parsedAS4Message) (string, error) {
	// Only handle Invoice messages for now
	if parsed.MessageType != "Invoice" {
		return "", fmt.Errorf("unsupported message type: %s", parsed.MessageType)
	}

	// Parse UBL invoice
	var ublInvoice ubl.UBLInvoice
	if err := xml.Unmarshal(parsed.Payload, &ublInvoice); err != nil {
		return "", fmt.Errorf("failed to parse UBL invoice: %w", err)
	}

	// Convert to canonical invoice model
	invoice := s.ublToCanonical(inboundMsg, &ublInvoice)
	invoice.ID = generateInvoiceID()

	// Determine tenant by recipient OIB
	// In a real implementation, you'd look up the tenant by OIB
	// For now, we'll set a placeholder tenant ID
	invoice.TenantID = "tenant_" + inboundMsg.RecipientOIB

	// Set initial status
	invoice.StatusDelivery = models.DeliveryStatusReceived
	invoice.StatusFiscalizationRecipient = models.FiscalizationStatusPending

	// Store the invoice
	if err := s.invoiceRepo.Create(ctx, invoice); err != nil {
		return "", fmt.Errorf("failed to create invoice: %w", err)
	}

	return invoice.ID, nil
}

// ublToCanonical converts a UBL invoice to the canonical invoice model
func (s *InboundService) ublToCanonical(inboundMsg *models.InboundMessage, ublInv *ubl.UBLInvoice) *models.Invoice {
	inv := &models.Invoice{
		Direction:            models.InvoiceDirectionInbound,
		InvoiceNumber:        ublInv.ID,
		Type:                 models.InvoiceTypeStandard,
		Currency:             ublInv.DocumentCurrencyCode,
		TrackingIdentifier:   inboundMsg.TrackingIdentifier,
		StatusDelivery:       models.DeliveryStatusReceived,
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
		StatusReporting:      models.ReportingStatusNone,
	}

	// Parse dates
	if issueDate, err := parseUBLDate(ublInv.IssueDate); err == nil {
		inv.IssueDate = issueDate
	}
	if ublInv.DueDate != "" {
		if dueDate, err := parseUBLDate(ublInv.DueDate); err == nil {
			inv.DueDate = &dueDate
		}
	}

	// Map supplier (sender)
	if ublInv.AccountingSupplierParty != nil {
		inv.Supplier = mapUBLParty(ublInv.AccountingSupplierParty.Party)
	} else {
		inv.Supplier.OIB = inboundMsg.SenderOIB
		inv.Supplier.Name = "Unknown Supplier"
	}

	// Map customer (recipient - should be us)
	if ublInv.AccountingCustomerParty != nil {
		inv.Customer = mapUBLParty(ublInv.AccountingCustomerParty.Party)
	} else {
		inv.Customer.OIB = inboundMsg.RecipientOIB
		inv.Customer.Name = "Our Company"
	}

	// Map payment terms
	if len(ublInv.PaymentMeans) > 0 {
		inv.Payment.Means = ublInv.PaymentMeans[0].PaymentMeansCode
		inv.Payment.Reference = ublInv.PaymentMeans[0].PaymentID
		if ublInv.PaymentMeans[0].PayeeFinancialAccount != nil {
			inv.Payment.BankAccount.IBAN = ublInv.PaymentMeans[0].PayeeFinancialAccount.ID.Value
		}
	}
	if len(ublInv.PaymentTerms) > 0 && ublInv.PaymentTerms[0].Note != "" {
		inv.Payment.Terms = ublInv.PaymentTerms[0].Note
	}

	// Map totals
	if lineTotal, err := parseUBLAmount(ublInv.LegalMonetaryTotal.LineExtensionAmount); err == nil {
		inv.Totals.LineTotal = lineTotal
	}
	if taxTotal, err := parseUBLAmount(ublInv.LegalMonetaryTotal.TaxInclusiveAmount); err == nil {
		inv.Totals.GrossAmount = taxTotal
	}
	if taxExclusive, err := parseUBLAmount(ublInv.LegalMonetaryTotal.TaxExclusiveAmount); err == nil {
		inv.Totals.NetAmount = taxExclusive
	}
	if payableAmount, err := parseUBLAmount(ublInv.LegalMonetaryTotal.PayableAmount); err == nil {
		inv.Totals.DueAmount = payableAmount
	}

	// Map tax breakdown
	for _, taxSubtotal := range ublInv.TaxTotal {
		for _, subtotal := range taxSubtotal.TaxSubtotal {
			taxableAmount, _ := parseUBLAmount(subtotal.TaxableAmount)
			taxAmount, _ := parseUBLAmount(subtotal.TaxAmount)

			vatCategory := models.VATCategoryStandard
			if subtotal.TaxCategory.ID.Value != "" {
				vatCategory = models.VATCategory(subtotal.TaxCategory.ID.Value)
			}

			vatRate := 0.0
			if subtotal.TaxCategory.Percent != "" {
				if rate, err := parseUBLAmount(subtotal.TaxCategory.Percent); err == nil {
					vatRate = rate
				}
			}

			inv.TaxBreakdown = append(inv.TaxBreakdown, models.TaxBreakdown{
				Category:      vatCategory,
				Rate:          vatRate,
				TaxableAmount: taxableAmount,
				TaxAmount:     taxAmount,
			})
		}
	}

	// Map lines
	for i, ublLine := range ublInv.InvoiceLine {
		line := models.InvoiceLine{
			ID:          i + 1,
			Description: getFirstDescription(ublLine.Item.Description),
			Quantity:    parseUBLQuantity(ublLine.InvoicedQuantity.Value),
			Unit:        ublLine.InvoicedQuantity.UnitCode,
		}

		if unitPrice, err := parseUBLAmount(ublLine.Price.PriceAmount.Value); err == nil {
			line.UnitPrice = unitPrice
		}
		if netAmount, err := parseUBLAmount(ublLine.LineExtensionAmount); err == nil {
			line.NetAmount = netAmount
		}

		// Map VAT
		if len(ublLine.Item.ClassifiedTaxCategory) > 0 {
			line.VATCategory = models.VATCategory(ublLine.Item.ClassifiedTaxCategory[0].ID.Value)
			if ublLine.Item.ClassifiedTaxCategory[0].Percent != "" {
				if rate, err := parseUBLAmount(ublLine.Item.ClassifiedTaxCategory[0].Percent); err == nil {
					line.VATRate = rate
				}
			}
		}

		// Extract KPD code from AdditionalItemProperty
		for _, prop := range ublLine.Item.AdditionalItemProperty {
			if prop.Name == "KPD" || strings.Contains(strings.ToUpper(prop.Name), "KPD") {
				line.KPDCode = prop.Value
			}
		}

		inv.Lines = append(inv.Lines, line)
	}

	// Map note
	if len(ublInv.Note) > 0 && ublInv.Note[0] != "" {
		inv.Note = ublInv.Note[0]
	}

	return inv
}

// Helper functions for UBL parsing

func mapUBLParty(party ubl.Party) models.Party {
	p := models.Party{
		Name: getFirstPartyName(party.PartyName),
	}

	if party.PostalAddress.Country.IdentificationCode != "" {
		p.Address.Country = party.PostalAddress.Country.IdentificationCode
	}
	if party.PostalAddress.CityName != "" {
		p.Address.City = party.PostalAddress.CityName
	}
	if party.PostalAddress.PostalZone != "" {
		p.Address.PostalCode = party.PostalAddress.PostalZone
	}
	if party.PostalAddress.StreetName != "" {
		p.Address.Street = party.PostalAddress.StreetName
	}

	// Extract OIB from party identification
	for _, ident := range party.PartyIdentification {
		if ident.ID.SchemeID == "9934" || strings.Contains(ident.ID.SchemeID, "OIB") {
			p.OIB = ident.ID.Value
		}
	}

	// Extract VAT number
	for _, taxScheme := range party.PartyTaxScheme {
		if taxScheme.CompanyID != "" {
			p.VATNumber = taxScheme.CompanyID
		}
	}

	if len(party.Contact) > 0 {
		p.Contact.Email = party.Contact[0].ElectronicMail
		p.Contact.Phone = party.Contact[0].Telephone
		if party.Contact[0].Name != "" {
			p.Contact.ContactName = party.Contact[0].Name
		}
	}

	return p
}

func getFirstPartyName(names []ubl.PartyName) string {
	if len(names) > 0 {
		return names[0].Name
	}
	return ""
}

func getFirstDescription(descs []string) string {
	if len(descs) > 0 {
		return descs[0]
	}
	return ""
}

func parseUBLDate(dateStr string) (time.Time, error) {
	// Try common date formats
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
		"02.01.2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

func parseUBLAmount(amountStr string) (float64, error) {
	// Remove whitespace and parse
	amountStr = strings.TrimSpace(amountStr)
	var amount float64
	if _, err := fmt.Sscanf(amountStr, "%f", &amount); err != nil {
		return 0, fmt.Errorf("unable to parse amount: %s", amountStr)
	}
	return amount, nil
}

func parseUBLQuantity(quantityStr string) float64 {
	quantityStr = strings.TrimSpace(quantityStr)
	var quantity float64
	if _, err := fmt.Sscanf(quantityStr, "%f", &quantity); err != nil {
		return 0
	}
	return quantity
}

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
