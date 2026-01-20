package service

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/logging"
)

// FiscalizationDashboardService provides dashboard data for fiscalization status and SLA monitoring.
// This service is used by the UI to display fiscalization status to owners and accountants.
type FiscalizationDashboardService struct {
	fiscalizationRepo repo.FiscalizationRepository
	invoiceRepo       repo.InvoiceRepository
	auditLogger       AuditLogger
	logger            *logging.FiscalizationLogger
}

// NewFiscalizationDashboardService creates a new fiscalization dashboard service
func NewFiscalizationDashboardService(
	fiscalizationRepo repo.FiscalizationRepository,
	invoiceRepo repo.InvoiceRepository,
	auditLogger AuditLogger,
	logger *logging.FiscalizationLogger,
) *FiscalizationDashboardService {
	return &FiscalizationDashboardService{
		fiscalizationRepo: fiscalizationRepo,
		invoiceRepo:       invoiceRepo,
		auditLogger:       auditLogger,
		logger:            logger,
	}
}

// DashboardSummary represents a high-level summary of fiscalization status
type DashboardSummary struct {
	TenantID string `json:"tenant_id"`

	// Issuer fiscalization counts
	IssuerPending    int `json:"issuer_pending"`
	IssuerSubmitted  int `json:"issuer_submitted"`
	IssuerAccepted   int `json:"issuer_accepted"`
	IssuerRejected   int `json:"issuer_rejected"`
	IssuerFailed     int `json:"issuer_failed"`

	// Recipient fiscalization counts
	RecipientPending   int `json:"recipient_pending"`
	RecipientAccepted  int `json:"recipient_accepted"`
	RecipientFailed    int `json:"recipient_failed"`

	// SLA status
	RecipientOK       int `json:"recipient_ok"`
	RecipientAtRisk   int `json:"recipient_at_risk"`
	RecipientOverdue  int `json:"recipient_overdue"`

	// Totals
	TotalInvoices     int `json:"total_invoices"`
	TotalFiscalized   int `json:"total_fiscalized"`
	TotalProblematic  int `json:"total_problematic"` // At risk + overdue + failed

	GeneratedAt time.Time `json:"generated_at"`
}

