package ai

import (
	"context"
	"testing"
)

// mockKPDLookupCatalog is a mock implementation for testing.
type mockKPDLookupCatalog struct {
	existingProducts map[string]string
	searchResults    map[string][]KPDCatalogEntry
}

func newMockKPDLookupCatalog() *mockKPDLookupCatalog {
	return &mockKPDLookupCatalog{
		existingProducts: make(map[string]string),
		searchResults:    make(map[string][]KPDCatalogEntry),
	}
}

func (m *mockKPDLookupCatalog) SearchByDescription(ctx context.Context, tenantID, query string, limit int) ([]KPDCatalogEntry, error) {
	if results, ok := m.searchResults[query]; ok {
		if len(results) > limit {
			return results[:limit], nil
		}
		return results, nil
	}
	return []KPDCatalogEntry{}, nil
}

func (m *mockKPDLookupCatalog) GetExistingKPD(ctx context.Context, tenantID, productID string) (string, error) {
	if kpd, ok := m.existingProducts[productID]; ok {
		return kpd, nil
	}
	return "", nil
}

func (m *mockKPDLookupCatalog) addSearchResult(query string, entries []KPDCatalogEntry) {
	m.searchResults[query] = entries
}

func (m *mockKPDLookupCatalog) setExistingKPD(productID, kpd string) {
	m.existingProducts[productID] = kpd
}

func TestKPDSuggestionService_SuggestKPD_RuleBased(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())
	provider := NewRuleBasedKPDSuggestionProvider()
	kpdService, err := NewKPDSuggestionService(service, provider, nil)
	if err != nil {
		t.Fatalf("NewKPDSuggestionService() error = %v", err)
	}

	tests := []struct {
		name             string
		input            KPDSuggestionInput
		wantCode         string
		minConfidence    float64
		wantAlternatives bool
	}{
		{
			name: "Software development service",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				UserID:          "user-456",
				ItemDescription: "Custom software development services",
				ItemType:        "service",
			},
			wantCode:      "620100",
			minConfidence: 0.7,
		},
		{
			name: "Legal consulting",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				UserID:          "user-456",
				ItemDescription: "Legal advisory services",
				ItemType:        "service",
			},
			wantCode:      "691000",
			minConfidence: 0.7,
		},
		{
			name: "Accounting services",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				UserID:          "user-456",
				ItemDescription: "Monthly bookkeeping and accounting",
				ItemType:        "service",
			},
			wantCode:      "692000",
			minConfidence: 0.7,
		},
		{
			name: "Computer hardware product",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				UserID:          "user-456",
				ItemDescription: "Laptop computer",
				ItemType:        "product",
			},
			wantCode:      "262000",
			minConfidence: 0.5,
		},
		{
			name: "IT consulting",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				UserID:          "user-456",
				ItemDescription: "IT consulting and cloud infrastructure",
				ItemType:        "service",
				ServiceCategory: "consulting",
			},
			wantCode:      "620100",
			minConfidence: 0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := kpdService.SuggestKPD(context.Background(), tt.input)
			if err != nil {
				t.Fatalf("SuggestKPD() error = %v", err)
			}

			if result.Request == nil {
				t.Error("expected AI request to be recorded")
			}

			if len(result.Suggestions) == 0 {
				t.Fatal("expected at least one suggestion")
			}

			suggestion := result.Suggestions[0]
			if suggestion.KPDCode != tt.wantCode {
				t.Errorf("KPDCode = %q, want %q", suggestion.KPDCode, tt.wantCode)
			}
			if suggestion.Confidence < tt.minConfidence {
				t.Errorf("Confidence = %v, want >= %v", suggestion.Confidence, tt.minConfidence)
			}
			if !suggestion.RequiresConfirmation {
				t.Error("expected RequiresConfirmation to be true")
			}
			if suggestion.Confirmed {
				t.Error("expected Confirmed to be false")
			}
		})
	}
}

func TestKPDSuggestionService_SuggestKPDWithCatalogFallback(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())
	provider := NewRuleBasedKPDSuggestionProvider()
	catalog := newMockKPDLookupCatalog()

	// Add catalog results for fallback
	catalog.addSearchResult("consulting", []KPDCatalogEntry{
		{KPDCode: "702200", Description: "Business and management consultancy", ItemType: "service", UseCount: 5},
		{KPDCode: "620100", Description: "Computer programming activities", ItemType: "service", UseCount: 3},
	})

	kpdService, err := NewKPDSuggestionService(service, provider, catalog)
	if err != nil {
		t.Fatalf("NewKPDSuggestionService() error = %v", err)
	}

	input := KPDSuggestionInput{
		TenantID:        "tenant-123",
		UserID:          "user-456",
		ItemDescription: "Business consulting",
		ItemType:        "service",
	}

	result, err := kpdService.SuggestKPDWithCatalogFallback(context.Background(), input, 5)
	if err != nil {
		t.Fatalf("SuggestKPDWithCatalogFallback() error = %v", err)
	}

	if len(result.Suggestions) == 0 {
		t.Fatal("expected at least one suggestion")
	}

	// First suggestion should be AI-based with high confidence
	if result.Suggestions[0].Confidence < 0.5 {
		t.Errorf("Primary suggestion confidence = %v, want >= 0.5", result.Suggestions[0].Confidence)
	}
}

