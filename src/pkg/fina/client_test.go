package fina

import (
	"context"
	"encoding/xml"
	"strings"
	"testing"
	"time"

	b2gmodels "fisky/src/internal/models/b2g"
	"fisky/src/internal/config"
	b2gerrors "fisky/src/pkg/errors/b2g"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *config.B2GConfig
		wantErr bool
	}{
		{
			name: "valid demo config",
			config: &config.B2GConfig{
				Environment:   "demo",
				BaseURL:       "https://demo.fina.hr/eracun/b2g",
				Timeout:       30 * time.Second,
				TLSSkipVerify: true,
				SupplierID:    "9934:12345678901",
			},
			wantErr: false,
		},
		{
			name: "valid prod config",
			config: &config.B2GConfig{
				Environment:   "prod",
				BaseURL:       "https://www.fina.hr/eracun/b2g",
				Timeout:       30 * time.Second,
				TLSSkipVerify: false,
				SupplierID:    "9934:12345678901",
			},
			wantErr: false,
		},
		{
			name: "invalid environment",
			config: &config.B2GConfig{
				Environment:   "invalid",
				BaseURL:       "https://demo.fina.hr/eracun/b2g",
				Timeout:       30 * time.Second,
				TLSSkipVerify: true,
				SupplierID:    "9934:12345678901",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("NewClient() returned nil client")
			}
		})
	}
}

