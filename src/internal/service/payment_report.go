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

// PaymentReportStorage stores monthly payment reporting payloads for evidence retention.
type PaymentReportStorage interface {
	StorePaymentReport(ctx context.Context, reportID string, data []byte) (location string, hash string, err error)
}

// PaymentReportSubmitter submits monthly payment reports to the external reporting endpoint.
type PaymentReportSubmitter interface {
	SubmitPaymentReport(ctx context.Context, payload []byte) (submissionID string, err error)
}

// PaymentReportService generates and submits monthly payment reports.
type PaymentReportService struct {
	paymentRepo  repo.PaymentRepository
	invoiceRepo  repo.InvoiceRepository
	storage      PaymentReportStorage
	submitter    PaymentReportSubmitter
	queue        *queue.Queue
	evidenceRepo repo.ReportEvidenceRepository
	auditLogger  AuditLogger
	now          func() time.Time
}

// NewPaymentReportService creates a new payment report service.
func NewPaymentReportService(
	paymentRepo repo.PaymentRepository,
	invoiceRepo repo.InvoiceRepository,
	storage PaymentReportStorage,
	submitter PaymentReportSubmitter,
	q *queue.Queue,
	evidenceRepo repo.ReportEvidenceRepository,
	auditLogger AuditLogger,
) *PaymentReportService {
	return &PaymentReportService{
		paymentRepo: paymentRepo,
		invoiceRepo: invoiceRepo,
		storage:     storage,
		submitter:   submitter,
		queue:       q,
		evidenceRepo: evidenceRepo,
		auditLogger: auditLogger,
		now:         time.Now,
	}
}

// PaymentReportEvidence captures immutable report evidence metadata.
type PaymentReportEvidence struct {
	Location string
	Hash     string
	HashAlgo string
	ResponseLocation string
	ResponseHash     string
	ResponseHashAlgo string
	StoredAt time.Time
}

// PaymentReportEntry represents a single payment entry in a monthly report.
type PaymentReportEntry struct {
	PaymentID       string  `json:"payment_id"`
	InvoiceID       string  `json:"invoice_id"`
	InvoiceNumber   string  `json:"invoice_number,omitempty"`
	CustomerOIB     string  `json:"customer_oib,omitempty"`
	CustomerName    string  `json:"customer_name,omitempty"`
	IssueDate       string  `json:"issue_date,omitempty"`
	PaidAt          string  `json:"paid_at"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency,omitempty"`
	Method          string  `json:"method,omitempty"`
	Reference       string  `json:"reference,omitempty"`
	BankAccount     string  `json:"bank_account,omitempty"`
	PayerName       string  `json:"payer_name,omitempty"`
	PayerOIB        string  `json:"payer_oib,omitempty"`
}

type paymentReportPayload struct {
	ReportID      string                  `json:"report_id"`
	TenantID      string                  `json:"tenant_id"`
	Period        string                  `json:"period"`
	GeneratedAt   string                  `json:"generated_at"`
	GeneratedBy   string                  `json:"generated_by"`
	TotalPayments int                     `json:"total_payments"`
	TotalAmount   float64                 `json:"total_amount"`
	Entries       []PaymentReportEntry    `json:"entries"`
}

// PaymentReportDraft represents a generated draft report for review.
type PaymentReportDraft struct {
	ReportID      string
	TenantID      string
	Period        string
	GeneratedAt   time.Time
	GeneratedBy   string
	TotalPayments int
	TotalAmount   float64
	Entries       []PaymentReportEntry
	Evidence      PaymentReportEvidence
	Payload       []byte
}

// PaymentReportSubmission represents a submitted report with evidence.
type PaymentReportSubmission struct {
	ReportID      string
	TenantID      string
	Period        string
	SubmittedAt   time.Time
	SubmittedBy   string
	SubmissionID  string
	TotalPayments int
	TotalAmount   float64
	Evidence      PaymentReportEvidence
}

// GeneratePaymentReportDraft builds a draft report for the given period.
func (s *PaymentReportService) GeneratePaymentReportDraft(
	ctx context.Context,
	tenantID, period, actorID string,
) (*PaymentReportDraft, error) {
	now := s.nowUTC()
	normalizedPeriod, err := normalizeReportPeriod(period, now)
	if err != nil {
		return nil, err
	}

	payload, payments, payloadBytes, err := s.buildPaymentReport(ctx, tenantID, normalizedPeriod, actorID, now)
	if err != nil {
		return nil, err
	}

	reportID := paymentReportID(tenantID, normalizedPeriod)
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

	totalAmount := 0.0
	for _, p := range payments {
		totalAmount += p.Amount
	}

	draft := &PaymentReportDraft{
		ReportID:      reportID,
		TenantID:      tenantID,
		Period:        normalizedPeriod,
		GeneratedAt:   now,
		GeneratedBy:   payload.GeneratedBy,
		TotalPayments: len(payments),
		TotalAmount:   totalAmount,
		Entries:       payload.Entries,
		Evidence:      evidence,
		Payload:       payloadBytes,
	}

	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    payload.GeneratedBy,
			TenantID:   tenantID,
			Action:     models.AuditActionReportPaymentGenerated,
			TargetType: "payment_report",
			TargetID:   reportID,
			Success:    true,
			Details: map[string]interface{}{
				"period":         normalizedPeriod,
				"total_payments": len(payments),
				"total_amount":   totalAmount,
				"location":       evidence.Location,
				"hash":           evidence.Hash,
			},
		})
	}

	return draft, nil
}

