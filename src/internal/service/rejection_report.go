package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/queue"
	"fisky/src/internal/repo"
)

// ReportStorage stores monthly reporting payloads for evidence retention.
type ReportStorage interface {
	StoreRejectionReport(ctx context.Context, reportID string, data []byte) (location string, hash string, err error)
}

// ReportSubmitter submits monthly reports to the external reporting endpoint.
type ReportSubmitter interface {
	SubmitRejectionReport(ctx context.Context, payload []byte) (submissionID string, err error)
}

// RejectionReportService generates and submits monthly rejection reports.
type RejectionReportService struct {
	rejectionRepo repo.RejectionRepository
	invoiceRepo   repo.InvoiceRepository
	storage       ReportStorage
	submitter     ReportSubmitter
	queue         *queue.Queue
	evidenceRepo  repo.ReportEvidenceRepository
	auditLogger   AuditLogger
	now           func() time.Time
}

// NewRejectionReportService creates a new rejection report service.
func NewRejectionReportService(
	rejectionRepo repo.RejectionRepository,
	invoiceRepo repo.InvoiceRepository,
	storage ReportStorage,
	submitter ReportSubmitter,
	q *queue.Queue,
	evidenceRepo repo.ReportEvidenceRepository,
	auditLogger AuditLogger,
) *RejectionReportService {
	return &RejectionReportService{
		rejectionRepo: rejectionRepo,
		invoiceRepo:   invoiceRepo,
		storage:       storage,
		submitter:     submitter,
		queue:         q,
		evidenceRepo:  evidenceRepo,
		auditLogger:   auditLogger,
		now:           time.Now,
	}
}

// RejectionReportEvidence captures immutable report evidence metadata.
type RejectionReportEvidence struct {
	Location string
	Hash     string
	HashAlgo string
	ResponseLocation string
	ResponseHash     string
	ResponseHashAlgo string
	StoredAt time.Time
}

// RejectionReportEntry represents a single rejection entry in a monthly report.
type RejectionReportEntry struct {
	RejectionID       string  `json:"rejection_id"`
	InvoiceID         string  `json:"invoice_id"`
	InvoiceNumber     string  `json:"invoice_number,omitempty"`
	SupplierOIB       string  `json:"supplier_oib,omitempty"`
	SupplierName      string  `json:"supplier_name,omitempty"`
	CustomerOIB       string  `json:"customer_oib,omitempty"`
	CustomerName      string  `json:"customer_name,omitempty"`
	IssueDate         string  `json:"issue_date,omitempty"`
	RejectedAt        string  `json:"rejected_at"`
	Reason            string  `json:"reason"`
	Notes             string  `json:"notes,omitempty"`
	OriginalMessageID string  `json:"original_message_id,omitempty"`
	ResponseMessageID string  `json:"response_message_id,omitempty"`
	Amount            float64 `json:"amount,omitempty"`
	Currency          string  `json:"currency,omitempty"`
}

type rejectionReportPayload struct {
	ReportID        string                `json:"report_id"`
	TenantID        string                `json:"tenant_id"`
	Period          string                `json:"period"`
	GeneratedAt     string                `json:"generated_at"`
	GeneratedBy     string                `json:"generated_by"`
	TotalRejections int                   `json:"total_rejections"`
	Entries         []RejectionReportEntry `json:"entries"`
}

// RejectionReportDraft represents a generated draft report for review.
type RejectionReportDraft struct {
	ReportID        string
	TenantID        string
	Period          string
	GeneratedAt     time.Time
	GeneratedBy     string
	TotalRejections int
	Entries         []RejectionReportEntry
	Evidence        RejectionReportEvidence
	Payload         []byte
}

// RejectionReportSubmission represents a submitted report with evidence.
type RejectionReportSubmission struct {
	ReportID        string
	TenantID        string
	Period          string
	SubmittedAt     time.Time
	SubmittedBy     string
	SubmissionID    string
	TotalRejections int
	Evidence        RejectionReportEvidence
}

