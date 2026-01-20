package ai

import (
	"context"
	"testing"
	"time"
)

func TestNewAIDataService(t *testing.T) {
	service := NewAIDataService(DefaultAIConfig())

	if service == nil {
		t.Fatal("NewAIDataService() returned nil")
	}

	if service.config == nil {
		t.Error("config is nil")
	}

	if service.minimizer == nil {
		t.Error("minimizer is nil")
	}

	if service.residencyEnforcer == nil {
		t.Error("residencyEnforcer is nil")
	}
}

func TestAIDataService_RegisterProvider(t *testing.T) {
	service := NewAIDataService(DefaultAIConfig())

	provider := &AIProvider{
		Name:      "test-eu",
		Endpoint:  "https://api.test.eu",
		Region:    "eu",
		IsEUBased: true,
	}

	err := service.RegisterProvider(provider)
	if err != nil {
		t.Errorf("RegisterProvider() error = %v", err)
	}

	// Try registering invalid provider
	err = service.RegisterProvider(nil)
	if err == nil {
		t.Error("RegisterProvider(nil) should return error")
	}
}

func TestAIDataService_PrepareRequest(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())

	// Register a provider
	provider := &AIProvider{
		Name:      "mistral-eu",
		Endpoint:  "https://api.mistral.ai",
		Region:    "europe-west1",
		IsEUBased: true,
	}
	if err := service.RegisterProvider(provider); err != nil {
		t.Fatalf("Failed to register provider: %v", err)
	}

	data := map[string]interface{}{
		"tenant_id":    "tenant-123",
		"description":  "Consulting services",
		"customer_oib": "12345678901",
		"quantity":     10,
		"unit_price":   100.50,
	}

	req, err := service.PrepareRequest(
		context.Background(),
		RequestTypeLineDrafting,
		"mistral-eu",
		"tenant-123",
		"user-456",
		data,
	)

	if err != nil {
		t.Fatalf("PrepareRequest() error = %v", err)
	}

	if req.ID == "" {
		t.Error("Request ID is empty")
	}

	if req.Provider != "mistral-eu" {
		t.Errorf("Provider = %s, want mistral-eu", req.Provider)
	}

	if req.TenantID != "tenant-123" {
		t.Errorf("TenantID = %s, want tenant-123", req.TenantID)
	}

	if req.MinimizedData == nil {
		t.Error("MinimizedData is nil")
	}

	if req.Timestamp.IsZero() {
		t.Error("Timestamp is zero")
	}

	// Original data should be sanitized
	if oib, ok := req.OriginalData["customer_oib"]; ok {
		if oib != "[REDACTED]" {
			t.Errorf("Original OIB should be redacted, got: %v", oib)
		}
	}
}

func TestAIDataService_PrepareRequest_NonEUProvider(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())

	// Register a non-EU provider
	provider := &AIProvider{
		Name:      "openai-us",
		Endpoint:  "https://api.openai.com",
		Region:    "us",
		IsEUBased: false,
	}
	if err := service.RegisterProvider(provider); err != nil {
		t.Fatalf("Failed to register provider: %v", err)
	}

	data := map[string]interface{}{
		"tenant_id":   "tenant-123",
		"description": "Test",
	}

	_, err := service.PrepareRequest(
		context.Background(),
		RequestTypeLineDrafting,
		"openai-us",
		"tenant-123",
		"user-456",
		data,
	)

	if err == nil {
		t.Error("PrepareRequest() with non-EU provider should fail in strict mode")
	}
}

func TestAIDataService_PrepareRequest_UnregisteredProvider(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())

	data := map[string]interface{}{
		"tenant_id":   "tenant-123",
		"description": "Test",
	}

	_, err := service.PrepareRequest(
		context.Background(),
		RequestTypeLineDrafting,
		"unknown-provider",
		"tenant-123",
		"user-456",
		data,
	)

	if err == nil {
		t.Error("PrepareRequest() with unregistered provider should fail")
	}
}

func TestAIDataService_GetRequestHistory(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())

	// Register a provider
	provider := &AIProvider{
		Name:      "test",
		Endpoint:  "https://api.test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	if err := service.RegisterProvider(provider); err != nil {
		t.Fatalf("Failed to register provider: %v", err)
	}

	// Create some requests
	for i := 0; i < 5; i++ {
		data := map[string]interface{}{
			"tenant_id":   "tenant-123",
			"description": "Test",
		}
		_, _ = service.PrepareRequest(
			context.Background(),
			RequestTypeLineDrafting,
			"test",
			"tenant-123",
			"user-456",
			data,
		)
	}

	// Get all history
	history := service.GetRequestHistory("", 0)
	if len(history) < 5 {
		t.Errorf("GetRequestHistory() returned %d entries, want at least 5", len(history))
	}

	// Get history for specific tenant
	tenantHistory := service.GetRequestHistory("tenant-123", 10)
	if len(tenantHistory) < 5 {
		t.Errorf("GetRequestHistory(tenant-123) returned %d entries, want at least 5", len(tenantHistory))
	}

	// All entries should be for the correct tenant
	for _, req := range tenantHistory {
		if req.TenantID != "tenant-123" {
			t.Errorf("Got request for tenant %s, want tenant-123", req.TenantID)
		}
	}

	// Test limit
	limitedHistory := service.GetRequestHistory("", 3)
	if len(limitedHistory) > 3 {
		t.Errorf("GetRequestHistory(limit=3) returned %d entries, want at most 3", len(limitedHistory))
	}
}

