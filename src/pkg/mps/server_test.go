package mps

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDefaultServerConfig(t *testing.T) {
	config := DefaultServerConfig()

	if config.Environment != "prod" {
		t.Errorf("expected environment 'prod', got '%s'", config.Environment)
	}
	if config.ReadTimeout != 10*time.Second {
		t.Errorf("expected ReadTimeout 10s, got %v", config.ReadTimeout)
	}
	if config.WriteTimeout != 10*time.Second {
		t.Errorf("expected WriteTimeout 10s, got %v", config.WriteTimeout)
	}
}

func TestDemoServerConfig(t *testing.T) {
	config := DemoServerConfig()

	if config.Environment != "demo" {
		t.Errorf("expected environment 'demo', got '%s'", config.Environment)
	}
	if config.ReadTimeout != 5*time.Second {
		t.Errorf("expected ReadTimeout 5s, got %v", config.ReadTimeout)
	}
}

func TestNewServer(t *testing.T) {
	config := DefaultServerConfig()
	server := NewServer(config)

	if server == nil {
		t.Fatal("expected non-nil server")
	}
	if server.GetConfig() != config {
		t.Error("server config not set correctly")
	}
	if server.GetParticipantCount() != 0 {
		t.Errorf("expected 0 participants, got %d", server.GetParticipantCount())
	}
}

func TestServer_handleRoot(t *testing.T) {
	server := NewServer(DemoServerConfig())

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	server.handleRoot(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "MPS (Metadata Publishing Service) Server") {
		t.Error("response body missing expected content")
	}
}

