package as4

import (
	"context"
	"errors"
	"testing"

	"fisky/src/pkg/compliance"
	apperrors "fisky/src/pkg/errors"
)

func TestClientSend_BlocksNonEURecipientEndpoint(t *testing.T) {
	policy := compliance.EUOnlyPolicy()

	client, err := NewClient(&Config{
		DomibusURL:      "https://domibus.example.hr",
		GatewayID:       "gateway-01",
		GatewayOIB:      "12345678901",
		EnableTLS:       true,
		ResidencyPolicy: policy,
	})
	if err != nil {
		t.Fatalf("expected client creation to succeed, got %v", err)
	}

	req := &SendRequest{
		TrackingIdentifier:  "track-001",
		OriginalSender:       "iso6523-actorid-upis::9934:12345678901",
		FinalRecipient:       "iso6523-actorid-upis::9934:10987654321",
		RecipientAS4Endpoint: "https://as4.example.com",
		Payload:              []byte("<invoice/>"),
		PayloadID:            "payload-001",
		ConversationID:       "conv-001",
	}

	_, err = client.Send(context.Background(), req)
	if err == nil {
		t.Fatal("expected residency policy to block non-EU endpoint")
	}

	var residencyErr *apperrors.ErrDataResidencyViolation
	if !errors.As(err, &residencyErr) {
		t.Fatalf("expected ErrDataResidencyViolation, got %T", err)
	}
}
