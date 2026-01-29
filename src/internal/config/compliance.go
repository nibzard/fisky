package config

import (
	"fmt"
	"sync"
	"time"
)

// ComplianceConfig contains ISO27001 compliance configuration.
type ComplianceConfig struct {
	// ControlMappingPath is the path to the ISO27001 control mapping YAML file.
	ControlMappingPath string `json:"control_mapping_path"`

	// EvidenceStoragePath is where evidence documents are stored.
	EvidenceStoragePath string `json:"evidence_storage_path"`

	// EvidenceRetentionPeriod is how long evidence is kept before archiving.
	// Default: 7 years for most compliance evidence.
	EvidenceRetentionPeriod time.Duration `json:"evidence_retention_period"`

	// ExpiryWarningPeriod is how long before evidence expiry to send alerts.
	// Default: 60 days.
	ExpiryWarningPeriod time.Duration `json:"expiry_warning_period"`

	// ReviewWarningPeriod is how long before a review is due to send alerts.
	// Default: 30 days.
	ReviewWarningPeriod time.Duration `json:"review_warning_period"`

	// AutomatedEvidenceCollection enables automatic evidence collection.
	AutomatedEvidenceCollection bool `json:"automated_evidence_collection"`

	// AutomatedCollectionInterval is how often to run automated collection.
	// Default: 24 hours.
	AutomatedCollectionInterval time.Duration `json:"automated_collection_interval"`

	// RequiredReviewFrequency is the default frequency for evidence review.
	// Options: "monthly", "quarterly", "annually"
	DefaultReviewFrequency string `json:"default_review_frequency"`

	// ComplianceReportInterval is how often to generate compliance reports.
	// Default: 7 days.
	ComplianceReportInterval time.Duration `json:"compliance_report_interval"`

	// EvidenceCategories defines retention and review policies by category.
	EvidenceCategories map[EvidenceCategory]EvidenceCategoryPolicy `json:"evidence_categories"`

	// NotificationConfig handles alerting for compliance issues.
	NotificationConfig NotificationConfig `json:"notification_config"`

	// LastUpdated tracks when settings were last modified.
	LastUpdated time.Time `json:"last_updated"`

	// UpdatedBy tracks who last modified the settings.
	UpdatedBy string `json:"updated_by"`
}

// EvidenceCategory represents the type of evidence for categorization.
type EvidenceCategory string

const (
	// EvidenceCategoryPolicyDocument is formal policy documents.
	EvidenceCategoryPolicyDocument EvidenceCategory = "policy_document"
	// EvidenceCategoryApproval is management approval records.
	EvidenceCategoryApproval EvidenceCategory = "approval_record"
	// EvidenceCategoryTraining is training completion records.
	EvidenceCategoryTraining EvidenceCategory = "training_completion_records"
	// EvidenceCategoryAudit is audit log entries.
	EvidenceCategoryAudit EvidenceCategory = "audit_logs"
	// EvidenceCategoryScan is security/vulnerability scan reports.
	EvidenceCategoryScan EvidenceCategory = "scan_reports"
	// EvidenceCategoryAccess is system access logs.
	EvidenceCategoryAccess EvidenceCategory = "access_logs"
	// EvidenceCategoryBackup is backup and restore logs.
	EvidenceCategoryBackup EvidenceCategory = "backup_logs"
	// EvidenceCategoryIncident is security incident reports.
	EvidenceCategoryIncident EvidenceCategory = "incident_reports"
	// EvidenceCategoryCodeReview is code review records.
	EvidenceCategoryCodeReview EvidenceCategory = "code_review_logs"
	// EvidenceCategoryConfig is infrastructure configuration state.
	EvidenceCategoryConfig EvidenceCategory = "iac_state"
	// EvidenceCategoryTest is security test results.
	EvidenceCategoryTest EvidenceCategory = "security_test_results"
	// EvidenceCategoryVendor is supplier security assessments.
	EvidenceCategoryVendor EvidenceCategory = "vendor_assessments"
	// EvidenceCategoryChange is change management records.
	EvidenceCategoryChange EvidenceCategory = "change_logs"
	// EvidenceCategoryReview is periodic review records.
	EvidenceCategoryReview EvidenceCategory = "review_records"
)

