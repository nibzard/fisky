package models

import (
	"time"
)

// EvidenceType represents the type of evidence artifact.
type EvidenceType string

const (
	// EvidenceTypePolicy is a formal policy document.
	EvidenceTypePolicy EvidenceType = "policy_document"
	// EvidenceTypeApproval is a management approval record.
	EvidenceTypeApproval EvidenceType = "approval_record"
	// EvidenceTypeTraining is training completion records.
	EvidenceTypeTraining EvidenceType = "training_completion_records"
	// EvidenceTypeAudit is audit log entries.
	EvidenceTypeAudit EvidenceType = "audit_logs"
	// EvidenceTypeScan is security/vulnerability scan reports.
	EvidenceTypeScan EvidenceType = "scan_reports"
	// EvidenceTypeAccess is system access logs.
	EvidenceTypeAccess EvidenceType = "access_logs"
	// EvidenceTypeBackup is backup and restore logs.
	EvidenceTypeBackup EvidenceType = "backup_logs"
	// EvidenceTypeIncident is security incident reports.
	EvidenceTypeIncident EvidenceType = "incident_reports"
	// EvidenceTypeCodeReview is code review records.
	EvidenceTypeCodeReview EvidenceType = "code_review_logs"
	// EvidenceTypeConfig is infrastructure configuration state.
	EvidenceTypeConfig EvidenceType = "iac_state"
	// EvidenceTypeTest is security test results.
	EvidenceTypeTest EvidenceType = "security_test_results"
	// EvidenceTypeVendor is supplier security assessments.
	EvidenceTypeVendor EvidenceType = "vendor_assessments"
	// EvidenceTypeChange is change management records.
	EvidenceTypeChange EvidenceType = "change_logs"
	// EvidenceTypeReview is periodic review records.
	EvidenceTypeReview EvidenceType = "review_records"
)

// EvidenceStatus represents the current status of evidence.
type EvidenceStatus string

const (
	// EvidenceStatusValid is evidence that is current and valid.
	EvidenceStatusValid EvidenceStatus = "valid"
	// EvidenceStatusExpiring is evidence that will expire soon.
	EvidenceStatusExpiring EvidenceStatus = "expiring"
	// EvidenceStatusExpired is evidence that has passed its expiry date.
	EvidenceStatusExpired EvidenceStatus = "expired"
	// EvidenceStatusMissing is evidence that is required but not yet collected.
	EvidenceStatusMissing EvidenceStatus = "missing"
	// EvidenceStatusArchived is evidence that has been archived.
	EvidenceStatusArchived EvidenceStatus = "archived"
)

