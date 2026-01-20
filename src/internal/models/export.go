package models

import (
	"time"
)

// ExportType identifies the type of export.
type ExportType string

const (
	// ExportTypeAccountantPack is the monthly accountant pack export
	ExportTypeAccountantPack ExportType = "accountant_pack"
	// ExportTypeInvoicesOnly is a simplified export with just invoices
	ExportTypeInvoicesOnly ExportType = "invoices_only"
	// ExportTypeFiscalizationOnly is a simplified export with just fiscalization data
	ExportTypeFiscalizationOnly ExportType = "fiscalization_only"
)

// ExportFormat identifies the format of the export.
type ExportFormat string

const (
	ExportFormatZIP ExportFormat = "zip"
)

// ExportStatus represents the status of an export job.
type ExportStatus string

const (
	ExportStatusPending   ExportStatus = "pending"
	ExportStatusGenerating ExportStatus = "generating"
	ExportStatusCompleted ExportStatus = "completed"
	ExportStatusFailed    ExportStatus = "failed"
	ExportStatusExpired   ExportStatus = "expired"
)

// Export represents a data export job for a tenant.
type Export struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Type of export
	Type ExportType `json:"type" db:"type"`

	// Format of the export
	Format ExportFormat `json:"format" db:"format"`

	// Period being exported (YYYY-MM format for monthly exports)
	Period string `json:"period,omitempty" db:"period"`

	// Date range for the export
	StartDate time.Time `json:"start_date" db:"start_date"`
	EndDate   time.Time `json:"end_date" db:"end_date"`

	// Status of the export
	Status ExportStatus `json:"status" db:"status"`

	// Requester information
	RequestedBy string `json:"requested_by" db:"requested_by"`
	ActorID     string `json:"actor_id,omitempty" db:"actor_id"`

	// File information
	FileName     string `json:"file_name,omitempty" db:"file_name"`
	FileSize     int64  `json:"file_size,omitempty" db:"file_size"`
	FileLocation string `json:"file_location,omitempty" db:"file_location"`
	FileHash     string `json:"file_hash,omitempty" db:"file_hash"`
	HashAlgo     string `json:"hash_algo,omitempty" db:"hash_algo"`

	// Export metadata (counts, totals)
	TotalInvoices        int `json:"total_invoices,omitempty" db:"total_invoices"`
	TotalOutbound        int `json:"total_outbound,omitempty" db:"total_outbound"`
	TotalInbound         int `json:"total_inbound,omitempty" db:"total_inbound"`
	TotalAttachments     int `json:"total_attachments,omitempty" db:"total_attachments"`
	TotalFiscalizations  int `json:"total_fiscalizations,omitempty" db:"total_fiscalizations"`
	TotalRejections      int `json:"total_rejections,omitempty" db:"total_rejections"`
	TotalReports         int `json:"total_reports,omitempty" db:"total_reports"`
	TotalAuditEvents     int `json:"total_audit_events,omitempty" db:"total_audit_events"`

	// Manifest (stored as JSON)
	Manifest string `json:"manifest,omitempty" db:"manifest"`

	// Error message if failed
	Error string `json:"error,omitempty" db:"error"`

	// Expiration time for the export file
	ExpiresAt *time.Time `json:"expires_at,omitempty" db:"expires_at"`

	// Timestamps
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

