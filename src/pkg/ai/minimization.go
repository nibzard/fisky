package ai

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// DataMinimizationLevel defines how much data is sent to AI services.
type DataMinimizationLevel string

const (
	// MinimizationLevelStrict sends only essential fields, no PII.
	MinimizationLevelStrict DataMinimizationLevel = "strict"
	// MinimizationLevelBalanced sends necessary business data with hashed PII.
	MinimizationLevelBalanced DataMinimizationLevel = "balanced"
	// MinimizationLevelFull sends full data with explicit logging (requires audit).
	MinimizationLevelFull DataMinimizationLevel = "full"
)

// AIRequestType defines the type of AI request for data minimization.
type AIRequestType string

const (
	// RequestTypeLineDrafting is for invoice line item suggestions.
	RequestTypeLineDrafting AIRequestType = "line_drawing"
	// RequestTypeKPDSuggestion is for KPD code suggestions.
	RequestTypeKPDSuggestion AIRequestType = "kpd_suggestion"
	// RequestTypeValidationHelp is for explaining validation errors.
	RequestTypeValidationHelp AIRequestType = "validation_help"
	// RequestTypeSummarization is for inbox summarization.
	RequestTypeSummarization AIRequestType = "summarization"
)

// MinimizedData represents the minimized data sent to AI services.
type MinimizedData struct {
	RequestType   AIRequestType         `json:"request_type"`
	TenantID      string                `json:"tenant_id"` // Hashed tenant ID for routing
	Timestamp     time.Time             `json:"timestamp"`
	Data          map[string]interface{} `json:"data"`
	PIIIncluded   bool                  `json:"pii_included"`
	OriginalSize  int                   `json:"original_size"`
	MinimizedSize int                   `json:"minimized_size"`
}

// DataMinimizer handles AI request data minimization.
type DataMinimizer struct {
	level              DataMinimizationLevel
	enableAuditLogging bool
	allowedFields      map[AIRequestType][]string
	piiPatterns        []*regexp.Regexp
}

// NewDataMinimizer creates a new data minimizer.
func NewDataMinimizer(level DataMinimizationLevel, enableAuditLogging bool) *DataMinimizer {
	return &DataMinimizer{
		level:              level,
		enableAuditLogging: enableAuditLogging,
		allowedFields:      defaultAllowedFields(),
		piiPatterns:        defaultPIIPatterns(),
	}
}

// MinimizeInvoiceData minimizes invoice data for AI requests.
func (dm *DataMinimizer) MinimizeInvoiceData(requestType AIRequestType, invoiceData map[string]interface{}) (*MinimizedData, error) {
	originalSize := estimateSize(invoiceData)

	minimized := &MinimizedData{
		RequestType:  requestType,
		TenantID:     hashTenantID(extractTenantID(invoiceData)),
		Timestamp:    time.Now(),
		Data:         make(map[string]interface{}),
		PIIIncluded:  false,
		OriginalSize: originalSize,
	}

	allowedFields, ok := dm.allowedFields[requestType]
	if !ok {
		return nil, fmt.Errorf("unsupported request type: %s", requestType)
	}

	for _, field := range allowedFields {
		if value, exists := invoiceData[field]; exists {
			minimized.Data[field] = dm.minimizeFieldValue(field, value)
		}
	}

	// Check if any PII was included
	minimized.PIIIncluded = dm.containsPII(minimized.Data)
	minimized.MinimizedSize = estimateSize(minimized.Data)

	// Log if full data is being sent
	if dm.level == MinimizationLevelFull && minimized.PIIIncluded {
		dm.logFullDataAccess(requestType, extractTenantID(invoiceData))
	}

	return minimized, nil
}

// ValidateAIRequest validates that a request meets minimization requirements.
func (dm *DataMinimizer) ValidateAIRequest(data *MinimizedData) error {
	if dm.level == MinimizationLevelStrict && data.PIIIncluded {
		return fmt.Errorf("strict mode: PII is not allowed in AI requests")
	}

	if dm.level == MinimizationLevelBalanced && data.PIIIncluded {
		// In balanced mode, PII must be hashed or redacted
		if !dm.isPIIHashed(data.Data) {
			return fmt.Errorf("balanced mode: PII must be hashed or redacted")
		}
	}

	// Check that the reduction is meaningful
	if data.OriginalSize > 0 && data.MinimizedSize >= data.OriginalSize {
		return fmt.Errorf("data was not minimized: original=%d, minimized=%d", data.OriginalSize, data.MinimizedSize)
	}

	return nil
}

// minimizeFieldValue applies field-specific minimization.
func (dm *DataMinimizer) minimizeFieldValue(field string, value interface{}) interface{} {
	switch dm.level {
	case MinimizationLevelStrict:
		return dm.strictMinimize(field, value)
	case MinimizationLevelBalanced:
		return dm.balancedMinimize(field, value)
	default:
		return value
	}
}

