package mps

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRouting_MPSEndpointCorrectness tests that MPS client routes to correct endpoints
func TestRouting_MPSEndpointCorrectness(t *testing.T) {
	tests := []struct {
		name                 string
		mpsURL               string
		participantOIB       string
		accessPointOIB       string
		expectedEndpointURL  string
	}{
		{
			name:                "basic endpoint routing",
			mpsURL:              "https://mps.example.com/metadata",
			participantOIB:      "12345678901",
			accessPointOIB:      "12345678901",
			expectedEndpointURL: "https://as4.example.com",
		},
		{
			name:                "different access point OIB",
			mpsURL:              "https://mps.example.com/metadata",
			participantOIB:      "12345678901",
			accessPointOIB:      "99999999999",
			expectedEndpointURL: "https://as4.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test server that returns valid SMP metadata
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusOK)

				// Build participant identifier
				participantID := BuildParticipantIdentifier(tt.participantOIB, "9934")

				// Return SMP metadata with endpoint info
				response := `<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata xmlns="http://docs.oasis-open.org/bdxr/ns/SMP/2016/05">
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>` + tt.expectedEndpointURL + `</EndpointReference>
					<Extension>
						<ParticipantOIB>` + tt.participantOIB + `</ParticipantOIB>
						<AccessPointOIB>` + tt.accessPointOIB + `</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`

				w.Write([]byte(response))
			}))
			defer server.Close()

			client := NewClient(nil)
			ctx := context.Background()

			info, err := client.LookupEndpoint(ctx, server.URL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Verify the endpoint URL matches
			if info.URL != tt.expectedEndpointURL {
				t.Errorf("endpoint URL mismatch: got %s, want %s", info.URL, tt.expectedEndpointURL)
			}

			// Verify participant OIB matches
			if info.ParticipantOIB != tt.participantOIB {
				t.Errorf("participant OIB mismatch: got %s, want %s", info.ParticipantOIB, tt.participantOIB)
			}

			// Verify access point OIB matches
			expectedAPOIB := tt.accessPointOIB
			if expectedAPOIB == "" {
				expectedAPOIB = tt.participantOIB
			}
			if info.AccessPointOIB != expectedAPOIB {
				t.Errorf("access point OIB mismatch: got %s, want %s", info.AccessPointOIB, expectedAPOIB)
			}

			// Verify the raw metadata is preserved
			if len(info.RawMetadata) == 0 {
				t.Error("raw metadata should be preserved")
			}

			// Verify the participant ID in raw metadata matches
			metadataStr := string(info.RawMetadata)
			expectedParticipantID := BuildParticipantIdentifier(tt.participantOIB, "9934")
			if !strings.Contains(metadataStr, expectedParticipantID) {
				t.Errorf("raw metadata should contain participant ID %s", expectedParticipantID)
			}
		})
	}
}

