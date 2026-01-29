package service

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/storage"
)

// ExportService generates accountant pack exports with manifests and hashes.
type ExportService struct {
	exportRepo      repo.ExportRepository
	invoiceRepo     repo.InvoiceRepository
	inboundRepo     repo.InboundMessageRepository
	artifactRepo    repo.ArtifactRepository
	auditRepo       repo.AuditRepository
	reportEvidenceRepo repo.ReportEvidenceRepository
	storage         storage.Backend
	auditLogger     AuditLogger
	now             func() time.Time
}

// NewExportService creates a new export service.
func NewExportService(
	exportRepo repo.ExportRepository,
	invoiceRepo repo.InvoiceRepository,
	inboundRepo repo.InboundMessageRepository,
	artifactRepo repo.ArtifactRepository,
	auditRepo repo.AuditRepository,
	reportEvidenceRepo repo.ReportEvidenceRepository,
	storage storage.Backend,
	auditLogger AuditLogger,
) *ExportService {
	return &ExportService{
		exportRepo:          exportRepo,
		invoiceRepo:         invoiceRepo,
		inboundRepo:         inboundRepo,
		artifactRepo:        artifactRepo,
		auditRepo:           auditRepo,
		reportEvidenceRepo:  reportEvidenceRepo,
		storage:             storage,
		auditLogger:         auditLogger,
		now:                 time.Now,
	}
}

// ExportRepository provides export persistence.
type ExportRepository interface {
	Create(ctx context.Context, export *models.Export) error
	GetByID(ctx context.Context, exportID string) (*models.Export, error)
	GetByTenantAndID(ctx context.Context, tenantID, exportID string) (*models.Export, error)
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*models.Export, error)
	Update(ctx context.Context, export *models.Export) error
	MarkCompleted(ctx context.Context, exportID string, fileName, fileLocation, fileHash string, fileSize int64, manifest string) error
	MarkFailed(ctx context.Context, exportID, errMsg string) error
	Delete(ctx context.Context, exportID string) error
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// ArtifactRepository provides artifact retrieval for exports.
type ArtifactRepository interface {
	ListByEntity(ctx context.Context, tenantID, entityType, entityID string) ([]*models.Artifact, error)
	GetByID(ctx context.Context, artifactID string) (*models.Artifact, error)
}

// ReportEvidenceRepository provides report evidence retrieval.
type ReportEvidenceRepository interface {
	ListByTenantAndPeriod(ctx context.Context, tenantID, period string) ([]*models.ReportEvidence, error)
}

// AuditRepository provides audit log retrieval.
type AuditRepository interface {
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*models.AuditLog, error)
	ListByTenantDateRange(ctx context.Context, tenantID string, start, end time.Time) ([]*models.AuditLog, error)
}

// InboundInvoiceRepository provides inbound invoice retrieval.
type InboundInvoiceRepository interface {
	ListByDateRange(ctx context.Context, tenantID string, start, end time.Time) ([]*models.InboundInvoice, error)
	GetByID(ctx context.Context, tenantID, inboundID string) (*models.InboundInvoice, error)
}