// EvidenceCategoryPolicy defines retention and review rules for an evidence category.
type EvidenceCategoryPolicy struct {
	// RetentionPeriod is how long evidence in this category must be kept.
	RetentionPeriod time.Duration `json:"retention_period"`

	// ReviewFrequency is how often evidence should be reviewed.
	// Options: "monthly", "quarterly", "annually", "never"
	ReviewFrequency string `json:"review_frequency"`

	// Confidential indicates if this category contains sensitive information.
	Confidential bool `json:"confidential"`

	// Description explains what this category contains.
	Description string `json:"description"`

	// AutomatedCollection indicates if evidence in this category is collected automatically.
	AutomatedCollection bool `json:"automated_collection"`
}

// NotificationConfig handles alerting for compliance issues.
type NotificationConfig struct {
	// Enabled enables compliance notifications.
	Enabled bool `json:"enabled"`

	// ExpiryWarnings enables alerts for evidence approaching expiry.
	ExpiryWarnings bool `json:"expiry_warnings"`

	// ReviewReminders enables alerts for evidence needing review.
	ReviewReminders bool `json:"review_reminders"`

	// ComplianceReportSummary enables periodic compliance summary reports.
	ComplianceReportSummary bool `json:"compliance_report_summary"`

	// AlertRecipients is the list of email addresses for compliance alerts.
	AlertRecipients []string `json:"alert_recipients"`

	// SeverityThresholds define which issues trigger alerts based on severity.
	SeverityThresholds SeverityThresholds `json:"severity_thresholds"`
}

// SeverityThresholds defines alert thresholds by severity.
type SeverityThresholds struct {
	// CriticalPriority controls whether critical control issues trigger alerts.
	CriticalPriority bool `json:"critical_priority"`

	// HighPriority controls whether high priority control issues trigger alerts.
	HighPriority bool `json:"high_priority"`

	// MediumPriority controls whether medium priority control issues trigger alerts.
	MediumPriority bool `json:"medium_priority"`

	// LowPriority controls whether low priority control issues trigger alerts.
	LowPriority bool `json:"low_priority"`
}

// DefaultComplianceConfig returns the default compliance configuration.
func DefaultComplianceConfig() *ComplianceConfig {
	return &ComplianceConfig{
		ControlMappingPath:           "docs/iso27001/control-mapping.yaml",
		EvidenceStoragePath:          "compliance/evidence",
		EvidenceRetentionPeriod:      7 * 365 * 24 * time.Hour, // 7 years
		ExpiryWarningPeriod:          60 * 24 * time.Hour,       // 60 days
		ReviewWarningPeriod:          30 * 24 * time.Hour,       // 30 days
		AutomatedEvidenceCollection:  true,
		AutomatedCollectionInterval:  24 * time.Hour, // daily
		DefaultReviewFrequency:       "annually",
		ComplianceReportInterval:     7 * 24 * time.Hour, // weekly
		EvidenceCategories:           defaultEvidenceCategories(),
		NotificationConfig:           defaultNotificationConfig(),
		LastUpdated:                  time.Now(),
		UpdatedBy:                    "system",
	}
}

// DemoComplianceConfig returns compliance config for demo environment.
func DemoComplianceConfig() *ComplianceConfig {
	config := DefaultComplianceConfig()
	config.EvidenceRetentionPeriod = 30 * 24 * time.Hour // 30 days for demo
	config.AutomatedEvidenceCollection = true
	config.NotificationConfig.Enabled = false // Disable alerts in demo
	config.LastUpdated = time.Now()
	return config
}

