package models

import "time"

// ReportType identifies the type of monthly report.
type ReportType string

const (
	ReportTypeRejection      ReportType = "rejection"
	ReportTypePayment        ReportType = "payment"
	ReportTypeFallbackERacun ReportType = "fallback_eracun"
)

// ReportEvidenceKind indicates which stage the evidence captures.
type ReportEvidenceKind string

const (
	ReportEvidenceDraft      ReportEvidenceKind = "draft"
	ReportEvidenceSubmission ReportEvidenceKind = "submission"
)

// ReportEvidence records immutable evidence metadata for report payloads.
type ReportEvidence struct {
	ID         string             `json:"id" db:"id"`
	TenantID   string             `json:"tenant_id" db:"tenant_id"`
	ReportID   string             `json:"report_id" db:"report_id"`
	ReportType ReportType         `json:"report_type" db:"report_type"`
	Period     string             `json:"period" db:"period"`
	Kind       ReportEvidenceKind `json:"kind" db:"kind"`
	ActorID    string             `json:"actor_id,omitempty" db:"actor_id"`

	SubmissionID string `json:"submission_id,omitempty" db:"submission_id"`

	PayloadLocation string `json:"payload_location,omitempty" db:"payload_location"`
	PayloadHash     string `json:"payload_hash,omitempty" db:"payload_hash"`
	PayloadHashAlgo string `json:"payload_hash_algo,omitempty" db:"payload_hash_algo"`

	ResponseLocation string `json:"response_location,omitempty" db:"response_location"`
	ResponseHash     string `json:"response_hash,omitempty" db:"response_hash"`
	ResponseHashAlgo string `json:"response_hash_algo,omitempty" db:"response_hash_algo"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