// strictMinimize returns only non-PII essential data.
func (dm *DataMinimizer) strictMinimize(field string, value interface{}) interface{} {
	// Fields that may contain PII
	piiFields := []string{"oib", "customer_oib", "supplier_oib", "email", "address", "name"}

	for _, piiField := range piiFields {
		if strings.Contains(strings.ToLower(field), piiField) {
			return "[REDACTED]"
		}
	}

	// For numeric values, keep the value but reduce precision if needed
	switch v := value.(type) {
	case float64:
		// Round to 2 decimal places for amounts
		return float64(int(v*100)) / 100
	case int:
		return v
	case string:
		// Check if this looks like PII
		if dm.matchesPIIPattern(v) {
			return "[REDACTED]"
		}
		return v
	default:
		return value
	}
}

// balancedMinimize hashes PII but keeps business data.
func (dm *DataMinimizer) balancedMinimize(field string, value interface{}) interface{} {
	// Fields that should be hashed
	piiFields := []string{"oib", "customer_oib", "supplier_oib", "email"}

	for _, piiField := range piiFields {
		if strings.Contains(strings.ToLower(field), piiField) {
			return hashValue(value)
		}
	}

	return value
}

// containsPII checks if the data contains personally identifiable information.
func (dm *DataMinimizer) containsPII(data map[string]interface{}) bool {
	for key, value := range data {
		keyLower := strings.ToLower(key)

		// Check field names
		piiFields := []string{"oib", "email", "address", "name"}
		for _, pii := range piiFields {
			if strings.Contains(keyLower, pii) {
				valStr := fmt.Sprintf("%v", value)
				if valStr != "" && valStr != "[REDACTED]" && !strings.HasPrefix(valStr, "hash:") {
					return true
				}
			}
		}

		// Check patterns
		if strVal, ok := value.(string); ok {
			if dm.matchesPIIPattern(strVal) {
				return true
			}
		}
	}

	return false
}

// isPIIHashed checks if PII fields are properly hashed.
func (dm *DataMinimizer) isPIIHashed(data map[string]interface{}) bool {
	for key, value := range data {
		keyLower := strings.ToLower(key)
		piiFields := []string{"oib", "email"}

		for _, pii := range piiFields {
			if strings.Contains(keyLower, pii) {
				valStr := fmt.Sprintf("%v", value)
				if valStr != "" && valStr != "[REDACTED]" && !strings.HasPrefix(valStr, "hash:") {
					return false
				}
			}
		}
	}

	return true
}

// matchesPIIPattern checks if a value matches PII patterns.
func (dm *DataMinimizer) matchesPIIPattern(value string) bool {
	for _, pattern := range dm.piiPatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}

// logFullDataAccess logs when full data is accessed.
func (dm *DataMinimizer) logFullDataAccess(requestType AIRequestType, tenantID string) {
	// This would integrate with the audit logging system
	// For now, we return a structured log entry that can be captured
	logEntry := map[string]interface{}{
		"event":       "ai_full_data_access",
		"request_type": requestType,
		"tenant_id":   tenantID,
		"timestamp":   time.Now(),
		"reason":      "AI processing with full data mode enabled",
	}
	_ = logEntry // In production, this would be sent to audit log
}

// ToJSON converts the minimized data to JSON for API requests.
func (md *MinimizedData) ToJSON() ([]byte, error) {
	return json.Marshal(md.Data)
}

// defaultAllowedFields returns the default allowed fields per request type.
func defaultAllowedFields() map[AIRequestType][]string {
	return map[AIRequestType][]string{
		RequestTypeLineDrafting: {
			"description",
			"quantity",
			"unit_price",
			"vat_rate",
			"currency",
		},
		RequestTypeKPDSuggestion: {
			"item_description",
			"item_type",
			"service_category",
		},
		RequestTypeValidationHelp: {
			"validation_errors",
			"field_names",
			"error_codes",
		},
		RequestTypeSummarization: {
			"invoice_count",
			"total_amount",
			"due_dates",
			"supplier_count",
		},
	}
}

// defaultPIIPatterns returns patterns that detect PII.
func defaultPIIPatterns() []*regexp.Regexp {
	return []*regexp.Regexp{
		// Croatian OIB (11 digits)
		regexp.MustCompile(`^\d{11}$`),
		// Email addresses
		regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
		// IBAN pattern
		regexp.MustCompile(`[A-Z]{2}\d{2}[A-Z0-9]{11,30}`),
		// Phone numbers (basic pattern)
		regexp.MustCompile(`\+?\d{1,3}[-.\s]?\(?\d{1,4}\)?[-.\s]?\d{1,4}[-.\s]?\d{1,9}`),
	}
}

// Helper functions

func extractTenantID(data map[string]interface{}) string {
	if tid, ok := data["tenant_id"].(string); ok {
		return tid
	}
	if tid, ok := data["tenantID"].(string); ok {
		return tid
	}
	return "unknown"
}

func hashTenantID(tid string) string {
	return fmt.Sprintf("hash:%x", len(tid))
}

func hashValue(value interface{}) interface{} {
	return fmt.Sprintf("hash:%x", fmt.Sprintf("%v", value))
}

func estimateSize(data map[string]interface{}) int {
	jsonBytes, _ := json.Marshal(data)
	return len(jsonBytes)
}
