package compliance

import (
	"errors"
	"testing"

	apperrors "fisky/src/pkg/errors"
)

func TestEUOnlyPolicy_CheckEndpointAllowsEUDomain(t *testing.T) {
	policy := EUOnlyPolicy()

	if err := policy.CheckEndpoint("https://api.example.hr"); err != nil {
		t.Fatalf("expected .hr endpoint to be allowed, got %v", err)
	}

	if err := policy.CheckEndpoint("https://service.example.eu"); err != nil {
		t.Fatalf("expected .eu endpoint to be allowed, got %v", err)
	}
}

func TestEUOnlyPolicy_CheckEndpointBlocksNonEUHost(t *testing.T) {
	policy := EUOnlyPolicy()

	err := policy.CheckEndpoint("https://api.example.com")
	if err == nil {
		t.Fatal("expected non-EU endpoint to be blocked")
	}

	var residencyErr *apperrors.ErrDataResidencyViolation
	if !errors.As(err, &residencyErr) {
		t.Fatalf("expected ErrDataResidencyViolation, got %T", err)
	}
}

func TestEUOnlyPolicy_CheckEndpointAllowsPrivateIP(t *testing.T) {
	policy := EUOnlyPolicy()

	if err := policy.CheckEndpoint("https://10.0.0.1"); err != nil {
		t.Fatalf("expected private IP endpoint to be allowed, got %v", err)
	}
}

func TestEUOnlyPolicy_IsRegionAllowed(t *testing.T) {
	policy := EUOnlyPolicy()

	if !policy.IsRegionAllowed("eu-central-1") {
		t.Fatal("expected EU region to be allowed")
	}
	if policy.IsRegionAllowed("us-east-1") {
		t.Fatal("expected non-EU region to be blocked")
	}
}