// TestRouting_DifferentMPSURLsRouteDifferently tests that different MPS URLs route to different endpoints
func TestRouting_DifferentMPSURLsRouteDifferently(t *testing.T) {
	// Create two different test servers with different endpoints
	server1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
					<EndpointReference>https://as4-server1.example.com</EndpointReference>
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
	defer server1.Close()

	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>iso6523-actorid-upis::9934:98765432109</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://as4-server2.example.com</EndpointReference>
					<Extension>
						<ParticipantOIB>98765432109</ParticipantOIB>
						<AccessPointOIB>98765432109</AccessPointOIB>
					</Extension>
				</ServiceEndpoint>
			</Process>
		</ProcessList>
	</ServiceMetadata>
</SignedServiceMetadata>`))
	}))
	defer server2.Close()

	client := NewClient(nil)
	ctx := context.Background()

	info1, err := client.LookupEndpoint(ctx, server1.URL)
	if err != nil {
		t.Fatalf("unexpected error from server1: %v", err)
	}

	info2, err := client.LookupEndpoint(ctx, server2.URL)
	if err != nil {
		t.Fatalf("unexpected error from server2: %v", err)
	}

	// Verify endpoints are different
	if info1.URL == info2.URL {
		t.Errorf("different MPS URLs should return different endpoints: both returned %s", info1.URL)
	}

	if info1.URL != "https://as4-server1.example.com" {
		t.Errorf("server1 endpoint mismatch: got %s, want https://as4-server1.example.com", info1.URL)
	}

	if info2.URL != "https://as4-server2.example.com" {
		t.Errorf("server2 endpoint mismatch: got %s, want https://as4-server2.example.com", info2.URL)
	}

	if info1.ParticipantOIB == info2.ParticipantOIB {
		t.Errorf("participant OIBs should be different: both returned %s", info1.ParticipantOIB)
	}
}

// TestRouting_CircuitBreakerPerEndpoint tests that circuit breakers are per-endpoint
func TestRouting_CircuitBreakerPerEndpoint(t *testing.T) {
	client := NewClient(nil)

	url1 := "https://mps1.example.com"
	url2 := "https://mps2.example.com"

	cb1 := client.getCircuitBreaker(url1)
	cb2 := client.getCircuitBreaker(url2)

	// Verify different circuit breakers for different URLs
	if cb1 == cb2 {
		t.Error("different URLs should have different circuit breakers")
	}

	// Verify same circuit breaker for same URL
	cb1Again := client.getCircuitBreaker(url1)
	if cb1 != cb1Again {
		t.Error("same URL should return same circuit breaker")
	}
}

// TestRouting_MPSCacheBehavior tests that MPS client doesn't cache incorrectly
func TestRouting_MPSCacheBehavior(t *testing.T) {
	var callCount int
	var lastOIB string

	// Create a test server that tracks calls
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)

		// Extract OIB from request path for tracking
		pathParts := strings.Split(r.URL.Path, "/")
		if len(pathParts) > 0 {
			lastOIB = pathParts[len(pathParts)-1]
		}

		participantID := "iso6523-actorid-upis::9934:12345678901"

		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<SignedServiceMetadata>
	<ServiceMetadata>
		<ServiceInformation>
			<ParticipantIdentifier>` + participantID + `</ParticipantIdentifier>
		</ServiceInformation>
		<ProcessList>
			<Process processIdentifier="urn:cen.eu:en16931:2017">
				<ServiceEndpoint transportProfile="urn:ces:eu:trns:transport:as4">
					<EndpointReference>https://as4.example.com</EndpointReference>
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

	// First call
	info1, err := client.LookupEndpoint(ctx, server.URL)
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}
	firstCallCount := callCount

	// Second call - should make a new request (MPS client doesn't cache)
	info2, err := client.LookupEndpoint(ctx, server.URL)
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}

	// Verify both calls succeeded
	if info1.URL != info2.URL {
		t.Errorf("endpoint URLs should match: got %s and %s", info1.URL, info2.URL)
	}

	if info1.ParticipantOIB != info2.ParticipantOIB {
		t.Errorf("participant OIBs should match: got %s and %s", info1.ParticipantOIB, info2.ParticipantOIB)
	}

	// Note: MPS client doesn't cache, so callCount should have increased
	if callCount <= firstCallCount {
		t.Error("expected multiple requests to MPS (no caching)")
	}
}

// TestRouting_WrongAccessPointHandling tests that wrong access points are handled correctly
func TestRouting_WrongAccessPointHandling(t *testing.T) {
	// Create a test server that returns metadata with a specific access point OIB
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
					<EndpointReference>https://as4.example.com</EndpointReference>
					<Extension>
						<ParticipantOIB>12345678901</ParticipantOIB>
						<AccessPointOIB>99999999999</AccessPointOIB>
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

	// Verify participant OIB
	if info.ParticipantOIB != "12345678901" {
		t.Errorf("participant OIB mismatch: got %s, want 12345678901", info.ParticipantOIB)
	}

	// Verify access point OIB is different
	if info.AccessPointOIB != "99999999999" {
		t.Errorf("access point OIB mismatch: got %s, want 99999999999", info.AccessPointOIB)
	}

	// GetAccessPointOIB should return the specific access point OIB
	if info.GetAccessPointOIB() != "99999999999" {
		t.Errorf("GetAccessPointOIB() should return access point OIB: got %s, want 99999999999", info.GetAccessPointOIB())
	}
}

// TestRouting_MPSEndpointNotFound tests that non-existent participants return correct error
func TestRouting_MPSEndpointNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewClient(nil)
	ctx := context.Background()

	_, err := client.LookupEndpoint(ctx, server.URL)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, "not found") {
		t.Errorf("expected 'not found' error, got: %v", err)
	}
}

// TestRouting_MPSEndpointInfoMethods tests the EndpointInfo methods
func TestRouting_MPSEndpointInfoMethods(t *testing.T) {
	tests := []struct {
		name            string
		info            *EndpointInfo
		expectedAS4     string
		expectedPOIB    string
		expectedAPOIB   string
	}{
		{
			name: "same participant and access point OIB",
			info: &EndpointInfo{
				URL:             "https://as4.example.com",
				ParticipantOIB:  "12345678901",
				AccessPointOIB:  "12345678901",
			},
			expectedAS4:   "https://as4.example.com",
			expectedPOIB:  "12345678901",
			expectedAPOIB: "12345678901",
		},
		{
			name: "different access point OIB",
			info: &EndpointInfo{
				URL:             "https://as4.example.com",
				ParticipantOIB:  "12345678901",
				AccessPointOIB:  "99999999999",
			},
			expectedAS4:   "https://as4.example.com",
			expectedPOIB:  "12345678901",
			expectedAPOIB: "99999999999",
		},
		{
			name: "empty access point OIB falls back to participant",
			info: &EndpointInfo{
				URL:             "https://as4.example.com",
				ParticipantOIB:  "12345678901",
				AccessPointOIB:  "",
			},
			expectedAS4:   "https://as4.example.com",
			expectedPOIB:  "12345678901",
			expectedAPOIB: "12345678901", // Should fall back
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.info.GetAS4Endpoint() != tt.expectedAS4 {
				t.Errorf("GetAS4Endpoint() = %s, want %s", tt.info.GetAS4Endpoint(), tt.expectedAS4)
			}

			if tt.info.GetParticipantOIB() != tt.expectedPOIB {
				t.Errorf("GetParticipantOIB() = %s, want %s", tt.info.GetParticipantOIB(), tt.expectedPOIB)
			}

			if tt.info.GetAccessPointOIB() != tt.expectedAPOIB {
				t.Errorf("GetAccessPointOIB() = %s, want %s", tt.info.GetAccessPointOIB(), tt.expectedAPOIB)
			}
		})
	}
}

// TestRouting_MPSCircuitBreakerIsolation tests that circuit breakers are isolated per endpoint
func TestRouting_MPSCircuitBreakerIsolation(t *testing.T) {
	client := NewClient(nil)

	urls := []string{
		"https://mps1.example.com",
		"https://mps2.example.com",
		"https://mps3.example.com",
	}

	// Get circuit breakers for all URLs
	cbs := make(map[string]*circuitBreaker)
	for _, url := range urls {
		cb := client.getCircuitBreaker(url)
		cbs[url] = cb
	}

	// Verify all are different
	for i, url1 := range urls {
		for j, url2 := range urls {
			if i != j {
				if cbs[url1] == cbs[url2] {
					t.Errorf("circuit breakers for %s and %s should be different", url1, url2)
				}
			}
		}
	}

	// Open one circuit breaker
	cb1 := cbs[urls[0]]
	for i := 0; i < 20; i++ {
		cb1.onFailure()
	}

	if cb1.state != circuitOpen {
		t.Error("circuit breaker should be open after failures")
	}

	// Verify other circuit breakers are still closed
	for _, url := range urls[1:] {
		cb := cbs[url]
		if cb.state != circuitClosed {
			t.Errorf("circuit breaker for %s should still be closed", url)
		}
	}
}

// TestRouting_MPSServerRoutes tests MPS server routing for different participants
func TestRouting_MPSServerRoutes(t *testing.T) {
	server := NewServer(nil)

	// Register multiple participants
	participants := []*ParticipantMetadata{
		{
			ParticipantOIB:  "12345678901",
			AccessPointOIB:  "12345678901",
			EndpointURL:     "https://as4-1.example.com",
			TransportProfile: "urn:ces:eu:trns:transport:as4",
		},
		{
			ParticipantOIB:  "98765432109",
			AccessPointOIB:  "98765432109",
			EndpointURL:     "https://as4-2.example.com",
			TransportProfile: "urn:ces:eu:trns:transport:as4",
		},
	}

	for _, p := range participants {
		err := server.RegisterParticipant(p)
		if err != nil {
			t.Fatalf("failed to register participant: %v", err)
		}
	}

	// Verify each participant has correct metadata
	for _, p := range participants {
		metadata, found := server.GetParticipant(p.ParticipantOIB)
		if !found {
			t.Errorf("participant %s not found", p.ParticipantOIB)
			continue
		}

		if metadata.EndpointURL != p.EndpointURL {
			t.Errorf("endpoint URL mismatch for %s: got %s, want %s",
				p.ParticipantOIB, metadata.EndpointURL, p.EndpointURL)
		}

		if metadata.ParticipantOIB != p.ParticipantOIB {
			t.Errorf("participant OIB mismatch: got %s, want %s",
				metadata.ParticipantOIB, p.ParticipantOIB)
		}

		expectedParticipantID := BuildParticipantIdentifier(p.ParticipantOIB, "9934")
		if metadata.ParticipantIdentifier != expectedParticipantID {
			t.Errorf("participant ID mismatch for %s: got %s, want %s",
				p.ParticipantOIB, metadata.ParticipantIdentifier, expectedParticipantID)
		}
	}

	// Verify count
	if server.GetParticipantCount() != len(participants) {
		t.Errorf("participant count mismatch: got %d, want %d",
			server.GetParticipantCount(), len(participants))
	}
}