// ExportManifest represents the manifest file included in the export archive.
// It provides a complete inventory of all files with their hashes for integrity verification.
type ExportManifest struct {
	// Export metadata
	ExportID    string    `json:"export_id"`
	TenantID    string    `json:"tenant_id"`
	TenantName  string    `json:"tenant_name,omitempty"`
	Period      string    `json:"period,omitempty"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
	GeneratedAt time.Time `json:"generated_at"`
	GeneratedBy string    `json:"generated_by"`

	// Content summary
	Summary ExportSummary `json:"summary"`

	// Files included in the export
	Files []ExportFileEntry `json:"files"`

	// Manifest integrity
	ManifestHash string `json:"manifest_hash"`
	HashAlgorithm string `json:"hash_algorithm"`
}

// ExportSummary provides a summary of the export contents.
type ExportSummary struct {
	TotalInvoices     int     `json:"total_invoices"`
	OutboundInvoices  int     `json:"outbound_invoices"`
	InboundInvoices   int     `json:"inbound_invoices"`
	TotalAttachments  int     `json:"total_attachments"`
	Fiscalizations    int     `json:"fiscalizations"`
	Rejections        int     `json:"rejections"`
	Reports           int     `json:"reports"`
	AuditEvents       int     `json:"audit_events"`
	TotalFileSize     int64   `json:"total_file_size"`
}

// ExportFileEntry represents a single file entry in the manifest.
type ExportFileEntry struct {
	// File path within the archive
	Path string `json:"path"`

	// Original filename
	Name string `json:"name"`

	// File type category
	Category ExportFileCategory `json:"category"`

	// File size in bytes
	Size int64 `json:"size"`

	// SHA-256 hash of the file content
	Hash string `json:"hash"`

	// Reference to related entity
	InvoiceID       string `json:"invoice_id,omitempty"`
	FiscalizationID string `json:"fiscalization_id,omitempty"`
	ReportID        string `json:"report_id,omitempty"`

	// Additional metadata
	Description string `json:"description,omitempty"`
	DocumentDate *time.Time `json:"document_date,omitempty"`
}

// ExportFileCategory identifies the category of a file in the export.
type ExportFileCategory string

const (
	ExportFileCategoryInvoiceXML         ExportFileCategory = "invoice_xml"
	ExportFileCategoryInvoicePDF         ExportFileCategory = "invoice_pdf"
	ExportFileCategoryAttachment         ExportFileCategory = "attachment"
	ExportFileCategoryFiscalizationReq   ExportFileCategory = "fiscalization_request"
	ExportFileCategoryFiscalizationRes   ExportFileCategory = "fiscalization_response"
	ExportFileCategoryAS4Receipt         ExportFileCategory = "as4_receipt"
	ExportFileCategoryAS4Message         ExportFileCategory = "as4_message"
	ExportFileCategoryRejection          ExportFileCategory = "rejection"
	ExportFileCategoryReport             ExportFileCategory = "report"
	ExportFileCategoryAuditLog           ExportFileCategory = "audit_log"
	ExportFileCategoryManifest           ExportFileCategory = "manifest"
)

// IsExpired returns true if the export has expired.
func (e *Export) IsExpired() bool {
	if e.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*e.ExpiresAt)
}

// IsComplete returns true if the export completed successfully.
func (e *Export) IsComplete() bool {
	return e.Status == ExportStatusCompleted
}

// IsFailed returns true if the export failed.
func (e *Export) IsFailed() bool {
	return e.Status == ExportStatusFailed
}

// IsPending returns true if the export is pending or generating.
func (e *Export) IsPending() bool {
	return e.Status == ExportStatusPending || e.Status == ExportStatusGenerating
}

// AccountantPackOptions contains options for generating an accountant pack export.
type AccountantPackOptions struct {
	// TenantID is the tenant to export
	TenantID string

	// Period is the period to export (YYYY-MM format)
	// If empty, uses date range
	Period string

	// StartDate is the start of the date range
	StartDate time.Time

	// EndDate is the end of the date range
	EndDate time.Time

	// IncludeInvoices controls whether to include invoices
	IncludeInvoices bool

	// IncludeInbound controls whether to include inbound invoices
	IncludeInbound bool

	// IncludeOutbound controls whether to include outbound invoices
	IncludeOutbound bool

	// IncludeXML controls whether to include invoice XML files
	IncludeXML bool

	// IncludePDF controls whether to include PDF representations
	IncludePDF bool

	// IncludeAttachments controls whether to include invoice attachments
	IncludeAttachments bool

	// IncludeFiscalization controls whether to include fiscalization evidence
	IncludeFiscalization bool

	// IncludeAS4Receipts controls whether to include AS4 delivery receipts
	IncludeAS4Receipts bool

	// IncludeRejections controls whether to include rejection evidence
	IncludeRejections bool

	// IncludeReports controls whether to include monthly reports
	IncludeReports bool

	// IncludeAuditLog controls whether to include the audit log
	IncludeAuditLog bool

	// RequestedBy is the user ID requesting the export
	RequestedBy string

	// ExpiresIn is the duration until the export expires
	// Default is 30 days
	ExpiresIn time.Duration
}

// DefaultAccountantPackOptions returns default options for an accountant pack export.
func DefaultAccountantPackOptions(tenantID string, opts AccountantPackOptions) AccountantPackOptions {
	if opts.ExpiresIn == 0 {
		opts.ExpiresIn = 30 * 24 * time.Hour // 30 days
	}
	if opts.RequestedBy == "" {
		opts.RequestedBy = "system"
	}
	// Include all content by default for accountant packs
	if !opts.IncludeInvoices && !opts.IncludeInbound && !opts.IncludeOutbound {
		opts.IncludeInvoices = true
		opts.IncludeInbound = true
		opts.IncludeOutbound = true
	}
	opts.IncludeXML = true
	opts.IncludeAttachments = true
	opts.IncludeFiscalization = true
	opts.IncludeAS4Receipts = true
	opts.IncludeRejections = true
	opts.IncludeReports = true
	opts.IncludeAuditLog = true

	return opts
}
