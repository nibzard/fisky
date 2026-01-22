package mps

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.HTTPTimeout != 10*time.Second {
		t.Errorf("expected HTTPTimeout 10s, got %v", config.HTTPTimeout)
	}
	if config.MaxRetries != 3 {
		t.Errorf("expected MaxRetries 3, got %d", config.MaxRetries)
	}
	if config.RetryDelay != 500*time.Millisecond {
		t.Errorf("expected RetryDelay 500ms, got %v", config.RetryDelay)
	}
}

func TestDemoConfig(t *testing.T) {
	config := DemoConfig()

	if config.HTTPTimeout != 5*time.Second {
		t.Errorf("expected HTTPTimeout 5s, got %v", config.HTTPTimeout)
	}
	if config.MaxRetries != 2 {
		t.Errorf("expected MaxRetries 2, got %d", config.MaxRetries)
	}
}

func TestNewClient(t *testing.T) {
	client := NewClient(nil)

	if client == nil {
		t.Fatal("expected non-nil client")
	}
	if client.config == nil {
		t.Fatal("expected default config to be set")
	}
	if client.httpClient == nil {
		t.Fatal("expected HTTP client to be initialized")
	}
}

func TestNewClientForEnv(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		timeout  time.Duration
		retries  int
	}{
		{"demo environment", "demo", 5 * time.Second, 2},
		{"prod environment", "prod", 10 * time.Second, 3},
		{"unknown environment defaults to prod", "unknown", 10 * time.Second, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClientForEnv(tt.env)
			if client.config.HTTPTimeout != tt.timeout {
				t.Errorf("expected timeout %v, got %v", tt.timeout, client.config.HTTPTimeout)
			}
			if client.config.MaxRetries != tt.retries {
				t.Errorf("expected retries %d, got %d", tt.retries, client.config.MaxRetries)
			}
		})
	}
}

func TestCircuitBreaker(t *testing.T) {
	cb := newCircuitBreaker(3, 100*time.Millisecond)

	// Initially closed
	if cb.state != circuitClosed {
		t.Errorf("expected initial state to be closed, got %v", cb.state)
	}

	// Should allow requests when closed
	if !cb.allow() {
		t.Error("expected request to be allowed in closed state")
	}

	// Record failures to open circuit
	for i := 0; i < 3; i++ {
		cb.onFailure()
	}

	// Circuit should be open now
	if cb.state != circuitOpen {
		t.Errorf("expected circuit to be open after threshold failures, got %v", cb.state)
	}

	// Should not allow requests when open
	if cb.allow() {
		t.Error("expected request to be blocked in open state")
	}

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Should transition to half-open and allow requests
	if !cb.allow() {
		t.Error("expected request to be allowed after timeout")
	}

	if cb.state != circuitHalfOpen {
		t.Errorf("expected state to be half-open after timeout, got %v", cb.state)
	}

	// Successful calls should close circuit again
	for i := 0; i < 3; i++ {
		cb.onSuccess()
	}

	if cb.state != circuitClosed {
		t.Errorf("expected circuit to close after successful calls, got %v", cb.state)
	}
}

func TestCircuitBreakerReset(t *testing.T) {
	cb := newCircuitBreaker(2, 10*time.Minute)

	// Open the circuit
	cb.onFailure()
	cb.onFailure()

	if cb.state != circuitOpen {
		t.Error("expected circuit to be open")
	}

	// Reset
	cb.reset()

	if cb.state != circuitClosed {
		t.Error("expected circuit to be closed after reset")
	}
	if cb.failures != 0 {
		t.Errorf("expected failures to be reset, got %d", cb.failures)
	}
}

func TestClientCircuitBreakerIntegration(t *testing.T) {
	client := NewClient(nil)
	mpsURL := "https://example.com/invalid-mps"

	cb := client.getCircuitBreaker(mpsURL)
	if cb == nil {
		t.Fatal("expected circuit breaker to be created")
	}

	// Same circuit breaker should be returned for same URL
	cb2 := client.getCircuitBreaker(mpsURL)
	if cb != cb2 {
		t.Error("expected same circuit breaker instance for same URL")
	}
}

