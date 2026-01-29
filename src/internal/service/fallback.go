package service

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/queue"
	apperrors "fisky/src/pkg/errors"
)

// FallbackService handles the eIzvještavanje fallback flow when a recipient
// is not discoverable in AMS. This is required per Croatian law:
// - If you can't issue eRačun because the recipient identifier isn't available in AMS,
//   the issuer isn't liable for not issuing eRačun
// - Can issue a paper invoice instead
// - Must send data via eIzvještavanje
type FallbackService struct {
	invoiceRepo     InvoiceRepository
	queue           *queue.Queue
	auditLogger     AuditLogger
	deliveryService *DeliveryService
}

// NewFallbackService creates a new fallback service
func NewFallbackService(
	invoiceRepo InvoiceRepository,
	q *queue.Queue,
	auditLogger AuditLogger,
	deliveryService *DeliveryService,
) *FallbackService {
	return &FallbackService{
		invoiceRepo:     invoiceRepo,
		queue:           q,
		auditLogger:     auditLogger,
		deliveryService: deliveryService,
	}
}

// NewFallbackServiceLite creates a minimal fallback service for testing
func NewFallbackServiceLite() *FallbackService {
	return &FallbackService{}
}

// FallbackMethod represents the method used for fallback invoice delivery
type FallbackMethod string

const (
	FallbackMethodPaper    FallbackMethod = "paper"     // Physical paper invoice
	FallbackMethodPDFEmail FallbackMethod = "pdf_email" // PDF sent via email
	FallbackMethodOther    FallbackMethod = "other"     // Other method
)

// FallbackRequest represents a request to initiate fallback flow
type FallbackRequest struct {
	// Invoice is the invoice that needs fallback
	Invoice *models.Invoice

	// Reason is why fallback is needed (e.g., "AMS_NOT_FOUND", "MPS_NOT_FOUND")
	Reason string

	// Method is how the fallback invoice will be delivered
	Method FallbackMethod

	// ActorID is the user initiating the fallback
	ActorID string

	// AutoQueueReport indicates if eIzvještavanje should be queued automatically
	AutoQueueReport bool
}

// FallbackResult represents the result of a fallback operation
type FallbackResult struct {
	// Success indicates if the fallback was initiated successfully
	Success bool

	// InvoiceID is the invoice that was processed
	InvoiceID string

	// Status is the new delivery status
	Status models.DeliveryStatus

	// QueuedForReporting indicates if eIzvještavanje was queued
	QueuedForReporting bool

	// JobID is the queued job ID (if applicable)
	JobID string

	// Error contains any error message
	Error string

	// Timestamp is when the fallback was initiated
	Timestamp time.Time
}

// InitiateFallback initiates the fallback flow for an invoice when the recipient
// is not discoverable in AMS.
//
// The flow is:
// 1. Validate invoice is ready for fallback
// 2. Transition status to fallback_pending
// 3. Store fallback reason and method
// 4. Optionally queue eIzvještavanje job
// 5. Log audit event
func (s *FallbackService) InitiateFallback(ctx context.Context, req *FallbackRequest) (*FallbackResult, error) {
	result := &FallbackResult{
		InvoiceID: req.Invoice.ID,
		Timestamp: time.Now(),
	}

	// Validate invoice
	if err := s.validateForFallback(req.Invoice); err != nil {
		result.Error = fmt.Sprintf("validation failed: %v", err)
		return result, fmt.Errorf("invoice validation failed: %w", err)
	}

	// Check if fallback is appropriate (domestic recipient with OIB)
	if !req.Invoice.CustomerIsDomestic() || !req.Invoice.CustomerHasOIB() {
		result.Error = "fallback is only applicable for domestic recipients with OIB"
		return result, fmt.Errorf("fallback not applicable: invoice is not for a domestic recipient with OIB")
	}

	// Transition to fallback_pending
	if err := req.Invoice.TransitionDeliveryStatus(models.DeliveryStatusFallbackPending); err != nil {
		result.Error = fmt.Sprintf("status transition failed: %v", err)
		result.Status = req.Invoice.StatusDelivery
		return result, fmt.Errorf("status transition failed: %w", err)
	}

	// Store fallback details
	req.Invoice.FallbackReason = req.Reason
	req.Invoice.FallbackMethod = string(req.Method)
	req.Invoice.UpdatedAt = time.Now()

	// Save updated invoice
	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Update(ctx, req.Invoice); err != nil {
			result.Error = fmt.Sprintf("failed to save invoice: %v", err)
			result.Status = req.Invoice.StatusDelivery
			return result, fmt.Errorf("failed to save invoice: %w", err)
		}
	}

	result.Status = models.DeliveryStatusFallbackPending
	result.Success = true

	// Queue eIzvještavanje job if requested
	if req.AutoQueueReport && s.queue != nil {
		jobID, err := s.queueFallbackReport(ctx, req.Invoice)
		if err != nil {
			// Log error but don't fail the fallback initiation
			// The report can be queued later
			_ = err
		} else {
			result.QueuedForReporting = true
			result.JobID = jobID
			// Transition to queued state
			_ = req.Invoice.TransitionReportingStatus(models.ReportingStatusQueuedFallbackERacun)
			if s.invoiceRepo != nil {
				_ = s.invoiceRepo.Update(ctx, req.Invoice)
			}
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"fallback_reason": req.Reason,
			"fallback_method": req.Method,
			"recipient_oib":   req.Invoice.Customer.OIB,
			"amount":          req.Invoice.Totals.GrossAmount,
			"currency":        req.Invoice.Currency,
			"queued_report":   result.QueuedForReporting,
		}
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     req.ActorID,
			TenantID:    req.Invoice.TenantID,
			Action:      models.AuditActionInvoiceFallback,
			TargetType:  "invoice",
			TargetID:    req.Invoice.ID,
			Success:     true,
			Details:     details,
		})
	}

	return result, nil
}

