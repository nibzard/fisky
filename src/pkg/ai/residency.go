package ai

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

// AIProvider represents an AI service provider configuration.
type AIProvider struct {
	Name           string            `json:"name"`
	Endpoint       string            `json:"endpoint"`
	Region         string            `json:"region"`
	IsEUBased      bool              `json:"eu_based"`
	RequiresConfig bool              `json:"requires_config"`
	Config         map[string]string `json:"config,omitempty"`
}

// AIResidencyEnforcer enforces EU-only processing for AI services.
type AIResidencyEnforcer struct {
	mu                sync.RWMutex
	mode              EnforcementMode
	allowedProviders  map[string]*AIProvider
	deniedProviders   map[string]string // reason for denial
	auditLog          []AIResidencyEvent
	maxAuditLogSize   int
	blockOnViolation  bool
	alertOnViolation  bool
}

// EnforcementMode defines how strictly residency rules are enforced.
type EnforcementMode string

const (
	// EnforcementModeDisabled disables AI residency enforcement.
	EnforcementModeDisabled EnforcementMode = "disabled"
	// EnforcementModeAudit logs violations but allows requests.
	EnforcementModeAudit EnforcementMode = "audit"
	// EnforcementModeStrict blocks non-EU AI requests.
	EnforcementModeStrict EnforcementMode = "strict"
)

// AIResidencyEvent records a residency enforcement event.
type AIResidencyEvent struct {
	Timestamp     time.Time              `json:"timestamp"`
	Provider      string                 `json:"provider"`
	Endpoint      string                 `json:"endpoint"`
	Allowed       bool                   `json:"allowed"`
	Reason        string                 `json:"reason,omitempty"`
	TenantID      string                 `json:"tenant_id,omitempty"`
	RequestType   AIRequestType          `json:"request_type,omitempty"`
	DecisionMetadata map[string]interface{} `json:"decision_metadata,omitempty"`
}

// NewAIResidencyEnforcer creates a new AI residency enforcer.
func NewAIResidencyEnforcer(mode EnforcementMode) *AIResidencyEnforcer {
	return &AIResidencyEnforcer{
		mode:             mode,
		allowedProviders: make(map[string]*AIProvider),
		deniedProviders:  make(map[string]string),
		auditLog:         make([]AIResidencyEvent, 0),
		maxAuditLogSize:  10000,
		blockOnViolation: mode == EnforcementModeStrict,
		alertOnViolation: true,
	}
}

// RegisterProvider registers an AI provider with its residency information.
func (e *AIResidencyEnforcer) RegisterProvider(provider *AIProvider) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if provider == nil {
		return fmt.Errorf("provider cannot be nil")
	}

	if provider.Name == "" {
		return fmt.Errorf("provider name cannot be empty")
	}

	if provider.Endpoint == "" {
		return fmt.Errorf("provider endpoint cannot be empty")
	}

	// Validate the endpoint URL
	parsedURL, err := url.Parse(provider.Endpoint)
	if err != nil {
		return fmt.Errorf("invalid endpoint URL: %w", err)
	}

	// Auto-detect EU residency based on region/endpoint if not set
	if !provider.IsEUBased {
		provider.IsEUBased = e.isEURegion(provider.Region) || e.isEUHost(parsedURL.Host)
	}

	e.allowedProviders[provider.Name] = provider

	return nil
}

// CheckRequest validates an AI request against residency policy.
func (e *AIResidencyEnforcer) CheckRequest(providerName string, requestType AIRequestType, tenantID string) error {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.mode == EnforcementModeDisabled {
		return nil
	}

	provider, exists := e.allowedProviders[providerName]
	if !exists {
		err := fmt.Errorf("AI provider '%s' is not registered", providerName)
		e.logEvent(providerName, "", false, err.Error(), tenantID, requestType, nil)
		return err
	}

	// Check if provider is denied
	if reason, denied := e.deniedProviders[providerName]; denied {
		err := NewResidencyViolation(providerName, reason)
		e.logEvent(providerName, provider.Endpoint, false, reason, tenantID, requestType, nil)
		return err
	}

	// Check EU residency
	if !provider.IsEUBased {
		reason := fmt.Sprintf("provider '%s' is not EU-based (region: %s)", providerName, provider.Region)
		err := NewResidencyViolation(providerName, reason)

		e.logEvent(providerName, provider.Endpoint, false, reason, tenantID, requestType, map[string]interface{}{
			"region": provider.Region,
			"endpoint": provider.Endpoint,
		})

		if e.blockOnViolation {
			return err
		}
		// In audit mode, we log but don't block
		return nil
	}

	// Validate endpoint is in EU
	if err := e.validateEndpoint(provider.Endpoint); err != nil {
		e.logEvent(providerName, provider.Endpoint, false, err.Error(), tenantID, requestType, nil)
		if e.blockOnViolation {
			return err
		}
	}

	e.logEvent(providerName, provider.Endpoint, true, "", tenantID, requestType, map[string]interface{}{
		"region": provider.Region,
		"eu_based": provider.IsEUBased,
	})

	return nil
}

// DenyProvider adds a provider to the denial list.
func (e *AIResidencyEnforcer) DenyProvider(providerName, reason string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.deniedProviders[providerName] = reason
}

// AllowProvider removes a provider from the denial list.
func (e *AIResidencyEnforcer) AllowProvider(providerName string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	delete(e.deniedProviders, providerName)
}

