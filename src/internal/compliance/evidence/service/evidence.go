package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"fisky/src/internal/compliance/evidence/models"
	"fisky/src/internal/compliance/evidence/repo"
)

// EvidenceService handles compliance evidence collection and management.
type EvidenceService struct {
	repo          repo.EvidenceRepository
	storage       EvidenceStorage
	controlMap    *ControlMapping
	reviewAhead   time.Duration
	expiryWarning time.Duration
}

// EvidenceStorage is the interface for storing evidence files.
type EvidenceStorage interface {
	// Store stores evidence data and returns the location and hash.
	Store(ctx context.Context, path string, data []byte) (location string, hash string, err error)

	// Retrieve retrieves evidence data from storage.
	Retrieve(ctx context.Context, location string) ([]byte, error)

	// Delete removes evidence from storage.
	Delete(ctx context.Context, location string) error
}

// FileSystemStorage implements EvidenceStorage for local filesystem.
type FileSystemStorage struct {
	basePath string
}

// NewFileSystemStorage creates a new filesystem-based evidence storage.
func NewFileSystemStorage(basePath string) *FileSystemStorage {
	return &FileSystemStorage{basePath: basePath}
}

// Store saves data to the filesystem.
func (s *FileSystemStorage) Store(ctx context.Context, path string, data []byte) (string, string, error) {
	fullPath := filepath.Join(s.basePath, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return "", "", fmt.Errorf("creating directory: %w", err)
	}

	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", "", fmt.Errorf("writing file: %w", err)
	}

	hash := sha256.Sum256(data)
	return fullPath, hex.EncodeToString(hash[:]), nil
}

// Retrieve reads data from the filesystem.
func (s *FileSystemStorage) Retrieve(ctx context.Context, location string) ([]byte, error) {
	return os.ReadFile(location)
}

// Delete removes a file from the filesystem.
func (s *FileSystemStorage) Delete(ctx context.Context, location string) error {
	return os.Remove(location)
}

// NewEvidenceService creates a new evidence service.
func NewEvidenceService(
	r repo.EvidenceRepository,
	storage EvidenceStorage,
	controlMappingPath string,
) (*EvidenceService, error) {
	controlMap, err := LoadControlMapping(controlMappingPath)
	if err != nil {
		return nil, fmt.Errorf("loading control mapping: %w", err)
	}

	return &EvidenceService{
		repo:          r,
		storage:       storage,
		controlMap:    controlMap,
		reviewAhead:   30 * 24 * time.Hour, // 30 days
		expiryWarning: 60 * 24 * time.Hour, // 60 days
	}, nil
}

// CollectEvidence stores evidence and records it in the repository.
func (s *EvidenceService) CollectEvidence(
	ctx context.Context,
	evidence *models.Evidence,
	data []byte,
) error {
	// Store the evidence data
	location, hash, err := s.storage.Store(ctx, evidence.Location, data)
	if err != nil {
		return fmt.Errorf("storing evidence: %w", err)
	}

	// Update evidence with storage info
	evidence.Location = location
	evidence.Hash = hash
	evidence.SizeBytes = int64(len(data))
	evidence.CollectedAt = time.Now()

	// Determine status
	if evidence.ValidUntil != nil && evidence.IsExpired() {
		evidence.Status = models.EvidenceStatusExpired
	} else if evidence.ValidUntil != nil && evidence.IsExpiring(s.expiryWarning) {
		evidence.Status = models.EvidenceStatusExpiring
	} else {
		evidence.Status = models.EvidenceStatusValid
	}

	// Store in repository
	if err := s.repo.Store(evidence); err != nil {
		// Rollback storage
		_ = s.storage.Delete(ctx, location)
		return fmt.Errorf("storing evidence record: %w", err)
	}

	return nil
}

// CollectEvidenceFromFile collects evidence from an existing file.
func (s *EvidenceService) CollectEvidenceFromFile(
	ctx context.Context,
	evidence *models.Evidence,
	filePath string,
) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	return s.CollectEvidence(ctx, evidence, data)
}

// GetEvidence retrieves evidence by ID.
func (s *EvidenceService) GetEvidence(ctx context.Context, id string) (*models.Evidence, error) {
	return s.repo.Get(id)
}

// ListEvidence lists evidence matching the given filter.
func (s *EvidenceService) ListEvidence(ctx context.Context, filter *models.EvidenceFilter) ([]*models.Evidence, error) {
	return s.repo.List(filter)
}

// ListEvidenceByControl lists all evidence for a specific control.
func (s *EvidenceService) ListEvidenceByControl(ctx context.Context, controlID string) ([]*models.Evidence, error) {
	return s.repo.ListByControl(controlID)
}

