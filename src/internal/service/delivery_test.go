package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/ams"
	"fisky/src/pkg/mps"
)

func TestDeliveryService_CheckDeliverability_MissingOIB(t *testing.T) {
	service := NewDeliveryServiceLite()

	result, err := service.CheckDeliverability(context.Background(), "", false)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Deliverable {
		t.Error("expected not deliverable for missing OIB")
	}

	if result.ReasonCode != ReasonCodeMissingOIB {
		t.Errorf("expected reason code %s, got %s", ReasonCodeMissingOIB, result.ReasonCode)
	}

	if result.CanUseFallback {
		t.Error("expected fallback not available for missing OIB")
	}
}

func TestDeliveryService_CheckDeliverability_NoResolver(t *testing.T) {
	service := NewDeliveryServiceLite()

	result, err := service.CheckDeliverability(context.Background(), "12345678901", false)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Deliverable {
		t.Error("expected not deliverable when resolver not configured")
	}

	if result.ReasonCode != ReasonCodeAMSQueryError {
		t.Errorf("expected reason code %s, got %s", ReasonCodeAMSQueryError, result.ReasonCode)
	}
}

func TestDeliveryService_QuickCanSend_MissingOIB(t *testing.T) {
	service := NewDeliveryServiceLite()

	canSend, reason := service.QuickCanSend(context.Background(), "")

	if canSend {
		t.Error("expected not deliverable for missing OIB")
	}

	if reason == "" {
		t.Error("expected a reason to be provided")
	}
}

func TestDeliveryService_CheckInvoiceDeliverability_InternationalRecipient(t *testing.T) {
	service := NewDeliveryServiceLite()

	invoice := &models.Invoice{
		Customer: models.Party{
			Name: "Foreign Customer",
			Address: models.Address{
				Country: "DE",
			},
		},
		Lines: []models.InvoiceLine{
			{
				Description: "Test item",
				Quantity:   1,
				UnitPrice:  100,
				KPDCode:    "123456",
			},
		},
	}

	result, validationErrors, err := service.CheckInvoiceDeliverability(context.Background(), invoice, nil)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !result.Deliverable {
		t.Errorf("expected deliverable for international recipient, got reason: %s", result.Reason)
	}

	if result.ReasonCode != ReasonCodeReady {
		t.Errorf("expected reason code %s, got %s", ReasonCodeReady, result.ReasonCode)
	}

	if len(validationErrors) > 0 {
		t.Errorf("expected no validation errors, got %d", len(validationErrors))
	}
}

func TestDeliveryService_CheckInvoiceDeliverability_DomesticNoOIB(t *testing.T) {
	service := NewDeliveryServiceLite()

	invoice := &models.Invoice{
		Customer: models.Party{
			Name: "Domestic Customer",
			Address: models.Address{
				Country: "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				Description: "Test item",
				Quantity:   1,
				UnitPrice:  100,
				KPDCode:    "123456",
			},
		},
	}

	result, validationErrors, err := service.CheckInvoiceDeliverability(context.Background(), invoice, nil)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Deliverable {
		t.Error("expected not deliverable for domestic recipient without OIB")
	}

	if result.ReasonCode != ReasonCodeMissingOIB {
		t.Errorf("expected reason code %s, got %s", ReasonCodeMissingOIB, result.ReasonCode)
	}

	if result.CanUseFallback {
		t.Error("expected fallback not available for missing OIB")
	}

	if len(validationErrors) > 0 {
		t.Errorf("expected no validation errors for invoice check, got %d", len(validationErrors))
	}
}

