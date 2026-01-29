package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/queue"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/logging"
)

// RecipientFiscalizationScheduler handles scheduling and monitoring of recipient fiscalization.
// Per Croatian law, inbound invoices must be fiscalized within 5 working days of receipt.
type RecipientFiscalizationScheduler struct {
	// Dependencies
	fiscalizationService *FiscalizationService
	invoiceRepo          InvoiceRepository
	jobQueue             *queue.Queue
	auditLogger          AuditLogger

	// Configuration
	slaConfig *models.SLAConfig

	// Monitoring
	mu           sync.RWMutex
	isRunning    bool
	stopCh       chan struct{}
	slaMonitorWG sync.WaitGroup

	// Logging
	logger *logging.SchedulerLogger
}

// NewRecipientFiscalizationScheduler creates a new recipient fiscalization scheduler
func NewRecipientFiscalizationScheduler(
	fiscalizationService *FiscalizationService,
	invoiceRepo InvoiceRepository,
	jobQueue *queue.Queue,
	auditLogger AuditLogger,
	slaConfig *models.SLAConfig,
	logger *logging.SchedulerLogger,
) *RecipientFiscalizationScheduler {
	if slaConfig == nil {
		slaConfig = models.DefaultSLAConfig()
	}

	return &RecipientFiscalizationScheduler{
		fiscalizationService: fiscalizationService,
		invoiceRepo:          invoiceRepo,
		jobQueue:             jobQueue,
		auditLogger:          auditLogger,
		slaConfig:            slaConfig,
		stopCh:               make(chan struct{}),
		logger:               logger,
	}
}

// Start begins the scheduler's monitoring loop
func (s *RecipientFiscalizationScheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isRunning {
		return fmt.Errorf("scheduler already running")
	}

	s.isRunning = true

	// Start SLA monitoring loop
	s.slaMonitorWG.Add(1)
	go s.slaMonitorLoop(ctx)

	s.logger.LogSchedulerStarted(ctx)

	return nil
}

// Stop gracefully shuts down the scheduler
func (s *RecipientFiscalizationScheduler) Stop(ctx context.Context) error {
	s.mu.Lock()
	if !s.isRunning {
		s.mu.Unlock()
		return nil
	}
	s.isRunning = false
	s.mu.Unlock()

	// Signal stop
	close(s.stopCh)

	// Wait for monitor loop to finish
	done := make(chan struct{})
	go func() {
		s.slaMonitorWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.logger.LogSchedulerStopped(ctx)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ScheduleRecipientFiscalization queues a recipient fiscalization job for an inbound invoice
func (s *RecipientFiscalizationScheduler) ScheduleRecipientFiscalization(
	ctx context.Context,
	invoice *models.Invoice,
	receivedAt time.Time,
) error {
	// Validate invoice is inbound
	if !invoice.IsInbound() {
		return &errors.ErrFiscalizationInvalidInvoice{
			InvoiceID: invoice.ID,
			Reason:    "recipient fiscalization only applies to inbound invoices",
		}
	}

	// Check if already fiscalized
	if invoice.StatusFiscalizationRecipient == models.FiscalizationStatusAccepted {
		s.logger.LogAlreadyFiscalized(ctx, invoice.ID, invoice.TenantID)
		return nil
	}

	// Calculate deadline (5 working days)
	deadlineAt := s.fiscalizationService.CalculateRecipientFiscalizationDeadline(receivedAt)

	// Create the job
	job := &models.Job{
		Type:     models.JobType(models.JobTypeFiscalizationRecipient),
		Payload:  map[string]interface{}{},
		Priority: 10, // High priority due to legal SLA
		TenantID: invoice.TenantID,
	}

	// Marshal payload into job
	job.Payload["invoice_id"] = invoice.ID
	job.Payload["invoice_number"] = invoice.InvoiceNumber
	job.Payload["tenant_id"] = invoice.TenantID
	job.Payload["received_at"] = receivedAt.Format(time.RFC3339)
	job.Payload["deadline_at"] = deadlineAt.Format(time.RFC3339)
	job.Payload["operator_oib"] = "" // Will be set from tenant config
	job.Payload["environment"] = "demo" // Will be set from tenant config

	// Idempotency key to prevent duplicate jobs
	job.IdempotencyKey = fmt.Sprintf("recipient-fiscalization-%s", invoice.ID)

	// Enqueue the job
	if err := s.jobQueue.Enqueue(ctx, job); err != nil {
		s.logger.LogScheduleFailed(ctx, invoice.ID, invoice.TenantID, err)
		return fmt.Errorf("failed to schedule recipient fiscalization: %w", err)
	}

	s.logger.LogScheduled(ctx, invoice.ID, invoice.TenantID, deadlineAt)

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     "system",
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionFiscalizationScheduled,
			TargetType:  "invoice",
			TargetID:    invoice.ID,
			Success:     true,
			Details: map[string]interface{}{
				"fiscalization_type": "recipient",
				"deadline_at":        deadlineAt,
				"invoice_number":     invoice.InvoiceNumber,
			},
		})
	}

	return nil
}

