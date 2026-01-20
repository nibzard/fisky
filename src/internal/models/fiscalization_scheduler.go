package models

import (
	"time"
)

// RecipientFiscalizationJob represents a job to fiscalize an inbound invoice
// This is the payload structure for the JobTypeFiscalizationRecipient job
type RecipientFiscalizationJob struct {
	// Invoice identification
	InboxItemID   string `json:"inbox_item_id"`
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`

	// Tenant context
	TenantID string `json:"tenant_id"`

	// SLA tracking
	ReceivedAt time.Time `json:"received_at"`
	DeadlineAt time.Time `json:"deadline_at"`

	// Operator OIB for signing
	OperatorOIB string `json:"operator_oib"`

	// Environment (demo or production)
	Environment string `json:"environment"`
}

// SLAStatus represents the SLA status for recipient fiscalization
type SLAStatus string

const (
	SLAStatusOK          SLAStatus = "ok"           // On track, no immediate action needed
	SLAStatusAtRisk      SLAStatus = "at_risk"     // Approaching deadline, needs attention
	SLAStatusOverdue     SLAStatus = "overdue"     // Past deadline, critical
	SLAStatusFiscalized  SLAStatus = "fiscalized"  // Successfully fiscalized
	SLAStatusFailed      SLAStatus = "failed"      // Fiscalization failed permanently
)

// RecipientFiscalizationSLA represents the SLA status for a recipient fiscalization
type RecipientFiscalizationSLA struct {
	// Invoice identification
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`
	TenantID      string `json:"tenant_id"`

	// SLA status
	Status SLAStatus `json:"status"`

	// Timing
	ReceivedAt    time.Time  `json:"received_at"`
	DeadlineAt    time.Time  `json:"deadline_at"`
	FiscalizedAt  *time.Time `json:"fiscalized_at,omitempty"`

	// Time remaining until deadline (negative if overdue)
	TimeRemaining time.Duration `json:"time_remaining"`

	// Fiscalization status
	FiscalizationStatus FiscalizationStatus `json:"fiscalization_status"`

	// Error state (if failed)
	LastError string `json:"last_error,omitempty"`
}

// SLAConfig contains configuration for SLA monitoring and escalation
type SLAConfig struct {
	// SLA threshold is 5 working days per law
	WorkingDaysUntilDeadline int `json:"working_days_until_deadline"`

	// Warning threshold - when to flag "at risk" status
	// Default: 1 working day before deadline
	WarningThresholdWorkingDays int `json:"warning_threshold_working_days"`

	// SLA risk threshold - time remaining before flagging as "at risk"
	// Default: 24 hours
	SLARiskThreshold time.Duration `json:"sla_risk_threshold"`

	// Alert thresholds for overdue handling
	OverdueAlertInterval time.Duration `json:"overdue_alert_interval"` // How often to alert for overdue items

	// Maximum retry attempts before marking as permanent failure
	MaxRetryAttempts int `json:"max_retry_attempts"`
}

// DefaultSLAConfig returns default SLA configuration
func DefaultSLAConfig() *SLAConfig {
	return &SLAConfig{
		WorkingDaysUntilDeadline:      5,
		WarningThresholdWorkingDays:   1,
		SLARiskThreshold:              24 * time.Hour,
		OverdueAlertInterval:          4 * time.Hour,
		MaxRetryAttempts:              5,
	}
}

// CalculateSLAStatus determines the SLA status based on timing and fiscalization state
func (s *RecipientFiscalizationSLA) CalculateSLAStatus() SLAStatus {
	// If successfully fiscalized, we're good
	if s.FiscalizationStatus == FiscalizationStatusAccepted {
		return SLAStatusFiscalized
	}

	// If permanently failed, mark as failed
	if s.FiscalizationStatus == FiscalizationStatusFailed {
		return SLAStatusFailed
	}

	now := time.Now()
	remaining := s.DeadlineAt.Sub(now)

	// Check if overdue
	if remaining <= 0 {
		return SLAStatusOverdue
	}

	// Check if at risk (using default 24 hour threshold)
	if remaining <= 24*time.Hour {
		return SLAStatusAtRisk
	}

	return SLAStatusOK
}