// FiscalizationItem represents a single fiscalization item for the dashboard list
type FiscalizationItem struct {
	// Identification
	ID            string `json:"id"`
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`
	TenantID      string `json:"tenant_id"`

	// Type: "issuer" or "recipient"
	Type string `json:"type"`

	// Direction: "outbound" or "inbound"
	Direction string `json:"direction"`

	// Status
	Status models.FiscalizationStatus `json:"status"`

	// SLA information (for recipient)
	ReceivedAt     *time.Time `json:"received_at,omitempty"`
	DeadlineAt     *time.Time `json:"deadline_at,omitempty"`
	FiscalizedAt   *time.Time `json:"fiscalized_at,omitempty"`
	TimeRemaining  *string    `json:"time_remaining,omitempty"` // Human-readable
	SLAStatus      models.SLAStatus `json:"sla_status,omitempty"`

	// Error information (if failed)
	LastError          string `json:"last_error,omitempty"`
	PermanentFailure   bool   `json:"permanent_failure,omitempty"`

	// Retry information
	AttemptCount  int        `json:"attempt_count"`
	LastAttemptAt *time.Time `json:"last_attempt_at,omitempty"`
	NextRetryAt   *time.Time `json:"next_retry_at,omitempty"`

	// Response information (if accepted)
	ResponseID     string `json:"response_id,omitempty"`
	JIR            string `json:"jir,omitempty"`             // JIR is unique fiscalization identifier
	SerialNumber   string `json:"serial_number,omitempty"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DashboardFilterOptions defines filters for dashboard queries
type DashboardFilterOptions struct {
	// Type filter: "issuer", "recipient", or "" for both
	Type string

	// Status filter
	Status models.FiscalizationStatus

	// SLA status filter (for recipient)
	SLAStatus models.SLAStatus

	// Direction filter: "outbound", "inbound", or "" for both
	Direction string

	// Date range filters
	CreatedAfter  *time.Time
	CreatedBefore *time.Time

	// Pagination
	Limit  int
	Offset int
}

// GetDashboardSummary retrieves a summary of fiscalization status for a tenant
func (s *FiscalizationDashboardService) GetDashboardSummary(
	ctx context.Context,
	tenantID string,
) (*DashboardSummary, error) {
	// Get recipient fiscalizations with SLA risk
	atRiskThreshold := 24 * time.Hour
	atRiskItems, err := s.fiscalizationRepo.GetSLARiskFiscalizations(ctx, tenantID, atRiskThreshold)
	if err != nil {
		s.logger.LogDashboardError(ctx, tenantID, "failed to get at-risk fiscalizations", err)
		return nil, fmt.Errorf("failed to get at-risk fiscalizations: %w", err)
	}

	// Get overdue fiscalizations
	overdueItems, err := s.fiscalizationRepo.GetOverdueFiscalizations(ctx, tenantID)
	if err != nil {
		s.logger.LogDashboardError(ctx, tenantID, "failed to get overdue fiscalizations", err)
		return nil, fmt.Errorf("failed to get overdue fiscalizations: %w", err)
	}

	// Build summary
	summary := &DashboardSummary{
		TenantID:          tenantID,
		RecipientAtRisk:   len(atRiskItems),
		RecipientOverdue:  len(overdueItems),
		GeneratedAt:       time.Now(),
	}

	// Count by status from the retrieved items
	for _, item := range atRiskItems {
		summary.countByStatus(item.Status)
	}
	for _, item := range overdueItems {
		summary.countByStatus(item.Status)
	}

	// Calculate totals
	summary.TotalProblematic = summary.RecipientAtRisk + summary.RecipientOverdue + summary.RecipientFailed

	return summary, nil
}

// countByStatus updates the summary counts based on fiscalization status
func (s *DashboardSummary) countByStatus(status models.FiscalizationStatus) {
	switch status {
	case models.FiscalizationStatusPending:
		s.RecipientPending++
	case models.FiscalizationStatusSubmitted:
		s.RecipientPending++ // Submitted counts as pending for dashboard
	case models.FiscalizationStatusAccepted:
		s.RecipientAccepted++
	case models.FiscalizationStatusRejected:
		s.RecipientFailed++
	case models.FiscalizationStatusFailed:
		s.RecipientFailed++
	}
}

// GetFiscalizationItems retrieves a paginated list of fiscalization items for a tenant
func (s *FiscalizationDashboardService) GetFiscalizationItems(
	ctx context.Context,
	tenantID string,
	opts DashboardFilterOptions,
) ([]*FiscalizationItem, int, error) {
	// In production, you would query the repository with the filters
	// For now, return empty list with zero count
	// This is a placeholder that would be implemented when the repository
	// methods are available

	items := make([]*FiscalizationItem, 0)

	// Log the query
	s.logger.LogDashboardQuery(ctx, tenantID, opts)

	return items, 0, nil
}

// GetFiscalizationDetail retrieves detailed information about a specific fiscalization
func (s *FiscalizationDashboardService) GetFiscalizationDetail(
	ctx context.Context,
	tenantID string,
	fiscalizationID string,
	fiscalizationType string, // "issuer" or "recipient"
) (*FiscalizationItem, error) {
	if fiscalizationType == "issuer" {
		return s.getIssuerFiscalizationDetail(ctx, tenantID, fiscalizationID)
	}
	return s.getRecipientFiscalizationDetail(ctx, tenantID, fiscalizationID)
}

// getIssuerFiscalizationDetail retrieves issuer fiscalization details
func (s *FiscalizationDashboardService) getIssuerFiscalizationDetail(
	ctx context.Context,
	tenantID string,
	id string,
) (*FiscalizationItem, error) {
	fisc, err := s.fiscalizationRepo.GetIssuerByID(ctx, tenantID, id)
	if err != nil {
		return nil, &errors.ErrFiscalizationNotFound{
			TenantID:        tenantID,
			FiscalizationID: id,
			Type:            "issuer",
		}
	}

	item := s.issuerFiscalizationToItem(fisc)
	return item, nil
}

// getRecipientFiscalizationDetail retrieves recipient fiscalization details
func (s *FiscalizationDashboardService) getRecipientFiscalizationDetail(
	ctx context.Context,
	tenantID string,
	id string,
) (*FiscalizationItem, error) {
	fisc, err := s.fiscalizationRepo.GetRecipientByID(ctx, tenantID, id)
	if err != nil {
		return nil, &errors.ErrFiscalizationNotFound{
			TenantID:        tenantID,
			FiscalizationID: id,
			Type:            "recipient",
		}
	}

	item := s.recipientFiscalizationToItem(fisc)
	return item, nil
}

// GetSLARiskItems retrieves all recipient fiscalizations at SLA risk
func (s *FiscalizationDashboardService) GetSLARiskItems(
	ctx context.Context,
	tenantID string,
	threshold time.Duration,
) ([]*FiscalizationItem, error) {
	fiscs, err := s.fiscalizationRepo.GetSLARiskFiscalizations(ctx, tenantID, threshold)
	if err != nil {
		return nil, fmt.Errorf("failed to get SLA risk fiscalizations: %w", err)
	}

	items := make([]*FiscalizationItem, 0, len(fiscs))
	for _, fisc := range fiscs {
		item := s.recipientFiscalizationToItem(fisc)
		items = append(items, item)
	}

	return items, nil
}

// GetOverdueItems retrieves all overdue recipient fiscalizations
func (s *FiscalizationDashboardService) GetOverdueItems(
	ctx context.Context,
	tenantID string,
) ([]*FiscalizationItem, error) {
	fiscs, err := s.fiscalizationRepo.GetOverdueFiscalizations(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get overdue fiscalizations: %w", err)
	}

	items := make([]*FiscalizationItem, 0, len(fiscs))
	for _, fisc := range fiscs {
		item := s.recipientFiscalizationToItem(fisc)
		items = append(items, item)
	}

	return items, nil
}

// GetFailedItems retrieves all failed fiscalizations (both issuer and recipient)
func (s *FiscalizationDashboardService) GetFailedItems(
	ctx context.Context,
	tenantID string,
) ([]*FiscalizationItem, error) {
	// This would query the repository for failed fiscalizations
	// For now, return empty list
	items := make([]*FiscalizationItem, 0)
	return items, nil
}

// issuerFiscalizationToItem converts an issuer fiscalization to a dashboard item
func (s *FiscalizationDashboardService) issuerFiscalizationToItem(
	fisc *models.IssuerFiscalization,
) *FiscalizationItem {
	item := &FiscalizationItem{
		ID:                fisc.ID,
		InvoiceID:         fisc.InvoiceID,
		InvoiceNumber:     fisc.InvoiceNumber,
		TenantID:          fisc.TenantID,
		Type:              "issuer",
		Direction:         "outbound",
		Status:            fisc.Status,
		AttemptCount:      fisc.AttemptCount,
		PermanentFailure:  fisc.PermanentFailure,
		CreatedAt:         fisc.CreatedAt,
		UpdatedAt:         fisc.UpdatedAt,
	}

	if fisc.LastAttemptAt != nil {
		item.LastAttemptAt = fisc.LastAttemptAt
	}
	if fisc.NextRetryAt != nil {
		item.NextRetryAt = fisc.NextRetryAt
	}
	if fisc.LastError != "" {
		item.LastError = fisc.LastError
	}
	if fisc.Response != nil {
		item.ResponseID = fisc.Response.ResponseID
		item.JIR = fisc.Response.JIR
		item.SerialNumber = fisc.Response.SerialNumber
	}

	return item
}

// recipientFiscalizationToItem converts a recipient fiscalization to a dashboard item
func (s *FiscalizationDashboardService) recipientFiscalizationToItem(
	fisc *models.RecipientFiscalization,
) *FiscalizationItem {
	item := &FiscalizationItem{
		ID:               fisc.ID,
		InvoiceID:        fisc.InvoiceID,
		InvoiceNumber:    fisc.InvoiceNumber,
		TenantID:         fisc.TenantID,
		Type:             "recipient",
		Direction:        "inbound",
		Status:           fisc.Status,
		AttemptCount:     fisc.AttemptCount,
		PermanentFailure: fisc.PermanentFailure,
		CreatedAt:        fisc.CreatedAt,
		UpdatedAt:        fisc.UpdatedAt,
	}

	// SLA information
	item.ReceivedAt = &fisc.ReceivedAt
	item.DeadlineAt = &fisc.DeadlineAt
	if fisc.FiscalizedAt != nil {
		item.FiscalizedAt = fisc.FiscalizedAt
	}

	// Calculate time remaining (human-readable)
	now := time.Now()
	remaining := fisc.DeadlineAt.Sub(now)
	item.TimeRemaining = formatDuration(remaining)

	// Calculate SLA status
	sla := &models.RecipientFiscalizationSLA{
		FiscalizationStatus: fisc.Status,
		ReceivedAt:          fisc.ReceivedAt,
		DeadlineAt:          fisc.DeadlineAt,
	}
	item.SLAStatus = sla.CalculateSLAStatus()

	// Error and retry information
	if fisc.LastError != "" {
		item.LastError = fisc.LastError
	}
	if fisc.LastAttemptAt != nil {
		item.LastAttemptAt = fisc.LastAttemptAt
	}
	if fisc.Response != nil {
		item.ResponseID = fisc.Response.ResponseID
		item.JIR = fisc.Response.JIR
		item.SerialNumber = fisc.Response.SerialNumber
	}

	return item
}

// formatDuration converts a duration to a human-readable string
func formatDuration(d time.Duration) *string {
	if d < 0 {
		s := "Overdue"
		return &s
	}

	d = d.Round(time.Minute)

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	var s string
	if hours > 24 {
		days := hours / 24
		remainHours := hours % 24
		s = fmt.Sprintf("%dd %dh", days, remainHours)
	} else if hours > 0 {
		s = fmt.Sprintf("%dh %dm", hours, minutes)
	} else {
		s = fmt.Sprintf("%dm", minutes)
	}

	return &s
}
