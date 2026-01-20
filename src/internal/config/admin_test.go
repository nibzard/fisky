package config

import (
	"testing"
	"time"
)

func TestDefaultAdminSettings(t *testing.T) {
	settings := DefaultAdminSettings()

	if settings.Environment != EnvironmentProd {
		t.Errorf("expected environment %s, got %s", EnvironmentProd, settings.Environment)
	}

	if settings.AMSEnvironment != "prod" {
		t.Errorf("expected AMS environment prod, got %s", settings.AMSEnvironment)
	}

	if !settings.FeatureFlags[FeatureAS4] {
		t.Error("expected AS4 feature to be enabled")
	}

	if !settings.FeatureFlags[FeatureFiscalization] {
		t.Error("expected fiscalization feature to be enabled")
	}

	if settings.FeatureFlags[FeatureBankIntegration] {
		t.Error("expected bank integration to be disabled by default")
	}

	if settings.MaintenanceMode {
		t.Error("expected maintenance mode to be disabled by default")
	}

	if !settings.TenantIsolationStrict {
		t.Error("expected tenant isolation to be strict by default")
	}

	if !settings.AuditLoggingEnabled {
		t.Error("expected audit logging to be enabled by default")
	}
}

func TestDemoAdminSettings(t *testing.T) {
	settings := DemoAdminSettings()

	if settings.Environment != EnvironmentDemo {
		t.Errorf("expected environment %s, got %s", EnvironmentDemo, settings.Environment)
	}

	if settings.AMSEnvironment != "demo" {
		t.Errorf("expected AMS environment demo, got %s", settings.AMSEnvironment)
	}

	if !settings.DebugMode {
		t.Error("expected debug mode to be enabled in demo")
	}

	if settings.RateLimitingEnabled {
		t.Error("expected rate limiting to be disabled in demo")
	}

	if settings.FeatureFlags[FeatureAI] {
		t.Error("expected AI feature to be disabled in demo")
	}
}

