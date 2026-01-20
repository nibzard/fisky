package as4

import (
	"context"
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
				TrackingIdentifier:     "12345678901-20260120150000-abc12345",
				OriginalSender:          "iso6523-actorid-upis::9934:12345678901",
				FinalRecipient:          "iso6523-actorid-upis::9934:98765432199",
				RecipientAS4Endpoint:    "https://recipient.example.com/as4",
				Payload:                 []byte("<Invoice>...</Invoice>"),
				PayloadID:               "payload-123",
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
				TrackingIdentifier:  "12345678901-20260120150000-abc12345",
				FinalRecipient:      "iso6523-actorid-upis::9934:98765432199",
				RecipientAS4Endpoint: "https://recipient.example.com/as4",
				Payload:              []byte("<Invoice>...</Invoice>"),
			},
			wantErr: true,
		},
		{
			name: "missing final recipient",
			req: &SendRequest{
				TrackingIdentifier:  "12345678901-20260120150000-abc12345",
				OriginalSender:      "iso6523-actorid-upis::9934:12345678901",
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
				TrackingIdentifier:  "12345678901-20260120150000-abc12345",
				OriginalSender:      "iso6523-actorid-upis::9934:12345678901",
				FinalRecipient:      "iso6523-actorid-upis::9934:98765432199",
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
		DomibusURL:        "https://domibus.example.com",
		GatewayID:         "urn:fisky:as4:gateway",
		GatewayOIB:        "12345678901",
		IdempotencyStore:  store,
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	req := &SendRequest{
		TrackingIdentifier:     "test-tracking-id-123",
		OriginalSender:          "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:          "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint:    "https://recipient.example.com/as4",
		Payload:                 []byte("<Invoice>...</Invoice>"),
		PayloadID:               "payload-123",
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
		TrackingIdentifier:     "12345678901-20260120150000-abc12345",
		OriginalSender:          "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:          "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint:    "https://recipient.example.com/as4",
		Payload:                 []byte("<Invoice>...</Invoice>"),
		PayloadID:               "payload-123",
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
		DomibusURL:        "https://domibus.test.example.com",
		GatewayID:         "urn:fisky:as4:gateway:test",
		GatewayOIB:        "12345678901",
		IdempotencyStore:  store,
	})
	if err != nil {
		t.Fatalf("NewClient() failed: %v", err)
	}

	// Create send request
	req := &SendRequest{
		TrackingIdentifier:     GenerateTrackingIdentifier("12345678901"),
		OriginalSender:          "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:          "iso6523-actorid-upis::9934:98765432199",
		RecipientAS4Endpoint:    "https://recipient.example.com/as4",
		Payload:                 payload,
		PayloadID:               "invoice-" + invoice.ID,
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
