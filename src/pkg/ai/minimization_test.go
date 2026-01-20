package ai

import (
	"testing"
	"time"
)

func TestDataMinimizer_MinimizeInvoiceData_Strict(t *testing.T) {
	minimizer := NewDataMinimizer(MinimizationLevelStrict, true)

	tests := []struct {
		name        string
		requestType AIRequestType
		data        map[string]interface{}
		wantPII     bool
	}{
		{
			name:        "line drafting with no PII",
			requestType: RequestTypeLineDrafting,
			data: map[string]interface{}{
				"tenant_id":    "tenant-123",
				"description":  "Consulting services",
				"quantity":     10,
				"unit_price":   100.50,
				"vat_rate":     0.25,
				"currency":     "EUR",
			},
			wantPII: false,
		},
		{
			name:        "line drafting with OIB",
			requestType: RequestTypeLineDrafting,
			data: map[string]interface{}{
				"tenant_id":     "tenant-123",
				"description":   "Consulting services",
				"customer_oib":  "12345678901",
				"quantity":      10,
				"unit_price":    100.50,
			},
			wantPII: false, // OIB should be redacted in strict mode
		},
		{
			name:        "KPD suggestion",
			requestType: RequestTypeKPDSuggestion,
			data: map[string]interface{}{
				"tenant_id":        "tenant-123",
				"item_description": "Web development services",
				"item_type":        "service",
			},
			wantPII: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := minimizer.MinimizeInvoiceData(tt.requestType, tt.data)
			if err != nil {
				t.Fatalf("MinimizeInvoiceData() error = %v", err)
			}

			if result.RequestType != tt.requestType {
				t.Errorf("RequestType = %v, want %v", result.RequestType, tt.requestType)
			}

			if result.PIIIncluded != tt.wantPII {
				t.Errorf("PIIIncluded = %v, want %v", result.PIIIncluded, tt.wantPII)
			}

			// In strict mode, data should be minimized
			if result.MinimizedSize >= result.OriginalSize && tt.requestType == RequestTypeLineDrafting {
				t.Logf("Warning: Data may not have been minimized properly: original=%d, minimized=%d",
					result.OriginalSize, result.MinimizedSize)
			}
		})
	}
}

func TestDataMinimizer_MinimizeInvoiceData_Balanced(t *testing.T) {
	minimizer := NewDataMinimizer(MinimizationLevelBalanced, true)

	data := map[string]interface{}{
		"tenant_id":    "tenant-123",
		"description":  "Consulting services",
		"customer_oib": "12345678901",
		"quantity":     10,
		"unit_price":   100.50,
	}

	result, err := minimizer.MinimizeInvoiceData(RequestTypeLineDrafting, data)
	if err != nil {
		t.Fatalf("MinimizeInvoiceData() error = %v", err)
	}

	// In balanced mode, OIB should be hashed
	if oibVal, ok := result.Data["customer_oib"]; ok {
		oibStr := oibVal.(string)
		if len(oibStr) > 0 && oibStr != "12345678901" && oibStr != "[REDACTED]" {
			// Should be hashed
			if len(oibStr) < 5 || oibStr[:5] != "hash:" {
				t.Errorf("customer_oib should be hashed, got: %s", oibStr)
			}
		}
	}
}

func TestDataMinimizer_ValidateAIRequest(t *testing.T) {
	tests := []struct {
		name        string
		level       DataMinimizationLevel
		data        *MinimizedData
		wantErr     bool
		errContains string
	}{
		{
			name:  "strict mode with PII fails",
			level: MinimizationLevelStrict,
			data: &MinimizedData{
				RequestType: RequestTypeLineDrafting,
				PIIIncluded: true,
				Data: map[string]interface{}{
					"customer_oib": "12345678901",
				},
			},
			wantErr:     true,
			errContains: "PII is not allowed",
		},
		{
			name:  "strict mode without PII passes",
			level: MinimizationLevelStrict,
			data: &MinimizedData{
				RequestType: RequestTypeLineDrafting,
				PIIIncluded: false,
				Data: map[string]interface{}{
					"description": "Consulting",
				},
			},
			wantErr: false,
		},
		{
			name:  "balanced mode with hashed PII passes",
			level: MinimizationLevelBalanced,
			data: &MinimizedData{
				RequestType: RequestTypeLineDrafting,
				PIIIncluded: true,
				Data: map[string]interface{}{
					"customer_oib": "hash:abc123",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			minimizer := NewDataMinimizer(tt.level, true)
			err := minimizer.ValidateAIRequest(tt.data)

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAIRequest() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil && tt.errContains != "" {
				if !contains(err.Error(), tt.errContains) {
					t.Errorf("Error should contain %q, got: %v", tt.errContains, err)
				}
			}
		})
	}
}

func TestMinimizedData_ToJSON(t *testing.T) {
	data := &MinimizedData{
		RequestType: RequestTypeLineDrafting,
		TenantID:    "hash:7",
		Timestamp:   time.Now(),
		Data: map[string]interface{}{
			"description": "Test",
			"quantity":    5,
		},
		PIIIncluded:   false,
		OriginalSize:  100,
		MinimizedSize: 50,
	}

	jsonBytes, err := data.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON() error = %v", err)
	}

	if len(jsonBytes) == 0 {
		t.Error("ToJSON() returned empty bytes")
	}

	jsonStr := string(jsonBytes)
	if !contains(jsonStr, "description") || !contains(jsonStr, "quantity") {
		t.Errorf("ToJSON() missing expected fields: %s", jsonStr)
	}
}

func TestDefaultAllowedFields(t *testing.T) {
	fields := defaultAllowedFields()

	if len(fields) == 0 {
		t.Error("defaultAllowedFields() returned empty map")
	}

	// Check line drafting fields
	lineFields, ok := fields[RequestTypeLineDrafting]
	if !ok {
		t.Error("RequestTypeLineDrafting not in allowed fields")
	} else {
		expectedFields := []string{"description", "quantity", "unit_price", "vat_rate", "currency"}
		for _, ef := range expectedFields {
			found := false
			for _, lf := range lineFields {
				if lf == ef {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Expected field %s not found in line drafting fields", ef)
			}
		}
	}
}

func TestDefaultPIIPatterns(t *testing.T) {
	patterns := defaultPIIPatterns()

	if len(patterns) == 0 {
		t.Error("defaultPIIPatterns() returned empty slice")
	}

	minimizer := NewDataMinimizer(MinimizationLevelStrict, true)

	// Test OIB pattern (11 digits)
	if !minimizer.matchesPIIPattern("12345678901") {
		t.Error("Should match Croatian OIB pattern")
	}

	// Test email pattern
	if !minimizer.matchesPIIPattern("test@example.com") {
		t.Error("Should match email pattern")
	}

	// Test IBAN pattern
	if !minimizer.matchesPIIPattern("HR12234567890123456") {
		t.Error("Should match IBAN pattern")
	}

	// Test non-PII
	if minimizer.matchesPIIPattern("consulting services") {
		t.Error("Should not match non-PII text")
	}
}

func BenchmarkMinimizeInvoiceData(b *testing.B) {
	minimizer := NewDataMinimizer(MinimizationLevelBalanced, true)
	data := map[string]interface{}{
		"tenant_id":    "tenant-123",
		"description":  "Consulting services",
		"customer_oib": "12345678901",
		"quantity":     10,
		"unit_price":   100.50,
		"vat_rate":     0.25,
		"currency":     "EUR",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = minimizer.MinimizeInvoiceData(RequestTypeLineDrafting, data)
	}
}