// GeneratePaymentReportDraftFromMatches builds a draft report from reconciled bank matches.
func (s *PaymentReportService) GeneratePaymentReportDraftFromMatches(
	ctx context.Context,
	tenantID, period, actorID string,
	matches []*models.PaymentMatch,
) (*PaymentReportDraft, error) {
	now := s.nowUTC()
	normalizedPeriod, err := normalizeReportPeriod(period, now)
	if err != nil {
		return nil, err
	}

	payments, err := paymentsFromMatches(tenantID, normalizedPeriod, actorID, matches)
	if err != nil {
		return nil, err
	}

	payload, _, payloadBytes, err := s.buildPaymentReportFromPayments(ctx, tenantID, normalizedPeriod, actorID, now, payments)
	if err != nil {
		return nil, err
	}

	reportID := paymentReportID(tenantID, normalizedPeriod)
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

	totalAmount := 0.0
	for _, p := range payments {
		totalAmount += p.Amount
	}

	draft := &PaymentReportDraft{
		ReportID:      reportID,
		TenantID:      tenantID,
		Period:        normalizedPeriod,
		GeneratedAt:   now,
		GeneratedBy:   payload.GeneratedBy,
		TotalPayments: len(payments),
		TotalAmount:   totalAmount,
		Entries:       payload.Entries,
		Evidence:      evidence,
		Payload:       payloadBytes,
	}

	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    payload.GeneratedBy,
			TenantID:   tenantID,
			Action:     models.AuditActionReportPaymentGenerated,
			TargetType: "payment_report",
			TargetID:   reportID,
			Success:    true,
			Details: map[string]interface{}{
				"period":         normalizedPeriod,
				"total_payments": len(payments),
				"total_amount":   totalAmount,
				"location":       evidence.Location,
				"hash":           evidence.Hash,
			},
		})
	}

	return draft, nil
}

// SubmitPaymentReport submits the report and marks payments as reported.
func (s *PaymentReportService) SubmitPaymentReport(
	ctx context.Context,
	tenantID, period, actorID string,
) (*PaymentReportSubmission, error) {
	now := s.nowUTC()
	normalizedPeriod, err := normalizeReportPeriod(period, now)
	if err != nil {
		return nil, err
	}

	payload, payments, payloadBytes, err := s.buildPaymentReport(ctx, tenantID, normalizedPeriod, actorID, now)
	if err != nil {
		return nil, err
	}

	reportID := paymentReportID(tenantID, normalizedPeriod)

	if s.storage == nil {
		return nil, fmt.Errorf("report storage not configured")
	}

	submissionID := fmt.Sprintf("payment-report-%s-%d", normalizedPeriod, now.Unix())
	if s.submitter != nil {
		submissionID, err = s.submitter.SubmitPaymentReport(ctx, payloadBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to submit payment report: %w", err)
		}
	}

	receiptBytes, err := buildReportReceipt(
		reportID,
		tenantID,
		normalizedPeriod,
		models.ReportTypePayment,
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

	// Mark payments as reported
	for _, payment := range payments {
		payment.MarkReported(normalizedPeriod)
		if err := s.paymentRepo.Update(ctx, payment); err != nil {
			return nil, fmt.Errorf("failed to update payment %s: %w", payment.ID, err)
		}
	}

	// Update invoice reporting status
	totalAmount := 0.0
	for _, payment := range payments {
		totalAmount += payment.Amount
	}

	// Group by invoice to update statuses
	invoiceUpdates := make(map[string]bool)
	for _, payment := range payments {
		invoiceUpdates[payment.InvoiceID] = true
	}

	if s.invoiceRepo != nil {
		for invoiceID := range invoiceUpdates {
			invoice, err := s.invoiceRepo.GetByID(ctx, tenantID, invoiceID)
			if err == nil {
				if err := invoice.TransitionReportingStatus(models.ReportingStatusReportedPayment); err == nil {
					invoice.UpdatedAt = now
					_ = s.invoiceRepo.Update(ctx, invoice)
				}
			}
		}
	}

	submission := &PaymentReportSubmission{
		ReportID:      reportID,
		TenantID:      tenantID,
		Period:        normalizedPeriod,
		SubmittedAt:   now,
		SubmittedBy:   payload.GeneratedBy,
		SubmissionID:  submissionID,
		TotalPayments: len(payments),
		TotalAmount:   totalAmount,
		Evidence:      evidence,
	}

	if s.auditLogger != nil {
		details := map[string]interface{}{
			"period":         normalizedPeriod,
			"total_payments": len(payments),
			"total_amount":   totalAmount,
			"submission_id":  submissionID,
			"location":       evidence.Location,
			"hash":           evidence.Hash,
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
			TargetType: "payment_report",
			TargetID:   reportID,
			Success:    true,
			Details:    details,
		})
	}

	return submission, nil
}