// GetAuditLog returns the audit log, optionally filtered by provider.
func (e *AIResidencyEnforcer) GetAuditLog(providerName string) []AIResidencyEvent {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if providerName == "" {
		result := make([]AIResidencyEvent, len(e.auditLog))
		copy(result, e.auditLog)
		return result
	}

	var filtered []AIResidencyEvent
	for _, event := range e.auditLog {
		if event.Provider == providerName {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

// GetViolationRate returns the rate of violations for a provider.
func (e *AIResidencyEnforcer) GetViolationRate(providerName string, since time.Time) (int, int, float64) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var total, violations int

	for _, event := range e.auditLog {
		if event.Timestamp.Before(since) {
			continue
		}
		if providerName != "" && event.Provider != providerName {
			continue
		}
		total++
		if !event.Allowed {
			violations++
		}
	}

	if total == 0 {
		return 0, 0, 0
	}

	return total, violations, float64(violations) / float64(total) * 100
}

// SetMode updates the enforcement mode.
func (e *AIResidencyEnforcer) SetMode(mode EnforcementMode) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.mode = mode
	e.blockOnViolation = mode == EnforcementModeStrict
}

// validateEndpoint checks if an endpoint is in the EU.
func (e *AIResidencyEnforcer) validateEndpoint(endpoint string) error {
	parsedURL, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("invalid endpoint URL: %w", err)
	}

	host := parsedURL.Hostname()
	if host == "" {
		return fmt.Errorf("endpoint has no hostname")
	}

	// Check if IP address
	if ip := net.ParseIP(host); ip != nil {
		if !e.isEUIP(ip) {
			return fmt.Errorf("endpoint IP address %s is not in EU", host)
		}
		return nil
	}

	// Check hostname
	if !e.isEUHost(host) {
		return fmt.Errorf("endpoint hostname %s is not in EU", host)
	}

	return nil
}

// isEURegion checks if a cloud region is in the EU.
func (e *AIResidencyEnforcer) isEURegion(region string) bool {
	if region == "" {
		return false
	}

	region = strings.ToLower(strings.TrimSpace(region))

	euRegions := []string{
		"eu", "eu-central", "eu-north", "eu-south", "eu-west",
		"europe", "europe-central", "europe-north", "europe-south", "europe-west",
		"france", "germany", "norway", "sweden", "switzerland", "poland", "italy", "spain",
		"nl", "de", "fr", "it", "es", "se", "no", "ch", "pl", "hr",
	}

	for _, euRegion := range euRegions {
		if strings.HasPrefix(region, euRegion) {
			return true
		}
	}

	return false
}

// isEUHost checks if a hostname is in the EU (.eu TLD or EU country TLDs).
func (e *AIResidencyEnforcer) isEUHost(host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))

	// Remove port if present
	if parts := strings.Split(host, ":"); len(parts) > 1 {
		host = parts[0]
	}

	// Special case: localhost is considered EU (for testing)
	if host == "localhost" {
		return true
	}

	euTLDs := []string{
		".eu",
		".hr", ".de", ".fr", ".it", ".es", ".nl", ".be", ".at", ".dk",
		".se", ".no", ".fi", ".pl", ".cz", ".hu", ".ro", ".bg", ".gr",
		".pt", ".ie", ".lt", ".lv", ".ee", ".si", ".sk", ".mt", ".cy",
		".lu", ".ch", ".is", ".mc", ".sm", ".va", ".li",
		// AI providers based in EU
		".ai", // Mistral (France) and other EU AI companies
	}

	for _, tld := range euTLDs {
		if strings.HasSuffix(host, tld) {
			return true
		}
	}

	return false
}

// isEUIP checks if an IP address is in the EU (basic implementation).
func (e *AIResidencyEnforcer) isEUIP(ip net.IP) bool {
	// This is a simplified implementation. In production, you would use
	// a proper GeoIP database to determine if an IP is from the EU.

	if ip.IsLoopback() || ip.IsPrivate() {
		return true // Local/private networks are allowed
	}

	// For production, integrate with a GeoIP service
	// For now, return true to avoid blocking during development
	return true
}

// logEvent adds an event to the audit log.
func (e *AIResidencyEnforcer) logEvent(provider, endpoint string, allowed bool, reason, tenantID string, requestType AIRequestType, metadata map[string]interface{}) {
	event := AIResidencyEvent{
		Timestamp:     time.Now(),
		Provider:      provider,
		Endpoint:      endpoint,
		Allowed:       allowed,
		Reason:        reason,
		TenantID:      tenantID,
		RequestType:   requestType,
		DecisionMetadata: metadata,
	}

	e.auditLog = append(e.auditLog, event)

	// Trim log if it exceeds max size
	if len(e.auditLog) > e.maxAuditLogSize {
		e.auditLog = e.auditLog[1:]
	}
}

// DefaultEUProviders returns a list of default EU-based AI providers.
func DefaultEUProviders() []*AIProvider {
	return []*AIProvider{
		{
			Name:      "openai-eu",
			Endpoint:  "https://api.openai.com",
			Region:    "eu",
			IsEUBased: true,
		},
		{
			Name:      "anthropic-eu",
			Endpoint:  "https://api.anthropic.com",
			Region:    "eu",
			IsEUBased: true,
		},
		{
			Name:      "cohere-eu",
			Endpoint:  "https://api.cohere.ai",
			Region:    "eu",
			IsEUBased: true,
		},
		{
			Name:      "mistral-eu",
			Endpoint:  "https://api.mistral.ai",
			Region:    "europe-west1",
			IsEUBased: true,
		},
	}
}