// GenerateAccountantPack generates an accountant pack export for the given options.
func (s *ExportService) GenerateAccountantPack(
	ctx context.Context,
	opts models.AccountantPackOptions,
) (*models.Export, error) {
	now := s.nowUTC()

	// Normalize options
	opts = models.DefaultAccountantPackOptions(opts.TenantID, opts)

	// Parse period or use date range
	var periodStart, periodEnd time.Time
	var period string

	if opts.Period != "" {
		period = opts.Period
		parsed, err := time.Parse("2006-01", period)
		if err != nil {
			return nil, errors.NewExportError(opts.TenantID, "parse_period", fmt.Errorf("%w: %s", errors.ErrInvalidPeriod, err))
		}
		periodStart = parsed
		// Move to first of next month at 00:00:00 for exclusive range
		periodEnd = parsed.AddDate(0, 1, 0)
		opts.StartDate = periodStart
		opts.EndDate = periodEnd
	} else {
		if opts.EndDate.Before(opts.StartDate) {
			return nil, errors.NewExportError(opts.TenantID, "validate_dates", errors.ErrInvalidDateRange)
		}
		periodStart = opts.StartDate
		periodEnd = opts.EndDate
	}

	// Create export record
	exportID := s.generateExportID()
	expiresAt := now.Add(opts.ExpiresIn)

	export := &models.Export{
		ID:        exportID,
		TenantID:  opts.TenantID,
		Type:      models.ExportTypeAccountantPack,
		Format:    models.ExportFormatZIP,
		Period:    period,
		StartDate: periodStart,
		EndDate:   periodEnd,
		Status:    models.ExportStatusPending,
		RequestedBy: opts.RequestedBy,
		ActorID:   opts.RequestedBy,
		ExpiresAt: &expiresAt,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.exportRepo.Create(ctx, export); err != nil {
		return nil, errors.NewExportError(opts.TenantID, "create_export", err)
	}

	// Generate the export pack
	if err := s.generatePack(ctx, export, opts); err != nil {
		_ = s.exportRepo.MarkFailed(ctx, exportID, err.Error())
		return nil, errors.NewExportError(opts.TenantID, "generate_pack", err)
	}

	return export, nil
}

// generatePack generates the accountant pack ZIP archive.
func (s *ExportService) generatePack(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
) error {
	now := s.nowUTC()

	// Update status to generating
	export.Status = models.ExportStatusGenerating
	export.UpdatedAt = now
	if err := s.exportRepo.Update(ctx, export); err != nil {
		return err
	}

	// Create a buffer for the ZIP file
	zipPath := s.buildExportPath(export)

	// Build manifest and collect files
	manifest := &models.ExportManifest{
		ExportID:     export.ID,
		TenantID:     export.TenantID,
		Period:       export.Period,
		StartDate:    export.StartDate.Format(time.RFC3339),
		EndDate:      export.EndDate.Format(time.RFC3339),
		GeneratedAt:  now,
		GeneratedBy:  export.RequestedBy,
		HashAlgorithm: "SHA-256",
	}

	files := make([]models.ExportFileEntry, 0)

	// Collect invoices if requested
	if opts.IncludeInvoices {
		outboundFiles, err := s.collectOutboundInvoices(ctx, export, opts, manifest)
		if err != nil {
			return fmt.Errorf("failed to collect outbound invoices: %w", err)
		}
		files = append(files, outboundFiles...)

		if opts.IncludeInbound {
			inboundFiles, err := s.collectInboundInvoices(ctx, export, opts, manifest)
			if err != nil {
				return fmt.Errorf("failed to collect inbound invoices: %w", err)
			}
			files = append(files, inboundFiles...)
		}
	}

	// Collect fiscalization evidence if requested
	if opts.IncludeFiscalization {
		fiscFiles, err := s.collectFiscalizationEvidence(ctx, export, opts, manifest)
		if err != nil {
			return fmt.Errorf("failed to collect fiscalization evidence: %w", err)
		}
		files = append(files, fiscFiles...)
	}

	// Collect AS4 receipts if requested
	if opts.IncludeAS4Receipts {
		as4Files, err := s.collectAS4Receipts(ctx, export, opts, manifest)
		if err != nil {
			return fmt.Errorf("failed to collect AS4 receipts: %w", err)
		}
		files = append(files, as4Files...)
	}

	// Collect rejections if requested
	if opts.IncludeRejections {
		rejFiles, err := s.collectRejections(ctx, export, opts, manifest)
		if err != nil {
			return fmt.Errorf("failed to collect rejections: %w", err)
		}
		files = append(files, rejFiles...)
	}

	// Collect reports if requested
	if opts.IncludeReports {
		reportFiles, err := s.collectReports(ctx, export, opts, manifest)
		if err != nil {
			return fmt.Errorf("failed to collect reports: %w", err)
		}
		files = append(files, reportFiles...)
	}

	// Collect audit log if requested
	if opts.IncludeAuditLog {
		auditFiles, err := s.collectAuditLog(ctx, export, opts, manifest)
		if err != nil {
			return fmt.Errorf("failed to collect audit log: %w", err)
		}
		files = append(files, auditFiles...)
	}

	// Calculate summary
	manifest.Summary = s.calculateSummary(files)
	manifest.Files = files

	// Create the ZIP file
	zipData, manifestHash, err := s.createZIPArchive(ctx, manifest)
	if err != nil {
		return fmt.Errorf("failed to create ZIP archive: %w", err)
	}

	// Store the ZIP file
	fileName := s.buildExportFileName(export)
	fileHash := hex.EncodeToString(manifestHash)
	fileSize := int64(len(zipData))

	_, err = s.storage.Store(ctx, zipPath, zipData)
	if err != nil {
		return fmt.Errorf("failed to store export file: %w", err)
	}

	// Serialize manifest for storage
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize manifest: %w", err)
	}

	// Update export with completion details
	manifest.ManifestHash = fileHash

	manifestJSON, err = json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize final manifest: %w", err)
	}

	if err := s.exportRepo.MarkCompleted(
		ctx,
		export.ID,
		fileName,
		zipPath,
		fileHash,
		fileSize,
		string(manifestJSON),
	); err != nil {
		return fmt.Errorf("failed to mark export complete: %w", err)
	}

	// Log the export creation
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    export.RequestedBy,
			TenantID:   export.TenantID,
			Action:     models.AuditActionExportCreated,
			TargetType: "export",
			TargetID:   export.ID,
			Success:    true,
			Details: map[string]interface{}{
				"export_type":    export.Type,
				"period":         export.Period,
				"start_date":     export.StartDate.Format(time.RFC3339),
				"end_date":       export.EndDate.Format(time.RFC3339),
				"file_size":      fileSize,
				"file_location":  zipPath,
				"file_hash":      fileHash,
				"total_invoices": manifest.Summary.TotalInvoices,
			},
		})
	}

	return nil
}

