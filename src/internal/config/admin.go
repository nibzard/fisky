package config

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// Environment represents the application environment
type Environment string

const (
	// EnvironmentDemo is the demo/testing environment
	EnvironmentDemo Environment = "demo"
	// EnvironmentProd is the production environment
	EnvironmentProd Environment = "prod"
)

// FeatureName represents a named feature flag
type FeatureName string

const (
	// FeatureAS4 enables AS4 eRačun exchange
	FeatureAS4 FeatureName = "as4"
	// FeatureFiscalization enables fiscalization operations
	FeatureFiscalization FeatureName = "fiscalization"
	// FeatureAI enables AI-assisted features
	FeatureAI FeatureName = "ai"
	// FeatureBankIntegration enables bank connectivity
	FeatureBankIntegration FeatureName = "bank_integration"
	// FeatureInboundReceiving enables inbound invoice receiving
	FeatureInboundReceiving FeatureName = "inbound_receiving"
	// FeatureMonthlyReporting enables monthly eIzvjestavanje reporting
	FeatureMonthlyReporting FeatureName = "monthly_reporting"
)

// FeatureFlag represents a feature that can be toggled on/off
type FeatureFlag struct {
	Name        FeatureName `json:"name"`
	Enabled     bool        `json:"enabled"`
	Description string      `json:"description"`
}

// AdminSettings contains administrative configuration for the application
type AdminSettings struct {
	// Environment is the current environment (demo or prod)
	Environment Environment `json:"environment"`

	// FeatureFlags control which features are enabled
	FeatureFlags map[FeatureName]bool `json:"feature_flags"`

	// AMSEnvironment determines which AMS to use for lookups
	AMSEnvironment string `json:"ams_environment"` // "demo" or "prod"

	// FiscalizationEndpoint is the fiscalization web service endpoint
	FiscalizationEndpoint string `json:"fiscalization_endpoint"`

	// MaintenanceMode when true, disables non-admin operations
	MaintenanceMode bool `json:"maintenance_mode"`

	// ReadOnlyMode when true, disables all write operations
	ReadOnlyMode bool `json:"read_only_mode"`

	// TenantIsolationStrict when true, enforces strict tenant isolation checks
	TenantIsolationStrict bool `json:"tenant_isolation_strict"`

	// AuditLoggingEnabled enables audit logging for all operations
	AuditLoggingEnabled bool `json:"audit_logging_enabled"`

	// DebugMode enables verbose logging and debug endpoints
	DebugMode bool `json:"debug_mode"`

	// RateLimitingEnabled enables API rate limiting
	RateLimitingEnabled bool `json:"rate_limiting_enabled"`

	// LastUpdated tracks when settings were last modified
	LastUpdated time.Time `json:"last_updated"`

	// UpdatedBy tracks who last modified the settings
	UpdatedBy string `json:"updated_by"`
}

// DefaultAdminSettings returns the default admin settings for production
func DefaultAdminSettings() *AdminSettings {
	return &AdminSettings{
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
		LastUpdated:           time.Now(),
		UpdatedBy:             "system",
	}
}

// DemoAdminSettings returns admin settings configured for demo environment
func DemoAdminSettings() *AdminSettings {
	settings := DefaultAdminSettings()
	settings.Environment = EnvironmentDemo
	settings.AMSEnvironment = "demo"
	settings.FiscalizationEndpoint = "https://demo.fiskalizacija.porezna-uprava.hr/fiskalizacijaService"
	settings.TenantIsolationStrict = true
	settings.AuditLoggingEnabled = true
	settings.DebugMode = true
	settings.RateLimitingEnabled = false // Relaxed for demo
	settings.FeatureFlags = demoFeatureFlags()
	settings.LastUpdated = time.Now()
	return settings
}

// defaultFeatureFlags returns all features enabled for production
func defaultFeatureFlags() map[FeatureName]bool {
	return map[FeatureName]bool{
		FeatureAS4:               true,
		FeatureFiscalization:     true,
		FeatureAI:                true,
		FeatureBankIntegration:   false, // Phase 2 feature
		FeatureInboundReceiving:  true,
		FeatureMonthlyReporting:  true,
	}
}

// demoFeatureFlags returns feature flags for demo environment
func demoFeatureFlags() map[FeatureName]bool {
	return map[FeatureName]bool{
		FeatureAS4:               true,
		FeatureFiscalization:     true,
		FeatureAI:                false, // AI disabled in demo by default
		FeatureBankIntegration:   false,
		FeatureInboundReceiving:  true,
		FeatureMonthlyReporting:  true,
	}
}

// Manager manages admin settings with thread-safe access
type Manager struct {
	mu       sync.RWMutex
	settings *AdminSettings
}