// QueuePaymentReportSubmission enqueues a monthly payment report submission job.
func (s *PaymentReportService) QueuePaymentReportSubmission(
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

	reportID := paymentReportID(tenantID, normalizedPeriod)

	payload := map[string]interface{}{
		"tenant_id":    tenantID,
		"period":       normalizedPeriod,
		"approved_by":  approvedBy,
		"report_id":    reportID,
		"report_type":  "payment",
		"requested_at": now.Format(time.RFC3339),
	}

	job := &models.Job{
		Type:           models.JobTypeReportPayment,
		TenantID:       tenantID,
		Payload:        payload,
		IdempotencyKey: fmt.Sprintf("payment-report-%s-%s", tenantID, normalizedPeriod),
		Priority:       5,
	}

	if err := s.queue.Enqueue(ctx, job); err != nil {
		return "", fmt.Errorf("failed to queue payment report: %w", err)
	}

	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    coalesceActor(approvedBy),
			TenantID:   tenantID,
			Action:     models.AuditActionReportQueued,
			TargetType: "payment_report",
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

// HandlePaymentReportJob handles queued monthly payment report jobs.
func (s *PaymentReportService) HandlePaymentReportJob(ctx context.Context, job *models.Job) error {
	if job == nil {
		return fmt.Errorf("job is required")
	}

	tenantID := payloadString(job.Payload, "tenant_id")
	period := payloadString(job.Payload, "period")
	approvedBy := payloadString(job.Payload, "approved_by")

	submission, err := s.SubmitPaymentReport(ctx, tenantID, period, approvedBy)
	if err != nil {
		return err
	}

	job.Result = map[string]interface{}{
		"report_id":      submission.ReportID,
		"submission_id":  submission.SubmissionID,
		"period":         submission.Period,
		"total_payments": submission.TotalPayments,
		"total_amount":   submission.TotalAmount,
	}

	return nil
}

type paymentBundle struct {
	payment *models.Payment
	invoice *models.Invoice
}

func (s *PaymentReportService) buildPaymentReport(
	ctx context.Context,
	tenantID, period, actorID string,
	now time.Time,
) (*paymentReportPayload, []*models.Payment, []byte, error) {
	if s.paymentRepo == nil {
		return nil, nil, nil, fmt.Errorf("payment repository not configured")
	}

	// Get the end of the reporting period
	periodEnd, err := time.Parse("2006-01", period)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid period: %w", err)
	}
	// Move to first day of next month at 00:00:00
	periodEnd = periodEnd.AddDate(0, 1, 0)

	payments, err := s.paymentRepo.GetPendingForReporting(ctx, tenantID, period, periodEnd)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load pending payments: %w", err)
	}

	return s.buildPaymentReportFromPayments(ctx, tenantID, period, actorID, now, payments)
}

