package ai

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Line drafting confidence thresholds
const (
	MaxLineDraftConfidence = 0.95 // Maximum confidence cap for line drafting
)

// LineDraftingInput contains the user prompt and optional defaults.
type LineDraftingInput struct {
	TenantID  string  `json:"tenant_id"`
	UserID    string  `json:"user_id,omitempty"`
	Provider  string  `json:"provider,omitempty"`
	Text      string  `json:"text"`
	Currency  string  `json:"currency,omitempty"`
	VATRate   float64 `json:"vat_rate,omitempty"`
	Unit      string  `json:"unit,omitempty"`
	Quantity  float64 `json:"quantity,omitempty"`
	UnitPrice float64 `json:"unit_price,omitempty"`
}

// LineDraftSuggestion represents a suggested invoice line that requires confirmation.
type LineDraftSuggestion struct {
	Description         string    `json:"description"`
	Quantity            float64   `json:"quantity"`
	Unit                string    `json:"unit,omitempty"`
	UnitPrice           float64   `json:"unit_price"`
	VATRate             float64   `json:"vat_rate,omitempty"`
	Currency            string    `json:"currency,omitempty"`
	Confidence          float64   `json:"confidence"`
	SourceText          string    `json:"source_text,omitempty"`
	RequiresConfirmation bool     `json:"requires_confirmation"`
	Confirmed           bool      `json:"confirmed"`
	ConfirmedBy         string    `json:"confirmed_by,omitempty"`
	ConfirmedAt         *time.Time `json:"confirmed_at,omitempty"`
	Warnings            []string  `json:"warnings,omitempty"`
}

// Confirm marks the suggestion as user-confirmed.
func (s *LineDraftSuggestion) Confirm(userID string) {
	now := time.Now()
	s.Confirmed = true
	s.RequiresConfirmation = false
	s.ConfirmedBy = userID
	s.ConfirmedAt = &now
}

// LineDraftingResult captures the AI request and suggestions.
type LineDraftingResult struct {
	Request     *AIRequest            `json:"request,omitempty"`
	Suggestions []LineDraftSuggestion `json:"suggestions"`
}

// LineDraftingProvider generates line draft suggestions.
type LineDraftingProvider interface {
	Name() string
	DraftLines(ctx context.Context, input LineDraftingInput) ([]LineDraftSuggestion, error)
}

// LineDraftingProviderInfo exposes residency metadata for a provider.
type LineDraftingProviderInfo interface {
	ProviderInfo() *AIProvider
}

// LineDraftingService coordinates data minimization, residency checks, and drafting.
type LineDraftingService struct {
	dataService *AIDataService
	provider    LineDraftingProvider
}

// NewLineDraftingService creates a new line drafting service.
func NewLineDraftingService(dataService *AIDataService, provider LineDraftingProvider) (*LineDraftingService, error) {
	if provider == nil {
		return nil, fmt.Errorf("line drafting provider is required")
	}
	if dataService == nil {
		dataService = NewAIDataService(DefaultAIConfig())
	}
	return &LineDraftingService{
		dataService: dataService,
		provider:    provider,
	}, nil
}