// NewManager creates a new admin settings manager
func NewManager(settings *AdminSettings) *Manager {
	if settings == nil {
		settings = DefaultAdminSettings()
	}
	return &Manager{
		settings: settings,
	}
}

// NewManagerForEnv creates a new manager configured for the specified environment
func NewManagerForEnv(env Environment) *Manager {
	var settings *AdminSettings
	switch env {
	case EnvironmentDemo:
		settings = DemoAdminSettings()
	default:
		settings = DefaultAdminSettings()
	}
	return NewManager(settings)
}

// GetSettings returns a copy of current settings
func (m *Manager) GetSettings() AdminSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return *m.settings
}

// IsFeatureEnabled checks if a feature is enabled
func (m *Manager) IsFeatureEnabled(feature FeatureName) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	enabled, ok := m.settings.FeatureFlags[feature]
	return ok && enabled
}

// EnableFeature enables a feature
func (m *Manager) EnableFeature(feature FeatureName, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.settings.ReadOnlyMode {
		return fmt.Errorf("cannot modify settings: read-only mode is enabled")
	}

	m.settings.FeatureFlags[feature] = true
	m.settings.LastUpdated = time.Now()
	m.settings.UpdatedBy = updatedBy
	return nil
}

// DisableFeature disables a feature
func (m *Manager) DisableFeature(feature FeatureName, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.settings.ReadOnlyMode {
		return fmt.Errorf("cannot modify settings: read-only mode is enabled")
	}

	m.settings.FeatureFlags[feature] = false
	m.settings.LastUpdated = time.Now()
	m.settings.UpdatedBy = updatedBy
	return nil
}

// SetEnvironment changes the application environment
func (m *Manager) SetEnvironment(env Environment, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.settings.ReadOnlyMode {
		return fmt.Errorf("cannot modify settings: read-only mode is enabled")
	}

	if env != EnvironmentDemo && env != EnvironmentProd {
		return fmt.Errorf("invalid environment: %s", env)
	}

	m.settings.Environment = env
	// Auto-switch AMS environment to match
	m.settings.AMSEnvironment = string(env)
	m.settings.LastUpdated = time.Now()
	m.settings.UpdatedBy = updatedBy
	return nil
}

// SetMaintenanceMode enables or disables maintenance mode
func (m *Manager) SetMaintenanceMode(enabled bool, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.settings.ReadOnlyMode && enabled {
		return fmt.Errorf("cannot enable maintenance mode: read-only mode is enabled")
	}

	m.settings.MaintenanceMode = enabled
	m.settings.LastUpdated = time.Now()
	m.settings.UpdatedBy = updatedBy
	return nil
}

// SetReadOnlyMode enables or disables read-only mode
func (m *Manager) SetReadOnlyMode(enabled bool, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.settings.ReadOnlyMode = enabled
	m.settings.LastUpdated = time.Now()
	m.settings.UpdatedBy = updatedBy
	return nil
}

// UpdateSettings updates all settings with validation
func (m *Manager) UpdateSettings(settings AdminSettings, updatedBy string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.settings.ReadOnlyMode {
		return fmt.Errorf("cannot modify settings: read-only mode is enabled")
	}

	// Validate environment
	if settings.Environment != EnvironmentDemo && settings.Environment != EnvironmentProd {
		return fmt.Errorf("invalid environment: %s", settings.Environment)
	}

	// Validate AMS environment
	if settings.AMSEnvironment != "demo" && settings.AMSEnvironment != "prod" {
		return fmt.Errorf("invalid AMS environment: %s", settings.AMSEnvironment)
	}

	// Validate fiscalization endpoint
	if settings.FiscalizationEndpoint == "" {
		return fmt.Errorf("fiscalization endpoint cannot be empty")
	}

	// Ensure required features for production
	if settings.Environment == EnvironmentProd {
		if !settings.FeatureFlags[FeatureAS4] {
			return fmt.Errorf("AS4 feature must be enabled in production")
		}
		if !settings.FeatureFlags[FeatureFiscalization] {
			return fmt.Errorf("fiscalization feature must be enabled in production")
		}
		if settings.DebugMode {
			return fmt.Errorf("debug mode should not be enabled in production")
		}
	}

	// Apply updates
	m.settings = &settings
	m.settings.LastUpdated = time.Now()
	m.settings.UpdatedBy = updatedBy
	return nil
}