// createZIPArchive creates the ZIP archive from the manifest.
func (s *ExportService) createZIPArchive(
	ctx context.Context,
	manifest *models.ExportManifest,
) ([]byte, []byte, error) {
	// Create in-memory buffer for ZIP
	buf := make([]byte, 0)
	writer := bytesWriter{buf: &buf}

	zipWriter := zip.NewWriter(&writer)
	defer zipWriter.Close()

	// Add all files to the ZIP
	for _, file := range manifest.Files {
		// Retrieve artifact content
		content, err := s.storage.Retrieve(ctx, file.Path)
		if err != nil {
			// Try to get by artifact ID (file path may be different)
			// For now, skip missing files
			continue
		}

		// Create file in ZIP
		header := &zip.FileHeader{
			Name:   filepath.ToSlash(file.Name),
			Method: zip.Deflate,
		}
		header.SetModTime(time.Now())

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to create file entry: %w", err)
		}

		if _, err := writer.Write(content); err != nil {
			return nil, nil, fmt.Errorf("failed to write file content: %w", err)
		}
	}

	// Add manifest.json
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal manifest: %w", err)
	}

	manifestHash := sha256.Sum256(manifestBytes)

	header := &zip.FileHeader{
		Name:   "manifest.json",
		Method: zip.Deflate,
	}
	header.SetModTime(time.Now())

	manifestWriter, err := zipWriter.CreateHeader(header)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create manifest entry: %w", err)
	}

	if _, err := manifestWriter.Write(manifestBytes); err != nil {
		return nil, nil, fmt.Errorf("failed to write manifest: %w", err)
	}

	if err := zipWriter.Close(); err != nil {
		return nil, nil, fmt.Errorf("failed to close ZIP writer: %w", err)
	}

	return *writer.buf, manifestHash[:], nil
}

// bytesWriter is a helper for writing to a byte slice.
type bytesWriter struct {
	buf *[]byte
}

func (w *bytesWriter) Write(p []byte) (n int, err error) {
	*w.buf = append(*w.buf, p...)
	return len(p), nil
}

// collectOutboundInvoices collects outbound invoice files for the export.
func (s *ExportService) collectOutboundInvoices(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	if s.invoiceRepo == nil {
		return nil, nil
	}

	files := make([]models.ExportFileEntry, 0)

	// Get invoices for the period
	dateFrom := export.StartDate.Format("2006-01-02")
	dateTo := export.EndDate.Format("2006-01-02")
	invoices, err := s.invoiceRepo.List(ctx, export.TenantID, repo.InvoiceFilter{
		DateFrom: &dateFrom,
		DateTo:   &dateTo,
	})
	if err != nil {
		return nil, err
	}

	for _, inv := range invoices {
		if inv.Direction != models.InvoiceDirectionOutbound {
			continue
		}

		// Get artifacts for this invoice
		artifacts, err := s.artifactRepo.ListByEntity(ctx, export.TenantID, "invoice", inv.ID)
		if err != nil {
			continue
		}

		for _, artifact := range artifacts {
			// Filter by type based on options
			if artifact.Type == models.ArtifactTypeInvoiceXML && !opts.IncludeXML {
				continue
			}
			if artifact.Type == models.ArtifactTypePDF && !opts.IncludePDF {
				continue
			}
			if artifact.Type == models.ArtifactTypeAttachment && !opts.IncludeAttachments {
				continue
			}

			category := s.artifactTypeToCategory(artifact.Type)
			if category == "" {
				continue
			}

			filePath := s.buildArtifactFilePath(export, artifact, inv)

			entry := models.ExportFileEntry{
				Path:         artifact.Location,
				Name:         filePath,
				Category:     category,
				Size:         artifact.Size,
				Hash:         artifact.Hash,
				InvoiceID:    inv.ID,
				DocumentDate: &inv.IssueDate,
				Description:  fmt.Sprintf("%s %s", inv.InvoiceNumber, category),
			}

			files = append(files, entry)
		}
	}

	manifest.Summary.OutboundInvoices = len(files)
	return files, nil
}

