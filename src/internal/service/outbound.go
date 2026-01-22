package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/as4"
	"fisky/src/pkg/ubl"
)

// OutboundService handles outbound AS4 message sending for eRačun delivery.
// It orchestrates UBL generation, AS4 client interaction, and invoice status updates.
type OutboundService struct {
	as4Client       *as4.Client
	ublGenerator    *ubl.Generator
	deliveryService *DeliveryService
	fallbackService *FallbackService
	invoiceRepo     InvoiceRepository
	auditLogger     AuditLogger
	gatewayOIB      string // Our access point OIB
	logger          *slog.Logger
}

// NewOutboundService creates a new outbound service
func NewOutboundService(
	as4Client *as4.Client,
	ublGenerator *ubl.Generator,
	deliveryService *DeliveryService,
	fallbackService *FallbackService,
	invoiceRepo InvoiceRepository,
	auditLogger AuditLogger,
	gatewayOIB string,
) *OutboundService {
	return &OutboundService{
		as4Client:       as4Client,
		ublGenerator:    ublGenerator,
		deliveryService: deliveryService,
		fallbackService: fallbackService,
		invoiceRepo:     invoiceRepo,
		auditLogger:     auditLogger,
		gatewayOIB:      gatewayOIB,
		logger:          slog.Default(),
	}
}

// NewOutboundServiceLite creates a minimal outbound service for testing
func NewOutboundServiceLite() *OutboundService {
	return &OutboundService{}
}

// SendResult contains the result of a send operation
type SendResult struct {
	// Success indicates if the send was successful
	Success bool

	// InvoiceID is the invoice that was sent
	InvoiceID string

	// TrackingIdentifier is the end-to-end tracking ID
	TrackingIdentifier string

	// MessageID is the AS4 message ID
	MessageID string

	// Status is the new delivery status
	Status models.DeliveryStatus

	// Timestamp is when the send was initiated
	Timestamp time.Time

	// Error contains any error message
	Error string

	// Receipt contains the AS4 receipt
	Receipt []byte
}