func TestManagerIsFeatureEnabled(t *testing.T) {
	tests := []struct {
		name     string
		settings *AdminSettings
		feature  FeatureName
		want     bool
	}{
		{
			name:     "AS4 enabled in prod",
			settings: DefaultAdminSettings(),
			feature:  FeatureAS4,
			want:     true,
		},
		{
			name:     "bank integration disabled by default",
			settings: DefaultAdminSettings(),
			feature:  FeatureBankIntegration,
			want:     false,
		},
		{
			name:     "AI disabled in demo",
			settings: DemoAdminSettings(),
			feature:  FeatureAI,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := NewManager(tt.settings)
			if got := mgr.IsFeatureEnabled(tt.feature); got != tt.want {
				t.Errorf("IsFeatureEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManagerEnableFeature(t *testing.T) {
	mgr := NewManager(DemoAdminSettings())

	// Enable AI feature
	err := mgr.EnableFeature(FeatureAI, "test-user")
	if err != nil {
		t.Fatalf("EnableFeature() error = %v", err)
	}

	if !mgr.IsFeatureEnabled(FeatureAI) {
		t.Error("expected AI feature to be enabled")
	}

	settings := mgr.GetSettings()
	if settings.UpdatedBy != "test-user" {
		t.Errorf("expected UpdatedBy to be test-user, got %s", settings.UpdatedBy)
	}
}

func TestManagerDisableFeature(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	// Disable AS4 feature
	err := mgr.DisableFeature(FeatureAS4, "test-user")
	if err != nil {
		t.Fatalf("DisableFeature() error = %v", err)
	}

	if mgr.IsFeatureEnabled(FeatureAS4) {
		t.Error("expected AS4 feature to be disabled")
	}
}

func TestManagerReadOnlyMode(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	// Enable read-only mode
	err := mgr.SetReadOnlyMode(true, "admin")
	if err != nil {
		t.Fatalf("SetReadOnlyMode() error = %v", err)
	}

	if !mgr.IsReadOnly() {
		t.Error("expected read-only mode to be enabled")
	}

	// Try to modify feature while in read-only mode
	err = mgr.EnableFeature(FeatureAI, "test-user")
	if err == nil {
		t.Error("expected error when modifying settings in read-only mode")
	}
}

func TestManagerSetEnvironment(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	// Switch to demo
	err := mgr.SetEnvironment(EnvironmentDemo, "admin")
	if err != nil {
		t.Fatalf("SetEnvironment() error = %v", err)
	}

	if !mgr.IsDemo() {
		t.Error("expected to be in demo environment")
	}

	// AMS environment should auto-switch
	if mgr.GetAMSEnvironmentString() != "demo" {
		t.Errorf("expected AMS environment to be demo, got %s", mgr.GetAMSEnvironmentString())
	}
}

func TestManagerInvalidEnvironment(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	err := mgr.SetEnvironment("invalid", "admin")
	if err == nil {
		t.Error("expected error for invalid environment")
	}
}

func TestManagerMaintenanceMode(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	err := mgr.SetMaintenanceMode(true, "admin")
	if err != nil {
		t.Fatalf("SetMaintenanceMode() error = %v", err)
	}

	if !mgr.InMaintenance() {
		t.Error("expected maintenance mode to be enabled")
	}
}

func TestManagerMaintenanceModeInReadOnly(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	// Enable read-only mode first
	mgr.SetReadOnlyMode(true, "admin")

	// Try to enable maintenance mode - should fail
	err := mgr.SetMaintenanceMode(true, "admin")
	if err == nil {
		t.Error("expected error when enabling maintenance mode in read-only mode")
	}
}

func TestManagerUpdateSettings(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	newSettings := AdminSettings{
		Environment:           EnvironmentDemo,
		FeatureFlags:          demoFeatureFlags(),
		AMSEnvironment:        "demo",
		FiscalizationEndpoint: "https://demo.example.com",
		MaintenanceMode:       false,
		ReadOnlyMode:          false,
		TenantIsolationStrict: true,
		AuditLoggingEnabled:   true,
		DebugMode:             true,
		RateLimitingEnabled:   false,
		LastUpdated:           time.Now(),
		UpdatedBy:             "system",
	}

	err := mgr.UpdateSettings(newSettings, "admin")
	if err != nil {
		t.Fatalf("UpdateSettings() error = %v", err)
	}

	current := mgr.GetSettings()
	if current.Environment != EnvironmentDemo {
		t.Errorf("expected environment %s, got %s", EnvironmentDemo, current.Environment)
	}

	if current.UpdatedBy != "admin" {
		t.Errorf("expected UpdatedBy admin, got %s", current.UpdatedBy)
	}
}

func TestManagerUpdateSettingsReadOnly(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())
	mgr.SetReadOnlyMode(true, "admin")

	newSettings := *DefaultAdminSettings()
	err := mgr.UpdateSettings(newSettings, "admin")
	if err == nil {
		t.Error("expected error when updating settings in read-only mode")
	}
}

func TestManagerUpdateSettingsValidation(t *testing.T) {
	tests := []struct {
		name     string
		settings AdminSettings
		wantErr  bool
	}{
		{
			name: "valid production settings",
			settings: AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             false,
				RateLimitingEnabled:   true,
			},
			wantErr: false,
		},
		{
			name: "production without AS4 - should fail",
			settings: AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          map[FeatureName]bool{FeatureAS4: false, FeatureFiscalization: true},
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             false,
				RateLimitingEnabled:   true,
			},
			wantErr: true,
		},
		{
			name: "production without fiscalization - should fail",
			settings: AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          map[FeatureName]bool{FeatureAS4: true, FeatureFiscalization: false},
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             false,
				RateLimitingEnabled:   true,
			},
			wantErr: true,
		},
		{
			name: "production with debug mode - should fail",
			settings: AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             true,
				RateLimitingEnabled:   true,
			},
			wantErr: true,
		},
		{
			name: "empty fiscalization endpoint - should fail",
			settings: AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             false,
				RateLimitingEnabled:   true,
			},
			wantErr: true,
		},
		{
			name: "invalid environment - should fail",
			settings: AdminSettings{
				Environment:           "invalid",
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             false,
				RateLimitingEnabled:   true,
			},
			wantErr: true,
		},
		{
			name: "invalid AMS environment - should fail",
			settings: AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "invalid",
				FiscalizationEndpoint: "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
				MaintenanceMode:       false,
				ReadOnlyMode:          false,
				TenantIsolationStrict: true,
				AuditLoggingEnabled:   true,
				DebugMode:             false,
				RateLimitingEnabled:   true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mgr := NewManager(DefaultAdminSettings())
			err := mgr.UpdateSettings(tt.settings, "admin")
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateSettings() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetFeatureFlags(t *testing.T) {
	mgr := NewManager(DefaultAdminSettings())

	flags := mgr.GetFeatureFlags()

	expectedFlags := []FeatureName{
		FeatureAS4,
		FeatureFiscalization,
		FeatureAI,
		FeatureBankIntegration,
		FeatureInboundReceiving,
		FeatureMonthlyReporting,
	}

	if len(flags) != len(expectedFlags) {
		t.Fatalf("expected %d flags, got %d", len(expectedFlags), len(flags))
	}

	flagMap := make(map[FeatureName]FeatureFlag)
	for _, f := range flags {
		flagMap[f.Name] = f
	}

	for _, expected := range expectedFlags {
		if _, ok := flagMap[expected]; !ok {
			t.Errorf("expected flag %s not found", expected)
		}
	}
}

func TestAdminSettingsValidate(t *testing.T) {
	tests := []struct {
		name     string
		settings *AdminSettings
		wantErr  bool
	}{
		{
			name:     "valid production settings",
			settings: DefaultAdminSettings(),
			wantErr:  false,
		},
		{
			name:     "valid demo settings",
			settings: DemoAdminSettings(),
			wantErr:  false,
		},
		{
			name: "invalid environment",
			settings: &AdminSettings{
				Environment:           "invalid",
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "https://example.com",
			},
			wantErr: true,
		},
		{
			name: "invalid AMS environment",
			settings: &AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "invalid",
				FiscalizationEndpoint: "https://example.com",
			},
			wantErr: true,
		},
		{
			name: "empty fiscalization endpoint",
			settings: &AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "",
			},
			wantErr: true,
		},
		{
			name: "invalid fiscalization endpoint URL",
			settings: &AdminSettings{
				Environment:           EnvironmentProd,
				FeatureFlags:          defaultFeatureFlags(),
				AMSEnvironment:        "prod",
				FiscalizationEndpoint: "not-a-url",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.settings.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAdminSettingsClone(t *testing.T) {
	original := DefaultAdminSettings()
	clone := original.Clone()

	// Modify clone
	clone.Environment = EnvironmentDemo
	clone.FeatureFlags[FeatureAI] = false

	// Original should be unchanged
	if original.Environment != EnvironmentProd {
		t.Error("original environment was modified")
	}

	if original.FeatureFlags[FeatureAI] != true {
		t.Error("original feature flags were modified")
	}
}

func TestNewManagerForEnv(t *testing.T) {
	t.Run("production", func(t *testing.T) {
		mgr := NewManagerForEnv(EnvironmentProd)
		if !mgr.IsProduction() {
			t.Error("expected production environment")
		}
		if mgr.IsDemo() {
			t.Error("expected not demo environment")
		}
	})

	t.Run("demo", func(t *testing.T) {
		mgr := NewManagerForEnv(EnvironmentDemo)
		if !mgr.IsDemo() {
			t.Error("expected demo environment")
		}
		if mgr.IsProduction() {
			t.Error("expected not production environment")
		}
	})
}

func TestNewManagerNilSettings(t *testing.T) {
	mgr := NewManager(nil)
	if mgr == nil {
		t.Fatal("expected manager to be created")
	}
	if !mgr.IsProduction() {
		t.Error("expected default to be production")
	}
}

func TestManagerGetFiscalizationEndpoint(t *testing.T) {
	prodMgr := NewManager(DefaultAdminSettings())
	demoMgr := NewManager(DemoAdminSettings())

	prodEndpoint := prodMgr.GetFiscalizationEndpoint()
	if prodEndpoint == "" {
		t.Error("expected production endpoint")
	}

	demoEndpoint := demoMgr.GetFiscalizationEndpoint()
	if demoEndpoint == "" {
		t.Error("expected demo endpoint")
	}

	if prodEndpoint == demoEndpoint {
		t.Error("expected different endpoints for prod and demo")
	}
}

func TestManagerGetAuthConfig(t *testing.T) {
	prodMgr := NewManager(DefaultAdminSettings())
	demoMgr := NewManager(DemoAdminSettings())

	prodCfg := prodMgr.GetAuthConfig()
	demoCfg := demoMgr.GetAuthConfig()

	if prodCfg == nil {
		t.Error("expected production config")
	}
	if demoCfg == nil {
		t.Error("expected demo config")
	}

	// Demo should have relaxed settings
	if demoCfg.MaxLoginAttempts <= prodCfg.MaxLoginAttempts {
		t.Error("expected demo to have more relaxed login attempts")
	}
}

func TestManagerGetCertificateConfig(t *testing.T) {
	prodMgr := NewManager(DefaultAdminSettings())
	demoMgr := NewManager(DemoAdminSettings())

	prodCfg := prodMgr.GetCertificateConfig()
	demoCfg := demoMgr.GetCertificateConfig()

	if prodCfg == nil {
		t.Error("expected production config")
	}
	if demoCfg == nil {
		t.Error("expected demo config")
	}

	// Demo should have rotation disabled
	if demoCfg.RotationEnabled {
		t.Error("expected rotation to be disabled in demo")
	}
}