func TestKPDSuggestionService_GetExistingKPD(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())
	provider := NewRuleBasedKPDSuggestionProvider()
	catalog := newMockKPDLookupCatalog()
	catalog.setExistingKPD("product-123", "620100")

	kpdService, err := NewKPDSuggestionService(service, provider, catalog)
	if err != nil {
		t.Fatalf("NewKPDSuggestionService() error = %v", err)
	}

	kpd, err := kpdService.GetExistingKPD(context.Background(), "tenant-123", "product-123")
	if err != nil {
		t.Fatalf("GetExistingKPD() error = %v", err)
	}

	if kpd != "620100" {
		t.Errorf("KPD code = %q, want 620100", kpd)
	}
}

func TestKPDSuggestion_Confirm(t *testing.T) {
	suggestion := KPDSuggestion{
		KPDCode:             "620100",
		Description:         "Software development",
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

func TestRuleBasedKPDSuggestionProvider_FallbackSuggestions(t *testing.T) {
	provider := NewRuleBasedKPDSuggestionProvider()
	input := KPDSuggestionInput{
		TenantID:        "tenant-123",
		ItemDescription: "Something completely unknown",
		ItemType:        "service",
	}

	suggestions, err := provider.SuggestKPD(context.Background(), input)
	if err != nil {
		t.Fatalf("SuggestKPD() error = %v", err)
	}

	if len(suggestions) == 0 {
		t.Fatal("expected at least one fallback suggestion")
	}

	if suggestions[0].Confidence >= 0.5 {
		t.Errorf("Fallback confidence should be low, got %v", suggestions[0].Confidence)
	}

	hasFallbackWarning := false
	for _, w := range suggestions[0].Warnings {
		if w == "fallback_suggestion" || w == "manual_selection_required" {
			hasFallbackWarning = true
			break
		}
	}
	if !hasFallbackWarning {
		t.Error("expected fallback suggestion to have warning")
	}
}

func TestRuleBasedKPDSuggestionProvider_AddCustomRule(t *testing.T) {
	provider := NewRuleBasedKPDSuggestionProvider()

	// Add custom rule
	customRule := KPDRule{
		KPDCode:     "123456",
		Description: "Custom service category",
		Keywords:    []string{"custom", "specialized"},
		Category:    "service",
		Priority:    3,
	}
	provider.AddRule("service", customRule)

	input := KPDSuggestionInput{
		TenantID:        "tenant-123",
		ItemDescription: "Specialized custom service",
		ItemType:        "service",
	}

	suggestions, err := provider.SuggestKPD(context.Background(), input)
	if err != nil {
		t.Fatalf("SuggestKPD() error = %v", err)
	}

	if len(suggestions) == 0 {
		t.Fatal("expected at least one suggestion")
	}

	// Should match the custom rule
	if suggestions[0].KPDCode != "123456" {
		t.Errorf("KPDCode = %q, want 123456 (custom rule)", suggestions[0].KPDCode)
	}
}

func TestKPDSuggestionService_ValidationError(t *testing.T) {
	service := NewAIDataService(StrictAIConfig())
	provider := NewRuleBasedKPDSuggestionProvider()
	kpdService, err := NewKPDSuggestionService(service, provider, nil)
	if err != nil {
		t.Fatalf("NewKPDSuggestionService() error = %v", err)
	}

	tests := []struct {
		name    string
		input   KPDSuggestionInput
		wantErr string
	}{
		{
			name: "Empty description",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				ItemDescription: "",
			},
			wantErr: "item description is required",
		},
		{
			name: "Whitespace only description",
			input: KPDSuggestionInput{
				TenantID:        "tenant-123",
				ItemDescription: "   ",
			},
			wantErr: "item description is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := kpdService.SuggestKPD(context.Background(), tt.input)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestRuleBasedKPDSuggestionProvider_NoTypeSpecified(t *testing.T) {
	provider := NewRuleBasedKPDSuggestionProvider()
	input := KPDSuggestionInput{
		TenantID:        "tenant-123",
		ItemDescription: "Software development and programming",
		// No ItemType specified - should search all categories
	}

	suggestions, err := provider.SuggestKPD(context.Background(), input)
	if err != nil {
		t.Fatalf("SuggestKPD() error = %v", err)
	}

	if len(suggestions) == 0 {
		t.Fatal("expected at least one suggestion")
	}

	// Should still find software development under "service"
	found := false
	for _, s := range suggestions {
		if s.KPDCode == "620100" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected to find KPD code 620100 (software development) even without type specified")
	}
}

func TestKPDSuggestion_Alternatives(t *testing.T) {
	provider := NewRuleBasedKPDSuggestionProvider()
	input := KPDSuggestionInput{
		TenantID:        "tenant-123",
		ItemDescription: "Software and consulting services",
		ItemType:        "service",
	}

	suggestions, err := provider.SuggestKPD(context.Background(), input)
	if err != nil {
		t.Fatalf("SuggestKPD() error = %v", err)
	}

	if len(suggestions) == 0 {
		t.Fatal("expected at least one suggestion")
	}

	// Primary suggestion should have alternatives if confidence is high
	if suggestions[0].Confidence > 0.7 && len(suggestions) > 1 {
		if len(suggestions[0].Alternatives) == 0 {
			t.Error("expected high-confidence suggestion to have alternatives")
		}
	}
}

func contains(s, substr string) bool {
	return indexOf(s, substr) >= 0
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