// SendInvoice sends an invoice as eRačun via AS4.
// It performs the following steps:
// 1. Validates the invoice for sending
// 2. Checks recipient deliverability (AMS discovery)
// 3. Generates UBL XML
// 4. Creates tracking identifier if not set
// 5. Sends via AS4 to the recipient's access point
// 6. Updates invoice status and stores receipt
func (s *OutboundService) SendInvoice(ctx context.Context, invoice *models.Invoice, actorID string) (*SendResult, error) {
	result := &SendResult{
		InvoiceID: invoice.ID,
		Timestamp: time.Now(),
	}

	// Validate invoice for sending
	if s.invoiceRepo != nil {
		invoiceService := NewInvoiceService(s.invoiceRepo, nil, nil, s.auditLogger)
		if validationErrors := invoiceService.ValidateForSend(invoice); validationErrors != nil {
			result.Error = fmt.Sprintf("validation failed: %v", validationErrors)
			result.Status = models.DeliveryStatusDraft
			return result, fmt.Errorf("invoice validation failed: %v", validationErrors)
		}
	}

	// Check recipient deliverability
	var deliverability *DeliverabilityResult
	if s.deliveryService != nil {
		var validationErrors []error
		deliverability, validationErrors, err := s.deliveryService.CheckInvoiceDeliverability(ctx, invoice, nil)
		if err != nil {
			result.Error = fmt.Sprintf("deliverability check failed: %v", err)
			result.Status = models.DeliveryStatusDraft
			return result, fmt.Errorf("deliverability check failed: %w", err)
		}
		if len(validationErrors) > 0 {
			result.Error = fmt.Sprintf("invoice validation failed: %v", validationErrors)
			result.Status = models.DeliveryStatusDraft
			return result, fmt.Errorf("invoice validation failed: %v", validationErrors)
		}
		if !deliverability.Deliverable {
			result.Error = fmt.Sprintf("recipient not deliverable: %s", deliverability.Reason)
			result.Status = models.DeliveryStatusDraft
			return result, fmt.Errorf("recipient not deliverable: %s", deliverability.Reason)
		}
	}
	// Verify we have the required deliverability information
	if deliverability == nil || deliverability.ASEndpoint == "" {
		result.Error = "delivery service or AS4 endpoint not available"
		result.Status = models.DeliveryStatusDraft
		return result, fmt.Errorf("delivery service or AS4 endpoint not available: configuration error")
	}

	// Generate UBL XML
	var payload []byte
	var err error
	if s.ublGenerator != nil {
		payload, err = s.ublGenerator.GenerateInvoice(invoice)
		if err != nil {
			result.Error = fmt.Sprintf("UBL generation failed: %v", err)
			result.Status = models.DeliveryStatusDraft
			return result, fmt.Errorf("UBL generation failed: %w", err)
		}
	} else {
		result.Error = "UBL generator not configured"
		result.Status = models.DeliveryStatusDraft
		return result, fmt.Errorf("UBL generator not configured")
	}

	// Generate tracking identifier if not set
	if invoice.TrackingIdentifier == "" {
		invoice.TrackingIdentifier = as4.GenerateTrackingIdentifier(s.gatewayOIB)
	}
	result.TrackingIdentifier = invoice.TrackingIdentifier

	// Build AS4 send request
	req := &as4.SendRequest{
		TrackingIdentifier:   invoice.TrackingIdentifier,
		OriginalSender:       formatParticipantID(invoice.Supplier.OIB),
		FinalRecipient:       formatParticipantID(invoice.Customer.OIB),
		RecipientAS4Endpoint: deliverability.ASEndpoint,
		Payload:              payload,
		PayloadID:            fmt.Sprintf("invoice-%s", invoice.ID),
		ConversationID:       invoice.ID,
	}

	// Update invoice status to sending
	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusSending); err != nil {
		result.Error = fmt.Sprintf("status transition failed: %v", err)
		result.Status = invoice.StatusDelivery
		return result, fmt.Errorf("status transition failed: %w", err)
	}
	invoice.UpdatedAt = time.Now()

	// Save updated invoice
	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
			result.Error = fmt.Sprintf("failed to save invoice: %v", err)
			result.Status = invoice.StatusDelivery
			return result, fmt.Errorf("failed to save invoice: %w", err)
		}
	}

	// Send via AS4
	var as4Resp *as4.SendResponse
	if s.as4Client != nil {
		as4Resp, err = s.as4Client.Send(ctx, req)
		if err != nil {
			result.Error = fmt.Sprintf("AS4 send failed: %v", err)
			_ = invoice.TransitionDeliveryStatus(models.DeliveryStatusFailed)
			result.Status = models.DeliveryStatusFailed
			return result, fmt.Errorf("AS4 send failed: %w", err)
		}
	} else {
		result.Error = "AS4 client not configured"
		_ = invoice.TransitionDeliveryStatus(models.DeliveryStatusFailed)
		result.Status = models.DeliveryStatusFailed
		return result, fmt.Errorf("AS4 client not configured")
	}

	// Update invoice status based on AS4 response
	if as4Resp.Success {
		if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusSent); err != nil {
			result.Error = fmt.Sprintf("status transition failed: %v", err)
			result.Status = invoice.StatusDelivery
			return result, fmt.Errorf("status transition failed: %w", err)
		}
		result.Success = true
		result.MessageID = as4Resp.MessageID
		result.Receipt = as4Resp.Receipt
	} else {
		if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusFailed); err != nil {
			result.Error = fmt.Sprintf("status transition failed: %v", err)
			result.Status = invoice.StatusDelivery
			return result, fmt.Errorf("status transition failed: %w", err)
		}
		result.Error = as4Resp.Error
		result.Receipt = as4Resp.Receipt
	}

	result.Status = invoice.StatusDelivery
	invoice.UpdatedAt = time.Now()

	// Save updated invoice
	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
			// Log invoice update failure after send but don't fail the operation
			s.logger.LogAttrs(ctx, slog.LevelError,
				"failed to update invoice after AS4 send",
				slog.String("invoice_id", invoice.ID),
				slog.String("tenant_id", invoice.TenantID),
				slog.String("tracking_identifier", invoice.TrackingIdentifier),
				slog.String("status", string(invoice.StatusDelivery)),
				slog.Bool("as4_success", as4Resp.Success),
				slog.String("error", err.Error()),
			)
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"tracking_identifier": invoice.TrackingIdentifier,
			"message_id":          as4Resp.MessageID,
			"recipient_oib":       invoice.Customer.OIB,
			"amount":              invoice.Totals.GrossAmount,
			"currency":            invoice.Currency,
		}
		if as4Resp.Success {
			_ = s.auditLogger.Log(ctx, &models.AuditLog{
				ActorID:    actorID,
				TenantID:   invoice.TenantID,
				Action:     models.AuditActionInvoiceSent,
				TargetType: "invoice",
				TargetID:   invoice.ID,
				Success:    true,
				Details:    details,
			})
		} else {
			_ = s.auditLogger.Log(ctx, &models.AuditLog{
				ActorID:    actorID,
				TenantID:   invoice.TenantID,
				Action:     models.AuditActionInvoiceSent,
				TargetType: "invoice",
				TargetID:   invoice.ID,
				Success:    false,
				Details:    details,
			})
		}
	}

	return result, nil
}