// GetControlStatus returns the compliance status for a control.
func (s *EvidenceService) GetControlStatus(ctx context.Context, controlID string) (*models.ControlStatus, error) {
	control, ok := s.controlMap.ByID[controlID]
	if !ok {
		return nil, fmt.Errorf("control not found: %s", controlID)
	}

	evidenceList, err := s.repo.ListByControl(controlID)
	if err != nil {
		return nil, fmt.Errorf("listing evidence: %w", err)
	}

	status := &models.ControlStatus{
		ControlID:          control.ID,
		Title:              control.Title,
		Priority:           control.Priority,
		ImplementationStatus: control.ImplementationStatus,
		TotalEvidence:      len(control.EvidenceRequired),
	}

	for _, e := range evidenceList {
		switch e.Status {
		case models.EvidenceStatusValid:
			status.ValidEvidence++
		case models.EvidenceStatusExpiring:
			status.ExpiringEvidence++
		case models.EvidenceStatusExpired:
			status.ExpiredEvidence++
		case models.EvidenceStatusMissing:
			status.MissingEvidence++
		}
	}

	status.CalculateComplianceScore()
	return status, nil
}

// GetAllControlStatuses returns compliance status for all controls.
func (s *EvidenceService) GetAllControlStatuses(ctx context.Context) ([]*models.ControlStatus, error) {
	var statuses []*models.ControlStatus

	for _, control := range s.controlMap.Controls {
		status, err := s.GetControlStatus(ctx, control.ID)
		if err != nil {
			return nil, fmt.Errorf("getting status for control %s: %w", control.ID, err)
		}
		statuses = append(statuses, status)
	}

	return statuses, nil
}

// GetExpiringEvidence returns evidence expiring within the warning period.
func (s *EvidenceService) GetExpiringEvidence(ctx context.Context) ([]*models.Evidence, error) {
	return s.repo.ListExpiring(s.expiryWarning)
}

// GetExpiredEvidence returns all expired evidence.
func (s *EvidenceService) GetExpiredEvidence(ctx context.Context) ([]*models.Evidence, error) {
	return s.repo.ListExpired()
}

// GetEvidenceNeedingReview returns evidence that needs periodic review.
func (s *EvidenceService) GetEvidenceNeedingReview(ctx context.Context) ([]*models.Evidence, error) {
	return s.repo.ListNeedingReview()
}

// ReviewEvidence marks evidence as reviewed.
func (s *EvidenceService) ReviewEvidence(ctx context.Context, evidenceID string, reviewer string, notes string) error {
	evidence, err := s.repo.Get(evidenceID)
	if err != nil {
		return fmt.Errorf("getting evidence: %w", err)
	}

	now := time.Now()
	evidence.LastReviewedAt = &now
	evidence.LastReviewedBy = &reviewer

	if evidence.Metadata == nil {
		evidence.Metadata = make(map[string]interface{})
	}
	if notes != "" {
		evidence.Metadata["review_notes"] = notes
	}

	return s.repo.Update(evidence)
}

// ArchiveExpiredEvidence archives evidence that has exceeded retention.
func (s *EvidenceService) ArchiveExpiredEvidence(ctx context.Context) ([]string, error) {
	var archived []string

	// Get evidence that should be archived
	allEvidence, err := s.repo.List(&models.EvidenceFilter{})
	if err != nil {
		return nil, fmt.Errorf("listing evidence: %w", err)
	}

	for _, e := range allEvidence {
		if e.ShouldBeArchived() {
			e.Status = models.EvidenceStatusArchived
			if err := s.repo.Update(e); err != nil {
				return nil, fmt.Errorf("archiving evidence %s: %w", e.ID, err)
			}
			archived = append(archived, e.ID)
		}
	}

	return archived, nil
}

// GenerateComplianceReport generates a compliance report for all controls.
func (s *EvidenceService) GenerateComplianceReport(ctx context.Context) (*ComplianceReport, error) {
	statuses, err := s.GetAllControlStatuses(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting control statuses: %w", err)
	}

	report := &ComplianceReport{
		GeneratedAt: time.Now(),
		Summary:     s.calculateSummary(statuses),
		Controls:    statuses,
		Actions:     s.generateRequiredActions(statuses),
	}

	return report, nil
}

// ComplianceReport summarizes the compliance status of all controls.
type ComplianceReport struct {
	GeneratedAt time.Time `json:"generated_at"`
	Summary     ReportSummary `json:"summary"`
	Controls    []*models.ControlStatus `json:"controls"`
	Actions     []RequiredAction `json:"actions"`
}

// ReportSummary contains high-level compliance metrics.
type ReportSummary struct {
	TotalControls      int     `json:"total_controls"`
	Implemented        int     `json:"implemented"`
	Partial            int     `json:"partial"`
	NotStarted         int     `json:"not_started"`
	OverallCompliance  float64 `json:"overall_compliance"`
	CriticalControls   int     `json:"critical_controls"`
	CriticalCompliance float64 `json:"critical_compliance"`
}