func (s *PaymentReportService) buildPaymentReportFromPayments(
	ctx context.Context,
	tenantID, period, actorID string,
	now time.Time,
	payments []*models.Payment,
) (*paymentReportPayload, []*models.Payment, []byte, error) {
	bundles := make([]paymentBundle, 0, len(payments))
	for _, payment := range payments {
		if payment == nil {
			return nil, nil, nil, fmt.Errorf("payment is required")
		}
		bundle := paymentBundle{payment: payment}
		if s.invoiceRepo != nil && payment.InvoiceID != "" {
			invoice, err := s.invoiceRepo.GetByID(ctx, tenantID, payment.InvoiceID)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("failed to load invoice %s: %w", payment.InvoiceID, err)
			}
			bundle.invoice = invoice
		}
		bundles = append(bundles, bundle)
	}

	// Sort by payment date, then by payment ID
	sort.Slice(bundles, func(i, j int) bool {
		left := bundles[i].payment.PaidAt
		right := bundles[j].payment.PaidAt
		if left.Equal(right) {
			return bundles[i].payment.ID < bundles[j].payment.ID
		}
		return left.Before(right)
	})

	entries := make([]PaymentReportEntry, 0, len(bundles))
	totalAmount := 0.0

	for _, bundle := range bundles {
		payment := bundle.payment
		totalAmount += payment.Amount

		entry := PaymentReportEntry{
			PaymentID:   payment.ID,
			InvoiceID:   payment.InvoiceID,
			PaidAt:      payment.PaidAt.UTC().Format(time.RFC3339),
			Amount:      payment.Amount,
			Method:      payment.Method,
			Reference:   payment.Reference,
			BankAccount: payment.BankAccount,
			PayerName:   payment.PayerName,
			PayerOIB:    payment.PayerOIB,
		}

		if bundle.invoice != nil {
			invoice := bundle.invoice
			entry.InvoiceNumber = invoice.InvoiceNumber
			entry.CustomerOIB = invoice.Customer.OIB
			entry.CustomerName = invoice.Customer.Name
			if !invoice.IssueDate.IsZero() {
				entry.IssueDate = invoice.IssueDate.UTC().Format(time.RFC3339)
			}
			entry.Currency = invoice.Currency
		}

		entries = append(entries, entry)
	}

	generatedBy := coalesceActor(actorID)

	payload := &paymentReportPayload{
		ReportID:      paymentReportID(tenantID, period),
		TenantID:      tenantID,
		Period:        period,
		GeneratedAt:   now.UTC().Format(time.RFC3339),
		GeneratedBy:   generatedBy,
		TotalPayments: len(entries),
		TotalAmount:   totalAmount,
		Entries:       entries,
	}

	payloadBytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to marshal report payload: %w", err)
	}

	return payload, payments, payloadBytes, nil
}

func paymentsFromMatches(tenantID, period, actorID string, matches []*models.PaymentMatch) ([]*models.Payment, error) {
	if len(matches) == 0 {
		return nil, nil
	}

	periodStart, err := time.Parse("2006-01", period)
	if err != nil {
		return nil, fmt.Errorf("invalid reporting period: %w", err)
	}
	periodEnd := periodStart.AddDate(0, 1, 0)

	payments := make([]*models.Payment, 0, len(matches))
	for _, match := range matches {
		if match == nil {
			return nil, fmt.Errorf("payment match is required")
		}
		if match.ID == "" {
			return nil, fmt.Errorf("payment match missing id")
		}
		if match.InvoiceID == "" {
			return nil, fmt.Errorf("payment match %s missing invoice id", match.ID)
		}
		if match.TenantID != "" && tenantID != "" && match.TenantID != tenantID {
			return nil, fmt.Errorf("payment match %s tenant mismatch", match.ID)
		}
		if match.PaidAt.IsZero() {
			return nil, fmt.Errorf("payment match %s missing paid_at", match.ID)
		}

		paidAt := match.PaidAt.UTC()
		if paidAt.Before(periodStart) || !paidAt.Before(periodEnd) {
			continue
		}

		reference := match.Reference
		if reference == "" {
			reference = match.TransactionID
		}

		resolvedTenantID := match.TenantID
		if resolvedTenantID == "" {
			resolvedTenantID = tenantID
		}

		recordedBy := match.MatchedBy
		if recordedBy == "" {
			recordedBy = coalesceActor(actorID)
		}

		createdAt := match.MatchedAt
		if createdAt.IsZero() {
			createdAt = paidAt
		}

		payment := &models.Payment{
			ID:          match.ID,
			TenantID:    resolvedTenantID,
			InvoiceID:   match.InvoiceID,
			Amount:      match.Amount,
			PaidAt:      paidAt,
			Method:      match.Method,
			Reference:   reference,
			BankAccount: match.BankAccount,
			PayerName:   match.PayerName,
			PayerOIB:    match.PayerOIB,
			RecordedBy:  recordedBy,
			CreatedAt:   createdAt,
			UpdatedAt:   createdAt,
		}

		payments = append(payments, payment)
	}

	return payments, nil
}

func (s *PaymentReportService) storeReport(
	ctx context.Context,
	tenantID, reportID, period, actorID string,
	kind models.ReportEvidenceKind,
	payload []byte,
	response []byte,
	submissionID string,
	now time.Time,
) (PaymentReportEvidence, error) {
	hash := sha256.Sum256(payload)
	evidence := PaymentReportEvidence{
		Hash:     hex.EncodeToString(hash[:]),
		HashAlgo: "SHA-256",
	}

	storageID := fmt.Sprintf("%s-%s", reportID, kind)
	if s.storage != nil {
		location, storedHash, err := s.storage.StorePaymentReport(ctx, storageID, payload)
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
			responseLocation, storedHash, err := s.storage.StorePaymentReport(ctx, responseID, response)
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
			ReportType:       models.ReportTypePayment,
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

func (s *PaymentReportService) nowUTC() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func paymentReportID(tenantID, period string) string {
	return fmt.Sprintf("payment-report-%s-%s", tenantID, period)
}