// SendBulk sends multiple invoices as eRačun via AS4.
// Each invoice is sent independently; failures are collected and returned.
func (s *OutboundService) SendBulk(ctx context.Context, invoices []*models.Invoice, actorID string) ([]*SendResult, error) {
	results := make([]*SendResult, len(invoices))

	for i, invoice := range invoices {
		result, err := s.SendInvoice(ctx, invoice, actorID)
		if err != nil {
			result.Error = fmt.Sprintf("send failed: %v", err)
		}
		results[i] = result
	}

	return results, nil
}

// PrepareToSend prepares an invoice for sending by:
// 1. Validating the invoice
// 2. Checking recipient deliverability
// 3. Generating tracking identifier
// 4. Returning send readiness information
func (s *OutboundService) PrepareToSend(ctx context.Context, invoice *models.Invoice) (*SendReadiness, error) {
	readiness := &SendReadiness{
		Ready:      true,
		CanSendER:  true,
		NextAction: "Review and send",
	}

	// Validate invoice
	if s.invoiceRepo != nil {
		invoiceService := NewInvoiceService(s.invoiceRepo, nil, nil, s.auditLogger)
		if validationErrors := invoiceService.ValidateForSend(invoice); validationErrors != nil {
			readiness.Ready = false
			readiness.CanSendER = false
			readiness.Missing = append(readiness.Missing, validationErrorsToFields(validationErrors)...)
			readiness.Reason = "Invoice validation failed"
			readiness.NextAction = "Fix validation errors"
			return readiness, nil
		}
	}

	// Check recipient deliverability
	if s.deliveryService != nil {
		var validationErrors []error
		deliverability, validationErrors, err := s.deliveryService.CheckInvoiceDeliverability(ctx, invoice, nil)
		if err != nil {
			readiness.Ready = false
			readiness.CanSendER = false
			readiness.Reason = fmt.Sprintf("Deliverability check failed: %v", err)
			readiness.NextAction = "Contact support"
			return readiness, nil
		}
		if len(validationErrors) > 0 {
			readiness.Ready = false
			readiness.CanSendER = false
			readiness.Invalid = append(readiness.Invalid, validationErrorsToFields(validationErrors)...)
			readiness.Reason = "Invoice validation failed"
			readiness.NextAction = "Fix validation errors"
			return readiness, nil
		}
		if !deliverability.Deliverable {
			readiness.Ready = false
			readiness.CanSendER = false
			readiness.Reason = deliverability.Reason
			readiness.Warnings = append(readiness.Warnings, deliverability.Reason)

			// Check if fallback is available
			if deliverability.CanUseFallback {
				readiness.CanFallback = true
				readiness.FallbackReason = deliverability.ReasonCode
				readiness.NextAction = "Use fallback to paper invoice or PDF with eIzvještavanje"
			} else {
				readiness.NextAction = "Contact support (recipient not in AMS and fallback not available)"
			}
			return readiness, nil
		}
	}

	// Generate tracking identifier if needed
	if invoice.TrackingIdentifier == "" {
		invoice.TrackingIdentifier = as4.GenerateTrackingIdentifier(s.gatewayOIB)
	}

	return readiness, nil
}

// GetTrackingInfo returns tracking information for an invoice
func (s *OutboundService) GetTrackingInfo(invoice *models.Invoice) *TrackingInfo {
	return &TrackingInfo{
		InvoiceID:          invoice.ID,
		TrackingIdentifier: invoice.TrackingIdentifier,
		Status:             invoice.StatusDelivery,
		CreatedAt:          invoice.CreatedAt,
		UpdatedAt:          invoice.UpdatedAt,
	}
}

// TrackingInfo contains tracking information for a sent invoice
type TrackingInfo struct {
	InvoiceID          string                `json:"invoice_id"`
	TrackingIdentifier string                `json:"tracking_identifier"`
	Status             models.DeliveryStatus `json:"status"`
	CreatedAt          time.Time             `json:"created_at"`
	UpdatedAt          time.Time             `json:"updated_at"`
}

// formatParticipantID formats an OIB as an ISO6523 participant identifier
func formatParticipantID(oib string) string {
	return fmt.Sprintf("iso6523-actorid-upis::9934:%s", oib)
}

// validationErrorsToFields extracts field names from validation errors
func validationErrorsToFields(validationErrors []error) []string {
	fields := make([]string, 0, len(validationErrors))
	for _, err := range validationErrors {
		// Extract field name from error message
		// Format: "field_name: error message"
		msg := err.Error()
		if colon := indexOf(msg, ':'); colon > 0 {
			fields = append(fields, trimSpace(msg[:colon]))
		} else {
			fields = append(fields, "unknown")
		}
	}
	return fields
}

func indexOf(s string, ch rune) int {
	for i, c := range s {
		if c == ch {
			return i
		}
	}
	return -1
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