func defaultEvidenceCategories() map[EvidenceCategory]EvidenceCategoryPolicy {
	return map[EvidenceCategory]EvidenceCategoryPolicy{
		EvidenceCategoryPolicyDocument: {
			RetentionPeriod:     10 * 365 * 24 * time.Hour, // 10 years
			ReviewFrequency:     "annually",
			Confidential:        false,
			Description:         "Formal policy documents approved by management",
			AutomatedCollection: false,
		},
		EvidenceCategoryApproval: {
			RetentionPeriod:     10 * 365 * 24 * time.Hour,
			ReviewFrequency:     "never",
			Confidential:        false,
			Description:         "Records of management approvals for policies and procedures",
			AutomatedCollection: false,
		},
		EvidenceCategoryTraining: {
			RetentionPeriod:     7 * 365 * 24 * time.Hour,
			ReviewFrequency:     "quarterly",
			Confidential:        true,
			Description:         "Employee security training completion records",
			AutomatedCollection: false,
		},
		EvidenceCategoryAudit: {
			RetentionPeriod:     7 * 365 * 24 * time.Hour,
			ReviewFrequency:     "never",
			Confidential:        false,
			Description:         "Immutable audit trail of material actions",
			AutomatedCollection: true,
		},
		EvidenceCategoryScan: {
			RetentionPeriod:     5 * 365 * 24 * time.Hour,
			ReviewFrequency:     "monthly",
			Confidential:        false,
			Description:         "Security and vulnerability scan reports",
			AutomatedCollection: true,
		},
		EvidenceCategoryAccess: {
			RetentionPeriod:     2 * 365 * 24 * time.Hour,
			ReviewFrequency:     "never",
			Confidential:        false,
			Description:         "System access and authentication logs",
			AutomatedCollection: true,
		},
		EvidenceCategoryBackup: {
			RetentionPeriod:     5 * 365 * 24 * time.Hour,
			ReviewFrequency:     "quarterly",
			Confidential:        false,
			Description:         "Backup execution and restore test logs",
			AutomatedCollection: true,
		},
		EvidenceCategoryIncident: {
			RetentionPeriod:     10 * 365 * 24 * time.Hour,
			ReviewFrequency:     "never",
			Confidential:        true,
			Description:         "Security incident reports and responses",
			AutomatedCollection: false,
		},
		EvidenceCategoryCodeReview: {
			RetentionPeriod:     5 * 365 * 24 * time.Hour,
			ReviewFrequency:     "never",
			Confidential:        false,
			Description:         "Code review records",
			AutomatedCollection: true,
		},
		EvidenceCategoryConfig: {
			RetentionPeriod:     5 * 365 * 24 * time.Hour,
			ReviewFrequency:     "annually",
			Confidential:        false,
			Description:         "Infrastructure configuration state",
			AutomatedCollection: true,
		},
		EvidenceCategoryTest: {
			RetentionPeriod:     5 * 365 * 24 * time.Hour,
			ReviewFrequency:     "quarterly",
			Confidential:        false,
			Description:         "Security test results",
			AutomatedCollection: true,
		},
		EvidenceCategoryVendor: {
			RetentionPeriod:     7 * 365 * 24 * time.Hour,
			ReviewFrequency:     "annually",
			Confidential:        false,
			Description:         "Supplier security assessments",
			AutomatedCollection: false,
		},
		EvidenceCategoryChange: {
			RetentionPeriod:     7 * 365 * 24 * time.Hour,
			ReviewFrequency:     "quarterly",
			Confidential:        false,
			Description:         "Change management records",
			AutomatedCollection: true,
		},
		EvidenceCategoryReview: {
			RetentionPeriod:     5 * 365 * 24 * time.Hour,
			ReviewFrequency:     "annually",
			Confidential:        false,
			Description:         "Periodic review records",
			AutomatedCollection: false,
		},
	}
}

func defaultNotificationConfig() NotificationConfig {
	return NotificationConfig{
		Enabled:                   true,
		ExpiryWarnings:            true,
		ReviewReminders:           true,
		ComplianceReportSummary:   true,
		AlertRecipients:           []string{"compliance@example.com"},
		SeverityThresholds: SeverityThresholds{
			CriticalPriority: true,
			HighPriority:     true,
			MediumPriority:   true,
			LowPriority:      false,
		},
	}
}

// ComplianceConfigManager manages compliance configuration with thread-safe access.
type ComplianceConfigManager struct {
	mu      sync.RWMutex
	config  *ComplianceConfig
}

// NewComplianceConfigManager creates a new compliance config manager.
func NewComplianceConfigManager(config *ComplianceConfig) *ComplianceConfigManager {
	if config == nil {
		config = DefaultComplianceConfig()
	}
	return &ComplianceConfigManager{
		config: config,
	}
}