// MarkFallbackIssued marks the fallback invoice as issued (e.g., paper sent, PDF emailed)
func (s *FallbackService) MarkFallbackIssued(ctx context.Context, invoice *models.Invoice, actorID string) error {
	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusFallbackIssued); err != nil {
		return fmt.Errorf("status transition failed: %w", err)
	}

	now := time.Now()
	invoice.FallbackIssuedAt = &now
	invoice.UpdatedAt = now

	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
			return fmt.Errorf("failed to save invoice: %w", err)
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"fallback_method": invoice.FallbackMethod,
			"recipient_oib":   invoice.Customer.OIB,
		}
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     actorID,
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionInvoiceFallbackIssued,
			TargetType:  "invoice",
			TargetID:    invoice.ID,
			Success:     true,
			Details:     details,
		})
	}

	return nil
}

// QueueFallbackReport queues an eIzvještavanje job for "could not issue eRačun"
func (s *FallbackService) QueueFallbackReport(ctx context.Context, invoice *models.Invoice, actorID string) (string, error) {
	if s.queue == nil {
		return "", fmt.Errorf("queue not configured")
	}

	// Check if already queued
	if invoice.StatusReporting == models.ReportingStatusQueuedFallbackERacun ||
		invoice.StatusReporting == models.ReportingStatusReportedFallbackERacun {
		return "", &apperrors.ErrDuplicateJob{
			IdempotencyKey: fmt.Sprintf("fallback-report-%s", invoice.ID),
		}
	}

	jobID, err := s.queueFallbackReport(ctx, invoice)
	if err != nil {
		return "", err
	}

	// Update reporting status
	if err := invoice.TransitionReportingStatus(models.ReportingStatusQueuedFallbackERacun); err != nil {
		return "", fmt.Errorf("failed to update reporting status: %w", err)
	}

	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
			return "", fmt.Errorf("failed to save invoice: %w", err)
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"job_id":        jobID,
			"invoice_id":    invoice.ID,
			"invoice_number": invoice.InvoiceNumber,
			"recipient_oib": invoice.Customer.OIB,
			"amount":        invoice.Totals.GrossAmount,
		}
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     actorID,
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionReportQueued,
			TargetType:  "invoice",
			TargetID:    invoice.ID,
			Success:     true,
			Details:     details,
		})
	}

	return jobID, nil
}

