package repo

import (
	"context"

	"fisky/src/internal/models"
)

// ReportEvidenceRepository defines storage operations for report evidence metadata.
type ReportEvidenceRepository interface {
	// Create stores a new report evidence record
	Create(ctx context.Context, evidence *models.ReportEvidence) error

	// GetByID retrieves evidence by ID
	GetByID(ctx context.Context, id string) (*models.ReportEvidence, error)

	// List retrieves evidence records with filtering
	List(ctx context.Context, filter ReportEvidenceFilter) ([]*models.ReportEvidence, error)

	// ListByReportID retrieves evidence records for a report
	ListByReportID(ctx context.Context, tenantID, reportID string) ([]*models.ReportEvidence, error)
}

// ReportEvidenceFilter defines filtering options for report evidence records.
type ReportEvidenceFilter struct {
	TenantID     *string
	ReportID     string
	ReportType   *models.ReportType
	Period       string
	Kind         *models.ReportEvidenceKind
	SubmissionID string
	Limit        int
	Offset       int
	SortBy       string
	SortOrder    string // "asc" or "desc"
}