// collectInboundInvoices collects inbound invoice files for the export.
func (s *ExportService) collectInboundInvoices(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	if s.inboundRepo == nil {
		return nil, nil
	}

	files := make([]models.ExportFileEntry, 0)

	// Get inbound invoices for the period
	dateFrom := export.StartDate.Format("2006-01-02")
	dateTo := export.EndDate.Format("2006-01-02")
	tenantID := export.TenantID
	inbound, err := s.inboundRepo.List(ctx, repo.InboundMessageFilter{
		TenantID: &tenantID,
		DateFrom:  &dateFrom,
		DateTo:    &dateTo,
	})
	if err != nil {
		return nil, err
	}

	for _, ib := range inbound {
		// Get artifacts for this inbound invoice
		artifacts, err := s.artifactRepo.ListByEntity(ctx, export.TenantID, "inbound", ib.ID)
		if err != nil {
			continue
		}

		for _, artifact := range artifacts {
			category := s.artifactTypeToCategory(artifact.Type)
			if category == "" {
				continue
			}

			filePath := s.buildInboundArtifactFilePath(export, artifact, ib)

			entry := models.ExportFileEntry{
				Path:         artifact.Location,
				Name:         filePath,
				Category:     category,
				Size:         artifact.Size,
				Hash:         artifact.Hash,
				InvoiceID:    ib.ID,
				DocumentDate: &ib.ReceivedAt,
				Description:  fmt.Sprintf("Inbound %s", category),
			}

			files = append(files, entry)
		}
	}

	manifest.Summary.InboundInvoices = len(files)
	return files, nil
}

// collectFiscalizationEvidence collects fiscalization evidence files.
func (s *ExportService) collectFiscalizationEvidence(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	files := make([]models.ExportFileEntry, 0)

	// Get all invoices and collect their fiscalization artifacts
	// This is a simplified approach - in production, you'd have a fiscalization repo

	return files, nil
}

// collectAS4Receipts collects AS4 delivery receipts.
func (s *ExportService) collectAS4Receipts(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	files := make([]models.ExportFileEntry, 0)

	// Collect AS4 artifacts from all invoices
	dateFrom := export.StartDate.Format("2006-01-02")
	dateTo := export.EndDate.Format("2006-01-02")
	invoices, err := s.invoiceRepo.List(ctx, export.TenantID, repo.InvoiceFilter{
		DateFrom: &dateFrom,
		DateTo:   &dateTo,
	})
	if err != nil {
		return nil, err
	}

	for _, inv := range invoices {
		artifacts, err := s.artifactRepo.ListByEntity(ctx, export.TenantID, "invoice", inv.ID)
		if err != nil {
			continue
		}

		for _, artifact := range artifacts {
			if artifact.Type == models.ArtifactTypeAS4Receipt || artifact.Type == models.ArtifactTypeAS4Message {
				category := s.artifactTypeToCategory(artifact.Type)
				filePath := path.Join("as4_receipts", fmt.Sprintf("%s-%s.xml", inv.InvoiceNumber, artifact.Type))

				entry := models.ExportFileEntry{
					Path:         artifact.Location,
					Name:         filePath,
					Category:     category,
					Size:         artifact.Size,
					Hash:         artifact.Hash,
					InvoiceID:    inv.ID,
					DocumentDate: &inv.IssueDate,
					Description:  fmt.Sprintf("AS4 %s for %s", artifact.Type, inv.InvoiceNumber),
				}

				files = append(files, entry)
			}
		}
	}

	return files, nil
}