// GetFeatureFlags returns all feature flags with descriptions
func (m *Manager) GetFeatureFlags() []FeatureFlag {
	m.mu.RLock()
	defer m.mu.RUnlock()

	flags := []FeatureFlag{
		{Name: FeatureAS4, Enabled: m.settings.FeatureFlags[FeatureAS4], Description: "AS4 eRačun exchange"},
		{Name: FeatureFiscalization, Enabled: m.settings.FeatureFlags[FeatureFiscalization], Description: "Fiscalization operations"},
		{Name: FeatureAI, Enabled: m.settings.FeatureFlags[FeatureAI], Description: "AI-assisted features"},
		{Name: FeatureBankIntegration, Enabled: m.settings.FeatureFlags[FeatureBankIntegration], Description: "Bank connectivity (Phase 2)"},
		{Name: FeatureInboundReceiving, Enabled: m.settings.FeatureFlags[FeatureInboundReceiving], Description: "Inbound invoice receiving"},
		{Name: FeatureMonthlyReporting, Enabled: m.settings.FeatureFlags[FeatureMonthlyReporting], Description: "Monthly eIzvještavanje reporting"},
	}
	return flags
}

// IsDemo returns true if running in demo environment
func (m *Manager) IsDemo() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Environment == EnvironmentDemo
}

// IsProduction returns true if running in production environment
func (m *Manager) IsProduction() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.Environment == EnvironmentProd
}

// InMaintenance returns true if maintenance mode is enabled
func (m *Manager) InMaintenance() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.MaintenanceMode
}

// IsReadOnly returns true if read-only mode is enabled
func (m *Manager) IsReadOnly() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.ReadOnlyMode
}

// GetAMSEnvironmentString returns the AMS environment string ("demo" or "prod")
func (m *Manager) GetAMSEnvironmentString() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.settings.AMSEnvironment == "" {
		return "prod"
	}
	return m.settings.AMSEnvironment
}

// IsAMSEnvironmentDemo returns true if AMS environment is demo
func (m *Manager) IsAMSEnvironmentDemo() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.AMSEnvironment == "demo"
}

// GetFiscalizationEndpoint returns the fiscalization web service endpoint
func (m *Manager) GetFiscalizationEndpoint() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings.FiscalizationEndpoint
}

// GetAuthConfig returns auth config for current environment
func (m *Manager) GetAuthConfig() *AuthConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.settings.Environment == EnvironmentDemo {
		return DemoAuthConfig()
	}
	return DefaultAuthConfig()
}

// GetCertificateConfig returns certificate config for current environment
func (m *Manager) GetCertificateConfig() *CertificateConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.settings.Environment == EnvironmentDemo {
		return DemoCertificateConfig()
	}
	return DefaultCertificateConfig()
}

// Validate performs validation on settings and returns any errors
func (s *AdminSettings) Validate() error {
	if s.Environment != EnvironmentDemo && s.Environment != EnvironmentProd {
		return fmt.Errorf("invalid environment: %s", s.Environment)
	}

	if s.AMSEnvironment != "demo" && s.AMSEnvironment != "prod" {
		return fmt.Errorf("invalid AMS environment: %s", s.AMSEnvironment)
	}

	if s.FiscalizationEndpoint == "" {
		return fmt.Errorf("fiscalization endpoint cannot be empty")
	}

	if !strings.HasPrefix(s.FiscalizationEndpoint, "http://") &&
		!strings.HasPrefix(s.FiscalizationEndpoint, "https://") {
		return fmt.Errorf("fiscalization endpoint must be a valid URL")
	}

	// Production safeguards
	if s.Environment == EnvironmentProd {
		if !s.FeatureFlags[FeatureAS4] {
			return fmt.Errorf("AS4 feature must be enabled in production")
		}
		if !s.FeatureFlags[FeatureFiscalization] {
			return fmt.Errorf("fiscalization feature must be enabled in production")
		}
		if s.DebugMode {
			return fmt.Errorf("debug mode should not be enabled in production")
		}
	}

	return nil
}

// Clone creates a deep copy of the settings
func (s *AdminSettings) Clone() *AdminSettings {
	flags := make(map[FeatureName]bool, len(s.FeatureFlags))
	for k, v := range s.FeatureFlags {
		flags[k] = v
	}
	return &AdminSettings{
		Environment:           s.Environment,
		FeatureFlags:          flags,
		AMSEnvironment:        s.AMSEnvironment,
		FiscalizationEndpoint: s.FiscalizationEndpoint,
		MaintenanceMode:       s.MaintenanceMode,
		ReadOnlyMode:          s.ReadOnlyMode,
		TenantIsolationStrict: s.TenantIsolationStrict,
		AuditLoggingEnabled:   s.AuditLoggingEnabled,
		DebugMode:             s.DebugMode,
		RateLimitingEnabled:   s.RateLimitingEnabled,
		LastUpdated:           s.LastUpdated,
		UpdatedBy:             s.UpdatedBy,
	}
}