func TestServer_handleHealth(t *testing.T) {
	server := NewServer(DemoServerConfig())

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.handleHealth(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"status":"healthy"`) {
		t.Errorf("unexpected response body: %s", string(body))
	}
}

func TestServer_RegisterParticipant(t *testing.T) {
	server := NewServer(DemoServerConfig())
	server.SetBaseURL("https://mps.example.com")

	metadata := &ParticipantMetadata{
		ParticipantOIB:      "12345678901",
		AccessPointOIB:      "98765432109",
		EndpointURL:         "https://as4.example.com",
		RequiresCertificate: true,
		SupportedProfiles:   []string{"urn:cen.eu:en16931:2017"},
		TransportProfile:    "urn:ces:eu:trns:transport:as4",
	}

	err := server.RegisterParticipant(metadata)
	if err != nil {
		t.Fatalf("failed to register participant: %v", err)
	}

	// Verify participant was stored
	stored, found := server.GetParticipant("12345678901")
	if !found {
		t.Fatal("participant not found after registration")
	}

	if stored.ParticipantOIB != "12345678901" {
		t.Errorf("expected OIB '12345678901', got '%s'", stored.ParticipantOIB)
	}
	if stored.AccessPointOIB != "98765432109" {
		t.Errorf("expected AccessPointOIB '98765432109', got '%s'", stored.AccessPointOIB)
	}
	if stored.EndpointURL != "https://as4.example.com" {
		t.Errorf("expected EndpointURL 'https://as4.example.com', got '%s'", stored.EndpointURL)
	}

	// Verify participant identifier was built correctly
	expectedID := "iso6523-actorid-upis::9934:12345678901"
	if stored.ParticipantIdentifier != expectedID {
		t.Errorf("expected participant identifier '%s', got '%s'", expectedID, stored.ParticipantIdentifier)
	}

	if server.GetParticipantCount() != 1 {
		t.Errorf("expected 1 participant, got %d", server.GetParticipantCount())
	}
}

func TestServer_RegisterParticipantDefaults(t *testing.T) {
	server := NewServer(DemoServerConfig())

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		EndpointURL:    "https://as4.example.com",
	}

	err := server.RegisterParticipant(metadata)
	if err != nil {
		t.Fatalf("failed to register participant: %v", err)
	}

	stored, _ := server.GetParticipant("12345678901")

	// AccessPointOIB should default to ParticipantOIB
	if stored.AccessPointOIB != "12345678901" {
		t.Errorf("expected AccessPointOIB to default to ParticipantOIB, got '%s'", stored.AccessPointOIB)
	}

	// TransportProfile should default to AS4
	if stored.TransportProfile != "urn:ces:eu:trns:transport:as4" {
		t.Errorf("expected default TransportProfile 'urn:ces:eu:trns:transport:as4', got '%s'", stored.TransportProfile)
	}

	// CreatedAt should be set
	if stored.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestServer_RegisterParticipantValidation(t *testing.T) {
	server := NewServer(DemoServerConfig())

	tests := []struct {
		name        string
		metadata    *ParticipantMetadata
		expectError bool
	}{
		{
			name:        "missing OIB",
			metadata:    &ParticipantMetadata{EndpointURL: "https://example.com"},
			expectError: true,
		},
		{
			name:        "missing EndpointURL",
			metadata:    &ParticipantMetadata{ParticipantOIB: "12345678901"},
			expectError: true,
		},
		{
			name: "valid metadata",
			metadata: &ParticipantMetadata{
				ParticipantOIB: "12345678901",
				EndpointURL:    "https://as4.example.com",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := server.RegisterParticipant(tt.metadata)
			if tt.expectError && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestServer_RemoveParticipant(t *testing.T) {
	server := NewServer(DemoServerConfig())

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		EndpointURL:    "https://as4.example.com",
	}

	server.RegisterParticipant(metadata)

	if server.GetParticipantCount() != 1 {
		t.Errorf("expected 1 participant before removal, got %d", server.GetParticipantCount())
	}

	removed := server.RemoveParticipant("12345678901")
	if !removed {
		t.Error("expected RemoveParticipant to return true")
	}

	if server.GetParticipantCount() != 0 {
		t.Errorf("expected 0 participants after removal, got %d", server.GetParticipantCount())
	}

	// Remove non-existent should return false
	removed = server.RemoveParticipant("99999999999")
	if removed {
		t.Error("expected RemoveParticipant of non-existent to return false")
	}
}

func TestServer_handleParticipant(t *testing.T) {
	server := NewServer(DemoServerConfig())

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		AccessPointOIB: "98765432109",
		EndpointURL:    "https://as4.example.com",
	}
	server.RegisterParticipant(metadata)

	req := httptest.NewRequest(http.MethodGet, "/participant/12345678901", nil)
	w := httptest.NewRecorder()

	server.handleParticipant(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "12345678901") {
		t.Errorf("response should contain OIB: %s", bodyStr)
	}
	if !strings.Contains(bodyStr, "98765432109") {
		t.Errorf("response should contain AccessPointOIB: %s", bodyStr)
	}
	if !strings.Contains(bodyStr, "https://as4.example.com") {
		t.Errorf("response should contain endpoint URL: %s", bodyStr)
	}
}

func TestServer_handleParticipantNotFound(t *testing.T) {
	server := NewServer(DemoServerConfig())

	req := httptest.NewRequest(http.MethodGet, "/participant/99999999999", nil)
	w := httptest.NewRecorder()

	server.handleParticipant(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", resp.StatusCode)
	}
}

func TestServer_handleMetadata(t *testing.T) {
	server := NewServer(DemoServerConfig())
	server.SetBaseURL("https://mps.example.com")

	metadata := &ParticipantMetadata{
		ParticipantOIB:   "12345678901",
		AccessPointOIB:   "98765432109",
		EndpointURL:      "https://as4.example.com",
		TransportProfile: "urn:ces:eu:trns:transport:as4",
	}
	server.RegisterParticipant(metadata)

	participantID := "iso6523-actorid-upis::9934:12345678901"
	req := httptest.NewRequest(http.MethodGet, "/metadata/"+participantID, nil)
	w := httptest.NewRecorder()

	server.handleMetadata(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/xml") {
		t.Errorf("expected Content-Type 'application/xml', got '%s'", contentType)
	}

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "SignedServiceMetadata") {
		t.Error("response should contain SignedServiceMetadata element")
	}
	if !strings.Contains(bodyStr, participantID) {
		t.Errorf("response should contain participant ID: %s", participantID)
	}
}

func TestServer_handleMetadataNotFound(t *testing.T) {
	server := NewServer(DemoServerConfig())

	req := httptest.NewRequest(http.MethodGet, "/metadata/iso6523-actorid-upis::9934:99999999999", nil)
	w := httptest.NewRecorder()

	server.handleMetadata(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", resp.StatusCode)
	}
}

func TestServer_handleAdminParticipantsList(t *testing.T) {
	server := NewServer(DemoServerConfig())

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		EndpointURL:    "https://as4.example.com",
	}
	server.RegisterParticipant(metadata)

	req := httptest.NewRequest(http.MethodGet, "/admin/participants", nil)
	w := httptest.NewRecorder()

	server.handleAdminParticipants(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	bodyStr := string(body)

	if !strings.Contains(bodyStr, "12345678901") {
		t.Errorf("response should contain participant: %s", bodyStr)
	}
}

func TestServer_handleMetadataWrongMethod(t *testing.T) {
	server := NewServer(DemoServerConfig())

	req := httptest.NewRequest(http.MethodPost, "/metadata/test", nil)
	w := httptest.NewRecorder()

	server.handleMetadata(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", resp.StatusCode)
	}
}

func TestServer_PublishToAMS(t *testing.T) {
	payloadCh := make(chan amsPublishRequest, 1)
	amsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload amsPublishRequest
		_ = json.NewDecoder(r.Body).Decode(&payload)
		payloadCh <- payload
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"published":true}`))
	}))
	defer amsServer.Close()

	config := DemoServerConfig()
	config.BaseURL = "https://mps.example.com"
	config.AMSRegistrationEndpoint = amsServer.URL
	server := NewServer(config)

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		EndpointURL:    "https://as4.example.com",
	}
	server.RegisterParticipant(metadata)

	err := server.PublishToAMS("12345678901", 5*time.Second)
	if err != nil {
		t.Errorf("PublishToAMS failed: %v", err)
	}

	// Verify the participant is marked as published
	stored, _ := server.GetParticipant("12345678901")
	if !stored.IsPublished {
		t.Error("expected participant to be marked as published")
	}

	if stored.PublishedAt == nil {
		t.Error("expected PublishedAt to be set")
	}

	select {
	case payload := <-payloadCh:
		expectedID := "iso6523-actorid-upis::9934:12345678901"
		if payload.ParticipantIdentifier != expectedID {
			t.Errorf("expected participant identifier '%s', got '%s'", expectedID, payload.ParticipantIdentifier)
		}
		expectedMetadataURL := "https://mps.example.com/metadata/" + expectedID
		if payload.MetadataURL != expectedMetadataURL {
			t.Errorf("expected metadata URL '%s', got '%s'", expectedMetadataURL, payload.MetadataURL)
		}
		if payload.AccessPointOIB != "12345678901" {
			t.Errorf("expected AccessPointOIB to default to participant OIB, got '%s'", payload.AccessPointOIB)
		}
		if payload.Environment != "demo" {
			t.Errorf("expected environment 'demo', got '%s'", payload.Environment)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("did not receive AMS publish payload")
	}
}