// collectRejections collects rejection evidence files.
func (s *ExportService) collectRejections(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	files := make([]models.ExportFileEntry, 0)

	// Get inbound invoices that were rejected
	dateFrom := export.StartDate.Format("2006-01-02")
	dateTo := export.EndDate.Format("2006-01-02")
	tenantID := export.TenantID
	inbound, err := s.inboundRepo.List(ctx, repo.InboundMessageFilter{
		TenantID: &tenantID,
		DateFrom:  &dateFrom,
		DateTo:    &dateTo,
	})
	if err != nil {
		return nil, err
	}

	for _, ib := range inbound {
		if ib.Status != models.InboundStatusFailed {
			continue
		}

		// Get ApplicationResponse artifacts
		artifacts, err := s.artifactRepo.ListByEntity(ctx, export.TenantID, "inbound", ib.ID)
		if err != nil {
			continue
		}

		for _, artifact := range artifacts {
			if artifact.Type == models.ArtifactTypeApplicationResponse {
				filePath := path.Join("rejections", fmt.Sprintf("%s-rejection.xml", ib.ID))

				entry := models.ExportFileEntry{
					Path:         artifact.Location,
					Name:         filePath,
					Category:     models.ExportFileCategoryRejection,
					Size:         artifact.Size,
					Hash:         artifact.Hash,
					InvoiceID:    ib.ID,
					DocumentDate: &ib.ReceivedAt,
					Description:  fmt.Sprintf("Rejection for %s: %s", ib.ID, ib.ErrorMessage),
				}

				files = append(files, entry)
			}
		}
	}

	manifest.Summary.Rejections = len(files)
	return files, nil
}

// collectReports collects monthly report files.
func (s *ExportService) collectReports(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	if s.reportEvidenceRepo == nil {
		return nil, nil
	}

	files := make([]models.ExportFileEntry, 0)

	// Get report evidence for the period
	tenantID := export.TenantID
	evidence, err := s.reportEvidenceRepo.List(ctx, repo.ReportEvidenceFilter{
		TenantID: &tenantID,
		Period:   export.Period,
	})
	if err != nil {
		return nil, err
	}

	for _, ev := range evidence {
		if ev.PayloadLocation == "" {
			continue
		}

		// Get the artifact
		artifact, err := s.artifactRepo.GetByID(ctx, ev.PayloadLocation)
		if err != nil {
			continue
		}

		reportPath := path.Join("reports", fmt.Sprintf("%s-%s-%s.json", ev.ReportType, ev.Period, ev.Kind))

		entry := models.ExportFileEntry{
			Path:         artifact.Location,
			Name:         reportPath,
			Category:     models.ExportFileCategoryReport,
			Size:         artifact.Size,
			Hash:         artifact.Hash,
			ReportID:     ev.ReportID,
			DocumentDate: &ev.CreatedAt,
			Description:  fmt.Sprintf("%s report for %s (%s)", ev.ReportType, ev.Period, ev.Kind),
		}

		files = append(files, entry)

		// Include response if available
		if ev.ResponseLocation != "" {
			respArtifact, err := s.artifactRepo.GetByID(ctx, ev.ResponseLocation)
			if err == nil {
				respPath := path.Join("reports", fmt.Sprintf("%s-%s-%s-response.json", ev.ReportType, ev.Period, ev.Kind))

				respEntry := models.ExportFileEntry{
					Path:         respArtifact.Location,
					Name:         respPath,
					Category:     models.ExportFileCategoryReport,
					Size:         respArtifact.Size,
					Hash:         respArtifact.Hash,
					ReportID:     ev.ReportID,
					DocumentDate: &ev.CreatedAt,
					Description:  fmt.Sprintf("%s report response for %s", ev.ReportType, ev.Period),
				}

				files = append(files, respEntry)
			}
		}
	}

	manifest.Summary.Reports = len(files)
	return files, nil
}