// GenerateRejectionReportDraft builds a draft report for the given period.
func (s *RejectionReportService) GenerateRejectionReportDraft(
	ctx context.Context,
	tenantID, period, actorID string,
) (*RejectionReportDraft, error) {
	now := s.nowUTC()
	normalizedPeriod, err := normalizeReportPeriod(period, now)
	if err != nil {
		return nil, err
	}

	payload, bundles, payloadBytes, err := s.buildRejectionReport(ctx, tenantID, normalizedPeriod, actorID, now)
	if err != nil {
		return nil, err
	}

	reportID := rejectionReportID(tenantID, normalizedPeriod)
	evidence, err := s.storeReport(
		ctx,
		tenantID,
		reportID,
		normalizedPeriod,
		payload.GeneratedBy,
		models.ReportEvidenceDraft,
		payloadBytes,
		nil,
		"",
		now,
	)
	if err != nil {
		return nil, err
	}

	draft := &RejectionReportDraft{
		ReportID:        reportID,
		TenantID:        tenantID,
		Period:          normalizedPeriod,
		GeneratedAt:     now,
		GeneratedBy:     payload.GeneratedBy,
		TotalRejections: len(bundles),
		Entries:         payload.Entries,
		Evidence:        evidence,
		Payload:         payloadBytes,
	}

	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    payload.GeneratedBy,
			TenantID:   tenantID,
			Action:     models.AuditActionReportRejectionGenerated,
			TargetType: "report",
			TargetID:   reportID,
			Success:    true,
			Details: map[string]interface{}{
				"period":          normalizedPeriod,
				"total_rejections": len(bundles),
				"location":        evidence.Location,
				"hash":            evidence.Hash,
			},
		})
	}

	return draft, nil
}

// SubmitRejectionReport submits the report and marks rejections as reported.
func (s *RejectionReportService) SubmitRejectionReport(
	ctx context.Context,
	tenantID, period, actorID string,
) (*RejectionReportSubmission, error) {
	now := s.nowUTC()
	normalizedPeriod, err := normalizeReportPeriod(period, now)
	if err != nil {
		return nil, err
	}

	payload, bundles, payloadBytes, err := s.buildRejectionReport(ctx, tenantID, normalizedPeriod, actorID, now)
	if err != nil {
		return nil, err
	}

	reportID := rejectionReportID(tenantID, normalizedPeriod)

	if s.storage == nil {
		return nil, fmt.Errorf("report storage not configured")
	}

	submissionID := fmt.Sprintf("rejection-report-%s-%d", normalizedPeriod, now.Unix())
	if s.submitter != nil {
		submissionID, err = s.submitter.SubmitRejectionReport(ctx, payloadBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to submit rejection report: %w", err)
		}
	}

	receiptBytes, err := buildReportReceipt(
		reportID,
		tenantID,
		normalizedPeriod,
		models.ReportTypeRejection,
		submissionID,
		now,
	)
	if err != nil {
		return nil, err
	}

	evidence, err := s.storeReport(
		ctx,
		tenantID,
		reportID,
		normalizedPeriod,
		payload.GeneratedBy,
		models.ReportEvidenceSubmission,
		payloadBytes,
		receiptBytes,
		submissionID,
		now,
	)
	if err != nil {
		return nil, err
	}

	for _, bundle := range bundles {
		bundle.rejection.MarkReported(normalizedPeriod)
		if err := s.rejectionRepo.Update(ctx, bundle.rejection); err != nil {
			return nil, fmt.Errorf("failed to update rejection %s: %w", bundle.rejection.ID, err)
		}

		if bundle.invoice != nil && s.invoiceRepo != nil {
			if err := bundle.invoice.TransitionReportingStatus(models.ReportingStatusReportedRejection); err == nil {
				bundle.invoice.UpdatedAt = now
				if err := s.invoiceRepo.Update(ctx, bundle.invoice); err != nil {
					return nil, fmt.Errorf("failed to update invoice %s: %w", bundle.invoice.ID, err)
				}
			}
		}
	}

	submission := &RejectionReportSubmission{
		ReportID:        reportID,
		TenantID:        tenantID,
		Period:          normalizedPeriod,
		SubmittedAt:     now,
		SubmittedBy:     payload.GeneratedBy,
		SubmissionID:    submissionID,
		TotalRejections: len(bundles),
		Evidence:        evidence,
	}

	if s.auditLogger != nil {
		details := map[string]interface{}{
			"period":           normalizedPeriod,
			"total_rejections": len(bundles),
			"submission_id":    submissionID,
			"location":         evidence.Location,
			"hash":             evidence.Hash,
		}
		if evidence.ResponseLocation != "" {
			details["response_location"] = evidence.ResponseLocation
		}
		if evidence.ResponseHash != "" {
			details["response_hash"] = evidence.ResponseHash
		}
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    payload.GeneratedBy,
			TenantID:   tenantID,
			Action:     models.AuditActionReportSubmitted,
			TargetType: "report",
			TargetID:   reportID,
			Success:    true,
			Details:    details,
		})
	}

	return submission, nil
}

