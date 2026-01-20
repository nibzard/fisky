package ai

import (
	"context"
	"fmt"
	"sync"
	"time"

	apperrors "fisky/src/pkg/errors"
)

// AIServiceConfig holds configuration for AI data protection.
type AIServiceConfig struct {
	MinimizationLevel    DataMinimizationLevel `json:"minimization_level"`
	ResidencyMode        EnforcementMode       `json:"residency_mode"`
	EnableAuditLogging   bool                  `json:"enable_audit_logging"`
	BlockOnViolation     bool                  `json:"block_on_violation"`
	AllowedProviders     []string              `json:"allowed_providers"`
	DefaultProvider      string                `json:"default_provider"`
}

// DefaultAIConfig returns default AI service configuration.
func DefaultAIConfig() *AIServiceConfig {
	return &AIServiceConfig{
		MinimizationLevel:  MinimizationLevelBalanced,
		ResidencyMode:      EnforcementModeAudit,
		EnableAuditLogging: true,
		BlockOnViolation:   false,
		AllowedProviders:   []string{},
		DefaultProvider:    "",
	}
}

// StrictAIConfig returns strict AI service configuration (production).
func StrictAIConfig() *AIServiceConfig {
	return &AIServiceConfig{
		MinimizationLevel:  MinimizationLevelStrict,
		ResidencyMode:      EnforcementModeStrict,
		EnableAuditLogging: true,
		BlockOnViolation:   true,
		AllowedProviders:   []string{"mistral-eu", "openai-eu"},
		DefaultProvider:    "mistral-eu",
	}
}

// DemoAIConfig returns demo AI service configuration.
func DemoAIConfig() *AIServiceConfig {
	return &AIServiceConfig{
		MinimizationLevel:  MinimizationLevelBalanced,
		ResidencyMode:      EnforcementModeDisabled,
		EnableAuditLogging: true,
		BlockOnViolation:   false,
		AllowedProviders:   []string{},
		DefaultProvider:    "",
	}
}

// AIRequest represents an AI request with full audit trail.
type AIRequest struct {
	ID              string                 `json:"id"`
	RequestType     AIRequestType          `json:"request_type"`
	Provider        string                 `json:"provider"`
	TenantID        string                 `json:"tenant_id"`
	UserID          string                 `json:"user_id,omitempty"`
	OriginalData    map[string]interface{} `json:"original_data"`
	MinimizedData   *MinimizedData         `json:"minimized_data"`
	ResidencyCheck  *AIResidencyEvent      `json:"residency_check"`
	Timestamp       time.Time              `json:"timestamp"`
	ResponseTime    time.Duration          `json:"response_time,omitempty"`
	Error           string                 `json:"error,omitempty"`
}

// AIDataService manages AI data protection combining minimization and residency.
type AIDataService struct {
	mu                sync.RWMutex
	config            *AIServiceConfig
	minimizer         *DataMinimizer
	residencyEnforcer *AIResidencyEnforcer
	requestHistory    []AIRequest
	maxHistorySize    int
}

// NewAIDataService creates a new AI data service.
func NewAIDataService(config *AIServiceConfig) *AIDataService {
	if config == nil {
		config = DefaultAIConfig()
	}

	return &AIDataService{
		config:            config,
		minimizer:         NewDataMinimizer(config.MinimizationLevel, config.EnableAuditLogging),
		residencyEnforcer: NewAIResidencyEnforcer(config.ResidencyMode),
		requestHistory:    make([]AIRequest, 0),
		maxHistorySize:    1000,
	}
}

// RegisterProvider registers an AI provider.
func (s *AIDataService) RegisterProvider(provider *AIProvider) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.residencyEnforcer.RegisterProvider(provider)
}