// collectAuditLog collects audit log entries.
func (s *ExportService) collectAuditLog(
	ctx context.Context,
	export *models.Export,
	opts models.AccountantPackOptions,
	manifest *models.ExportManifest,
) ([]models.ExportFileEntry, error) {
	if s.auditRepo == nil {
		return nil, nil
	}

	files := make([]models.ExportFileEntry, 0)

	// Get audit logs for the period
	startDate := export.StartDate
	endDate := export.EndDate
	auditLogs, err := s.auditRepo.ListByTenant(ctx, export.TenantID, repo.AuditFilter{
		StartDate: &startDate,
		EndDate:   &endDate,
	})
	if err != nil {
		return nil, err
	}

	if len(auditLogs) == 0 {
		return files, nil
	}

	// Serialize audit logs to CSV/JSON
	auditData, err := json.MarshalIndent(auditLogs, "", "  ")
	if err != nil {
		return nil, err
	}

	// Calculate hash
	hash := sha256.Sum256(auditData)

	// Create audit log entry
	auditPath := path.Join("audit", fmt.Sprintf("audit-%s-%s.json", export.Period, export.ID[:8]))

	entry := models.ExportFileEntry{
		Path:        auditPath,
		Name:        auditPath,
		Category:    models.ExportFileCategoryAuditLog,
		Size:        int64(len(auditData)),
		Hash:        hex.EncodeToString(hash[:]),
		Description: fmt.Sprintf("Audit log for %s", export.Period),
	}

	files = append(files, entry)
	manifest.Summary.AuditEvents = len(auditLogs)

	return files, nil
}

// calculateSummary calculates the export summary from file entries.
func (s *ExportService) calculateSummary(files []models.ExportFileEntry) models.ExportSummary {
	summary := models.ExportSummary{}

	for _, file := range files {
		summary.TotalFileSize += file.Size

		switch file.Category {
		case models.ExportFileCategoryInvoiceXML, models.ExportFileCategoryInvoicePDF:
			summary.TotalInvoices++
		case models.ExportFileCategoryAttachment:
			summary.TotalAttachments++
		case models.ExportFileCategoryFiscalizationReq, models.ExportFileCategoryFiscalizationRes:
			summary.Fiscalizations++
		case models.ExportFileCategoryRejection:
			summary.Rejections++
		case models.ExportFileCategoryReport:
			summary.Reports++
		}
	}

	return summary
}

// artifactTypeToCategory converts an artifact type to an export file category.
func (s *ExportService) artifactTypeToCategory(artifactType models.ArtifactType) models.ExportFileCategory {
	switch artifactType {
	case models.ArtifactTypeInvoiceXML:
		return models.ExportFileCategoryInvoiceXML
	case models.ArtifactTypePDF:
		return models.ExportFileCategoryInvoicePDF
	case models.ArtifactTypeAttachment:
		return models.ExportFileCategoryAttachment
	case models.ArtifactTypeFiscalizationRequest:
		return models.ExportFileCategoryFiscalizationReq
	case models.ArtifactTypeFiscalizationResponse:
		return models.ExportFileCategoryFiscalizationRes
	case models.ArtifactTypeAS4Receipt:
		return models.ExportFileCategoryAS4Receipt
	case models.ArtifactTypeAS4Message:
		return models.ExportFileCategoryAS4Message
	case models.ArtifactTypeApplicationResponse:
		return models.ExportFileCategoryRejection
	case models.ArtifactTypeReportPayload, models.ArtifactTypeReportResponse:
		return models.ExportFileCategoryReport
	default:
		return ""
	}
}

// buildExportPath builds the storage path for an export file.
func (s *ExportService) buildExportPath(export *models.Export) string {
	return fmt.Sprintf("exports/%s/%s.zip", export.TenantID, export.ID)
}

// buildExportFileName builds the download filename for an export.
func (s *ExportService) buildExportFileName(export *models.Export) string {
	period := ""
	if export.Period != "" {
		period = "-" + strings.ReplaceAll(export.Period, "-", "")
	}
	return fmt.Sprintf("accountant-pack-%s%s-%s.zip", export.TenantID, period, export.ID[:8])
}

// buildArtifactFilePath builds the archive path for an invoice artifact.
func (s *ExportService) buildArtifactFilePath(export *models.Export, artifact *models.Artifact, invoice *models.Invoice) string {
	dir := "outbound"
	if invoice.Direction == models.InvoiceDirectionInbound {
		dir = "inbound"
	}

	period := ""
	if export.Period != "" {
		period = export.Period + "-"
	}

	ext := s.fileExtensionForType(artifact.Type)
	filename := fmt.Sprintf("%s-%s%s", invoice.InvoiceNumber, artifact.ID[:8], ext)

	return path.Join(dir, period+filename)
}