// QueueRejectionReportSubmission enqueues a monthly rejection report submission job.
func (s *RejectionReportService) QueueRejectionReportSubmission(
	ctx context.Context,
	tenantID, period, approvedBy string,
) (string, error) {
	if s.queue == nil {
		return "", fmt.Errorf("queue not configured")
	}

	now := s.nowUTC()
	normalizedPeriod, err := normalizeReportPeriod(period, now)
	if err != nil {
		return "", err
	}

	reportID := rejectionReportID(tenantID, normalizedPeriod)

	payload := map[string]interface{}{
		"tenant_id":    tenantID,
		"period":       normalizedPeriod,
		"approved_by":  approvedBy,
		"report_id":    reportID,
		"report_type":  "rejection",
		"requested_at": now.Format(time.RFC3339),
	}

	job := &models.Job{
		Type:           models.JobTypeReportRejection,
		TenantID:       tenantID,
		Payload:        payload,
		IdempotencyKey: fmt.Sprintf("rejection-report-%s-%s", tenantID, normalizedPeriod),
		Priority:       5,
	}

	if err := s.queue.Enqueue(ctx, job); err != nil {
		return "", fmt.Errorf("failed to queue rejection report: %w", err)
	}

	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    coalesceActor(approvedBy),
			TenantID:   tenantID,
			Action:     models.AuditActionReportQueued,
			TargetType: "report",
			TargetID:   reportID,
			Success:    true,
			Details: map[string]interface{}{
				"period": normalizedPeriod,
				"job_id": job.ID,
			},
		})
	}

	return job.ID, nil
}

// HandleRejectionReportJob handles queued monthly rejection report jobs.
func (s *RejectionReportService) HandleRejectionReportJob(ctx context.Context, job *models.Job) error {
	if job == nil {
		return fmt.Errorf("job is required")
	}

	tenantID := payloadString(job.Payload, "tenant_id")
	period := payloadString(job.Payload, "period")
	approvedBy := payloadString(job.Payload, "approved_by")

	submission, err := s.SubmitRejectionReport(ctx, tenantID, period, approvedBy)
	if err != nil {
		return err
	}

	job.Result = map[string]interface{}{
		"report_id":        submission.ReportID,
		"submission_id":    submission.SubmissionID,
		"period":           submission.Period,
		"total_rejections": submission.TotalRejections,
	}

	return nil
}

type rejectionBundle struct {
	rejection *models.Rejection
	invoice   *models.Invoice
}

func (s *RejectionReportService) buildRejectionReport(
	ctx context.Context,
	tenantID, period, actorID string,
	now time.Time,
) (*rejectionReportPayload, []rejectionBundle, []byte, error) {
	if s.rejectionRepo == nil {
		return nil, nil, nil, fmt.Errorf("rejection repository not configured")
	}

	rejections, err := s.rejectionRepo.GetPendingForReporting(ctx, tenantID, period)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load pending rejections: %w", err)
	}

	bundles := make([]rejectionBundle, 0, len(rejections))
	for _, rejection := range rejections {
		bundle := rejectionBundle{rejection: rejection}
		if s.invoiceRepo != nil && rejection.InvoiceID != "" {
			invoice, err := s.invoiceRepo.GetByID(ctx, tenantID, rejection.InvoiceID)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("failed to load invoice %s: %w", rejection.InvoiceID, err)
			}
			bundle.invoice = invoice
		}
		bundles = append(bundles, bundle)
	}

	sort.Slice(bundles, func(i, j int) bool {
		left := bundles[i].rejection.RejectedAt
		right := bundles[j].rejection.RejectedAt
		if left.Equal(right) {
			return bundles[i].rejection.ID < bundles[j].rejection.ID
		}
		return left.Before(right)
	})

	entries := make([]RejectionReportEntry, 0, len(bundles))
	for _, bundle := range bundles {
		rejection := bundle.rejection
		entry := RejectionReportEntry{
			RejectionID:       rejection.ID,
			InvoiceID:         rejection.InvoiceID,
			RejectedAt:        rejection.RejectedAt.UTC().Format(time.RFC3339),
			Reason:            string(rejection.Reason),
			Notes:             rejection.Notes,
			OriginalMessageID: rejection.OriginalMessageID,
			ResponseMessageID: rejection.ResponseMessageID,
		}

		if bundle.invoice != nil {
			invoice := bundle.invoice
			entry.InvoiceNumber = invoice.InvoiceNumber
			entry.SupplierOIB = invoice.Supplier.OIB
			entry.SupplierName = invoice.Supplier.Name
			entry.CustomerOIB = invoice.Customer.OIB
			entry.CustomerName = invoice.Customer.Name
			if !invoice.IssueDate.IsZero() {
				entry.IssueDate = invoice.IssueDate.UTC().Format(time.RFC3339)
			}
			entry.Amount = invoice.Totals.GrossAmount
			entry.Currency = invoice.Currency
		}

		entries = append(entries, entry)
	}

	generatedBy := coalesceActor(actorID)

	payload := &rejectionReportPayload{
		ReportID:        rejectionReportID(tenantID, period),
		TenantID:        tenantID,
		Period:          period,
		GeneratedAt:     now.UTC().Format(time.RFC3339),
		GeneratedBy:     generatedBy,
		TotalRejections: len(entries),
		Entries:         entries,
	}

	payloadBytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to marshal report payload: %w", err)
	}

	return payload, bundles, payloadBytes, nil
}

