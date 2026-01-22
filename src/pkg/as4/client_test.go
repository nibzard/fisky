package as4

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/ubl"
)

// mockIdempotencyStore is a mock implementation of IdempotencyStore
type mockIdempotencyStore struct {
	processed map[string]bool
}

func newMockIdempotencyStore() *mockIdempotencyStore {
	return &mockIdempotencyStore{
		processed: make(map[string]bool),
	}
}

func (m *mockIdempotencyStore) Check(ctx context.Context, trackingID string) (bool, error) {
	return m.processed[trackingID], nil
}

func (m *mockIdempotencyStore) Mark(ctx context.Context, trackingID string) error {
	m.processed[trackingID] = true
	return nil
}

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				DomibusURL:     "https://domibus.example.com",
				GatewayID:      "urn:fisky:as4:gateway",
				GatewayOIB:     "12345678901",
				EnableTLS:      true,
				RequestTimeout: 30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "missing DomibusURL",
			cfg: &Config{
				GatewayID:  "urn:fisky:as4:gateway",
				GatewayOIB: "12345678901",
			},
			wantErr: true,
		},
		{
			name: "missing GatewayID",
			cfg: &Config{
				DomibusURL: "https://domibus.example.com",
				GatewayOIB: "12345678901",
			},
			wantErr: true,
		},
		{
			name: "missing GatewayOIB",
			cfg: &Config{
				DomibusURL: "https://domibus.example.com",
				GatewayID:  "urn:fisky:as4:gateway",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewClient(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestClientTLSConfig(t *testing.T) {
	tests := []struct {
		name              string
		enableTLS         bool
		wantSkipVerify    bool
		wantMinTLSVersion uint16
	}{
		{
			name:              "TLS enabled - production mode",
			enableTLS:         true,
			wantSkipVerify:    false,
			wantMinTLSVersion: tls.VersionTLS12,
		},
		{
			name:              "TLS disabled - demo/self-signed mode",
			enableTLS:         false,
			wantSkipVerify:    true,
			wantMinTLSVersion: 0, // MinVersion not set for insecure mode
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(&Config{
				DomibusURL: "https://domibus.example.com",
				GatewayID:  "urn:fisky:as4:gateway",
				GatewayOIB: "12345678901",
				EnableTLS:  tt.enableTLS,
			})
			if err != nil {
				t.Fatalf("NewClient() failed: %v", err)
			}

			transport, ok := client.httpClient.Transport.(*http.Transport)
			if !ok {
				t.Fatal("httpClient.Transport is not *http.Transport")
			}

			if transport.TLSClientConfig == nil {
				t.Fatal("TLSClientConfig is nil")
			}

			if transport.TLSClientConfig.InsecureSkipVerify != tt.wantSkipVerify {
				t.Errorf("InsecureSkipVerify = %v, want %v",
					transport.TLSClientConfig.InsecureSkipVerify, tt.wantSkipVerify)
			}

			if tt.enableTLS {
				if transport.TLSClientConfig.MinVersion != tt.wantMinTLSVersion {
					t.Errorf("MinVersion = %v, want %v",
						transport.TLSClientConfig.MinVersion, tt.wantMinTLSVersion)
				}
			}
		})
	}
}

func TestClientEnableTLSFlagStored(t *testing.T) {
	tests := []struct {
		name      string
		enableTLS bool
	}{
		{
			name:      "TLS enabled",
			enableTLS: true,
		},
		{
			name:      "TLS disabled",
			enableTLS: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(&Config{
				DomibusURL: "https://domibus.example.com",
				GatewayID:  "urn:fisky:as4:gateway",
				GatewayOIB: "12345678901",
				EnableTLS:  tt.enableTLS,
			})
			if err != nil {
				t.Fatalf("NewClient() failed: %v", err)
			}

			if client.enableTLS != tt.enableTLS {
				t.Errorf("enableTLS = %v, want %v", client.enableTLS, tt.enableTLS)
			}
		})
	}
}

func TestBuildTLSConfig(t *testing.T) {
	tests := []struct {
		name              string
		enableTLS         bool
		wantSkipVerify    bool
		wantMinTLSVersion uint16
	}{
		{
			name:              "TLS enabled",
			enableTLS:         true,
			wantSkipVerify:    false,
			wantMinTLSVersion: tls.VersionTLS12,
		},
		{
			name:              "TLS disabled",
			enableTLS:         false,
			wantSkipVerify:    true,
			wantMinTLSVersion: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := buildTLSConfig(tt.enableTLS)

			if config == nil {
				t.Fatal("buildTLSConfig() returned nil")
			}

			if config.InsecureSkipVerify != tt.wantSkipVerify {
				t.Errorf("InsecureSkipVerify = %v, want %v",
					config.InsecureSkipVerify, tt.wantSkipVerify)
			}

			if tt.enableTLS {
				if config.MinVersion != tt.wantMinTLSVersion {
					t.Errorf("MinVersion = %v, want %v",
						config.MinVersion, tt.wantMinTLSVersion)
				}
			}
		})
	}
}