func TestAIDataService_GetResidencyStats(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())

	// Register providers
	euProvider := &AIProvider{
		Name:      "eu-test",
		Endpoint:  "https://api.eu-test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	if err := service.RegisterProvider(euProvider); err != nil {
		t.Fatalf("Failed to register EU provider: %v", err)
	}

	nonEUProvider := &AIProvider{
		Name:      "us-test",
		Endpoint:  "https://api.us-test.com",
		Region:    "us",
		IsEUBased: false,
	}
	if err := service.RegisterProvider(nonEUProvider); err != nil {
		t.Fatalf("Failed to register US provider: %v", err)
	}

	// Create some requests
	for i := 0; i < 10; i++ {
		data := map[string]interface{}{
			"tenant_id":   "tenant-123",
			"description": "Test",
		}

		// Alternate between providers
		providerName := "eu-test"
		if i%2 == 0 {
			providerName = "us-test" // Will fail in strict mode, but will be logged
		}

		_ = service.PrepareRequest(
			context.Background(),
			RequestTypeLineDrafting,
			providerName,
			"tenant-123",
			"user-456",
			data,
		)
	}

	stats := service.GetResidencyStats()

	// Check stats structure
	if _, ok := stats["total_requests"]; !ok {
		t.Error("Stats missing total_requests")
	}
	if _, ok := stats["violations"]; !ok {
		t.Error("Stats missing violations")
	}
	if _, ok := stats["violation_rate_pct"]; !ok {
		t.Error("Stats missing violation_rate_pct")
	}
	if _, ok := stats["enforcement_mode"]; !ok {
		t.Error("Stats missing enforcement_mode")
	}
	if _, ok := stats["minimization_level"]; !ok {
		t.Error("Stats missing minimization_level")
	}
}

func TestAIDataService_SetConfig(t *testing.T) {
	service := NewAIDataService(DefaultAIConfig())

	// Update to strict config
	err := service.SetConfig(StrictAIConfig())
	if err != nil {
		t.Errorf("SetConfig() error = %v", err)
	}

	if service.config.MinimizationLevel != MinimizationLevelStrict {
		t.Errorf("MinimizationLevel = %s, want %s", service.config.MinimizationLevel, MinimizationLevelStrict)
	}

	if service.config.ResidencyMode != EnforcementModeStrict {
		t.Errorf("ResidencyMode = %s, want %s", service.config.ResidencyMode, EnforcementModeStrict)
	}
}

func TestAIServiceConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *AIServiceConfig
		wantErr bool
	}{
		{
			name: "default config is valid",
			config: DefaultAIConfig(),
			wantErr: false,
		},
		{
			name: "strict config is valid",
			config: StrictAIConfig(),
			wantErr: false,
		},
		{
			name: "demo config is valid",
			config: DemoAIConfig(),
			wantErr: false,
		},
		{
			name: "invalid minimization level",
			config: &AIServiceConfig{
				MinimizationLevel: "invalid",
				ResidencyMode:     EnforcementModeStrict,
			},
			wantErr: true,
		},
		{
			name: "invalid residency mode",
			config: &AIServiceConfig{
				MinimizationLevel: MinimizationLevelStrict,
				ResidencyMode:     "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultAIConfig(t *testing.T) {
	config := DefaultAIConfig()

	if config.MinimizationLevel != MinimizationLevelBalanced {
		t.Errorf("MinimizationLevel = %s, want %s", config.MinimizationLevel, MinimizationLevelBalanced)
	}

	if config.ResidencyMode != EnforcementModeAudit {
		t.Errorf("ResidencyMode = %s, want %s", config.ResidencyMode, EnforcementModeAudit)
	}

	if !config.EnableAuditLogging {
		t.Error("EnableAuditLogging should be true")
	}
}

func TestStrictAIConfig(t *testing.T) {
	config := StrictAIConfig()

	if config.MinimizationLevel != MinimizationLevelStrict {
		t.Errorf("MinimizationLevel = %s, want %s", config.MinimizationLevel, MinimizationLevelStrict)
	}

	if config.ResidencyMode != EnforcementModeStrict {
		t.Errorf("ResidencyMode = %s, want %s", config.ResidencyMode, EnforcementModeStrict)
	}

	if !config.BlockOnViolation {
		t.Error("BlockOnViolation should be true")
	}

	if len(config.AllowedProviders) == 0 {
		t.Error("AllowedProviders should not be empty")
	}
}

func TestDemoAIConfig(t *testing.T) {
	config := DemoAIConfig()

	if config.MinimizationLevel != MinimizationLevelBalanced {
		t.Errorf("MinimizationLevel = %s, want %s", config.MinimizationLevel, MinimizationLevelBalanced)
	}

	if config.ResidencyMode != EnforcementModeDisabled {
		t.Errorf("ResidencyMode = %s, want %s", config.ResidencyMode, EnforcementModeDisabled)
	}

	if config.BlockOnViolation {
		t.Error("BlockOnViolation should be false in demo mode")
	}
}

func BenchmarkPrepareRequest(b *testing.B) {
	service := NewAIDataService(StrictAIConfig())

	provider := &AIProvider{
		Name:      "test",
		Endpoint:  "https://api.test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	service.RegisterProvider(provider)

	data := map[string]interface{}{
		"tenant_id":    "tenant-123",
		"description":  "Consulting services",
		"customer_oib": "12345678901",
		"quantity":     10,
		"unit_price":   100.50,
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.PrepareRequest(ctx, RequestTypeLineDrafting, "test", "tenant-123", "user-456", data)
	}
}
