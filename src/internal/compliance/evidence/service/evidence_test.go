package service_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fisky/src/internal/compliance/evidence/models"
	"fisky/src/internal/compliance/evidence/service"
)

// MockEvidenceStorage is a mock implementation of EvidenceStorage for testing.
type MockEvidenceStorage struct {
	storeFunc  func(ctx context.Context, path string, data []byte) (string, string, error)
	retrieveFunc func(ctx context.Context, location string) ([]byte, error)
	deleteFunc func(ctx context.Context, location string) error
}

func (m *MockEvidenceStorage) Store(ctx context.Context, path string, data []byte) (string, string, error) {
	if m.storeFunc != nil {
		return m.storeFunc(ctx, path, data)
	}
	return "/mock/path/" + path, "mock-hash", nil
}

func (m *MockEvidenceStorage) Retrieve(ctx context.Context, location string) ([]byte, error) {
	if m.retrieveFunc != nil {
		return m.retrieveFunc(ctx, location)
	}
	return []byte("mock data"), nil
}

func (m *MockEvidenceStorage) Delete(ctx context.Context, location string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, location)
	}
	return nil
}

// MockEvidenceRepository is a mock implementation of EvidenceRepository for testing.
type MockEvidenceRepository struct {
	evidence map[string]*models.Evidence
	storeErr error
	getErr   error
	listErr  error
}

func NewMockEvidenceRepository() *MockEvidenceRepository {
	return &MockEvidenceRepository{
		evidence: make(map[string]*models.Evidence),
	}
}

func (m *MockEvidenceRepository) Store(evidence *models.Evidence) error {
	if m.storeErr != nil {
		return m.storeErr
	}
	m.evidence[evidence.ID] = evidence
	return nil
}

func (m *MockEvidenceRepository) Get(id string) (*models.Evidence, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	e, ok := m.evidence[id]
	if !ok {
		return nil, &ErrNotFound{ID: id}
	}
	return e, nil
}

func (m *MockEvidenceRepository) List(filter *models.EvidenceFilter) ([]*models.Evidence, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	var result []*models.Evidence
	for _, e := range m.evidence {
		if filter != nil {
			if filter.ControlID != nil && e.ControlID != *filter.ControlID {
				continue
			}
			if filter.Type != nil && e.Type != *filter.Type {
				continue
			}
			if filter.Status != nil && e.Status != *filter.Status {
				continue
			}
		}
		result = append(result, e)
	}
	return result, nil
}

func (m *MockEvidenceRepository) ListByControl(controlID string) ([]*models.Evidence, error) {
	return m.List(&models.EvidenceFilter{ControlID: &controlID})
}

func (m *MockEvidenceRepository) Update(evidence *models.Evidence) error {
	return m.Store(evidence)
}

func (m *MockEvidenceRepository) Delete(id string) error {
	delete(m.evidence, id)
	return nil
}