// GetConfig returns a copy of current config.
func (m *ComplianceConfigManager) GetConfig() ComplianceConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return *m.config
}

// GetEvidenceRetention returns the retention period for a given category.
func (m *ComplianceConfigManager) GetEvidenceRetention(category EvidenceCategory) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if policy, ok := m.config.EvidenceCategories[category]; ok {
		return policy.RetentionPeriod
	}
	return m.config.EvidenceRetentionPeriod
}

// GetReviewFrequency returns the review frequency for a given category.
func (m *ComplianceConfigManager) GetReviewFrequency(category EvidenceCategory) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if policy, ok := m.config.EvidenceCategories[category]; ok {
		return policy.ReviewFrequency
	}
	return m.config.DefaultReviewFrequency
}

// IsCategoryConfidential returns whether a category is marked as confidential.
func (m *ComplianceConfigManager) IsCategoryConfidential(category EvidenceCategory) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if policy, ok := m.config.EvidenceCategories[category]; ok {
		return policy.Confidential
	}
	return false
}

// UpdateConfig updates the compliance config with validation.
func (m *ComplianceConfigManager) UpdateConfig(config ComplianceConfig, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	m.config = &config
	m.config.LastUpdated = time.Now()
	m.config.UpdatedBy = updatedBy
	return nil
}

// Validate performs validation on compliance config.
func (c *ComplianceConfig) Validate() error {
	if c.ControlMappingPath == "" {
		return fmt.Errorf("control mapping path cannot be empty")
	}
	if c.EvidenceStoragePath == "" {
		return fmt.Errorf("evidence storage path cannot be empty")
	}
	if c.EvidenceRetentionPeriod < 24*time.Hour {
		return fmt.Errorf("evidence retention period must be at least 24 hours")
	}
	if c.ExpiryWarningPeriod < 0 {
		return fmt.Errorf("expiry warning period cannot be negative")
	}
	if c.ReviewWarningPeriod < 0 {
		return fmt.Errorf("review warning period cannot be negative")
	}
	if c.DefaultReviewFrequency != "" {
		switch c.DefaultReviewFrequency {
		case "monthly", "quarterly", "annually", "never":
			// Valid
		default:
			return fmt.Errorf("invalid review frequency: %s", c.DefaultReviewFrequency)
		}
	}
	return nil
}

// Clone creates a deep copy of the compliance config.
func (c *ComplianceConfig) Clone() *ComplianceConfig {
	categories := make(map[EvidenceCategory]EvidenceCategoryPolicy, len(c.EvidenceCategories))
	for k, v := range c.EvidenceCategories {
		categories[k] = v
	}
	recipients := make([]string, len(c.NotificationConfig.AlertRecipients))
	copy(recipients, c.NotificationConfig.AlertRecipients)

	return &ComplianceConfig{
		ControlMappingPath:          c.ControlMappingPath,
		EvidenceStoragePath:         c.EvidenceStoragePath,
		EvidenceRetentionPeriod:     c.EvidenceRetentionPeriod,
		ExpiryWarningPeriod:         c.ExpiryWarningPeriod,
		ReviewWarningPeriod:         c.ReviewWarningPeriod,
		AutomatedEvidenceCollection: c.AutomatedEvidenceCollection,
		AutomatedCollectionInterval: c.AutomatedCollectionInterval,
		DefaultReviewFrequency:      c.DefaultReviewFrequency,
		ComplianceReportInterval:    c.ComplianceReportInterval,
		EvidenceCategories:          categories,
		NotificationConfig: NotificationConfig{
			Enabled:                   c.NotificationConfig.Enabled,
			ExpiryWarnings:            c.NotificationConfig.ExpiryWarnings,
			ReviewReminders:           c.NotificationConfig.ReviewReminders,
			ComplianceReportSummary:   c.NotificationConfig.ComplianceReportSummary,
			AlertRecipients:           recipients,
			SeverityThresholds:        c.NotificationConfig.SeverityThresholds,
		},
		LastUpdated: c.LastUpdated,
		UpdatedBy:   c.UpdatedBy,
	}
}
