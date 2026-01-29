package ai

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// KPD suggestion confidence thresholds and limits
const (
	MinConfidenceThreshold    = 0.3 // Minimum confidence to include a suggestion
	HighConfidenceThreshold   = 0.7 // Confidence level considered "high"
	MaxKPDSuggestions         = 5   // Maximum number of suggestions to return
	MaxAlternativesPerSuggestion = 3 // Maximum alternative suggestions per primary suggestion
)

// KPDSuggestionInput contains the data needed to suggest KPD codes.
type KPDSuggestionInput struct {
	TenantID         string  `json:"tenant_id"`
	UserID           string  `json:"user_id,omitempty"`
	Provider         string  `json:"provider,omitempty"`
	ItemDescription  string  `json:"item_description"`
	ItemType         string  `json:"item_type,omitempty"`         // "product" or "service"
	ServiceCategory  string  `json:"service_category,omitempty"`  // Optional category hint
	ExistingProductID string `json:"existing_product_id,omitempty"` // If updating existing product
}

// KPDSuggestion represents a suggested KPD code that requires confirmation.
type KPDSuggestion struct {
	KPDCode             string    `json:"kpd_code"`
	Description         string    `json:"description"`
	Confidence          float64   `json:"confidence"`
	SourceDescription   string    `json:"source_description,omitempty"`
	CategoryHint        string    `json:"category_hint,omitempty"`
	RequiresConfirmation bool     `json:"requires_confirmation"`
	Confirmed           bool      `json:"confirmed"`
	ConfirmedBy         string    `json:"confirmed_by,omitempty"`
	ConfirmedAt         *time.Time `json:"confirmed_at,omitempty"`
	Alternatives        []KPDSuggestionAlternative `json:"alternatives,omitempty"`
	Warnings            []string  `json:"warnings,omitempty"`
}

// KPDSuggestionAlternative represents an alternative KPD code suggestion.
type KPDSuggestionAlternative struct {
	KPDCode    string  `json:"kpd_code"`
	Description string `json:"description"`
	Confidence  float64 `json:"confidence"`
	Reason      string `json:"reason,omitempty"`
}

// Confirm marks the suggestion as user-confirmed.
func (s *KPDSuggestion) Confirm(userID string) {
	now := time.Now()
	s.Confirmed = true
	s.RequiresConfirmation = false
	s.ConfirmedBy = userID
	s.ConfirmedAt = &now
}

// KPDSuggestionResult captures the AI request and suggestions.
type KPDSuggestionResult struct {
	Request     *AIRequest      `json:"request,omitempty"`
	Suggestions []KPDSuggestion `json:"suggestions"`
}

// KPDSuggestionProvider generates KPD code suggestions.
type KPDSuggestionProvider interface {
	Name() string
	SuggestKPD(ctx context.Context, input KPDSuggestionInput) ([]KPDSuggestion, error)
}

// KPDSuggestionProviderInfo exposes residency metadata for a provider.
type KPDSuggestionProviderInfo interface {
	ProviderInfo() *AIProvider
}

// KPDSuggestionService coordinates data minimization, residency checks, and KPD suggestions.
type KPDSuggestionService struct {
	dataService *AIDataService
	provider    KPDSuggestionProvider
	catalog     KPDLookupCatalog
	mu          sync.RWMutex
}

// KPDLookupCatalog provides catalog-based KPD lookups for fallback/suggestions.
type KPDLookupCatalog interface {
	SearchByDescription(ctx context.Context, tenantID, query string, limit int) ([]KPDCatalogEntry, error)
	GetExistingKPD(ctx context.Context, tenantID, productID string) (string, error)
}

// KPDCatalogEntry represents a KPD entry from the catalog.
type KPDCatalogEntry struct {
	KPDCode     string
	Description string
	ItemType    string
	UseCount    int
}

// NewKPDSuggestionService creates a new KPD suggestion service.
func NewKPDSuggestionService(dataService *AIDataService, provider KPDSuggestionProvider, catalog KPDLookupCatalog) (*KPDSuggestionService, error) {
	if provider == nil {
		return nil, fmt.Errorf("KPD suggestion provider is required")
	}
	if dataService == nil {
		dataService = NewAIDataService(DefaultAIConfig())
	}
	return &KPDSuggestionService{
		dataService: dataService,
		provider:    provider,
		catalog:     catalog,
	}, nil
}