// buildInboundArtifactFilePath builds the archive path for an inbound invoice artifact.
func (s *ExportService) buildInboundArtifactFilePath(export *models.Export, artifact *models.Artifact, inbound *models.InboundMessage) string {
	period := ""
	if export.Period != "" {
		period = export.Period + "-"
	}

	ext := s.fileExtensionForType(artifact.Type)
	filename := fmt.Sprintf("%s-%s%s", inbound.ID, artifact.ID[:8], ext)

	return path.Join("inbound", period+filename)
}

// fileExtensionForType returns the file extension for an artifact type.
func (s *ExportService) fileExtensionForType(artifactType models.ArtifactType) string {
	switch artifactType {
	case models.ArtifactTypeInvoiceXML, models.ArtifactTypeAS4Message, models.ArtifactTypeAS4Receipt, models.ArtifactTypeApplicationResponse:
		return ".xml"
	case models.ArtifactTypePDF:
		return ".pdf"
	case models.ArtifactTypeFiscalizationRequest, models.ArtifactTypeFiscalizationResponse, models.ArtifactTypeReportPayload, models.ArtifactTypeReportResponse:
		return ".json"
	default:
		return ".bin"
	}
}

// GetExport retrieves an export by ID.
func (s *ExportService) GetExport(ctx context.Context, tenantID, exportID string) (*models.Export, error) {
	export, err := s.exportRepo.GetByTenantAndID(ctx, tenantID, exportID)
	if err != nil {
		return nil, errors.NewExportError(tenantID, "retrieve", err)
	}

	if export.IsExpired() {
		return nil, errors.NewExportExpiredError(exportID)
	}

	return export, nil
}

// ListExports lists all exports for a tenant.
func (s *ExportService) ListExports(ctx context.Context, tenantID string, limit, offset int) ([]*models.Export, error) {
	exports, err := s.exportRepo.ListByTenant(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, errors.NewExportError(tenantID, "list", err)
	}
	return exports, nil
}

// DownloadExport retrieves the export file content.
func (s *ExportService) DownloadExport(ctx context.Context, tenantID, exportID string) (*models.Export, []byte, error) {
	export, err := s.GetExport(ctx, tenantID, exportID)
	if err != nil {
		return nil, nil, err
	}

	if !export.IsComplete() {
		return nil, nil, errors.NewExportError(tenantID, "download", fmt.Errorf("export not complete: %s", export.Status))
	}

	content, err := s.storage.Retrieve(ctx, export.FileLocation)
	if err != nil {
		return nil, nil, errors.NewExportError(tenantID, "retrieve_file", err)
	}

	// Verify hash
	hash := sha256.Sum256(content)
	if hex.EncodeToString(hash[:]) != export.FileHash {
		return nil, nil, errors.NewExportError(tenantID, "verify_hash", fmt.Errorf("file hash mismatch"))
	}

	return export, content, nil
}

// DeleteExport deletes an export and its file.
func (s *ExportService) DeleteExport(ctx context.Context, tenantID, exportID string) error {
	export, err := s.exportRepo.GetByTenantAndID(ctx, tenantID, exportID)
	if err != nil {
		return errors.NewExportError(tenantID, "retrieve", err)
	}

	// Delete the file from storage
	if export.FileLocation != "" {
		if err := s.storage.Delete(ctx, export.FileLocation, true); err != nil {
			return errors.NewExportError(tenantID, "delete_file", err)
		}
	}

	// Delete the export record
	if err := s.exportRepo.Delete(ctx, exportID); err != nil {
		return errors.NewExportError(tenantID, "delete_record", err)
	}

	// Log the deletion
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    tenantID,
			TenantID:   tenantID,
			Action:     models.AuditActionExportDeleted,
			TargetType: "export",
			TargetID:   exportID,
			Success:    true,
			Details: map[string]interface{}{
				"export_type": export.Type,
				"period":      export.Period,
			},
		})
	}

	return nil
}

// CleanupExpiredExports removes all expired exports.
func (s *ExportService) CleanupExpiredExports(ctx context.Context) (int64, error) {
	now := s.nowUTC()
	count, err := s.exportRepo.DeleteExpired(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired exports: %w", err)
	}

	// Also clean up expired files from storage
	// This would require a separate storage cleanup mechanism

	return count, nil
}

// generateExportID generates a unique export ID.
func (s *ExportService) generateExportID() string {
	return fmt.Sprintf("exp_%d", time.Now().UnixNano())
}

// nowUTC returns the current time in UTC.
func (s *ExportService) nowUTC() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}