func TestServer_PublishToAMSNotFound(t *testing.T) {
	server := NewServer(DemoServerConfig())

	err := server.PublishToAMS("99999999999", 5*time.Second)
	if err == nil {
		t.Error("expected error for non-existent participant")
	}
}

func TestServer_PublishToAMSTimeout(t *testing.T) {
	amsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"published":true}`))
	}))
	defer amsServer.Close()

	config := DemoServerConfig()
	config.BaseURL = "https://mps.example.com"
	config.AMSRegistrationEndpoint = amsServer.URL
	server := NewServer(config)

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		EndpointURL:    "https://as4.example.com",
	}
	server.RegisterParticipant(metadata)

	// Use a short timeout that will expire before the mock registration completes
	err := server.PublishToAMS("12345678901", 50*time.Millisecond)
	if err == nil {
		t.Error("expected timeout error")
	}

	stored, _ := server.GetParticipant("12345678901")
	if stored.IsPublished {
		t.Error("expected participant to remain unpublished on timeout")
	}
}

func TestServer_StartWithContextShutdown(t *testing.T) {
	server := NewServer(DemoServerConfig())

	ctx, cancel := context.WithCancel(context.Background())

	// Start server in a goroutine
	errCh := make(chan error, 1)
	go func() {
		errCh <- server.StartWithContext(ctx, ":0") // Use :0 to get a random available port
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Cancel context to trigger shutdown
	cancel()

	// Wait for shutdown to complete
	select {
	case err := <-errCh:
		if err != nil {
			t.Errorf("unexpected error from StartWithContext: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("server did not shutdown within timeout")
	}
}

func TestBuildParticipantIdentifier(t *testing.T) {
	tests := []struct {
		oib      string
		code     string
		expected string
	}{
		{
			oib:      "12345678901",
			code:     "9934",
			expected: "iso6523-actorid-upis::9934:12345678901",
		},
		{
			oib:      "99999999999",
			code:     "0088",
			expected: "iso6523-actorid-upis::0088:99999999999",
		},
	}

	for _, tt := range tests {
		t.Run(tt.oib, func(t *testing.T) {
			result := BuildParticipantIdentifier(tt.oib, tt.code)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestServer_GenerateMetadataURL(t *testing.T) {
	server := NewServer(DemoServerConfig())
	server.config.BaseURL = "https://mps.example.com"

	participantID := "iso6523-actorid-upis::9934:12345678901"
	expected := "https://mps.example.com/metadata/" + participantID

	result := server.GenerateMetadataURL(participantID)
	if result != expected {
		t.Errorf("expected '%s', got '%s'", expected, result)
	}
}

func TestServer_IsTLSCertRequired(t *testing.T) {
	t.Run("prod environment requires TLS", func(t *testing.T) {
		config := DefaultServerConfig()
		config.Environment = "prod"
		server := NewServer(config)

		if !server.IsTLSCertRequired() {
			t.Error("expected TLS cert to be required in prod")
		}
	})

	t.Run("demo environment does not require TLS", func(t *testing.T) {
		config := DemoServerConfig()
		config.Environment = "demo"
		server := NewServer(config)

		if server.IsTLSCertRequired() {
			t.Error("expected TLS cert to not be required in demo")
		}
	})
}

func TestServer_findMetadataByParticipantID(t *testing.T) {
	server := NewServer(DemoServerConfig())

	metadata := &ParticipantMetadata{
		ParticipantOIB: "12345678901",
		EndpointURL:    "https://as4.example.com",
	}
	server.RegisterParticipant(metadata)

	participantID := "iso6523-actorid-upis::9934:12345678901"

	found, ok := server.findMetadataByParticipantID(participantID)
	if !ok {
		t.Fatal("metadata not found by participant ID")
	}

	if found.ParticipantOIB != "12345678901" {
		t.Errorf("expected OIB '12345678901', got '%s'", found.ParticipantOIB)
	}
}

func TestServer_buildSMPMetadata(t *testing.T) {
	config := DemoServerConfig()
	config.BaseURL = "https://mps.example.com"
	server := NewServer(config)

	metadata := &ParticipantMetadata{
		ParticipantOIB:        "12345678901",
		AccessPointOIB:        "98765432109",
		EndpointURL:           "https://as4.example.com",
		ParticipantIdentifier: "iso6523-actorid-upis::9934:12345678901",
	}

	smpMetadata := server.buildSMPMetadata(metadata)

	if smpMetadata.XMLNS == "" {
		t.Error("expected XMLNS to be set")
	}
	if smpMetadata.ServiceMetadata.ServiceInformation.ParticipantIdentifier != metadata.ParticipantIdentifier {
		t.Error("participant identifier not set correctly in SMP metadata")
	}
}

func TestServer_buildSMPMetadataDetail(t *testing.T) {
	config := DemoServerConfig()
	config.BaseURL = "https://mps.example.com"
	server := NewServer(config)

	metadata := &ParticipantMetadata{
		ParticipantOIB:        "12345678901",
		AccessPointOIB:        "98765432109",
		EndpointURL:           "https://as4.example.com",
		TransportProfile:      "urn:ces:eu:trns:transport:as4",
		RequiresCertificate:   true,
		ParticipantIdentifier: "iso6523-actorid-upis::9934:12345678901",
	}

	detail := server.buildSMPMetadataDetail(metadata)

	if detail.ServiceMetadata.ServiceInformation.ParticipantIdentifier != metadata.ParticipantIdentifier {
		t.Error("participant identifier not set correctly in SMP detail")
	}

	if len(detail.ServiceMetadata.ProcessList.Process) == 0 {
		t.Fatal("expected at least one process")
	}

	process := detail.ServiceMetadata.ProcessList.Process[0]
	if len(process.ServiceEndpoint) == 0 {
		t.Fatal("expected at least one service endpoint")
	}

	endpoint := process.ServiceEndpoint[0]
	if endpoint.EndpointReference != metadata.EndpointURL {
		t.Errorf("expected endpoint URL '%s', got '%s'", metadata.EndpointURL, endpoint.EndpointReference)
	}

	if endpoint.Extension.ParticipantOIB != metadata.ParticipantOIB {
		t.Errorf("expected ParticipantOIB '%s', got '%s'", metadata.ParticipantOIB, endpoint.Extension.ParticipantOIB)
	}

	if endpoint.Extension.AccessPointOIB != metadata.AccessPointOIB {
		t.Errorf("expected AccessPointOIB '%s', got '%s'", metadata.AccessPointOIB, endpoint.Extension.AccessPointOIB)
	}
}

func TestEncodeCertificatePEM(t *testing.T) {
	// Test with nil certificate
	result := EncodeCertificatePEM(nil)
	if result != "" {
		t.Errorf("expected empty string for nil cert, got '%s'", result)
	}
}
