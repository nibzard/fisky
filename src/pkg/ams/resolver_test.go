package ams

import (
	"testing"
	"time"
)

func TestBuildParticipantIdentifier(t *testing.T) {
	tests := []struct {
		name     string
		oib      string
		code     ISO6523Code
		expected string
	}{
		{
			name:     "standard OIB with code 9934",
			oib:      "12345678903",
			code:     Code9934,
			expected: "iso6523-actorid-upis::9934:12345678903",
		},
		{
			name:     "different OIB",
			oib:      "98765432101",
			code:     Code9934,
			expected: "iso6523-actorid-upis::9934:98765432101",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildParticipantIdentifier(tt.oib, tt.code)
			if result != tt.expected {
				t.Errorf("BuildParticipantIdentifier() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBuildDNSQueryName(t *testing.T) {
	tests := []struct {
		name          string
		participantID string
		env           Environment
		wantContains  []string // Parts that should be in the result
	}{
		{
			name:          "production environment",
			participantID: "iso6523-actorid-upis::9934:12345678903",
			env:           EnvironmentProd,
			wantContains:  []string{"iso6523-actorid-upis", "prod.ams.porezna-uprava.hr"},
		},
		{
			name:          "demo environment",
			participantID: "iso6523-actorid-upis::9934:12345678903",
			env:           EnvironmentDemo,
			wantContains:  []string{"iso6523-actorid-upis", "demo.ams.porezna-uprava.hr"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildDNSQueryName(tt.participantID, tt.env)

			// Check that result contains expected parts
			for _, expected := range tt.wantContains {
				if !contains(result, expected) {
					t.Errorf("BuildDNSQueryName() result = %v, does not contain %v", result, expected)
				}
			}

			// Verify the hash part (should be base32 without padding)
			parts := splitByDot(result)
			if len(parts) < 3 {
				t.Errorf("BuildDNSQueryName() result has unexpected format: %v", result)
			}

			// Check that hash part has no '=' padding
			hashPart := parts[0]
			if contains(hashPart, "=") {
				t.Errorf("BuildDNSQueryName() hash part should not contain '=', got: %v", hashPart)
			}
		})
	}
}

func TestBuildDNSQueryNameDeterministic(t *testing.T) {
	participantID := "iso6523-actorid-upis::9934:12345678903"
	env := EnvironmentProd

	result1 := BuildDNSQueryName(participantID, env)
	result2 := BuildDNSQueryName(participantID, env)

	if result1 != result2 {
		t.Errorf("BuildDNSQueryName() should be deterministic: %v != %v", result1, result2)
	}
}

func TestNewResolver(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
	}{
		{
			name:   "default config",
			config: nil,
		},
		{
			name:   "custom config",
			config: DefaultConfig(),
		},
		{
			name:   "demo config",
			config: DemoConfig(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewResolver(tt.config)
			if r == nil {
				t.Fatal("NewResolver() returned nil")
			}
			if r.config == nil {
				t.Fatal("resolver config is nil")
			}
		})
	}
}

func TestNewResolverForEnv(t *testing.T) {
	tests := []struct {
		name   string
		env    Environment
		wantEnv Environment
	}{
		{
			name:   "demo environment",
			env:    EnvironmentDemo,
			wantEnv: EnvironmentDemo,
		},
		{
			name:   "production environment",
			env:    EnvironmentProd,
			wantEnv: EnvironmentProd,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewResolverForEnv(tt.env)
			if r == nil {
				t.Fatal("NewResolverForEnv() returned nil")
			}
			if r.config.Environment != tt.wantEnv {
				t.Errorf("NewResolverForEnv() environment = %v, want %v", r.config.Environment, tt.wantEnv)
			}
		})
	}
}

func TestResolver_ClearCache(t *testing.T) {
	r := NewResolver(DemoConfig())

	// Add some dummy entries to caches
	r.positiveCache["test"] = &cacheEntry{
		metadataURL: "https://example.com",
		expiresAt:   time.Now().Add(time.Hour),
	}
	r.negativeCache["test2"] = time.Now().Add(time.Hour)

	r.ClearCache()

	if len(r.positiveCache) != 0 {
		t.Errorf("ClearCache() did not clear positive cache, got %d entries", len(r.positiveCache))
	}
	if len(r.negativeCache) != 0 {
		t.Errorf("ClearCache() did not clear negative cache, got %d entries", len(r.negativeCache))
	}
}

func TestResolver_GetConfig(t *testing.T) {
	config := DemoConfig()
	r := NewResolver(config)

	got := r.GetConfig()
	if got != config {
		t.Errorf("GetConfig() = %v, want %v", got, config)
	}
}

func TestResolver_SetConfig(t *testing.T) {
	r := NewResolver(DemoConfig())

	newConfig := DefaultConfig()
	r.SetConfig(newConfig)

	if r.config != newConfig {
		t.Errorf("SetConfig() did not set config, got %v, want %v", r.config, newConfig)
	}
}

func TestCacheTTL(t *testing.T) {
	r := NewResolver(&Config{
		Environment:        EnvironmentDemo,
		CacheTTL:           100 * time.Millisecond,
		NegativeCacheTTL:   50 * time.Millisecond,
		DNSQueryTimeout:    1 * time.Second,
	})

	queryName := "test.example.com"

	// Set positive cache entry
	r.setPositiveCache(queryName, "https://example.com/metadata")

	// Should be in cache
	if url, found := r.checkPositiveCache(queryName); !found || url != "https://example.com/metadata" {
		t.Error("positive cache entry not found immediately after setting")
	}

	// Wait for expiry
	time.Sleep(150 * time.Millisecond)

	// Should be expired
	if _, found := r.checkPositiveCache(queryName); found {
		t.Error("positive cache entry should have expired")
	}
}

func TestNegativeCache(t *testing.T) {
	r := NewResolver(&Config{
		Environment:        EnvironmentDemo,
		CacheTTL:           100 * time.Millisecond,
		NegativeCacheTTL:   50 * time.Millisecond,
		DNSQueryTimeout:    1 * time.Second,
	})

	queryName := "test.example.com"

	// Set negative cache entry
	r.setNegativeCache(queryName)

	// Should be in negative cache
	if !r.checkNegativeCache(queryName) {
		t.Error("negative cache entry not found immediately after setting")
	}

	// Wait for expiry
	time.Sleep(60 * time.Millisecond)

	// Should be expired
	if r.checkNegativeCache(queryName) {
		t.Error("negative cache entry should have expired")
	}
}

// Helper functions

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && indexOfSubstring(s, substr) >= 0)
}

func indexOfSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func splitByDot(s string) []string {
	var parts []string
	start := 0
	for i, c := range s {
		if c == '.' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}