// Evidence represents a single piece of compliance evidence.
type Evidence struct {
	// ID is the unique identifier for this evidence.
	ID string `json:"id" db:"id"`

	// ControlID is the ISO27001 control this evidence supports (e.g., "A.8.5").
	ControlID string `json:"control_id" db:"control_id"`

	// Type is the category of evidence.
	Type EvidenceType `json:"type" db:"type"`

	// Title is a human-readable title for the evidence.
	Title string `json:"title" db:"title"`

	// Description provides additional context about the evidence.
	Description string `json:"description" db:"description"`

	// Location is where the evidence is stored (file path, URL, or database reference).
	Location string `json:"location" db:"location"`

	// StorageType indicates how the evidence is stored (file, database, external).
	StorageType string `json:"storage_type" db:"storage_type"`

	// Format is the file format (pdf, markdown, yaml, etc.).
	Format string `json:"format" db:"format"`

	// Hash is the SHA-256 hash of the evidence for integrity verification.
	Hash string `json:"hash,omitempty" db:"hash"`

	// SizeBytes is the size of the evidence in bytes.
	SizeBytes int64 `json:"size_bytes,omitempty" db:"size_bytes"`

	// CollectedAt is when the evidence was collected.
	CollectedAt time.Time `json:"collected_at" db:"collected_at"`

	// CollectedBy is the user or system that collected the evidence.
	CollectedBy string `json:"collected_by" db:"collected_by"`

	// ValidFrom is when this evidence becomes valid.
	ValidFrom time.Time `json:"valid_from" db:"valid_from"`

	// ValidUntil is when this evidence expires (optional for permanent evidence).
	ValidUntil *time.Time `json:"valid_until,omitempty" db:"valid_until"`

	// RetentionUntil is when the evidence can be archived/deleted based on retention policy.
	RetentionUntil time.Time `json:"retention_until" db:"retention_until"`

	// Status is the current status of the evidence.
	Status EvidenceStatus `json:"status" db:"status"`

	// Confidential indicates if the evidence contains sensitive information.
	Confidential bool `json:"confidential" db:"confidential"`

	// Automated indicates if this evidence is collected automatically.
	Automated bool `json:"automated" db:"automated"`

	// ReviewFrequency is how often this evidence should be reviewed (e.g., "annually").
	ReviewFrequency string `json:"review_frequency,omitempty" db:"review_frequency"`

	// LastReviewedAt is when this evidence was last reviewed.
	LastReviewedAt *time.Time `json:"last_reviewed_at,omitempty" db:"last_reviewed_at"`

	// LastReviewedBy is who last reviewed this evidence.
	LastReviewedBy *string `json:"last_reviewed_by,omitempty" db:"last_reviewed_by"`

	// Tags are arbitrary labels for grouping and filtering.
	Tags []string `json:"tags,omitempty" db:"tags"`

	// Metadata stores additional structured data about the evidence.
	Metadata map[string]interface{} `json:"metadata,omitempty" db:"metadata"`

	// TenantID is the tenant this evidence belongs to (empty for platform-wide evidence).
	TenantID *string `json:"tenant_id,omitempty" db:"tenant_id"`

	// CreatedAt is when this evidence record was created.
	CreatedAt time.Time `json:"created_at" db:"created_at"`

	// UpdatedAt is when this evidence record was last modified.
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// EvidenceFilter is used to query evidence with filters.
type EvidenceFilter struct {
	// ControlID filters by specific control.
	ControlID *string

	// Type filters by evidence type.
	Type *EvidenceType

	// Status filters by evidence status.
	Status *EvidenceStatus

	// Confidential filters by confidentiality flag.
	Confidential *bool

	// Automated filters by automated collection flag.
	Automated *bool

	// TenantID filters by tenant (nil for platform-wide evidence).
	TenantID *string

	// ExpiringBefore filters for evidence expiring before the given time.
	ExpiringBefore *time.Time

	// ExpiringAfter filters for evidence expiring after the given time.
	ExpiringAfter *time.Time

	// CollectedAfter filters for evidence collected after the given time.
	CollectedAfter *time.Time

	// CollectedBefore filters for evidence collected before the given time.
	CollectedBefore *time.Time

	// Tags filters for evidence with any of the given tags.
	Tags []string

	// Limit is the maximum number of results to return.
	Limit *int

	// Offset is the number of results to skip.
	Offset *int

	// SortBy is the field to sort by.
	SortBy string

	// SortOrder is the sort direction (asc or desc).
	SortOrder string
}

// Control represents an ISO27001 control with its implementation status.
type Control struct {
	// ID is the control identifier (e.g., "A.8.5").
	ID string `json:"id" yaml:"control_id"`

	// Title is the control title.
	Title string `json:"title" yaml:"title"`

	// Description is the control description from ISO27001.
	Description string `json:"description" yaml:"description"`

	// Priority is the importance level (critical, high, medium, low).
	Priority string `json:"priority" yaml:"priority"`

	// ImplementationStatus is the current implementation state.
	ImplementationStatus string `json:"implementation_status" yaml:"implementation_status"`

	// EvidenceRequired lists the evidence types needed for this control.
	EvidenceRequired []ControlEvidence `json:"evidence_required,omitempty" yaml:"evidence_required"`

	// AutomatedChecks are validation checks that can run automatically.
	AutomatedChecks []string `json:"automated_checks,omitempty" yaml:"automated_checks"`

	// RelatedCode points to code files implementing this control.
	RelatedCode []string `json:"related_code,omitempty" yaml:"related_code"`

	// Blockers are items preventing full implementation.
	Blockers []string `json:"blockers,omitempty" yaml:"blockers"`

	// Notes contain additional context about the control.
	Notes string `json:"notes,omitempty" yaml:"note"`
}

// ControlEvidence describes a single evidence requirement for a control.
type ControlEvidence struct {
	// Type is the evidence type.
	Type EvidenceType `json:"type" yaml:"type"`

	// Title is the evidence title.
	Title string `json:"title" yaml:"title"`

	// Location is where the evidence should be stored.
	Location string `json:"location" yaml:"location"`

	// Retention is how long this evidence must be kept.
	Retention string `json:"retention" yaml:"retention"`

	// ReviewFrequency is how often this evidence should be reviewed.
	ReviewFrequency string `json:"review_frequency,omitempty" yaml:"review_frequency"`

	// Confidential indicates if this evidence is sensitive.
	Confidential bool `json:"confidential,omitempty" yaml:"confidential"`
}

// ControlStatus summarizes the compliance status for a control.
type ControlStatus struct {
	// ControlID is the control identifier.
	ControlID string `json:"control_id"`

	// Title is the control title.
	Title string `json:"title"`

	// Priority is the control priority.
	Priority string `json:"priority"`

	// ImplementationStatus is the implementation state.
	ImplementationStatus string `json:"implementation_status"`

	// TotalEvidence is the number of evidence items required.
	TotalEvidence int `json:"total_evidence"`

	// ValidEvidence is the number of valid, current evidence items.
	ValidEvidence int `json:"valid_evidence"`

	// ExpiringEvidence is the number of evidence items expiring soon.
	ExpiringEvidence int `json:"expiring_evidence"`

	// ExpiredEvidence is the number of expired evidence items.
	ExpiredEvidence int `json:"expired_evidence"`

	// MissingEvidence is the number of required but missing evidence items.
	MissingEvidence int `json:"missing_evidence"`

	// ComplianceScore is the percentage of required evidence that is valid.
	ComplianceScore float64 `json:"compliance_score"`

	// LastReviewedAt is when the control was last reviewed.
	LastReviewedAt *time.Time `json:"last_reviewed_at,omitempty"`

	// NextReviewAt is when the control should be reviewed next.
	NextReviewAt *time.Time `json:"next_review_at,omitempty"`
}

// IsExpired returns true if the evidence has passed its valid until date.
func (e *Evidence) IsExpired() bool {
	if e.ValidUntil == nil {
		return false
	}
	return time.Now().After(*e.ValidUntil)
}

// IsExpiring returns true if the evidence will expire within the given duration.
func (e *Evidence) IsExpiring(within time.Duration) bool {
	if e.ValidUntil == nil {
		return false
	}
	return time.Now().Add(within).After(*e.ValidUntil) && !e.IsExpired()
}

// ShouldBeArchived returns true if the evidence retention period has passed.
func (e *Evidence) ShouldBeArchived() bool {
	return time.Now().After(e.RetentionUntil)
}

// CalculateComplianceScore calculates the compliance score for a control status.
func (c *ControlStatus) CalculateComplianceScore() {
	if c.TotalEvidence == 0 {
		c.ComplianceScore = 100.0
		return
	}
	c.ComplianceScore = float64(c.ValidEvidence) / float64(c.TotalEvidence) * 100.0
}

// EvidenceRepository is the interface for evidence persistence.
type EvidenceRepository interface {
	// Store saves evidence to the repository.
	Store(evidence *Evidence) error

	// Get retrieves evidence by ID.
	Get(id string) (*Evidence, error)

	// List retrieves evidence matching the given filter.
	List(filter *EvidenceFilter) ([]*Evidence, error)

	// ListByControl retrieves all evidence for a specific control.
	ListByControl(controlID string) ([]*Evidence, error)

	// Update updates an existing evidence record.
	Update(evidence *Evidence) error

	// Delete marks evidence as deleted (soft delete).
	Delete(id string) error

	// ListExpiring retrieves evidence expiring within the given duration.
	ListExpiring(within time.Duration) ([]*Evidence, error)

	// ListExpired retrieves evidence that has expired.
	ListExpired() ([]*Evidence, error)

	// ListNeedingReview retrieves evidence that needs periodic review.
	ListNeedingReview() ([]*Evidence, error)
}