func (s *RejectionReportService) storeReport(
	ctx context.Context,
	tenantID, reportID, period, actorID string,
	kind models.ReportEvidenceKind,
	payload []byte,
	response []byte,
	submissionID string,
	now time.Time,
) (RejectionReportEvidence, error) {
	hash := sha256.Sum256(payload)
	evidence := RejectionReportEvidence{
		Hash:     hex.EncodeToString(hash[:]),
		HashAlgo: "SHA-256",
	}

	storageID := fmt.Sprintf("%s-%s", reportID, kind)
	if s.storage != nil {
		location, storedHash, err := s.storage.StoreRejectionReport(ctx, storageID, payload)
		if err != nil {
			return evidence, fmt.Errorf("failed to store report evidence: %w", err)
		}

		evidence.Location = location
		if storedHash != "" {
			evidence.Hash = storedHash
		}
		evidence.StoredAt = now
	}

	if len(response) > 0 {
		responseHash := sha256.Sum256(response)
		evidence.ResponseHash = hex.EncodeToString(responseHash[:])
		evidence.ResponseHashAlgo = "SHA-256"
		if s.storage != nil {
			responseID := storageID + "-response"
			responseLocation, storedHash, err := s.storage.StoreRejectionReport(ctx, responseID, response)
			if err != nil {
				return evidence, fmt.Errorf("failed to store report response evidence: %w", err)
			}
			evidence.ResponseLocation = responseLocation
			if storedHash != "" {
				evidence.ResponseHash = storedHash
			}
		}
	}

	if s.evidenceRepo != nil {
		record := &models.ReportEvidence{
			ID:               generateReportEvidenceID(now),
			TenantID:         tenantID,
			ReportID:         reportID,
			ReportType:       models.ReportTypeRejection,
			Period:           period,
			Kind:             kind,
			ActorID:          coalesceActor(actorID),
			SubmissionID:     submissionID,
			PayloadLocation:  evidence.Location,
			PayloadHash:      evidence.Hash,
			PayloadHashAlgo:  evidence.HashAlgo,
			ResponseLocation: evidence.ResponseLocation,
			ResponseHash:     evidence.ResponseHash,
			ResponseHashAlgo: evidence.ResponseHashAlgo,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		if err := s.evidenceRepo.Create(ctx, record); err != nil {
			return evidence, fmt.Errorf("failed to persist report evidence: %w", err)
		}
	}

	return evidence, nil
}

func (s *RejectionReportService) nowUTC() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func normalizeReportPeriod(period string, now time.Time) (string, error) {
	if period == "" {
		period = previousMonthPeriod(now)
	}

	parsed, err := time.Parse("2006-01", period)
	if err != nil {
		return "", fmt.Errorf("invalid reporting period: %w", err)
	}

	return parsed.Format("2006-01"), nil
}

func previousMonthPeriod(now time.Time) string {
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	previousMonth := firstOfMonth.AddDate(0, -1, 0)
	return previousMonth.Format("2006-01")
}

func rejectionReportID(tenantID, period string) string {
	return fmt.Sprintf("rejection-report-%s-%s", tenantID, period)
}

type reportSubmissionReceipt struct {
	ReportID     string `json:"report_id"`
	TenantID     string `json:"tenant_id"`
	Period       string `json:"period"`
	ReportType   string `json:"report_type"`
	SubmissionID string `json:"submission_id"`
	SubmittedAt  string `json:"submitted_at"`
}

func buildReportReceipt(reportID, tenantID, period string, reportType models.ReportType, submissionID string, submittedAt time.Time) ([]byte, error) {
	receipt := reportSubmissionReceipt{
		ReportID:     reportID,
		TenantID:     tenantID,
		Period:       period,
		ReportType:   string(reportType),
		SubmissionID: submissionID,
		SubmittedAt:  submittedAt.UTC().Format(time.RFC3339),
	}

	payload, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal report receipt: %w", err)
	}

	return payload, nil
}

func payloadString(payload map[string]interface{}, key string) string {
	value, ok := payload[key]
	if !ok || value == nil {
		return ""
	}

	switch typed := value.(type) {
	case string:
		return typed
	case json.Number:
		return typed.String()
	default:
		return fmt.Sprintf("%v", typed)
	}
}

func coalesceActor(actorID string) string {
	if actorID == "" {
		return "system"
	}
	return actorID
}

func generateReportEvidenceID(now time.Time) string {
	return fmt.Sprintf("report-evidence-%d", now.UnixNano())
}