func TestValidateOIBIdentifier(t *testing.T) {
	tests := []struct {
		name      string
		identifier string
		wantErr   bool
	}{
		{
			name:      "valid OIB with 9934 prefix",
			identifier: "9934:12345678901",
			wantErr:   false,
		},
		{
			name:      "valid OIB with 11 digits",
			identifier: "9934:33392005961",
			wantErr:   false,
		},
		{
			name:      "empty identifier",
			identifier: "",
			wantErr:   true,
		},
		{
			name:      "missing colon separator",
			identifier: "993412345678901",
			wantErr:   true,
		},
		{
			name:      "wrong ISO6523 code",
			identifier: "0088:12345678901",
			wantErr:   true,
		},
		{
			name:      "OIB too short",
			identifier: "9934:1234567890",
			wantErr:   true,
		},
		{
			name:      "OIB too long",
			identifier: "9934:123456789012",
			wantErr:   true,
		},
		{
			name:      "OIB contains non-digits",
			identifier: "9934:1234567890a",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOIBIdentifier(tt.identifier)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateOIBIdentifier() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBase64Encode(t *testing.T) {
	tests := []struct {
		name string
		input string
		want string
	}{
		{
			name: "simple string",
			input: "Hello, World!",
			want: "SGVsbG8sIFdvcmxkIQ==",
		},
		{
			name: "empty string",
			input: "",
			want: "",
		},
		{
			name: "XML content",
			input: "<Invoice xmlns=\"urn:oasis:names:specification:ubl:schema:xsd:Invoice-2\"></Invoice>",
			want: "PEludm9pY2UgeG1sbnM9InVybjpvYXNpczpuYW1lczpzcGVjaWZpY2F0aW9uOnVibDpzY2hlbWE6eHNkOkludm9pY2UtMiI+PC9JbnZvaWNlPg==",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Base64Encode(tt.input)
			if got != tt.want {
				t.Errorf("Base64Encode() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Mock implementations for testing

type mockHTTPClient struct {
	responseFunc func(req string) ([]byte, error)
}

func (m *mockHTTPClient) Do(req interface{}) (*interface{}, error) {
	return nil, nil
}

// Test B2G Ack Status Code methods

func TestB2GAckStatusCode_String(t *testing.T) {
	tests := []struct {
		code b2gmodels.B2GAckStatusCode
		want string
	}{
		{b2gmodels.B2GAckStatusCodeAccepted, "Message Received"},
		{b2gmodels.B2GAckStatusCodeInvalidXML, "Invalid XML message"},
		{b2gmodels.B2GAckStatusCodeInvalidSignature, "Invalid message signature"},
		{b2gmodels.B2GAckStatusCodeSystemError, "Web service system error"},
		{b2gmodels.B2GAckStatusCode(0), "Unknown status code"},
	}

	for _, tt := range tests {
		t.Run(tt.code.String(), func(t *testing.T) {
			got := tt.code.String()
			if got != tt.want {
				t.Errorf("B2GAckStatusCode.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test message type constants

func TestB2GMessageTypes(t *testing.T) {
	tests := []struct {
		name     string
		msgType  b2gmodels.B2GMessageType
		expected string
	}{
		{"Echo", b2gmodels.B2GMessageEcho, "9999"},
		{"EchoAck", b2gmodels.B2GMessageEchoAck, "10000"},
		{"SendInvoice", b2gmodels.B2GMessageSendInvoice, "9001"},
		{"SendInvoiceAck", b2gmodels.B2GMessageSendInvoiceAck, "9002"},
		{"GetStatus", b2gmodels.B2GMessageGetStatus, "9011"},
		{"GetStatusAck", b2gmodels.B2GMessageGetStatusAck, "9012"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.msgType) != tt.expected {
				t.Errorf("B2GMessageType %s = %s, want %s", tt.name, tt.msgType, tt.expected)
			}
		})
	}
}

// Test SOAP envelope building

func TestBuildEchoSOAP(t *testing.T) {
	c := &Client{
		supplierID:   "9934:12345678901",
		additionalID: "",
		erpID:        "TEST_ERP",
	}

	req := &b2gmodels.B2GEchoRequest{
		B2GMessage: b2gmodels.B2GMessage{
			MessageID:   "TEST-MSG-001",
			SupplierID:  "9934:12345678901",
			MessageType: b2gmodels.B2GMessageEcho,
		},
		Echo: "Ping",
	}

	soapEnv, err := c.buildEchoSOAP(req)
	if err != nil {
		t.Fatalf("buildEchoSOAP() error = %v", err)
	}

	// Verify it's valid XML
	var envelope soapEnvelope
	if err := xml.Unmarshal(soapEnv, &envelope); err != nil {
		t.Fatalf("failed to unmarshal SOAP: %v", err)
	}

	if envelope.Body.EchoRequest == nil {
		t.Error("SOAP body does not contain EchoRequest")
	}

	if envelope.Body.EchoRequest.Echo != "Ping" {
		t.Errorf("EchoRequest.Echo = %s, want Ping", envelope.Body.EchoRequest.Echo)
	}
}

func TestBuildSendInvoiceSOAP(t *testing.T) {
	c := &Client{
		supplierID:   "9934:12345678901",
		additionalID: "",
		erpID:        "TEST_ERP",
	}

	req := &b2gmodels.B2GSendInvoiceRequest{
		B2GMessage: b2gmodels.B2GMessage{
			MessageID:   "TEST-MSG-002",
			SupplierID:  "9934:12345678901",
			MessageType: b2gmodels.B2GMessageSendInvoice,
		},
		XMLStandard:             "UBL",
		SpecificationIdentifier: "urn:cen.eu:en16931:2017",
		SupplierInvoiceID:       "INV-2024-001",
		BuyerID:                 "9934:99999999999",
		InvoiceEnvelope:         Base64Encode("<Invoice></Invoice>"),
	}

	soapEnv, err := c.buildSendInvoiceSOAP(req)
	if err != nil {
		t.Fatalf("buildSendInvoiceSOAP() error = %v", err)
	}

	// Verify it's valid XML
	var envelope soapEnvelope
	if err := xml.Unmarshal(soapEnv, &envelope); err != nil {
		t.Fatalf("failed to unmarshal SOAP: %v", err)
	}

	if envelope.Body.SendInvoiceReq == nil {
		t.Error("SOAP body does not contain SendInvoiceReq")
	}

	if envelope.Body.SendInvoiceReq.SupplierInvoiceID != "INV-2024-001" {
		t.Errorf("SendInvoiceReq.SupplierInvoiceID = %s, want INV-2024-001", envelope.Body.SendInvoiceReq.SupplierInvoiceID)
	}
}

func TestBuildGetStatusSOAP(t *testing.T) {
	c := &Client{
		supplierID:   "9934:12345678901",
		additionalID: "",
		erpID:        "TEST_ERP",
	}

	req := &b2gmodels.B2GGetStatusRequest{
		B2GMessage: b2gmodels.B2GMessage{
			MessageID:   "TEST-MSG-003",
			SupplierID:  "9934:12345678901",
			MessageType: b2gmodels.B2GMessageGetStatus,
		},
		SupplierInvoiceID: "INV-2024-001",
		InvoiceYear:       2024,
	}

	soapEnv, err := c.buildGetStatusSOAP(req)
	if err != nil {
		t.Fatalf("buildGetStatusSOAP() error = %v", err)
	}

	// Verify it's valid XML
	var envelope soapEnvelope
	if err := xml.Unmarshal(soapEnv, &envelope); err != nil {
		t.Fatalf("failed to unmarshal SOAP: %v", err)
	}

	if envelope.Body.GetStatusReq == nil {
		t.Error("SOAP body does not contain GetStatusReq")
	}

	if envelope.Body.GetStatusReq.SupplierInvoiceID != "INV-2024-001" {
		t.Errorf("GetStatusReq.SupplierInvoiceID = %s, want INV-2024-001", envelope.Body.GetStatusReq.SupplierInvoiceID)
	}
}

// Test error creation helpers

func TestB2GErrorCreation(t *testing.T) {
	t.Run("ErrB2GInvalidMessage", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvalidMessage{Field: "SupplierInvoiceID"}
		if !strings.Contains(err.Error(), "SupplierInvoiceID") {
			t.Errorf("error message should contain field name: %v", err)
		}
		if !b2gerrors.IsErrB2GInvalidMessage(err) {
			t.Error("IsErrB2GInvalidMessage should return true")
		}
	})

	t.Run("ErrB2GInvalidSupplierID", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvalidSupplierID{SupplierID: "invalid", Reason: "wrong format"}
		if !strings.Contains(err.Error(), "invalid") {
			t.Errorf("error message should contain supplier ID: %v", err)
		}
		if !b2gerrors.IsErrB2GInvalidSupplierID(err) {
			t.Error("IsErrB2GInvalidSupplierID should return true")
		}
	})

	t.Run("ErrB2GInvalidBuyerID", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvalidBuyerID{BuyerID: "invalid", Reason: "wrong format"}
		if !strings.Contains(err.Error(), "invalid") {
			t.Errorf("error message should contain buyer ID: %v", err)
		}
		if !b2gerrors.IsErrB2GInvalidBuyerID(err) {
			t.Error("IsErrB2GInvalidBuyerID should return true")
		}
	})

	t.Run("ErrB2GNotRegistered", func(t *testing.T) {
		err := &b2gerrors.ErrB2GNotRegistered{TenantID: "tenant-123"}
		if !strings.Contains(err.Error(), "tenant-123") {
			t.Errorf("error message should contain tenant ID: %v", err)
		}
		if !b2gerrors.IsErrB2GNotRegistered(err) {
			t.Error("IsErrB2GNotRegistered should return true")
		}
	})

	t.Run("ErrB2GMessageRejected", func(t *testing.T) {
		err := &b2gerrors.ErrB2GMessageRejected{
			MessageID:   "MSG-001",
			StatusCode:  90,
			StatusText:  "Invalid XML",
			ErrorCode:   "ERR-001",
			Description: "Missing required field",
		}
		if !strings.Contains(err.Error(), "MSG-001") {
			t.Errorf("error message should contain message ID: %v", err)
		}
		if !b2gerrors.IsErrB2GMessageRejected(err) {
			t.Error("IsErrB2GMessageRejected should return true")
		}
	})

	t.Run("ErrB2GInvalidInvoice", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvalidInvoice{
			SupplierInvoiceID: "INV-001",
			Errors:            []string{"Missing buyer OIB", "Invalid VAT amount"},
		}
		if !strings.Contains(err.Error(), "INV-001") {
			t.Errorf("error message should contain invoice ID: %v", err)
		}
		if !b2gerrors.IsErrB2GInvalidInvoice(err) {
			t.Error("IsErrB2GInvalidInvoice should return true")
		}
		if len(err.Errors()) != 2 {
			t.Errorf("Errors() should return 2 errors, got %d", len(err.Errors()))
		}
	})

	t.Run("ErrB2GInvalidSignature", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvalidSignature{Reason: "certificate expired"}
		if !strings.Contains(err.Error(), "certificate expired") {
			t.Errorf("error message should contain reason: %v", err)
		}
		if !b2gerrors.IsErrB2GInvalidSignature(err) {
			t.Error("IsErrB2GInvalidSignature should return true")
		}
	})

	t.Run("ErrB2GSystemError", func(t *testing.T) {
		err := &b2gerrors.ErrB2GSystemError{MessageID: "MSG-001", Details: "Internal server error"}
		if !strings.Contains(err.Error(), "MSG-001") {
			t.Errorf("error message should contain message ID: %v", err)
		}
		if !b2gerrors.IsErrB2GSystemError(err) {
			t.Error("IsErrB2GSystemError should return true")
		}
	})

	t.Run("ErrB2GInvalidXMLStandard", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvalidXMLStandard{XMLStandard: "INVALID"}
		if !strings.Contains(err.Error(), "INVALID") {
			t.Errorf("error message should contain standard: %v", err)
		}
		if !b2gerrors.IsErrB2GInvalidXMLStandard(err) {
			t.Error("IsErrB2GInvalidXMLStandard should return true")
		}
	})

	t.Run("ErrB2GInvoiceNotFound", func(t *testing.T) {
		err := &b2gerrors.ErrB2GInvoiceNotFound{SupplierInvoiceID: "INV-001", InvoiceYear: 2024}
		if !strings.Contains(err.Error(), "INV-001") {
			t.Errorf("error message should contain invoice ID: %v", err)
		}
		if !b2gerrors.IsErrB2GInvoiceNotFound(err) {
			t.Error("IsErrB2GInvoiceNotFound should return true")
		}
	})
}

// Test generateMessageID produces unique IDs

func TestGenerateMessageID(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateMessageID()
		if ids[id] {
			t.Errorf("generated duplicate message ID: %s", id)
		}
		ids[id] = true
		if !strings.HasPrefix(id, "MSG-") {
			t.Errorf("message ID should start with MSG-, got: %s", id)
		}
	}
}

// Test config endpoint URL generation

func TestB2GConfigEndpoints(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		baseURL  string
		sendURL  string
		statusURL string
		echoURL  string
	}{
		{
			name:      "demo environment",
			env:       "demo",
			baseURL:   "https://demo.fina.hr/eracun/b2g",
			sendURL:   "https://demo.fina.hr/eracun/b2g/SendB2GOutgoingInvoice",
			statusURL: "https://demo.fina.hr/eracun/b2g/GetB2GOutgoingInvoiceStatus",
			echoURL:   "https://demo.fina.hr/eracun/b2g/EchoMsg",
		},
		{
			name:      "prod environment",
			env:       "prod",
			baseURL:   "https://www.fina.hr/eracun/b2g",
			sendURL:   "https://www.fina.hr/eracun/b2g/SendB2GOutgoingInvoice",
			statusURL: "https://www.fina.hr/eracun/b2g/GetB2GOutgoingInvoiceStatus",
			echoURL:   "https://www.fina.hr/eracun/b2g/EchoMsg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.B2GConfig{
				Environment: tt.env,
				BaseURL:     tt.baseURL,
			}

			if cfg.SendEndpoint() != tt.sendURL {
				t.Errorf("SendEndpoint() = %s, want %s", cfg.SendEndpoint(), tt.sendURL)
			}
			if cfg.StatusEndpoint() != tt.statusURL {
				t.Errorf("StatusEndpoint() = %s, want %s", cfg.StatusEndpoint(), tt.statusURL)
			}
			if cfg.EchoEndpoint() != tt.echoURL {
				t.Errorf("EchoEndpoint() = %s, want %s", cfg.EchoEndpoint(), tt.echoURL)
			}
		})
	}
}

func TestB2GConfigSpecificationIdentifier(t *testing.T) {
	cfg := &config.B2GConfig{
		Environment: "demo",
		BaseURL:     "https://demo.fina.hr/eracun/b2g",
	}

	specID := cfg.SpecificationIdentifier()
	expected := "urn:cen.eu:en16931:2017#compliant#urn:mfin.gov.hr:cius-2025:1.0#conformant#urn:mfin.gov.hr:ext-2025:1.0"

	if specID != expected {
		t.Errorf("SpecificationIdentifier() = %s, want %s", specID, expected)
	}
}

// Benchmark tests

func BenchmarkBase64Encode(b *testing.B) {
	input := strings.Repeat("<Invoice><LineItem>Description</LineItem></Invoice>", 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Base64Encode(input)
	}
}

func BenchmarkValidateOIBIdentifier(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validateOIBIdentifier("9934:12345678901")
	}
}

func BenchmarkGenerateMessageID(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		generateMessageID()
	}
}

func BenchmarkBuildEchoSOAP(b *testing.B) {
	c := &Client{
		supplierID:   "9934:12345678901",
		additionalID: "",
		erpID:        "TEST_ERP",
	}

	req := &b2gmodels.B2GEchoRequest{
		B2GMessage: b2gmodels.B2GMessage{
			MessageID:   "TEST-MSG-001",
			SupplierID:  "9934:12345678901",
			MessageType: b2gmodels.B2GMessageEcho,
		},
		Echo: "Ping",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = c.buildEchoSOAP(req)
	}
}