// DraftLines creates draft line suggestions that require human confirmation.
func (s *LineDraftingService) DraftLines(ctx context.Context, input LineDraftingInput) (*LineDraftingResult, error) {
	if s == nil || s.provider == nil {
		return nil, fmt.Errorf("line drafting provider is not configured")
	}
	if strings.TrimSpace(input.Text) == "" {
		return nil, fmt.Errorf("input text is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	providerName := s.provider.Name()
	if providerName == "" {
		return nil, fmt.Errorf("line drafting provider name is empty")
	}
	if input.Provider != "" && input.Provider != providerName {
		return nil, fmt.Errorf("requested provider '%s' does not match configured provider '%s'", input.Provider, providerName)
	}

	if infoProvider, ok := s.provider.(LineDraftingProviderInfo); ok && s.dataService != nil {
		if providerInfo := infoProvider.ProviderInfo(); providerInfo != nil {
			_ = s.dataService.RegisterProvider(providerInfo)
		}
	}

	var request *AIRequest
	if s.dataService != nil {
		data := map[string]interface{}{
			"tenant_id":  input.TenantID,
			"description": input.Text,
		}
		if input.Quantity > 0 {
			data["quantity"] = input.Quantity
		}
		if input.UnitPrice > 0 {
			data["unit_price"] = input.UnitPrice
		}
		if input.VATRate > 0 {
			data["vat_rate"] = input.VATRate
		}
		if input.Currency != "" {
			data["currency"] = input.Currency
		}

		req, err := s.dataService.PrepareRequest(ctx, RequestTypeLineDrafting, providerName, input.TenantID, input.UserID, data)
		if err != nil {
			return nil, err
		}
		request = req
	}

	suggestions, err := s.provider.DraftLines(ctx, input)
	if err != nil {
		return nil, err
	}

	for i := range suggestions {
		suggestions[i].RequiresConfirmation = true
		suggestions[i].Confirmed = false
	}

	return &LineDraftingResult{
		Request:     request,
		Suggestions: suggestions,
	}, nil
}

// RuleBasedLineDraftingProvider uses simple parsing for suggestions.
type RuleBasedLineDraftingProvider struct {
	name string
}

// NewRuleBasedLineDraftingProvider creates a local rule-based provider.
func NewRuleBasedLineDraftingProvider() *RuleBasedLineDraftingProvider {
	return &RuleBasedLineDraftingProvider{name: "rule-based"}
}

// Name returns the provider name.
func (p *RuleBasedLineDraftingProvider) Name() string {
	if p == nil || p.name == "" {
		return "rule-based"
	}
	return p.name
}

// ProviderInfo returns metadata for residency checks.
func (p *RuleBasedLineDraftingProvider) ProviderInfo() *AIProvider {
	name := p.Name()
	return &AIProvider{
		Name:      name,
		Endpoint:  "https://local.ai.eu",
		Region:    "eu",
		IsEUBased: true,
	}
}

// DraftLines creates a single suggested line item from the input text.
func (p *RuleBasedLineDraftingProvider) DraftLines(ctx context.Context, input LineDraftingInput) ([]LineDraftSuggestion, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	text := strings.TrimSpace(input.Text)
	if text == "" {
		return nil, fmt.Errorf("input text is required")
	}

	description := text
	warnings := []string{}

	quantity, unit, description, qtyFound := parseQuantityUnit(description)
	unitPrice, currency, description, priceFound := parseUnitPrice(description)
	vatRate, description, vatFound := parseVATRate(description)

	if quantity <= 0 {
		if input.Quantity > 0 {
			quantity = input.Quantity
		} else {
			quantity = 1
			warnings = append(warnings, "quantity_defaulted")
		}
	}

	if unit == "" {
		if input.Unit != "" {
			unit = strings.ToUpper(strings.TrimSpace(input.Unit))
		} else {
			unit = "EA"
		}
	}

	if unitPrice < 0 {
		return nil, fmt.Errorf("unit price cannot be negative")
	}
	if unitPrice == 0 {
		if input.UnitPrice > 0 {
			unitPrice = input.UnitPrice
		} else {
			warnings = append(warnings, "unit_price_missing")
		}
	}

	if currency == "" {
		if input.Currency != "" {
			currency = strings.ToUpper(strings.TrimSpace(input.Currency))
		} else {
			currency = "EUR"
		}
	}

	if vatRate == 0 && input.VATRate > 0 {
		vatRate = input.VATRate
	}

	description = normalizeWhitespace(description)
	if description == "" {
		description = text
	}

	confidence := 0.4
	if qtyFound || input.Quantity > 0 {
		confidence += 0.2
	}
	if priceFound || input.UnitPrice > 0 {
		confidence += 0.2
	}
	if currency != "" {
		confidence += 0.1
	}
	if vatFound || input.VATRate > 0 {
		confidence += 0.1
	}
	if confidence > MaxLineDraftConfidence {
		confidence = MaxLineDraftConfidence
	}

	suggestion := LineDraftSuggestion{
		Description:          description,
		Quantity:             quantity,
		Unit:                 unit,
		UnitPrice:            unitPrice,
		VATRate:              vatRate,
		Currency:             currency,
		Confidence:           confidence,
		SourceText:           text,
		RequiresConfirmation: true,
		Confirmed:            false,
		Warnings:             warnings,
	}

	return []LineDraftSuggestion{suggestion}, nil
}

var quantityUnitPattern = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*(h|hr|hrs|hour|hours|day|days|d|kom|pcs|pc|piece|pieces|kg|g|m|km|l|liter|litre)\b`)
var quantityXPattern = regexp.MustCompile(`(?i)(\d+(?:[.,]\d+)?)\s*x\b`)
var priceAtPattern = regexp.MustCompile(`(?i)(?:@| at )\s*([0-9]+(?:[.,][0-9]+)?)\s*([a-z]{3}|eur|euro|usd|hrk|kn)?`)
var priceCurrencyPattern = regexp.MustCompile(`(?i)\b([0-9]+(?:[.,][0-9]+)?)\s*(eur|euro|usd|hrk|kn)\b`)
var vatPattern = regexp.MustCompile(`(?i)\b(?:vat|pdv)?\s*([0-9]+(?:[.,][0-9]+)?)\s*%\b`)

func parseQuantityUnit(text string) (float64, string, string, bool) {
	if match := quantityUnitPattern.FindStringSubmatchIndex(text); match != nil {
		quantity, err := parseNumber(text[match[2]:match[3]])
		if err != nil {
			return 0, "", text, false
		}
		unitToken := strings.ToLower(text[match[4]:match[5]])
		unit := mapUnit(unitToken)
		cleaned := removeRange(text, match[0], match[1])
		return quantity, unit, cleaned, true
	}

	if match := quantityXPattern.FindStringSubmatchIndex(text); match != nil {
		quantity, err := parseNumber(text[match[2]:match[3]])
		if err != nil {
			return 0, "", text, false
		}
		cleaned := removeRange(text, match[0], match[1])
		return quantity, "EA", cleaned, true
	}

	return 0, "", text, false
}

func parseUnitPrice(text string) (float64, string, string, bool) {
	if match := priceAtPattern.FindStringSubmatchIndex(text); match != nil {
		price, err := parseNumber(text[match[2]:match[3]])
		if err != nil {
			return 0, "", text, false
		}
		currencyToken := ""
		if len(match) >= 6 && match[4] != -1 {
			currencyToken = text[match[4]:match[5]]
		}
		currency := parseCurrencyToken(currencyToken)
		cleaned := removeRange(text, match[0], match[1])
		return price, currency, cleaned, true
	}

	if match := priceCurrencyPattern.FindStringSubmatchIndex(text); match != nil {
		price, err := parseNumber(text[match[2]:match[3]])
		if err != nil {
			return 0, "", text, false
		}
		currency := parseCurrencyToken(text[match[4]:match[5]])
		cleaned := removeRange(text, match[0], match[1])
		return price, currency, cleaned, true
	}

	return 0, "", text, false
}

func parseVATRate(text string) (float64, string, bool) {
	if match := vatPattern.FindStringSubmatchIndex(text); match != nil {
		rate, err := parseNumber(text[match[2]:match[3]])
		if err != nil {
			return 0, text, false
		}
		cleaned := removeRange(text, match[0], match[1])
		return rate, cleaned, true
	}
	return 0, text, false
}

func mapUnit(token string) string {
	switch token {
	case "h", "hr", "hrs", "hour", "hours":
		return "HUR"
	case "day", "days", "d":
		return "DAY"
	case "kom", "pcs", "pc", "piece", "pieces":
		return "EA"
	case "kg":
		return "KGM"
	case "g":
		return "GRM"
	case "m":
		return "MTR"
	case "km":
		return "KMT"
	case "l", "liter", "litre":
		return "LTR"
	default:
		return ""
	}
}

func parseCurrencyToken(token string) string {
	switch strings.ToLower(strings.TrimSpace(token)) {
	case "eur", "euro":
		return "EUR"
	case "usd":
		return "USD"
	case "hrk", "kn":
		return "HRK"
	default:
		return ""
	}
}

func parseNumber(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.ReplaceAll(raw, ",", ".")
	return strconv.ParseFloat(raw, 64)
}

func removeRange(text string, start, end int) string {
	if start < 0 || end > len(text) || start >= end {
		return text
	}
	return strings.TrimSpace(text[:start] + " " + text[end:])
}

func normalizeWhitespace(text string) string {
	fields := strings.Fields(text)
	return strings.TrimSpace(strings.Join(fields, " "))
}
