package ai

import (
	"testing"
	"time"
)

func TestNewAIResidencyEnforcer(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeStrict)

	if enforcer == nil {
		t.Fatal("NewAIResidencyEnforcer() returned nil")
	}

	if enforcer.mode != EnforcementModeStrict {
		t.Errorf("mode = %v, want %v", enforcer.mode, EnforcementModeStrict)
	}
}

func TestAIResidencyEnforcer_RegisterProvider(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeStrict)

	tests := []struct {
		name    string
		provider *AIProvider
		wantErr bool
	}{
		{
			name: "valid EU provider",
			provider: &AIProvider{
				Name:      "test-eu",
				Endpoint:  "https://api.test.eu",
				Region:    "eu",
				IsEUBased: true,
			},
			wantErr: false,
		},
		{
			name: "nil provider",
			provider: nil,
			wantErr: true,
		},
		{
			name: "empty name",
			provider: &AIProvider{
				Endpoint: "https://api.test.com",
			},
			wantErr: true,
		},
		{
			name: "invalid endpoint",
			provider: &AIProvider{
				Name:     "test",
				Endpoint: "://invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := enforcer.RegisterProvider(tt.provider)
			if (err != nil) != tt.wantErr {
				t.Errorf("RegisterProvider() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAIResidencyEnforcer_CheckRequest(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeStrict)

	// Register a valid EU provider
	euProvider := &AIProvider{
		Name:      "openai-eu",
		Endpoint:  "https://api.openai.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	if err := enforcer.RegisterProvider(euProvider); err != nil {
		t.Fatalf("Failed to register EU provider: %v", err)
	}

	// Register a non-EU provider
	nonEUProvider := &AIProvider{
		Name:      "openai-us",
		Endpoint:  "https://api.openai.com",
		Region:    "us",
		IsEUBased: false,
	}
	if err := enforcer.RegisterProvider(nonEUProvider); err != nil {
		t.Fatalf("Failed to register non-EU provider: %v", err)
	}

	tests := []struct {
		name        string
		provider    string
		requestType AIRequestType
		tenantID    string
		mode        EnforcementMode
		wantErr     bool
	}{
		{
			name:        "EU provider passes in strict mode",
			provider:    "openai-eu",
			requestType: RequestTypeLineDrafting,
			tenantID:    "tenant-123",
			mode:        EnforcementModeStrict,
			wantErr:     false,
		},
		{
			name:        "non-EU provider blocked in strict mode",
			provider:    "openai-us",
			requestType: RequestTypeLineDrafting,
			tenantID:    "tenant-123",
			mode:        EnforcementModeStrict,
			wantErr:     true,
		},
		{
			name:        "non-EU provider passes in audit mode",
			provider:    "openai-us",
			requestType: RequestTypeLineDrafting,
			tenantID:    "tenant-123",
			mode:        EnforcementModeAudit,
			wantErr:     false,
		},
		{
			name:        "unregistered provider fails",
			provider:    "unknown",
			requestType: RequestTypeLineDrafting,
			tenantID:    "tenant-123",
			mode:        EnforcementModeStrict,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			enforcer.SetMode(tt.mode)
			err := enforcer.CheckRequest(tt.provider, tt.requestType, tt.tenantID)

			if (err != nil) != tt.wantErr {
				t.Errorf("CheckRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAIResidencyEnforcer_DenyProvider(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeStrict)

	provider := &AIProvider{
		Name:      "test",
		Endpoint:  "https://api.test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	if err := enforcer.RegisterProvider(provider); err != nil {
		t.Fatalf("Failed to register provider: %v", err)
	}

	// Should work initially
	err := enforcer.CheckRequest("test", RequestTypeLineDrafting, "tenant-123")
	if err != nil {
		t.Errorf("CheckRequest() should work initially, got: %v", err)
	}

	// Deny the provider
	enforcer.DenyProvider("test", "security policy")

	// Should fail now
	err = enforcer.CheckRequest("test", RequestTypeLineDrafting, "tenant-123")
	if err == nil {
		t.Error("CheckRequest() should fail for denied provider")
	}

	// Allow the provider back
	enforcer.AllowProvider("test")

	// Should work again
	err = enforcer.CheckRequest("test", RequestTypeLineDrafting, "tenant-123")
	if err != nil {
		t.Errorf("CheckRequest() should work after allowing, got: %v", err)
	}
}

func TestAIResidencyEnforcer_GetAuditLog(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeAudit)

	provider := &AIProvider{
		Name:      "test",
		Endpoint:  "https://api.test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	if err := enforcer.RegisterProvider(provider); err != nil {
		t.Fatalf("Failed to register provider: %v", err)
	}

	// Make some requests
	for i := 0; i < 5; i++ {
		_ = enforcer.CheckRequest("test", RequestTypeLineDrafting, "tenant-123")
	}

	// Get all logs
	allLogs := enforcer.GetAuditLog("")
	if len(allLogs) < 5 {
		t.Errorf("GetAuditLog() returned %d entries, want at least 5", len(allLogs))
	}

	// Get logs for specific provider
	providerLogs := enforcer.GetAuditLog("test")
	if len(providerLogs) < 5 {
		t.Errorf("GetAuditLog(test) returned %d entries, want at least 5", len(providerLogs))
	}

	// All entries should be for the test provider
	for _, log := range providerLogs {
		if log.Provider != "test" {
			t.Errorf("Got log for provider %s, want test", log.Provider)
		}
	}
}

func TestAIResidencyEnforcer_GetViolationRate(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeAudit)

	// Register providers
	euProvider := &AIProvider{
		Name:      "eu-provider",
		Endpoint:  "https://api.eu-test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	if err := enforcer.RegisterProvider(euProvider); err != nil {
		t.Fatalf("Failed to register EU provider: %v", err)
	}

	nonEUProvider := &AIProvider{
		Name:      "us-provider",
		Endpoint:  "https://api.us-test.com",
		Region:    "us",
		IsEUBased: false,
	}
	if err := enforcer.RegisterProvider(nonEUProvider); err != nil {
		t.Fatalf("Failed to register US provider: %v", err)
	}

	// Make some requests
	for i := 0; i < 10; i++ {
		_ = enforcer.CheckRequest("eu-provider", RequestTypeLineDrafting, "tenant-123")
		_ = enforcer.CheckRequest("us-provider", RequestTypeLineDrafting, "tenant-123")
	}

	since := time.Now().Add(-time.Hour)
	total, violations, rate := enforcer.GetViolationRate("", since)

	if total < 20 {
		t.Errorf("GetViolationRate() total = %d, want at least 20", total)
	}

	if violations < 10 {
		t.Errorf("GetViolationRate() violations = %d, want at least 10", violations)
	}

	if rate < 0 || rate > 100 {
		t.Errorf("GetViolationRate() rate = %f, want between 0 and 100", rate)
	}
}

func TestAIResidencyEnforcer_IsEURegion(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeStrict)

	tests := []struct {
		region string
		want   bool
	}{
		{"eu", true},
		{"eu-central-1", true},
		{"eu-west-1", true},
		{"europe-north1", true},
		{"europe-west4", true},
		{"us-east-1", false},
		{"us-west-2", false},
		{"ap-southeast-1", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.region, func(t *testing.T) {
			if got := enforcer.isEURegion(tt.region); got != tt.want {
				t.Errorf("isEURegion(%q) = %v, want %v", tt.region, got, tt.want)
			}
		})
	}
}

func TestAIResidencyEnforcer_IsEUHost(t *testing.T) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeStrict)

	tests := []struct {
		host string
		want bool
	}{
		{"api.example.eu", true},
		{"api.example.hr", true},
		{"api.example.de", true},
		{"api.example.fr", true},
		{"api.example.com", false},
		{"api.example.us", false},
		{"api.example.cn", false},
		{"localhost", true}, // Special case
	}

	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			if got := enforcer.isEUHost(tt.host); got != tt.want {
				t.Errorf("isEUHost(%q) = %v, want %v", tt.host, got, tt.want)
			}
		})
	}
}

func TestDefaultEUProviders(t *testing.T) {
	providers := DefaultEUProviders()

	if len(providers) == 0 {
		t.Error("DefaultEUProviders() returned empty list")
	}

	// Check that all providers are marked as EU-based
	for _, provider := range providers {
		if !provider.IsEUBased {
			t.Errorf("Provider %s is not marked as EU-based", provider.Name)
		}
		if provider.Endpoint == "" {
			t.Errorf("Provider %s has no endpoint", provider.Name)
		}
	}
}

func BenchmarkCheckRequest(b *testing.B) {
	enforcer := NewAIResidencyEnforcer(EnforcementModeAudit)

	provider := &AIProvider{
		Name:      "test",
		Endpoint:  "https://api.test.eu",
		Region:    "eu",
		IsEUBased: true,
	}
	enforcer.RegisterProvider(provider)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = enforcer.CheckRequest("test", RequestTypeLineDrafting, "tenant-123")
	}
}