func TestGenerateTrackingIdentifier(t *testing.T) {
	oib := "12345678901"

	trackingID := GenerateTrackingIdentifier(oib)

	if trackingID == "" {
		t.Error("GenerateTrackingIdentifier() returned empty string")
	}

	// Check format: <OIB>-<timestamp>-<random>
	parts := splitTrackingID(trackingID)
	if len(parts) != 3 {
		t.Errorf("GenerateTrackingIdentifier() format invalid, got %d parts, want 3", len(parts))
	}

	if parts[0] != oib {
		t.Errorf("GenerateTrackingIdentifier() OIB = %s, want %s", parts[0], oib)
	}
}

func TestGenerateTrackingIdentifierUniqueness(t *testing.T) {
	oib := "12345678901"

	// Generate multiple tracking IDs
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := GenerateTrackingIdentifier(oib)
		if ids[id] {
			t.Errorf("GenerateTrackingIdentifier() generated duplicate ID: %s", id)
		}
		ids[id] = true
		// Small delay to ensure timestamp changes
		time.Sleep(10 * time.Millisecond)
	}
}

func TestClientValidateSendRequest(t *testing.T) {
	client, err := NewClient(&Config{
		DomibusURL: "https://domibus.example.com",
		GatewayID:  "urn:fisky:as4:gateway",
		GatewayOIB: "12345678901",
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	tests := []struct {
		name    string
		req     *SendRequest
		wantErr bool
	}{
		{
			name: "valid request",
			req: &SendRequest{
				TrackingIdentifier:   "12345678901-20260120150000-abc12345",
				OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
				FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
				RecipientAS4Endpoint: "https://recipient.example.com/as4",
				Payload:              []byte("<Invoice>...</Invoice>"),
				PayloadID:            "payload-123",
			},
			wantErr: false,
		},
		{
			name: "missing tracking identifier",
			req: &SendRequest{
				OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
				FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
				RecipientAS4Endpoint: "https://recipient.example.com/as4",
				Payload:              []byte("<Invoice>...</Invoice>"),
			},
			wantErr: true,
		},
		{
			name: "missing original sender",
			req: &SendRequest{
				TrackingIdentifier:   "12345678901-20260120150000-abc12345",
				FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
				RecipientAS4Endpoint: "https://recipient.example.com/as4",
				Payload:              []byte("<Invoice>...</Invoice>"),
			},
			wantErr: true,
		},
		{
			name: "missing final recipient",
			req: &SendRequest{
				TrackingIdentifier:   "12345678901-20260120150000-abc12345",
				OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
				RecipientAS4Endpoint: "https://recipient.example.com/as4",
				Payload:              []byte("<Invoice>...</Invoice>"),
			},
			wantErr: true,
		},
		{
			name: "missing recipient endpoint",
			req: &SendRequest{
				TrackingIdentifier: "12345678901-20260120150000-abc12345",
				OriginalSender:     "iso6523-actorid-upis::9934:12345678901",
				FinalRecipient:     "iso6523-actorid-upis::9934:98765432199",
				Payload:            []byte("<Invoice>...</Invoice>"),
			},
			wantErr: true,
		},
		{
			name: "missing payload",
			req: &SendRequest{
				TrackingIdentifier:   "12345678901-20260120150000-abc12345",
				OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
				FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
				RecipientAS4Endpoint: "https://recipient.example.com/as4",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := client.validateSendRequest(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateSendRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestClientIdempotency(t *testing.T) {
	store := newMockIdempotencyStore()
	client, err := NewClient(&Config{
		DomibusURL:       "https://domibus.example.com",
		GatewayID:        "urn:fisky:as4:gateway",
		GatewayOIB:       "12345678901",
		IdempotencyStore: store,
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	req := &SendRequest{
		TrackingIdentifier:   "test-tracking-id-123",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              []byte("<Invoice>...</Invoice>"),
		PayloadID:            "payload-123",
	}

	// First send - should not be marked as processed
	processed, err := store.Check(context.Background(), req.TrackingIdentifier)
	if err != nil {
		t.Fatalf("Check() failed: %v", err)
	}
	if processed {
		t.Error("Check() returned true for unprocessed tracking ID")
	}

	// Mark as processed
	err = store.Mark(context.Background(), req.TrackingIdentifier)
	if err != nil {
		t.Fatalf("Mark() failed: %v", err)
	}

	// Check again - should be marked as processed
	processed, err = store.Check(context.Background(), req.TrackingIdentifier)
	if err != nil {
		t.Fatalf("Check() failed: %v", err)
	}
	if !processed {
		t.Error("Check() returned false for processed tracking ID")
	}
}

func TestClientSendIdempotentSkipsRequest(t *testing.T) {
	store := newMockIdempotencyStore()
	client, err := NewClient(&Config{
		DomibusURL:       "https://domibus.example.com",
		GatewayID:        "urn:fisky:as4:gateway",
		GatewayOIB:       "12345678901",
		IdempotencyStore: store,
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	req := &SendRequest{
		TrackingIdentifier:   "idempotent-tracking-123",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              []byte("<Invoice>...</Invoice>"),
		PayloadID:            "payload-123",
	}

	if err := store.Mark(context.Background(), req.TrackingIdentifier); err != nil {
		t.Fatalf("Mark() failed: %v", err)
	}

	attempts := 0
	client.httpClient = &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader("ok")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	resp, err := client.Send(context.Background(), req)
	if err != nil {
		t.Fatalf("Send() failed: %v", err)
	}
	if !resp.Success {
		t.Fatalf("Send() expected success for idempotent send, got error: %s", resp.Error)
	}
	if resp.Status != models.DeliveryStatusSent {
		t.Errorf("Send() Status = %s, want %s", resp.Status, models.DeliveryStatusSent)
	}
	if attempts != 0 {
		t.Errorf("Send() attempts = %d, want 0 for idempotent send", attempts)
	}
}

func TestClientSendRetriesOnTransientHTTP(t *testing.T) {
	attempts := 0
	client, err := NewClient(&Config{
		DomibusURL:     "https://domibus.example.com",
		GatewayID:      "urn:fisky:as4:gateway",
		GatewayOIB:     "12345678901",
		MaxRetries:     2,
		RetryBaseDelay: 5 * time.Millisecond,
		RetryMaxDelay:  20 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	client.httpClient = &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			if attempts < 3 {
				return &http.Response{
					StatusCode: 503,
					Body:       io.NopCloser(strings.NewReader("service unavailable")),
					Header:     make(http.Header),
				}, nil
			}
			return &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(strings.NewReader("ok")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	req := &SendRequest{
		TrackingIdentifier:   "retry-tracking-123",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              []byte("<Invoice>...</Invoice>"),
		PayloadID:            "payload-123",
	}

	resp, err := client.Send(context.Background(), req)
	if err != nil {
		t.Fatalf("Send() failed: %v", err)
	}
	if !resp.Success {
		t.Fatalf("Send() expected success, got error: %s", resp.Error)
	}
	if attempts != 3 {
		t.Errorf("Send() attempts = %d, want 3", attempts)
	}
}

func TestFormatPartyID(t *testing.T) {
	client, _ := NewClient(&Config{
		DomibusURL: "https://domibus.example.com",
		GatewayID:  "urn:fisky:as4:gateway",
		GatewayOIB: "12345678901",
	})

	result := client.formatPartyID("12345678901")
	expected := "iso6523-actorid-upis::9934:12345678901"
	if result != expected {
		t.Errorf("formatPartyID() = %s, want %s", result, expected)
	}
}

func TestExtractOIB(t *testing.T) {
	tests := []struct {
		name       string
		identifier string
		want       string
	}{
		{
			name:       "valid ISO6523 identifier",
			identifier: "iso6523-actorid-upis::9934:12345678901",
			want:       "12345678901",
		},
		{
			name:       "malformed identifier - should return original",
			identifier: "invalid-format",
			want:       "invalid-format",
		},
		{
			name:       "bare OIB",
			identifier: "12345678901",
			want:       "12345678901",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractOIB(tt.identifier); got != tt.want {
				t.Errorf("extractOIB() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuildSOAPEnvelope(t *testing.T) {
	client, _ := NewClient(&Config{
		DomibusURL: "https://domibus.example.com",
		GatewayID:  "urn:fisky:as4:gateway",
		GatewayOIB: "12345678901",
	})

	req := &SendRequest{
		TrackingIdentifier:   "12345678901-20260120150000-abc12345",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              []byte("<Invoice>...</Invoice>"),
		PayloadID:            "payload-123",
	}

	soap := client.buildSOAPEnvelope(req, "msg-123")

	soapStr := string(soap)

	// Check that SOAP envelope contains required elements
	requiredElements := []string{
		"<soap:Envelope",
		"<eb:Messaging",
		"<eb:MessageInfo>",
		"<eb:MessageId>msg-123</eb:MessageId>",
		"<eb:PartyId",
		"iso6523-actorid-upis::9934:12345678901",
		"iso6523-actorid-upis::9934:98765432199",
		"<eb:Property name=\"originalSender\">iso6523-actorid-upis::9934:12345678901</eb:Property>",
		"<eb:Property name=\"finalRecipient\">iso6523-actorid-upis::9934:98765432199</eb:Property>",
		"<eb:Property name=\"trackingIdentifier\">12345678901-20260120150000-abc12345</eb:Property>",
	}

	for _, elem := range requiredElements {
		if !contains(soapStr, elem) {
			t.Errorf("SOAP envelope missing required element: %s", elem)
		}
	}
}

// Helper functions

type roundTripperFunc func(req *http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func splitTrackingID(id string) []string {
	parts := make([]string, 0)
	current := ""
	for _, c := range id {
		if c == '-' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestSendIntegration demonstrates how Send would work with a mock UBL invoice
// Note: This test requires a running Domibus instance to pass fully
func TestSendIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create a sample UBL invoice
	generator := ubl.NewGenerator(ubl.GetDefaultProfile())
	invoice := createSampleInvoice()

	payload, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("GenerateInvoice() failed: %v", err)
	}

	// Create AS4 client
	store := newMockIdempotencyStore()
	client, err := NewClient(&Config{
		DomibusURL:       "https://domibus.test.example.com",
		GatewayID:        "urn:fisky:as4:gateway:test",
		GatewayOIB:       "12345678901",
		IdempotencyStore: store,
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	// Create send request
	req := &SendRequest{
		TrackingIdentifier:   GenerateTrackingIdentifier("12345678901"),
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              payload,
		PayloadID:            "invoice-" + invoice.ID,
	}

	// Send (this will fail without a real Domibus instance)
	ctx := context.Background()
	resp, err := client.Send(ctx, req)

	if err != nil {
		t.Logf("Send() failed (expected without Domibus): %v", err)
	}

	// Verify response structure
	if resp != nil {
		if resp.TrackingIdentifier != req.TrackingIdentifier {
			t.Errorf("Send() TrackingIdentifier = %s, want %s", resp.TrackingIdentifier, req.TrackingIdentifier)
		}
		if resp.Timestamp.IsZero() {
			t.Error("Send() Timestamp is zero")
		}
	}
}

func createSampleInvoice() *models.Invoice {
	now := time.Now()
	dueDate := now.AddDate(0, 0, 30)

	return &models.Invoice{
		ID:            "inv-test-123",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2026-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Test Supplier d.o.o.",
			Address: models.Address{
				Street:     "Ilica 1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			OIB:  "98765432199",
			Name: "Test Customer d.o.o.",
			Address: models.Address{
				Street:     "Vukovarska 1",
				City:       "Split",
				PostalCode: "21000",
				Country:    "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Consulting Services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   1000.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   1000.00,
			NetAmount:   1000.00,
			TaxTotal:    250.00,
			GrossAmount: 1250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1000.00,
				TaxAmount:     250.00,
			},
		},
		StatusDelivery:            models.DeliveryStatusDraft,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		StatusReporting:           models.ReportingStatusNone,
	}
}

func TestSendResponseShouldCreateRetryJob(t *testing.T) {
	tests := []struct {
		name     string
		resp     SendResponse
		expected bool
	}{
		{
			name: "successful send - no retry job",
			resp: SendResponse{
				Success:   true,
				Retryable: false,
				ErrorCode: "",
			},
			expected: false,
		},
		{
			name: "retryable transient error - create job",
			resp: SendResponse{
				Success:   false,
				Retryable: true,
				ErrorCode: ErrorCodeTransient,
			},
			expected: true,
		},
		{
			name: "retryable timeout - create job",
			resp: SendResponse{
				Success:   false,
				Retryable: true,
				ErrorCode: ErrorCodeTimeout,
			},
			expected: true,
		},
		{
			name: "authentication error - no retry job",
			resp: SendResponse{
				Success:   false,
				Retryable: true,
				ErrorCode: ErrorCodeAuthentication,
			},
			expected: false,
		},
		{
			name: "invalid payload error - no retry job",
			resp: SendResponse{
				Success:   false,
				Retryable: true,
				ErrorCode: ErrorCodeInvalidPayload,
			},
			expected: false,
		},
		{
			name: "not retryable - no retry job",
			resp: SendResponse{
				Success:   false,
				Retryable: false,
				ErrorCode: ErrorCodeClient,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.resp.ShouldCreateRetryJob(); got != tt.expected {
				t.Errorf("ShouldCreateRetryJob() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSendResponseJobPriority(t *testing.T) {
	tests := []struct {
		name     string
		resp     SendResponse
		expected int
	}{
		{
			name:     "rate limited - lowest priority",
			resp:     SendResponse{ErrorCode: ErrorCodeRateLimited},
			expected: 1,
		},
		{
			name:     "server error - lower priority",
			resp:     SendResponse{ErrorCode: ErrorCodeServer},
			expected: 3,
		},
		{
			name:     "timeout - medium priority",
			resp:     SendResponse{ErrorCode: ErrorCodeTimeout},
			expected: 5,
		},
		{
			name:     "network error - medium priority",
			resp:     SendResponse{ErrorCode: ErrorCodeNetwork},
			expected: 5,
		},
		{
			name:     "transient error - medium priority",
			resp:     SendResponse{ErrorCode: ErrorCodeTransient},
			expected: 5,
		},
		{
			name:     "unknown error - default medium priority",
			resp:     SendResponse{ErrorCode: ErrorCodeUnknown},
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.resp.JobPriority(); got != tt.expected {
				t.Errorf("JobPriority() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestGetErrorInfo(t *testing.T) {
	tests := []struct {
		name           string
		code           ErrorCode
		wantTitle      string
		wantCanRetry   bool
		wantContactSup bool
	}{
		{
			name:           "transient error",
			code:           ErrorCodeTransient,
			wantTitle:      "Temporary Connection Issue",
			wantCanRetry:   true,
			wantContactSup: false,
		},
		{
			name:           "timeout",
			code:           ErrorCodeTimeout,
			wantTitle:      "Request Timeout",
			wantCanRetry:   true,
			wantContactSup: false,
		},
		{
			name:           "network error",
			code:           ErrorCodeNetwork,
			wantTitle:      "Network Error",
			wantCanRetry:   true,
			wantContactSup: false,
		},
		{
			name:           "server error",
			code:           ErrorCodeServer,
			wantTitle:      "Service Unavailable",
			wantCanRetry:   true,
			wantContactSup: false,
		},
		{
			name:           "rate limited",
			code:           ErrorCodeRateLimited,
			wantTitle:      "Too Many Requests",
			wantCanRetry:   true,
			wantContactSup: false,
		},
		{
			name:           "client error",
			code:           ErrorCodeClient,
			wantTitle:      "Invalid Request",
			wantCanRetry:   true,
			wantContactSup: true,
		},
		{
			name:           "invalid payload",
			code:           ErrorCodeInvalidPayload,
			wantTitle:      "Invalid Invoice Format",
			wantCanRetry:   true,
			wantContactSup: true,
		},
		{
			name:           "authentication error",
			code:           ErrorCodeAuthentication,
			wantTitle:      "Authentication Failed",
			wantCanRetry:   false,
			wantContactSup: true,
		},
		{
			name:           "unknown error",
			code:           ErrorCodeUnknown,
			wantTitle:      "Unknown Error",
			wantCanRetry:   true,
			wantContactSup: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := GetErrorInfo(tt.code)
			if info.Title != tt.wantTitle {
				t.Errorf("GetErrorInfo().Title = %v, want %v", info.Title, tt.wantTitle)
			}
			if info.CanRetry != tt.wantCanRetry {
				t.Errorf("GetErrorInfo().CanRetry = %v, want %v", info.CanRetry, tt.wantCanRetry)
			}
			if info.ContactSupport != tt.wantContactSup {
				t.Errorf("GetErrorInfo().ContactSupport = %v, want %v", info.ContactSupport, tt.wantContactSup)
			}
			if info.Description == "" {
				t.Error("GetErrorInfo().Description should not be empty")
			}
			if info.NextAction == "" {
				t.Error("GetErrorInfo().NextAction should not be empty")
			}
		})
	}
}

func TestClientClassifyHTTPError(t *testing.T) {
	client, _ := NewClient(&Config{
		DomibusURL: "https://domibus.example.com",
		GatewayID:  "urn:fisky:as4:gateway",
		GatewayOIB: "12345678901",
	})

	tests := []struct {
		name     string
		status   int
		expected ErrorCode
	}{
		{
			name:     "request timeout",
			status:   http.StatusRequestTimeout,
			expected: ErrorCodeTimeout,
		},
		{
			name:     "too many requests",
			status:   http.StatusTooManyRequests,
			expected: ErrorCodeRateLimited,
		},
		{
			name:     "unauthorized",
			status:   http.StatusUnauthorized,
			expected: ErrorCodeAuthentication,
		},
		{
			name:     "forbidden",
			status:   http.StatusForbidden,
			expected: ErrorCodeAuthentication,
		},
		{
			name:     "bad request",
			status:   http.StatusBadRequest,
			expected: ErrorCodeInvalidPayload,
		},
		{
			name:     "unprocessable entity",
			status:   http.StatusUnprocessableEntity,
			expected: ErrorCodeInvalidPayload,
		},
		{
			name:     "other client error",
			status:   http.StatusNotFound,
			expected: ErrorCodeClient,
		},
		{
			name:     "internal server error",
			status:   http.StatusInternalServerError,
			expected: ErrorCodeServer,
		},
		{
			name:     "bad gateway",
			status:   http.StatusBadGateway,
			expected: ErrorCodeServer,
		},
		{
			name:     "unknown status",
			status:   http.StatusCreated,
			expected: ErrorCodeUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.classifyHTTPError(tt.status)
			if got != tt.expected {
				t.Errorf("classifyHTTPError() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestClientSendPopulatesResponseFields(t *testing.T) {
	attempts := 0
	client, _ := NewClient(&Config{
		DomibusURL:     "https://domibus.example.com",
		GatewayID:      "urn:fisky:as4:gateway",
		GatewayOIB:     "12345678901",
		MaxRetries:     1,
		RetryBaseDelay: 5 * time.Millisecond,
		RetryMaxDelay:  20 * time.Millisecond,
	})

	client.httpClient = &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			return &http.Response{
				StatusCode: 503,
				Body:       io.NopCloser(strings.NewReader("service unavailable")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	req := &SendRequest{
		TrackingIdentifier:   "retry-fields-123",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              []byte("<Invoice>...</Invoice>"),
		PayloadID:            "payload-123",
	}

	resp, err := client.Send(context.Background(), req)
	if err != nil {
		t.Fatalf("Send() failed: %v", err)
	}

	// Verify response fields are populated
	if resp.Attempts == 0 {
		t.Error("Send() Attempts should be > 0")
	}
	if resp.LastAttemptAt.IsZero() {
		t.Error("Send() LastAttemptAt should not be zero")
	}
	if resp.ErrorCode == "" {
		t.Error("Send() ErrorCode should be set for failure")
	}
	if resp.Timestamp.IsZero() {
		t.Error("Send() Timestamp should not be zero")
	}
}

func TestClientSendHandlesNonRetryableErrors(t *testing.T) {
	client, _ := NewClient(&Config{
		DomibusURL:     "https://domibus.example.com",
		GatewayID:      "urn:fisky:as4:gateway",
		GatewayOIB:     "12345678901",
		MaxRetries:     3,
		RetryBaseDelay: 5 * time.Millisecond,
		RetryMaxDelay:  20 * time.Millisecond,
	})

	attempts := 0
	client.httpClient = &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			attempts++
			// Return 401 Unauthorized - not retryable
			return &http.Response{
				StatusCode: http.StatusUnauthorized,
				Body:       io.NopCloser(strings.NewReader("unauthorized")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	req := &SendRequest{
		TrackingIdentifier:   "auth-error-123",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint: "https://recipient.example.com/as4",
		Payload:              []byte("<Invoice>...</Invoice>"),
		PayloadID:            "payload-123",
	}

	resp, err := client.Send(context.Background(), req)
	if err != nil {
		t.Fatalf("Send() failed: %v", err)
	}

	// Should only make one attempt for non-retryable error
	if attempts != 1 {
		t.Errorf("Send() attempts = %d, want 1 for non-retryable error", attempts)
	}

	// Verify error code is set correctly
	if resp.ErrorCode != ErrorCodeAuthentication {
		t.Errorf("Send() ErrorCode = %v, want %v", resp.ErrorCode, ErrorCodeAuthentication)
	}

	// Should not be retryable
	if resp.Retryable {
		t.Error("Send() Retryable should be false for authentication error")
	}
}
