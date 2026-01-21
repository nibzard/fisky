package ai

import (
	"context"
	"testing"
)

func TestLineDraftingService_DraftLines_RuleBased(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())
	provider := NewRuleBasedLineDraftingProvider()
	lineService, err := NewLineDraftingService(service, provider)
	if err != nil {
		t.Fatalf("NewLineDraftingService() error = %v", err)
	}

	input := LineDraftingInput{
		TenantID: "tenant-123",
		UserID:   "user-456",
		Text:     "Consulting 10h @ 60 EUR VAT 25%",
	}

	result, err := lineService.DraftLines(context.Background(), input)
	if err != nil {
		t.Fatalf("DraftLines() error = %v", err)
	}

	if result.Request == nil {
		t.Error("expected AI request to be recorded")
	}

	if len(result.Suggestions) != 1 {
		t.Fatalf("expected 1 suggestion, got %d", len(result.Suggestions))
	}

	suggestion := result.Suggestions[0]
	if suggestion.Description != "Consulting" {
		t.Errorf("Description = %q, want %q", suggestion.Description, "Consulting")
	}
	if suggestion.Quantity != 10 {
		t.Errorf("Quantity = %v, want 10", suggestion.Quantity)
	}
	if suggestion.Unit != "HUR" {
		t.Errorf("Unit = %q, want HUR", suggestion.Unit)
	}
	if suggestion.UnitPrice != 60 {
		t.Errorf("UnitPrice = %v, want 60", suggestion.UnitPrice)
	}
	if suggestion.Currency != "EUR" {
		t.Errorf("Currency = %q, want EUR", suggestion.Currency)
	}
	if suggestion.VATRate != 25 {
		t.Errorf("VATRate = %v, want 25", suggestion.VATRate)
	}
	if suggestion.Confidence < 0.9 {
		t.Errorf("Confidence = %v, want >= 0.9", suggestion.Confidence)
	}
	if !suggestion.RequiresConfirmation {
		t.Error("expected RequiresConfirmation to be true")
	}
	if suggestion.Confirmed {
		t.Error("expected Confirmed to be false")
	}
}

func TestLineDraftSuggestion_Confirm(t *testing.T) {
	suggestion := LineDraftSuggestion{
		Description:          "Consulting",
		RequiresConfirmation: true,
	}

	suggestion.Confirm("user-1")

	if !suggestion.Confirmed {
		t.Error("expected Confirmed to be true")
	}
	if suggestion.RequiresConfirmation {
		t.Error("expected RequiresConfirmation to be false")
	}
	if suggestion.ConfirmedBy != "user-1" {
		t.Errorf("ConfirmedBy = %q, want user-1", suggestion.ConfirmedBy)
	}
	if suggestion.ConfirmedAt == nil {
		t.Error("expected ConfirmedAt to be set")
	}
}

func TestRuleBasedLineDraftingProvider_Defaults(t *testing.T) {
	provider := NewRuleBasedLineDraftingProvider()
	input := LineDraftingInput{
		Text:      "Subscription",
		Quantity:  2,
		Unit:      "EA",
		UnitPrice: 99,
		Currency:  "USD",
		VATRate:   10,
	}

	suggestions, err := provider.DraftLines(context.Background(), input)
	if err != nil {
		t.Fatalf("DraftLines() error = %v", err)
	}

	if len(suggestions) != 1 {
		t.Fatalf("expected 1 suggestion, got %d", len(suggestions))
	}

	suggestion := suggestions[0]
	if suggestion.Quantity != 2 {
		t.Errorf("Quantity = %v, want 2", suggestion.Quantity)
	}
	if suggestion.Unit != "EA" {
		t.Errorf("Unit = %q, want EA", suggestion.Unit)
	}
	if suggestion.UnitPrice != 99 {
		t.Errorf("UnitPrice = %v, want 99", suggestion.UnitPrice)
	}
	if suggestion.Currency != "USD" {
		t.Errorf("Currency = %q, want USD", suggestion.Currency)
	}
	if suggestion.VATRate != 10 {
		t.Errorf("VATRate = %v, want 10", suggestion.VATRate)
	}
}