func TestLookupEndpointInvalidURL(t *testing.T) {
	client := NewClient(nil)
	ctx := context.Background()

	_, err := client.LookupEndpoint(ctx, "not-a-valid-url")
	if err == nil {
		t.Error("expected error for invalid URL")
	}
	if !strings.Contains(err.Error(), "invalid MPS URL") {
		t.Errorf("expected 'invalid MPS URL' error, got: %v", err)
	}
}

func TestLookupEndpointCircuitBreakerOpen(t *testing.T) {
	client := NewClient(nil)
	ctx := context.Background()

	mpsURL := "https://example.com/mps"
	cb := client.getCircuitBreaker(mpsURL)

	// Open the circuit
	for i := 0; i < 10; i++ {
		cb.onFailure()
	}

	_, err := client.LookupEndpoint(ctx, mpsURL)
	if err == nil {
		t.Error("expected error when circuit breaker is open")
	}
	if !strings.Contains(err.Error(), "circuit breaker") {
		t.Errorf("expected circuit breaker error, got: %v", err)
	}
}

func TestLookupEndpointHTTPError(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(nil)
	ctx := context.Background()

	_, err := client.LookupEndpoint(ctx, server.URL)
	if err == nil {
		t.Error("expected error for 404 response")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' error, got: %v", err)
	}
}

func TestLookupEndpointSuccess(t *testing.T) {
	// Create a test server that returns a valid SMP response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		// Return a valid SMP metadata response with ProcessList
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:12345678901</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://as4.example.com/mps</EndpointReference>
					<Extension>
						<ParticipantOIB>12345678901</ParticipantOIB>
						<AccessPointOIB>12345678901</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`))
	}))
	defer server.Close()

	client := NewClient(nil)
	ctx := context.Background()

	info, err := client.LookupEndpoint(ctx, server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if info == nil {
		t.Fatal("expected endpoint info, got nil")
	}

	if len(info.RawMetadata) == 0 {
		t.Error("expected raw metadata to be populated")
	}

	if info.URL != "https://as4.example.com/mps" {
		t.Errorf("expected URL 'https://as4.example.com/mps', got %s", info.URL)
	}

	if info.ParticipantOIB != "12345678901" {
		t.Errorf("expected ParticipantOIB '12345678901', got %s", info.ParticipantOIB)
	}
}

func TestLookupEndpointContextCancellation(t *testing.T) {
	// Create a test server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(nil)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := client.LookupEndpoint(ctx, server.URL)
	if err == nil {
		t.Error("expected error due to context cancellation")
	}
	if !strings.Contains(err.Error(), "context") && err != context.DeadlineExceeded {
		t.Logf("got error: %v", err)
	}
}

func TestCanSendTo(t *testing.T) {
	// Create a test server that returns success
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:12345678901</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://as4.example.com/mps</EndpointReference>
					<Extension>
						<ParticipantOIB>12345678901</ParticipantOIB>
						<AccessPointOIB>12345678901</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`))
	}))
	defer server.Close()

	client := NewClient(nil)
	ctx := context.Background()

	if !client.CanSendTo(ctx, server.URL) {
		t.Error("expected CanSendTo to return true")
	}
}

func TestCanSendToFailure(t *testing.T) {
	// Create a test server that returns 404
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(nil)
	ctx := context.Background()

	if client.CanSendTo(ctx, server.URL) {
		t.Error("expected CanSendTo to return false for 404")
	}
}

func TestResetCircuitBreaker(t *testing.T) {
	client := NewClient(nil)
	mpsURL := "https://example.com/mps"

	cb := client.getCircuitBreaker(mpsURL)
	// Open the circuit
	for i := 0; i < 10; i++ {
		cb.onFailure()
	}

	client.ResetCircuitBreaker(mpsURL)

	if cb.state != circuitClosed {
		t.Error("expected circuit to be closed after reset")
	}
}