// SuggestKPD creates KPD code suggestions that require human confirmation.
func (s *KPDSuggestionService) SuggestKPD(ctx context.Context, input KPDSuggestionInput) (*KPDSuggestionResult, error) {
	if s == nil || s.provider == nil {
		return nil, fmt.Errorf("KPD suggestion provider is not configured")
	}
	if strings.TrimSpace(input.ItemDescription) == "" {
		return nil, fmt.Errorf("item description is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	providerName := s.provider.Name()
	if providerName == "" {
		return nil, fmt.Errorf("KPD suggestion provider name is empty")
	}
	if input.Provider != "" && input.Provider != providerName {
		return nil, fmt.Errorf("requested provider '%s' does not match configured provider '%s'", input.Provider, providerName)
	}

	if infoProvider, ok := s.provider.(KPDSuggestionProviderInfo); ok && s.dataService != nil {
		if providerInfo := infoProvider.ProviderInfo(); providerInfo != nil {
			_ = s.dataService.RegisterProvider(providerInfo)
		}
	}

	var request *AIRequest
	if s.dataService != nil {
		data := map[string]interface{}{
			"tenant_id":         input.TenantID,
			"item_description":  input.ItemDescription,
		}
		if input.ItemType != "" {
			data["item_type"] = input.ItemType
		}
		if input.ServiceCategory != "" {
			data["service_category"] = input.ServiceCategory
		}

		req, err := s.dataService.PrepareRequest(ctx, RequestTypeKPDSuggestion, providerName, input.TenantID, input.UserID, data)
		if err != nil {
			return nil, err
		}
		request = req
	}

	suggestions, err := s.provider.SuggestKPD(ctx, input)
	if err != nil {
		return nil, err
	}

	// Enforce human confirmation requirement
	for i := range suggestions {
		suggestions[i].RequiresConfirmation = true
		suggestions[i].Confirmed = false
		suggestions[i].SourceDescription = input.ItemDescription
		if input.ServiceCategory != "" {
			suggestions[i].CategoryHint = input.ServiceCategory
		}
	}

	return &KPDSuggestionResult{
		Request:     request,
		Suggestions: suggestions,
	}, nil
}

// SuggestKPDWithCatalogFallback suggests KPD codes using AI first, then falls back to catalog search.
func (s *KPDSuggestionService) SuggestKPDWithCatalogFallback(ctx context.Context, input KPDSuggestionInput, maxSuggestions int) (*KPDSuggestionResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	result, err := s.SuggestKPD(ctx, input)
	if err != nil {
		return nil, err
	}

	// If we got suggestions from AI, check if we need catalog fallback
	if len(result.Suggestions) >= maxSuggestions {
		return result, nil
	}

	// Fall back to catalog search for additional suggestions
	if s.catalog != nil {
		catalogEntries, catalogErr := s.catalog.SearchByDescription(ctx, input.TenantID, input.ItemDescription, maxSuggestions-len(result.Suggestions))
		if catalogErr == nil && len(catalogEntries) > 0 {
			// Merge catalog suggestions avoiding duplicates
			existingCodes := make(map[string]bool)
			for _, sugg := range result.Suggestions {
				existingCodes[sugg.KPDCode] = true
			}

			for _, entry := range catalogEntries {
				if !existingCodes[entry.KPDCode] {
					altSuggestion := KPDSuggestion{
						KPDCode:             entry.KPDCode,
						Description:         entry.Description,
						Confidence:          0.5, // Catalog suggestions have moderate confidence
						SourceDescription:   input.ItemDescription,
						RequiresConfirmation: true,
						Confirmed:           false,
						Warnings:            []string{"catalog_based_suggestion"},
					}
					result.Suggestions = append(result.Suggestions, altSuggestion)
					existingCodes[entry.KPDCode] = true

					if len(result.Suggestions) >= maxSuggestions {
						break
					}
				}
			}
		}
	}

	return result, nil
}

// GetExistingKPD retrieves the existing KPD code for a product.
func (s *KPDSuggestionService) GetExistingKPD(ctx context.Context, tenantID, productID string) (string, error) {
	if s.catalog == nil {
		return "", fmt.Errorf("catalog lookup not available")
	}
	return s.catalog.GetExistingKPD(ctx, tenantID, productID)
}

// RuleBasedKPDSuggestionProvider uses keyword matching and patterns for KPD suggestions.
type RuleBasedKPDSuggestionProvider struct {
	name    string
	kpdMap  map[string][]KPDRule
	mu      sync.RWMutex
}

// KPDRule represents a rule for matching descriptions to KPD codes.
type KPDRule struct {
	KPDCode     string
	Description string
	Keywords    []string
	Category    string
	Priority    int
}

// NewRuleBasedKPDSuggestionProvider creates a local rule-based KPD provider.
func NewRuleBasedKPDSuggestionProvider() *RuleBasedKPDSuggestionProvider {
	provider := &RuleBasedKPDSuggestionProvider{
		name:   "rule-based",
		kpdMap: make(map[string][]KPDRule),
	}
	provider.initializeDefaultRules()
	return provider
}

// Name returns the provider name.
func (p *RuleBasedKPDSuggestionProvider) Name() string {
	if p == nil || p.name == "" {
		return "rule-based"
	}
	return p.name
}

// ProviderInfo returns metadata for residency checks.
func (p *RuleBasedKPDSuggestionProvider) ProviderInfo() *AIProvider {
	name := p.Name()
	return &AIProvider{
		Name:      name,
		Endpoint:  "https://local.ai.eu",
		Region:    "eu",
		IsEUBased: true,
	}
}

// SuggestKPD suggests KPD codes based on description keywords.
func (p *RuleBasedKPDSuggestionProvider) SuggestKPD(ctx context.Context, input KPDSuggestionInput) ([]KPDSuggestion, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	description := strings.ToLower(strings.TrimSpace(input.ItemDescription))
	if description == "" {
		return nil, fmt.Errorf("item description is required")
	}

	suggestions := []KPDSuggestion{}
	matchedCodes := make(map[string]bool)

	// Determine which category to search
	searchCategories := []string{}
	if input.ItemType != "" {
		searchCategories = append(searchCategories, strings.ToLower(input.ItemType))
	} else {
		// Search all categories if type not specified
		searchCategories = []string{"product", "service", "general"}
	}
	if input.ServiceCategory != "" {
		searchCategories = append(searchCategories, strings.ToLower(input.ServiceCategory))
	}

	// Search for matches in each category
	for _, category := range searchCategories {
		rules, exists := p.kpdMap[category]
		if !exists {
			continue
		}

		for _, rule := range rules {
			if matchedCodes[rule.KPDCode] {
				continue
			}

			confidence := p.calculateConfidence(description, rule, input.ServiceCategory)
			if confidence > MinConfidenceThreshold {
				matchedCodes[rule.KPDCode] = true

				suggestion := KPDSuggestion{
					KPDCode:             rule.KPDCode,
					Description:         rule.Description,
					Confidence:          confidence,
					SourceDescription:   input.ItemDescription,
					CategoryHint:        category,
					RequiresConfirmation: true,
					Confirmed:           false,
				}

				if confidence < HighConfidenceThreshold {
					suggestion.Warnings = []string{"low_confidence_suggestion"}
				}

				suggestions = append(suggestions, suggestion)
			}
		}
	}

	// Sort by confidence (descending)
	p.sortSuggestionsByConfidence(suggestions)

	// Add alternatives if we have high confidence matches
	if len(suggestions) > 0 && suggestions[0].Confidence > HighConfidenceThreshold {
		suggestions[0] = p.addAlternatives(suggestions[0], suggestions, MaxAlternativesPerSuggestion)
	}

	// Limit results
	if len(suggestions) > MaxKPDSuggestions {
		suggestions = suggestions[:MaxKPDSuggestions]
	}

	// Return at least one fallback suggestion if no matches
	if len(suggestions) == 0 {
		suggestions = p.getFallbackSuggestions(input)
	}

	return suggestions, nil
}

// AddRule adds a custom KPD rule.
func (p *RuleBasedKPDSuggestionProvider) AddRule(category string, rule KPDRule) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.kpdMap == nil {
		p.kpdMap = make(map[string][]KPDRule)
	}

	p.kpdMap[category] = append(p.kpdMap[category], rule)
}

// calculateConfidence calculates the confidence score for a rule match.
func (p *RuleBasedKPDSuggestionProvider) calculateConfidence(description string, rule KPDRule, categoryHint string) float64 {
	confidence := 0.0
	matchCount := 0

	descWords := tokenize(description)

	// Check for keyword matches
	for _, keyword := range rule.Keywords {
		keywordLower := strings.ToLower(keyword)
		for _, word := range descWords {
			if strings.Contains(word, keywordLower) || strings.Contains(keywordLower, word) {
				confidence += 0.3
				matchCount++
				break
			}
		}
	}

	// Bonus for exact phrase match
	if strings.Contains(description, strings.ToLower(rule.Description)) {
		confidence += 0.2
	}

	// Bonus for category match
	if categoryHint != "" && strings.Contains(strings.ToLower(rule.Category), strings.ToLower(categoryHint)) {
		confidence += 0.15
	}

	// Bonus for priority
	confidence += float64(rule.Priority) * 0.05

	// Cap at 1.0
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

// sortSuggestionsByConfidence sorts suggestions by confidence in descending order.
func (p *RuleBasedKPDSuggestionProvider) sortSuggestionsByConfidence(suggestions []KPDSuggestion) {
	for i := 0; i < len(suggestions); i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[j].Confidence > suggestions[i].Confidence {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
}

// addAlternatives adds alternative suggestions to the primary suggestion.
func (p *RuleBasedKPDSuggestionProvider) addAlternatives(primary KPDSuggestion, all []KPDSuggestion, maxAlternatives int) KPDSuggestion {
	alternatives := []KPDSuggestionAlternative{}
	alternativeCount := 0

	for _, s := range all {
		if s.KPDCode != primary.KPDCode && alternativeCount < maxAlternatives {
			alternatives = append(alternatives, KPDSuggestionAlternative{
				KPDCode:    s.KPDCode,
				Description: s.Description,
				Confidence:  s.Confidence,
			})
			alternativeCount++
		}
	}

	primary.Alternatives = alternatives
	return primary
}

// getFallbackSuggestions returns generic suggestions when no matches found.
func (p *RuleBasedKPDSuggestionProvider) getFallbackSuggestions(input KPDSuggestionInput) []KPDSuggestion {
	// Default fallback KPD codes for common categories
	fallbackKPD := "999999" // Other services
	description := "Other services"

	inputType := strings.ToLower(input.ItemType)
	if inputType == "product" || containsAny(strings.ToLower(input.ItemDescription), []string{"goods", "material", "equipment", "hardware"}) {
		fallbackKPD = "999998" // Other products
		description = "Other products"
	}

	return []KPDSuggestion{
		{
			KPDCode:             fallbackKPD,
			Description:         description,
			Confidence:          0.2,
			SourceDescription:   input.ItemDescription,
			RequiresConfirmation: true,
			Confirmed:           false,
			Warnings:            []string{"fallback_suggestion", "manual_selection_required"},
		},
	}
}

// initializeDefaultRules initializes the default KPD mapping rules.
// This is a simplified set - production would have comprehensive KPD nomenclature.
func (p *RuleBasedKPDSuggestionProvider) initializeDefaultRules() {
	// Professional services
	p.kpdMap["service"] = []KPDRule{
		{
			KPDCode:     "620100",
			Description: "Computer programming, consultancy and related activities",
			Keywords:    []string{"software", "programming", "development", "coding", "it consulting", "app"},
			Category:    "service",
			Priority:    3,
		},
		{
			KPDCode:     "691000",
			Description: "Legal activities",
			Keywords:    []string{"legal", "attorney", "law", "lawyer"},
			Category:    "service",
			Priority:    3,
		},
		{
			KPDCode:     "692000",
			Description: "Accounting, bookkeeping and auditing activities",
			Keywords:    []string{"accounting", "bookkeeping", "audit", "accountant"},
			Category:    "service",
			Priority:    3,
		},
		{
			KPDCode:     "702200",
			Description: "Business and other management consultancy activities",
			Keywords:    []string{"consulting", "consultancy", "business advisory"},
			Category:    "service",
			Priority:    2,
		},
		{
			KPDCode:     "731000",
			Description: "Advertising",
			Keywords:    []string{"advertising", "marketing", "promotion"},
			Category:    "service",
			Priority:    2,
		},
		{
			KPDCode:     "821100",
			Description: "Combined administrative service activities",
			Keywords:    []string{"administrative", "office support"},
			Category:    "service",
			Priority:    1,
		},
		{
			KPDCode:     "412000",
			Description: "Construction of residential and non-residential buildings",
			Keywords:    []string{"construction", "building", "renovation"},
			Category:    "service",
			Priority:    3,
		},
		{
			KPDCode:     "433000",
			Description: "Building completion and finishing",
			Keywords:    []string{"finishing", "painting", "plumbing", "electrical"},
			Category:    "service",
			Priority:    2,
		},
		{
			KPDCode:     "494100",
			Description: "Freight transport by road",
			Keywords:    []string{"transport", "shipping", "delivery", "freight"},
			Category:    "service",
			Priority:    2,
		},
		{
			KPDCode:     "631100",
			Description: "Data processing, hosting and related activities",
			Keywords:    []string{"hosting", "server", "cloud", "data processing"},
			Category:    "service",
			Priority:    3,
		},
		{
			KPDCode:     "582900",
			Description: "Other software publishing",
			Keywords:    []string{"saas", "software subscription", "platform"},
			Category:    "service",
			Priority:    2,
		},
	}

	// Products
	p.kpdMap["product"] = []KPDRule{
		{
			KPDCode:     "261100",
			Description: "Electronic components",
			Keywords:    []string{"electronics", "component", "chip", "circuit"},
			Category:    "product",
			Priority:    3,
		},
		{
			KPDCode:     "262000",
			Description: "Computers and peripheral equipment",
			Keywords:    []string{"computer", "laptop", "pc", "hardware"},
			Category:    "product",
			Priority:    3,
		},
		{
			KPDCode:     "270000",
			Description: "Manufacture of electrical equipment",
			Keywords:    []string{"equipment", "machinery", "appliance"},
			Category:    "product",
			Priority:    2,
		},
		{
			KPDCode:     "470000",
			Description: "Retail trade",
			Keywords:    []string{"retail", "goods", "merchandise"},
			Category:    "product",
			Priority:    1,
		},
		{
			KPDCode:     "106100",
			Description: "Animal and vegetable oils and fats",
			Keywords:    []string{"oil", "fat", "food ingredient"},
			Category:    "product",
			Priority:    2,
		},
		{
			KPDCode:     "107100",
			Description: "Bakery and farinaceous products",
			Keywords:    []string{"bread", "bakery", "pastry", "flour"},
			Category:    "product",
			Priority:    2,
		},
		{
			KPDCode:     "110000",
			Description: "Beverages",
			Keywords:    []string{"beverage", "drink", "juice", "water"},
			Category:    "product",
			Priority:    2,
		},
		{
			KPDCode:     "170000",
			Description: "Paper and paper products",
			Keywords:    []string{"paper", "cardboard", "stationery"},
			Category:    "product",
			Priority:    2,
		},
		{
			KPDCode:     "200000",
			Description: "Chemicals and chemical products",
			Keywords:    []string{"chemical", "cleaning", "detergent"},
			Category:    "product",
			Priority:    2,
		},
		{
			KPDCode:     "250000",
			Description: "Fabricated metal products",
			Keywords:    []string{"metal", "steel", "aluminum"},
			Category:    "product",
			Priority:    2,
		},
	}

	// General (uncategorized)
	p.kpdMap["general"] = []KPDRule{
		{
			KPDCode:     "999999",
			Description: "Other services",
			Keywords:    []string{"service"},
			Category:    "general",
			Priority:    0,
		},
		{
			KPDCode:     "999998",
			Description: "Other products",
			Keywords:    []string{"product", "goods"},
			Category:    "general",
			Priority:    0,
		},
	}
}

// Helper functions

var tokenizePattern = regexp.MustCompile(`[\s,.;:!?()]+`)

func tokenize(text string) []string {
	tokens := tokenizePattern.Split(text, -1)
	result := make([]string, 0, len(tokens))
	for _, token := range tokens {
		token = strings.TrimSpace(token)
		if token != "" {
			result = append(result, token)
		}
	}
	return result
}

func containsAny(text string, substrings []string) bool {
	textLower := strings.ToLower(text)
	for _, sub := range substrings {
		if strings.Contains(textLower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}