// queueFallbackReport creates and enqueues a job for eIzvještavanje submission
func (s *FallbackService) queueFallbackReport(ctx context.Context, invoice *models.Invoice) (string, error) {
	// Create job payload
	payload := map[string]interface{}{
		"invoice_id":     invoice.ID,
		"invoice_number": invoice.InvoiceNumber,
		"report_type":    "fallback_eracun",
		"recipient_oib":  invoice.Customer.OIB,
		"issue_date":     invoice.IssueDate,
		"amount":         invoice.Totals.GrossAmount,
		"currency":       invoice.Currency,
		"fallback_reason": invoice.FallbackReason,
		"fallback_method": invoice.FallbackMethod,
	}

	job := &models.Job{
		Type:           models.JobTypeReportFallbackERacun,
		TenantID:       invoice.TenantID,
		TrackingID:     invoice.TrackingIdentifier,
		Payload:        payload,
		IdempotencyKey: fmt.Sprintf("fallback-report-%s", invoice.ID),
		Priority:       5, // Medium priority
	}

	if err := s.queue.Enqueue(ctx, job); err != nil {
		return "", fmt.Errorf("failed to queue fallback report: %w", err)
	}

	return job.ID, nil
}

// validateForFallback validates that an invoice is ready for fallback
func (s *FallbackService) validateForFallback(invoice *models.Invoice) error {
	// Must be an outbound invoice
	if !invoice.IsOutbound() {
		return fmt.Errorf("only outbound invoices can use fallback")
	}

	// Must have valid invoice number
	if invoice.InvoiceNumber == "" {
		return fmt.Errorf("invoice number is required")
	}

	// Must have customer OIB
	if !invoice.CustomerHasOIB() {
		return fmt.Errorf("customer OIB is required for fallback")
	}

	// Must be domestic
	if !invoice.CustomerIsDomestic() {
		return fmt.Errorf("fallback is only for domestic recipients")
	}

	// Must have KPD complete
	if !invoice.HasKPDComplete() {
		return fmt.Errorf("all line items must have KPD codes")
	}

	// Must have due date
	if !invoice.HasDueDate() {
		return fmt.Errorf("due date is required for fallback")
	}

	return nil
}

// GetFallbackStatus returns the current fallback status of an invoice
type FallbackStatus struct {
	InvoiceID          string                      `json:"invoice_id"`
	Status             models.DeliveryStatus       `json:"status"`
	ReportingStatus    models.ReportingStatus      `json:"reporting_status"`
	FallbackReason     string                      `json:"fallback_reason,omitempty"`
	FallbackMethod     string                      `json:"fallback_method,omitempty"`
	FallbackIssuedAt   *time.Time                  `json:"fallback_issued_at,omitempty"`
	eIzvjestavanjeID   string                      `json:"eizvjestavanje_id,omitempty"`
	CanIssueFallback   bool                        `json:"can_issue_fallback"`
	CanQueueReport     bool                        `json:"can_queue_report"`
	CanConvertToERacun bool                        `json:"can_convert_to_eracun"`
	ConvertedToERacunAt *time.Time                 `json:"converted_to_eracun_at,omitempty"`
	ConversionNote     string                      `json:"conversion_note,omitempty"`
}

// GetFallbackStatus returns detailed fallback status for an invoice
func (s *FallbackService) GetFallbackStatus(invoice *models.Invoice) *FallbackStatus {
	status := &FallbackStatus{
		InvoiceID:           invoice.ID,
		Status:              invoice.StatusDelivery,
		ReportingStatus:     invoice.StatusReporting,
		FallbackReason:      invoice.FallbackReason,
		FallbackMethod:      invoice.FallbackMethod,
		FallbackIssuedAt:    invoice.FallbackIssuedAt,
		eIzvjestavanjeID:    invoice.EIzvjestavanjeID,
		CanConvertToERacun:  invoice.CanConvertToERacun(),
		ConvertedToERacunAt: invoice.ConvertedToERacunAt,
		ConversionNote:      invoice.ConversionNote,
	}

	// Determine what actions are available
	status.CanIssueFallback = invoice.StatusDelivery == models.DeliveryStatusReadyToSend ||
		invoice.StatusDelivery == models.DeliveryStatusDraft

	status.CanQueueReport = invoice.StatusDelivery == models.DeliveryStatusFallbackPending ||
		invoice.StatusDelivery == models.DeliveryStatusFallbackIssued

	return status
}

// ConvertToERacunResult represents the result of converting a fallback invoice to eRačun
type ConvertToERacunResult struct {
	// Success indicates if conversion was successful
	Success bool

	// InvoiceID is the invoice that was converted
	InvoiceID string

	// CanConvert indicates if the invoice is eligible for conversion
	CanConvert bool

	// Reason explains why conversion is not possible
	Reason string

	// Status is the new delivery status after conversion
	Status models.DeliveryStatus

	// Timestamp is when the conversion was initiated
	Timestamp time.Time
}

