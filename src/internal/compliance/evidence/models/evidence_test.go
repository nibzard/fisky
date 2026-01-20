package models_test

import (
	"testing"
	"time"

	"fisky/src/internal/compliance/evidence/models"
)

func TestEvidence_IsExpired(t *testing.T) {
	tests := []struct {
		name     string
		valid    *time.Time
		expected bool
	}{
		{
			name:     "no expiry date",
			valid:    nil,
			expected: false,
		},
		{
			name:     "expired yesterday",
			valid:    ptrTime(time.Now().Add(-24 * time.Hour)),
			expected: true,
		},
		{
			name:     "expires in future",
			valid:    ptrTime(time.Now().Add(24 * time.Hour)),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &models.Evidence{
				ValidUntil: tt.valid,
			}
			if got := e.IsExpired(); got != tt.expected {
				t.Errorf("Evidence.IsExpired() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestEvidence_IsExpiring(t *testing.T) {
	now := time.Now()
	within := 7 * 24 * time.Hour

	tests := []struct {
		name     string
		valid    *time.Time
		within   time.Duration
		expected bool
	}{
		{
			name:     "no expiry date",
			valid:    nil,
			within:   within,
			expected: false,
		},
		{
			name:     "already expired",
			valid:    ptrTime(now.Add(-24 * time.Hour)),
			within:   within,
			expected: false,
		},
		{
			name:     "expires tomorrow",
			valid:    ptrTime(now.Add(24 * time.Hour)),
			within:   within,
			expected: true,
		},
		{
			name:     "expires in 10 days",
			valid:    ptrTime(now.Add(10 * 24 * time.Hour)),
			within:   within,
			expected: false,
		},
		{
			name:     "expires exactly at warning threshold",
			valid:    ptrTime(now.Add(within)),
			within:   within,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &models.Evidence{
				ValidUntil: tt.valid,
			}
			if got := e.IsExpiring(tt.within); got != tt.expected {
				t.Errorf("Evidence.IsExpiring(%v) = %v, want %v", tt.within, got, tt.expected)
			}
		})
	}
}

func TestEvidence_ShouldBeArchived(t *testing.T) {
	tests := []struct {
		name         string
		retention    time.Time
		expected     bool
	}{
		{
			name:      "retention period passed",
			retention: time.Now().Add(-24 * time.Hour),
			expected:  true,
		},
		{
			name:      "retention period in future",
			retention: time.Now().Add(24 * time.Hour),
			expected:  false,
		},
		{
			name:      "retention period exactly now",
			retention: time.Now(),
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &models.Evidence{
				RetentionUntil: tt.retention,
			}
			if got := e.ShouldBeArchived(); got != tt.expected {
				t.Errorf("Evidence.ShouldBeArchived() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestControlStatus_CalculateComplianceScore(t *testing.T) {
	tests := []struct {
		name          string
		total         int
		valid         int
		expectedScore float64
	}{
		{
			name:          "full compliance",
			total:         10,
			valid:         10,
			expectedScore: 100.0,
		},
		{
			name:          "partial compliance",
			total:         10,
			valid:         7,
			expectedScore: 70.0,
		},
		{
			name:          "no compliance",
			total:         10,
			valid:         0,
			expectedScore: 0.0,
		},
		{
			name:          "no evidence required",
			total:         0,
			valid:         0,
			expectedScore: 100.0,
		},
		{
			name:          "single item",
			total:         1,
			valid:         1,
			expectedScore: 100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &models.ControlStatus{
				TotalEvidence: tt.total,
				ValidEvidence: tt.valid,
			}
			c.CalculateComplianceScore()
			if c.ComplianceScore != tt.expectedScore {
				t.Errorf("ComplianceScore = %v, want %v", c.ComplianceScore, tt.expectedScore)
			}
		})
	}
}

func TestEvidenceStatus_String(t *testing.T) {
	tests := []struct {
		status models.EvidenceStatus
		want   string
	}{
		{models.EvidenceStatusValid, "valid"},
		{models.EvidenceStatusExpiring, "expiring"},
		{models.EvidenceStatusExpired, "expired"},
		{models.EvidenceStatusMissing, "missing"},
		{models.EvidenceStatusArchived, "archived"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := string(tt.status); got != tt.want {
				t.Errorf("EvidenceStatus = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvidenceType_String(t *testing.T) {
	tests := []struct {
		etype models.EvidenceType
		want  string
	}{
		{models.EvidenceTypePolicy, "policy_document"},
		{models.EvidenceTypeApproval, "approval_record"},
		{models.EvidenceTypeTraining, "training_completion_records"},
		{models.EvidenceTypeAudit, "audit_logs"},
		{models.EvidenceTypeScan, "scan_reports"},
		{models.EvidenceTypeAccess, "access_logs"},
		{models.EvidenceTypeBackup, "backup_logs"},
		{models.EvidenceTypeIncident, "incident_reports"},
		{models.EvidenceTypeCodeReview, "code_review_logs"},
		{models.EvidenceTypeConfig, "iac_state"},
		{models.EvidenceTypeTest, "security_test_results"},
		{models.EvidenceTypeVendor, "vendor_assessments"},
		{models.EvidenceTypeChange, "change_logs"},
		{models.EvidenceTypeReview, "review_records"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := string(tt.etype); got != tt.want {
				t.Errorf("EvidenceType = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper function to create a time pointer
func ptrTime(t time.Time) *time.Time {
	return &t
}