// RequiredAction represents an action needed to maintain compliance.
type RequiredAction struct {
	Type        string    `json:"type"` // "evidence_expiry", "evidence_review", "missing_evidence", "control_not_implemented"
	ControlID   string    `json:"control_id"`
	Title       string    `json:"title"`
	Priority    string    `json:"priority"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
}

func (s *EvidenceService) calculateSummary(statuses []*models.ControlStatus) ReportSummary {
	var summary ReportSummary
	summary.TotalControls = len(statuses)

	totalScore := 0.0
	criticalScore := 0.0
	criticalCount := 0

	for _, status := range statuses {
		totalScore += status.ComplianceScore

		switch status.ImplementationStatus {
		case "implemented":
			summary.Implemented++
		case "partial":
			summary.Partial++
		case "not_started":
			summary.NotStarted++
		}

		if status.Priority == "critical" {
			summary.CriticalControls++
			criticalScore += status.ComplianceScore
			criticalCount++
		}
	}

	if summary.TotalControls > 0 {
		summary.OverallCompliance = totalScore / float64(summary.TotalControls)
	}
	if criticalCount > 0 {
		summary.CriticalCompliance = criticalScore / float64(criticalCount)
	}

	return summary
}

func (s *EvidenceService) generateRequiredActions(statuses []*models.ControlStatus) []RequiredAction {
	var actions []RequiredAction
	now := time.Now()

	// Evidence expiry actions
	expiring, _ := s.GetExpiringEvidence(context.Background())
	for _, e := range expiring {
		if e.ValidUntil != nil {
			actions = append(actions, RequiredAction{
				Type:        "evidence_expiry",
				ControlID:   e.ControlID,
				Title:       e.Title,
				Priority:    "high",
				Description: fmt.Sprintf("Evidence expires on %s", e.ValidUntil.Format("2006-01-02")),
				DueDate:     *e.ValidUntil,
			})
		}
	}

	// Missing evidence actions
	for _, status := range statuses {
		if status.MissingEvidence > 0 {
			actions = append(actions, RequiredAction{
				Type:        "missing_evidence",
				ControlID:   status.ControlID,
				Title:       status.Title,
				Priority:    status.Priority,
				Description: fmt.Sprintf("%d required evidence items are missing", status.MissingEvidence),
				DueDate:     now.Add(30 * 24 * time.Hour),
			})
		}

		if status.ImplementationStatus == "not_started" {
			actions = append(actions, RequiredAction{
				Type:        "control_not_implemented",
				ControlID:   status.ControlID,
				Title:       status.Title,
				Priority:    status.Priority,
				Description: "Control has not been implemented",
				DueDate:     now.Add(90 * 24 * time.Hour),
			})
		}
	}

	// Review actions
	needingReview, _ := s.GetEvidenceNeedingReview(context.Background())
	for _, e := range needingReview {
		actions = append(actions, RequiredAction{
			Type:        "evidence_review",
			ControlID:   e.ControlID,
			Title:       e.Title,
			Priority:    "medium",
			Description: fmt.Sprintf("Evidence needs %s review", e.ReviewFrequency),
			DueDate:     now.Add(14 * 24 * time.Hour),
		})
	}

	return actions
}

// ControlMapping represents the parsed ISO27001 control mapping.
type ControlMapping struct {
	SchemaVersion int                `json:"schema_version" yaml:"schema_version"`
	LastReviewed  string             `json:"last_reviewed" yaml:"last_reviewed"`
	NextReview    string             `json:"next_review" yaml:"next_review"`
	Controls      []*models.Control  `json:"controls" yaml:"controls"`
	ByID          map[string]*models.Control `json:"-" yaml:"-"`
}

// LoadControlMapping loads the control mapping from a YAML file.
func LoadControlMapping(path string) (*ControlMapping, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	var mapping ControlMapping
	if err := yamlUnmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("parsing yaml: %w", err)
	}

	mapping.ByID = make(map[string]*models.Control)
	for _, c := range mapping.Controls {
		mapping.ByID[c.ID] = c
	}

	return &mapping, nil
}

// yamlUnmarshal unmarshals YAML data. Uses a simple fallback for now.
func yamlUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v) // Fallback - would use gopkg.in/yaml.v3 in production
}

// ExportEvidence exports evidence and related files for a given date range.
func (s *EvidenceService) ExportEvidence(
	ctx context.Context,
	controlID string,
	from, to time.Time,
) ([]byte, error) {
	filter := &models.EvidenceFilter{
		ControlID:     &controlID,
		CollectedAfter: &from,
		CollectedBefore: &to,
	}

	evidenceList, err := s.repo.List(filter)
	if err != nil {
		return nil, fmt.Errorf("listing evidence: %w", err)
	}

	// Create a simple export
	export := map[string]interface{}{
		"control_id":    controlID,
		"from":          from,
		"to":            to,
		"evidence_count": len(evidenceList),
		"evidence":      evidenceList,
	}

	return json.MarshalIndent(export, "", "  ")
}

// StoreFromFileReader stores evidence from an io.Reader.
func (s *EvidenceService) StoreFromFileReader(
	ctx context.Context,
	evidence *models.Evidence,
	reader io.Reader,
) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("reading data: %w", err)
	}

	return s.CollectEvidence(ctx, evidence, data)
}