// slaMonitorLoop periodically checks SLA status and escalates as needed
func (s *RecipientFiscalizationScheduler) slaMonitorLoop(ctx context.Context) {
	defer s.slaMonitorWG.Done()

	ticker := time.NewTicker(15 * time.Minute) // Check every 15 minutes
	defer ticker.Stop()

	// Do initial check on startup
	s.checkSLAStatuses(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkSLAStatuses(ctx)
		}
	}
}

// checkSLAStatuses checks SLA status for all pending recipient fiscalizations
func (s *RecipientFiscalizationScheduler) checkSLAStatuses(ctx context.Context) {
	// In a real implementation, you would:
	// 1. Query for all invoices requiring recipient fiscalization
	// 2. Check their SLA status
	// 3. Log/alert for at-risk and overdue items
	// 4. Trigger escalation actions for overdue items

	s.logger.LogSLACheckPerformed(ctx, 0, 0, 0) // Placeholder
}

// GetSLAStatus retrieves the SLA status for a specific invoice
func (s *RecipientFiscalizationScheduler) GetSLAStatus(
	ctx context.Context,
	tenantID, invoiceID string,
) (*models.RecipientFiscalizationSLA, error) {
	invoice, err := s.invoiceRepo.GetByID(ctx, tenantID, invoiceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get invoice: %w", err)
	}

	// In production, you'd retrieve the received_at time from the inbound message record
	receivedAt := invoice.IssueDate // Using issue date as fallback
	deadlineAt := s.fiscalizationService.CalculateRecipientFiscalizationDeadline(receivedAt)

	now := time.Now()
	sla := &models.RecipientFiscalizationSLA{
		InvoiceID:           invoice.ID,
		InvoiceNumber:       invoice.InvoiceNumber,
		TenantID:            invoice.TenantID,
		FiscalizationStatus: invoice.StatusFiscalizationRecipient,
		ReceivedAt:          receivedAt,
		DeadlineAt:          deadlineAt,
		TimeRemaining:       deadlineAt.Sub(now),
	}

	sla.Status = sla.CalculateSLAStatus()

	return sla, nil
}

// GetSLAReport retrieves a comprehensive SLA report for a tenant
func (s *RecipientFiscalizationScheduler) GetSLAReport(
	ctx context.Context,
	tenantID string,
) (*SLAReport, error) {
	// In production, you'd query for all pending recipient fiscalizations
	// and compile a comprehensive report

	return &SLAReport{
		TenantID:       tenantID,
		GeneratedAt:    time.Now(),
		TotalPending:   0,
		AtRisk:         0,
		Overdue:        0,
		OK:             0,
		Failed:         0,
		Fiscalized:     0,
	}, nil
}

// SLAReport represents a comprehensive SLA status report
type SLAReport struct {
	TenantID    string    `json:"tenant_id"`
	GeneratedAt time.Time `json:"generated_at"`

	// Counts by status
	TotalPending int `json:"total_pending"`
	AtRisk       int `json:"at_risk"`
	Overdue      int `json:"overdue"`
	OK           int `json:"ok"`
	Failed       int `json:"failed"`
	Fiscalized   int `json:"fiscalized"`

	// Details for problematic items
	AtRiskItems  []*models.RecipientFiscalizationSLA `json:"at_risk_items,omitempty"`
	OverdueItems []*models.RecipientFiscalizationSLA `json:"overdue_items,omitempty"`
	FailedItems  []*models.RecipientFiscalizationSLA `json:"failed_items,omitempty"`
}

// RecipientFiscalizationHandler is the job handler for recipient fiscalization jobs
func RecipientFiscalizationHandler(
	svc *FiscalizationService,
	invoiceRepo InvoiceRepository,
	auditLogger AuditLogger,
) queue.JobHandler {
	return func(ctx context.Context, job *models.Job) error {
		// Extract job payload
		invoiceID, ok := job.Payload["invoice_id"].(string)
		if !ok {
			return fmt.Errorf("missing invoice_id in job payload")
		}

		tenantID, _ := job.Payload["tenant_id"].(string)
		deadlineAtStr, _ := job.Payload["deadline_at"].(string)

		// Parse deadline
		deadlineAt, err := time.Parse(time.RFC3339, deadlineAtStr)
		if err != nil {
			return fmt.Errorf("invalid deadline_at format: %w", err)
		}

		// Check if we're past the SLA deadline
		if time.Now().After(deadlineAt) {
			// Log that we're processing past SLA, but still attempt fiscalization
			if auditLogger != nil {
				_ = auditLogger.Log(ctx, &models.AuditLog{
					ActorID:     "system",
					TenantID:    tenantID,
					Action:      models.AuditActionFiscalizationSLABreach,
					TargetType:  "invoice",
					TargetID:    invoiceID,
					Success:     false,
					Details: map[string]interface{}{
						"deadline_at":  deadlineAt,
						"processed_at": time.Now(),
					},
				})
			}
		}

		// In production, you would:
		// 1. Load the invoice
		// 2. Extract the recipient fiscalization dataset
		// 3. Build the fiscalization request
		// 4. Submit to the fiscalization web service
		// 5. Store the response
		// 6. Update the invoice status

		// For now, this is a placeholder implementation
		return nil
	}
}