func TestResetAllCircuitBreakers(t *testing.T) {
	client := NewClient(nil)

	// Create multiple circuit breakers and open them
	urls := []string{
		"https://example1.com/mps",
		"https://example2.com/mps",
		"https://example3.com/mps",
	}

	for _, url := range urls {
		cb := client.getCircuitBreaker(url)
		for i := 0; i < 10; i++ {
			cb.onFailure()
		}
	}

	client.ResetAllCircuitBreakers()

	for _, url := range urls {
		cb := client.getCircuitBreaker(url)
		if cb.state != circuitClosed {
			t.Errorf("expected circuit for %s to be closed after reset", url)
		}
	}
}

func TestGetConfig(t *testing.T) {
	config := &Config{
		HTTPTimeout: 30 * time.Second,
		MaxRetries:  5,
	}
	client := NewClient(config)

	retrievedConfig := client.GetConfig()
	if retrievedConfig.HTTPTimeout != 30*time.Second {
		t.Errorf("expected HTTPTimeout 30s, got %v", retrievedConfig.HTTPTimeout)
	}
	if retrievedConfig.MaxRetries != 5 {
		t.Errorf("expected MaxRetries 5, got %d", retrievedConfig.MaxRetries)
	}
}

func TestEndpointInfoAccessors(t *testing.T) {
	info := &EndpointInfo{
		URL:             "https://as4.example.com",
		ParticipantOIB:  "12345678901",
		AccessPointOIB:  "99999999999",
		RawMetadata:     []byte("metadata"),
	}

	if info.GetAS4Endpoint() != "https://as4.example.com" {
		t.Error("unexpected AS4 endpoint")
	}

	if info.GetParticipantOIB() != "12345678901" {
		t.Error("unexpected participant OIB")
	}

	if info.GetAccessPointOIB() != "99999999999" {
		t.Error("unexpected access point OIB")
	}

	// Test fallback when AccessPointOIB is empty
	info.AccessPointOIB = ""
	if info.GetAccessPointOIB() != "12345678901" {
		t.Error("expected participant OIB to be returned as fallback")
	}
}

func TestParseSimpleMetadataFallback(t *testing.T) {
	// Test that parseSimpleMetadata returns an error
	_, err := parseSimpleMetadata([]byte("not valid xml"))
	if err == nil {
		t.Error("expected error from parseSimpleMetadata for invalid data")
	}
}

// TestParseSMPMetadataWithDifferentOIBs tests parsing SMP metadata with different
// participant and access point OIBs
func TestParseSMPMetadataWithDifferentOIBs(t *testing.T) {
	tests := []struct {
		name             string
		xml              string
		expectedURL      string
		expectedPartOIB  string
		expectedAPOIB    string
		expectError      bool
	}{
		{
			name: "same participant and access point OIB",
			xml: `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:12345678901</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://as4.example.com/mps</EndpointReference>
					<Extension>
						<ParticipantOIB>12345678901</ParticipantOIB>
						<AccessPointOIB>12345678901</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`,
			expectedURL:     "https://as4.example.com/mps",
			expectedPartOIB: "12345678901",
			expectedAPOIB:   "12345678901",
			expectError:     false,
		},
		{
			name: "different access point OIB",
			xml: `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:98765432109</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://as4-intermediary.example.com</EndpointReference>
					<Extension>
						<ParticipantOIB>98765432109</ParticipantOIB>
						<AccessPointOIB>11111111111</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`,
			expectedURL:     "https://as4-intermediary.example.com",
			expectedPartOIB: "98765432109",
			expectedAPOIB:   "11111111111",
			expectError:     false,
		},
		{
			name: "no endpoint in metadata",
			xml: `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:12345678901</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := parseSMPMetadata([]byte(tt.xml))

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if info.URL != tt.expectedURL {
				t.Errorf("expected URL %s, got %s", tt.expectedURL, info.URL)
			}

			if info.ParticipantOIB != tt.expectedPartOIB {
				t.Errorf("expected ParticipantOIB %s, got %s", tt.expectedPartOIB, info.ParticipantOIB)
			}

			if info.AccessPointOIB != tt.expectedAPOIB {
				t.Errorf("expected AccessPointOIB %s, got %s", tt.expectedAPOIB, info.AccessPointOIB)
			}
		})
	}
}
