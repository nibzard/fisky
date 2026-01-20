package models

import (
	"time"
)

// AlertSeverity represents the severity level of a certificate alert
type AlertSeverity string

const (
	AlertSeverityCritical AlertSeverity = "critical" // 14 days or less
	AlertSeverityWarning  AlertSeverity = "warning"  // 30 days or less
	AlertSeverityNotice   AlertSeverity = "notice"   // 60 days or less
	AlertSeverityInfo     AlertSeverity = "info"     // General information
)

// AlertStatus represents the status of an alert
type AlertStatus string

const (
	AlertStatusActive   AlertStatus = "active"   // Alert is active and needs attention
	AlertStatusResolved AlertStatus = "resolved" // Alert has been resolved (e.g., cert rotated)
	AlertStatusAcked    AlertStatus = "acked"    // Alert has been acknowledged but not yet resolved
)

// CertificateAlert represents a certificate expiry alert
type CertificateAlert struct {
	ID              string        `json:"id" db:"id"`
	TenantID        string        `json:"tenant_id" db:"tenant_id"`
	CertificateID   string        `json:"certificate_id" db:"certificate_id"`
	CertificateType string        `json:"certificate_type" db:"certificate_type"`
	Severity        AlertSeverity `json:"severity" db:"severity"`
	Status          AlertStatus   `json:"status" db:"status"`
	NotAfter        time.Time     `json:"not_after" db:"not_after"`
	DaysUntilExpiry int           `json:"days_until_expiry" db:"days_until_expiry"`
	Message         string        `json:"message" db:"message"`
	ActionRequired  string        `json:"action_required" db:"action_required"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at" db:"updated_at"`
	ResolvedAt      *time.Time    `json:"resolved_at,omitempty" db:"resolved_at"`
	AckedAt         *time.Time    `json:"acked_at,omitempty" db:"acked_at"`
	AckedBy         *string       `json:"acked_by,omitempty" db:"acked_by"`
	ResolvedBy      *string       `json:"resolved_by,omitempty" db:"resolved_by"`
	CommonName      string        `json:"common_name" db:"common_name"`
	Issuer          string        `json:"issuer" db:"issuer"`
}

// IsActive returns true if the alert is active
func (a *CertificateAlert) IsActive() bool {
	return a.Status == AlertStatusActive
}

// IsResolved returns true if the alert is resolved
func (a *CertificateAlert) IsResolved() bool {
	return a.Status == AlertStatusResolved
}

// IsAcked returns true if the alert is acknowledged
func (a *CertificateAlert) IsAcked() bool {
	return a.Status == AlertStatusAcked
}

// AlertReportOptions defines options for generating alert reports
type AlertReportOptions struct {
	Severity   *AlertSeverity `json:"severity,omitempty"`
	Status     *AlertStatus   `json:"status,omitempty"`
	CertType   *string        `json:"cert_type,omitempty"`
	StartDate  *time.Time     `json:"start_date,omitempty"`
	EndDate    *time.Time     `json:"end_date,omitempty"`
}