// CheckConvertToERacunEligibility checks if a fallback invoice can now be sent as eRačun
// by verifying that the recipient has registered in AMS
func (s *FallbackService) CheckConvertToERacunEligibility(ctx context.Context, invoice *models.Invoice, deliveryService *DeliveryService) (*ConvertToERacunResult, error) {
	result := &ConvertToERacunResult{
		InvoiceID: invoice.ID,
		Timestamp: time.Now(),
	}

	// Check if invoice is in fallback flow
	if !invoice.InFallbackFlow() {
		result.Reason = "Invoice is not in fallback flow"
		return result, nil
	}

	// Check if invoice can be converted
	if !invoice.CanConvertToERacun() {
		result.Reason = "Invoice cannot be converted from fallback (status: " + string(invoice.StatusDelivery) + ")"
		return result, nil
	}

	// Check recipient deliverability
	if deliveryService == nil {
		result.Reason = "Delivery service not available"
		return result, nil
	}

	deliverability, err := deliveryService.CheckDeliverability(ctx, invoice.Customer.OIB, true)
	if err != nil {
		result.Reason = "Failed to check recipient deliverability: " + err.Error()
		return result, nil
	}

	if !deliverability.Deliverable {
		result.Reason = "Recipient still not discoverable in AMS: " + deliverability.Reason
		return result, nil
	}

	// Recipient is now discoverable!
	result.CanConvert = true
	result.Success = true
	result.Status = models.DeliveryStatusReadyToSend
	result.Reason = "Recipient is now discoverable in AMS"

	return result, nil
}

// PrepareForERacunSend prepares a fallback invoice for sending as eRačun
// This transitions the invoice from fallback_issued/fallback_reported to ready_to_send
func (s *FallbackService) PrepareForERacunSend(ctx context.Context, invoice *models.Invoice, actorID string, conversionNote string) (*ConvertToERacunResult, error) {
	result := &ConvertToERacunResult{
		InvoiceID: invoice.ID,
		Timestamp: time.Now(),
	}

	// Check if invoice can be converted
	if !invoice.CanConvertToERacun() {
		result.Reason = "Invoice cannot be converted from fallback (status: " + string(invoice.StatusDelivery) + ")"
		return result, fmt.Errorf("cannot convert invoice: %s", result.Reason)
	}

	// Check recipient deliverability
	if s.deliveryService == nil {
		result.Reason = "Delivery service not configured"
		return result, fmt.Errorf("delivery service not configured")
	}

	deliverability, err := s.deliveryService.CheckDeliverability(ctx, invoice.Customer.OIB, true)
	if err != nil {
		result.Reason = "Failed to check recipient deliverability: " + err.Error()
		return result, fmt.Errorf("deliverability check failed: %w", err)
	}

	if !deliverability.Deliverable {
		result.Reason = "Recipient still not discoverable in AMS: " + deliverability.Reason
		return result, fmt.Errorf("recipient not discoverable: %s", deliverability.Reason)
	}

	// Transition to ready_to_send
	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusReadyToSend); err != nil {
		result.Reason = "Status transition failed: " + err.Error()
		return result, fmt.Errorf("status transition failed: %w", err)
	}

	// Record conversion metadata
	now := time.Now()
	invoice.ConvertedToERacunAt = &now
	if conversionNote != "" {
		invoice.ConversionNote = conversionNote
	}
	invoice.UpdatedAt = now

	// Save updated invoice
	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
			result.Reason = "Failed to save invoice: " + err.Error()
			return result, fmt.Errorf("failed to save invoice: %w", err)
		}
	}

	result.Success = true
	result.CanConvert = true
	result.Status = models.DeliveryStatusReadyToSend
	result.Reason = "Invoice converted from fallback to eRačun"

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"previous_status":   "fallback",
			"new_status":        "ready_to_send",
			"fallback_reason":   invoice.FallbackReason,
			"fallback_method":   invoice.FallbackMethod,
			"fallback_issued_at": invoice.FallbackIssuedAt,
			"conversion_note":   conversionNote,
			"recipient_oib":     invoice.Customer.OIB,
		}
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     actorID,
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionInvoiceConvertedToERacun,
			TargetType:  "invoice",
			TargetID:    invoice.ID,
			Success:     true,
			Details:     details,
		})
	}

	return result, nil
}
