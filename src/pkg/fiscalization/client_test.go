package fiscalization

import (
	"errors"
	"testing"

	"fisky/src/pkg/compliance"
	apperrors "fisky/src/pkg/errors"
)

func TestNewClient_RejectsNonEUEndpoint(t *testing.T) {
	policy := compliance.EUOnlyPolicy()

	_, err := NewClient(&Config{
		EndpointURL:     "https://fiscalization.example.com",
		ResidencyPolicy: policy,
	})
	if err == nil {
		t.Fatal("expected non-EU endpoint to be blocked")
	}

	var residencyErr *apperrors.ErrDataResidencyViolation
	if !errors.As(err, &residencyErr) {
		t.Fatalf("expected ErrDataResidencyViolation, got %T", err)
	}
}

func TestNewClient_AllowsEUEndpoint(t *testing.T) {
	policy := compliance.EUOnlyPolicy()

	_, err := NewClient(&Config{
		EndpointURL:     "https://fiskalizacija.porezna-uprava.hr/fiskalizacijaService",
		ResidencyPolicy: policy,
	})
	if err != nil {
		t.Fatalf("expected EU endpoint to be allowed, got %v", err)
	}
}