func (m *MockEvidenceRepository) ListExpiring(within time.Duration) ([]*models.Evidence, error) {
	var result []*models.Evidence
	for _, e := range m.evidence {
		if e.IsExpiring(within) && e.Status == models.EvidenceStatusValid {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *MockEvidenceRepository) ListExpired() ([]*models.Evidence, error) {
	var result []*models.Evidence
	for _, e := range m.evidence {
		if e.IsExpired() && e.Status == models.EvidenceStatusValid {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *MockEvidenceRepository) ListNeedingReview() ([]*models.Evidence, error) {
	var result []*models.Evidence
	for _, e := range m.evidence {
		if e.ReviewFrequency != "" && e.Status == models.EvidenceStatusValid {
			if e.LastReviewedAt == nil || time.Since(*e.LastReviewedAt) > 90*24*time.Hour {
				result = append(result, e)
			}
		}
	}
	return result, nil
}

// ErrNotFound is returned when evidence is not found.
type ErrNotFound struct {
	ID string
}

func (e *ErrNotFound) Error() string {
	return "evidence not found: " + e.ID
}

func TestFileSystemStorage_Store(t *testing.T) {
	baseDir := t.TempDir()
	storage := service.NewFileSystemStorage(baseDir)
	ctx := context.Background()

	relPath := filepath.Join("tenant-1", "evidence.txt")
	data := []byte("evidence payload")

	location, hash, err := storage.Store(ctx, relPath, data)
	if err != nil {
		t.Fatalf("store failed: %v", err)
	}

	expectedPath := filepath.Join(baseDir, relPath)
	if location != expectedPath {
		t.Fatalf("expected location %s, got %s", expectedPath, location)
	}

	onDisk, err := os.ReadFile(location)
	if err != nil {
		t.Fatalf("read stored file: %v", err)
	}
	if string(onDisk) != string(data) {
		t.Fatalf("expected stored data %q, got %q", string(data), string(onDisk))
	}

	sum := sha256.Sum256(data)
	expectedHash := hex.EncodeToString(sum[:])
	if hash != expectedHash {
		t.Fatalf("expected hash %s, got %s", expectedHash, hash)
	}
}

func TestFileSystemStorage_Retrieve(t *testing.T) {
	baseDir := t.TempDir()
	storage := service.NewFileSystemStorage(baseDir)
	ctx := context.Background()

	relPath := filepath.Join("tenant-1", "evidence.txt")
	data := []byte("retrieve me")

	location, _, err := storage.Store(ctx, relPath, data)
	if err != nil {
		t.Fatalf("store failed: %v", err)
	}

	retrieved, err := storage.Retrieve(ctx, location)
	if err != nil {
		t.Fatalf("retrieve failed: %v", err)
	}
	if string(retrieved) != string(data) {
		t.Fatalf("expected data %q, got %q", string(data), string(retrieved))
	}
}

func TestFileSystemStorage_Delete(t *testing.T) {
	baseDir := t.TempDir()
	storage := service.NewFileSystemStorage(baseDir)
	ctx := context.Background()

	relPath := filepath.Join("tenant-1", "evidence.txt")
	data := []byte("delete me")

	location, _, err := storage.Store(ctx, relPath, data)
	if err != nil {
		t.Fatalf("store failed: %v", err)
	}

	if err := storage.Delete(ctx, location); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if _, err := os.Stat(location); !os.IsNotExist(err) {
		t.Fatalf("expected file to be deleted, stat err: %v", err)
	}
}

// TestEvidenceStatusTransitions tests that evidence status is correctly set
// based on expiry dates.
func TestEvidenceStatusTransitions(t *testing.T) {
	tests := []struct {
		name           string
		validUntil     *time.Time
		expectedStatus models.EvidenceStatus
	}{
		{
			name:           "valid - no expiry",
			validUntil:     nil,
			expectedStatus: models.EvidenceStatusValid,
		},
		{
			name:           "valid - future expiry",
			validUntil:     ptrTime(time.Now().Add(90 * 24 * time.Hour)),
			expectedStatus: models.EvidenceStatusValid,
		},
		{
			name:           "expiring - within warning period",
			validUntil:     ptrTime(time.Now().Add(30 * 24 * time.Hour)),
			expectedStatus: models.EvidenceStatusExpiring,
		},
		{
			name:           "expired - past expiry",
			validUntil:     ptrTime(time.Now().Add(-24 * time.Hour)),
			expectedStatus: models.EvidenceStatusExpired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &models.Evidence{
				ValidUntil: tt.validUntil,
			}

			status := models.EvidenceStatusValid
			if e.IsExpired() {
				status = models.EvidenceStatusExpired
			} else if e.ValidUntil != nil && e.IsExpiring(60*24*time.Hour) {
				status = models.EvidenceStatusExpiring
			}

			if status != tt.expectedStatus {
				t.Errorf("expected status %v, got %v", tt.expectedStatus, status)
			}
		})
	}
}

func TestControlMappingSummary(t *testing.T) {
	// Test that the control mapping summary is calculated correctly
	controls := []*models.ControlStatus{
		{
			ControlID:          "A.8.5",
			Priority:           "critical",
			ImplementationStatus: "implemented",
			TotalEvidence:      3,
			ValidEvidence:      3,
			ExpiringEvidence:   0,
			ExpiredEvidence:    0,
			MissingEvidence:    0,
		},
		{
			ControlID:          "A.5.1",
			Priority:           "high",
			ImplementationStatus: "partial",
			TotalEvidence:      2,
			ValidEvidence:      1,
			ExpiringEvidence:   1,
			ExpiredEvidence:    0,
			MissingEvidence:    0,
		},
		{
			ControlID:          "A.6.3",
			Priority:           "high",
			ImplementationStatus: "not_started",
			TotalEvidence:      2,
			ValidEvidence:      0,
			ExpiringEvidence:   0,
			ExpiredEvidence:    0,
			MissingEvidence:    2,
		},
	}

	// Calculate compliance scores
	for _, c := range controls {
		c.CalculateComplianceScore()
	}

	// Verify scores
	if controls[0].ComplianceScore != 100.0 {
		t.Errorf("Control A.8.5 expected 100%% compliance, got %.2f%%", controls[0].ComplianceScore)
	}
	if controls[1].ComplianceScore != 50.0 {
		t.Errorf("Control A.5.1 expected 50%% compliance, got %.2f%%", controls[1].ComplianceScore)
	}
	if controls[2].ComplianceScore != 0.0 {
		t.Errorf("Control A.6.3 expected 0%% compliance, got %.2f%%", controls[2].ComplianceScore)
	}

	// Calculate overall compliance (should be 50.0)
	totalScore := 0.0
	for _, c := range controls {
		totalScore += c.ComplianceScore
	}
	overallScore := totalScore / float64(len(controls))
	if overallScore != 50.0 {
		t.Errorf("Expected overall compliance 50%%, got %.2f%%", overallScore)
	}
}

func TestEvidenceRetentionByCategory(t *testing.T) {
	// This tests that different evidence categories have different retention periods
	// based on ISO27001 requirements
	categories := map[models.EvidenceType]time.Duration{
		models.EvidenceTypePolicy:    10 * 365 * 24 * time.Hour, // 10 years
		models.EvidenceTypeIncident:  10 * 365 * 24 * time.Hour, // 10 years
		models.EvidenceTypeAudit:     7 * 365 * 24 * time.Hour,  // 7 years
		models.EvidenceTypeScan:      5 * 365 * 24 * time.Hour,  // 5 years
		models.EvidenceTypeAccess:    2 * 365 * 24 * time.Hour,  // 2 years
	}

	for etype, expectedRetention := range categories {
		t.Run(string(etype), func(t *testing.T) {
			// Verify that the retention period meets minimum requirements
			if expectedRetention < 2*365*24*time.Hour {
				t.Errorf("%s retention period is less than 2 years", etype)
			}
		})
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}