func TestDeliveryService_CheckInvoiceDeliverability_ValidationFailed(t *testing.T) {
	service := NewDeliveryServiceLite()

	invoice := &models.Invoice{
		Customer: models.Party{
			Name: "Domestic Customer",
			OIB:  "12345678901",
			Address: models.Address{
				Country: "HR",
			},
		},
		Lines: []models.InvoiceLine{}, // No lines
	}

	result, validationErrors, err := service.CheckInvoiceDeliverability(context.Background(), invoice, nil)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(validationErrors) == 0 {
		t.Error("expected validation errors for invoice without lines")
	}

	if result.Deliverable {
		t.Error("expected not deliverable when invoice validation fails")
	}

	if result.ReasonCode != "VALIDATION_FAILED" {
		t.Errorf("expected reason code VALIDATION_FAILED, got %s", result.ReasonCode)
	}
}

func TestDeliveryService_SetEnvironment(t *testing.T) {
	resolver := ams.NewResolver(ams.DemoConfig())
	service := NewDeliveryService(resolver, nil)

	// Verify initial environment
	if resolver.GetConfig().Environment != ams.EnvironmentDemo {
		t.Error("expected demo environment initially")
	}

	// Switch to prod
	service.SetEnvironment(ams.EnvironmentProd)

	if resolver.GetConfig().Environment != ams.EnvironmentProd {
		t.Error("expected prod environment after SetEnvironment")
	}
}

func TestDeliveryService_ClearCache(t *testing.T) {
	resolver := ams.NewResolver(ams.DefaultConfig())
	service := NewDeliveryService(resolver, nil)

	// Add a dummy cache entry by calling CanSendAsERacun
	// (will fail but that's fine, we just want to test cache clearing)
	_ = resolver.CanSendAsERacun("99999999999")

	service.ClearCache()

	// Cache should be empty (no way to directly verify, but this ensures no panic)
}

func TestDeliverabilityResult_Fields(t *testing.T) {
	now := time.Now()
	result := &DeliverabilityResult{
		Deliverable:     true,
		Reason:          "Ready to send",
		ReasonCode:      ReasonCodeReady,
		RecipientOIB:    "12345678901",
		AMSURL:          "https://mps.example.com",
		ASEndpoint:      "https://as4.example.com",
		AccessPointOIB:  "98765432109",
		CanUseFallback:  false,
		CheckedAt:       now,
		Environment:     ams.EnvironmentProd,
	}

	if !result.Deliverable {
		t.Error("expected deliverable")
	}

	if result.ReasonCode != ReasonCodeReady {
		t.Errorf("expected reason code %s, got %s", ReasonCodeReady, result.ReasonCode)
	}

	if result.RecipientOIB != "12345678901" {
		t.Error("recipient OIB mismatch")
	}

	if result.AMSURL == "" {
		t.Error("expected AMS URL to be set")
	}

	if result.ASEndpoint == "" {
		t.Error("expected AS endpoint to be set")
	}

	if result.CheckedAt.IsZero() {
		t.Error("expected CheckedAt to be set")
	}

	if result.Environment != ams.EnvironmentProd {
		t.Error("expected prod environment")
	}
}

func TestReasonCodes(t *testing.T) {
	codes := []string{
		ReasonCodeReady,
		ReasonCodeMissingOIB,
		ReasonCodeAMSNotFound,
		ReasonCodeAMSQueryError,
		ReasonCodeMPSNotFound,
		ReasonCodeMPSQueryError,
		ReasonCodeNetworkError,
		ReasonCodeCircuitBreakerOpen,
	}

	for _, code := range codes {
		if code == "" {
			t.Errorf("reason code should not be empty")
		}
	}
}

// Benchmark_CheckDeliverability_NoLookup benchmarks the deliverability check without MPS lookup
func Benchmark_CheckDeliverability_NoLookup(b *testing.B) {
	resolver := ams.NewResolver(ams.DefaultConfig())
	service := NewDeliveryService(resolver, nil)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = service.CheckDeliverability(ctx, "12345678901", false)
	}
}

// Benchmark_QuickCanSend benchmarks the quick can send check
func Benchmark_QuickCanSend(b *testing.B) {
	service := NewDeliveryServiceLite()
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.QuickCanSend(ctx, "12345678901")
	}
}