// PrepareRequest prepares an AI request with minimization and residency checks.
func (s *AIDataService) PrepareRequest(ctx context.Context, requestType AIRequestType, provider string, tenantID, userID string, data map[string]interface{}) (*AIRequest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	reqID := generateRequestID()

	// Step 1: Minimize data
	minimized, err := s.minimizer.MinimizeInvoiceData(requestType, data)
	if err != nil {
		return nil, fmt.Errorf("data minimization failed: %w", err)
	}

	// Step 2: Validate minimization
	if err := s.minimizer.ValidateAIRequest(minimized); err != nil {
		if s.config.BlockOnViolation {
			return nil, fmt.Errorf("minimization validation failed: %w", err)
		}
		// Log violation but continue in audit mode
	}

	// Step 3: Check residency
	if err := s.residencyEnforcer.CheckRequest(provider, requestType, tenantID); err != nil {
		return nil, fmt.Errorf("AI residency check failed: %w", err)
	}

	// Create the request record
	req := &AIRequest{
		ID:            reqID,
		RequestType:   requestType,
		Provider:      provider,
		TenantID:      tenantID,
		UserID:        userID,
		OriginalData:  s.sanitizeOriginalData(data),
		MinimizedData: minimized,
		Timestamp:     time.Now(),
	}

	// Store in history
	s.requestHistory = append(s.requestHistory, *req)
	if len(s.requestHistory) > s.maxHistorySize {
		s.requestHistory = s.requestHistory[1:]
	}

	return req, nil
}

// GetRequestHistory returns the request history for a tenant.
func (s *AIDataService) GetRequestHistory(tenantID string, limit int) []AIRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 100
	}

	var filtered []AIRequest
	for i := len(s.requestHistory) - 1; i >= 0 && len(filtered) < limit; i-- {
		if tenantID == "" || s.requestHistory[i].TenantID == tenantID {
			filtered = append(filtered, s.requestHistory[i])
		}
	}

	return filtered
}

// GetResidencyAuditLog returns the residency audit log.
func (s *AIDataService) GetResidencyAuditLog(provider string) []AIResidencyEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.residencyEnforcer.GetAuditLog(provider)
}

// GetViolationRate returns the violation rate for a provider.
func (s *AIDataService) GetViolationRate(provider string, since time.Time) (int, int, float64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.residencyEnforcer.GetViolationRate(provider, since)
}

// GetResidencyStats returns residency statistics.
func (s *AIDataService) GetResidencyStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	since := time.Now().AddDate(0, 0, -30) // Last 30 days

	total, violations, rate := s.residencyEnforcer.GetViolationRate("", since)

	return map[string]interface{}{
		"total_requests":       total,
		"violations":           violations,
		"violation_rate_pct":   rate,
		"enforcement_mode":     s.config.ResidencyMode,
		"minimization_level":   s.config.MinimizationLevel,
		"audit_log_entries":    len(s.residencyEnforcer.GetAuditLog("")),
		"request_history_size": len(s.requestHistory),
	}
}

// SetConfig updates the service configuration.
func (s *AIDataService) SetConfig(config *AIServiceConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := config.Validate(); err != nil {
		return err
	}

	s.config = config
	s.minimizer = NewDataMinimizer(config.MinimizationLevel, config.EnableAuditLogging)
	s.residencyEnforcer.SetMode(config.ResidencyMode)

	return nil
}

// Validate validates the AI service configuration.
func (c *AIServiceConfig) Validate() error {
	switch c.MinimizationLevel {
	case MinimizationLevelStrict, MinimizationLevelBalanced, MinimizationLevelFull:
		// Valid
	default:
		return fmt.Errorf("invalid minimization level: %s", c.MinimizationLevel)
	}

	switch c.ResidencyMode {
	case EnforcementModeDisabled, EnforcementModeAudit, EnforcementModeStrict:
		// Valid
	default:
		return fmt.Errorf("invalid residency mode: %s", c.ResidencyMode)
	}

	return nil
}

// sanitizeOriginalData removes sensitive data from the original data for audit logging.
func (s *AIDataService) sanitizeOriginalData(data map[string]interface{}) map[string]interface{} {
	sanitized := make(map[string]interface{})

	sensitiveFields := []string{"oib", "customer_oib", "supplier_oib", "email", "iban", "bank_account"}

	for key, value := range data {
		isSensitive := false
		keyLower := toLower(key)

		for _, sensitive := range sensitiveFields {
			if contains(keyLower, sensitive) {
				isSensitive = true
				sanitized[key] = "[REDACTED]"
				break
			}
		}

		if !isSensitive {
			sanitized[key] = value
		}
	}

	return sanitized
}

func generateRequestID() string {
	return fmt.Sprintf("req-%d", time.Now().UnixNano())
}

func toLower(s string) string {
	// Simple implementation to avoid import
	result := []rune(s)
	for i := range result {
		if result[i] >= 'A' && result[i] <= 'Z' {
			result[i] = result[i] + ('a' - 'A')
		}
	}
	return string(result)
}

func contains(s, substr string) bool {
	return indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
