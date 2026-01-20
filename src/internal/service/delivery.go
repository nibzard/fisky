package service

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"

	"fisky/src/pkg/ams"
	"fisky/src/pkg/mps"
)

// DeliveryService handles recipient discovery and eRačun deliverability checks.
// It combines AMS (Access Point Directory) and MPS (Metadata Publishing Service)
// to determine if an invoice can be sent as eRačun.
type DeliveryService struct {
	amsResolver *ams.Resolver
	mpsClient   *mps.Client
}

// NewDeliveryService creates a new delivery service
func NewDeliveryService(amsResolver *ams.Resolver, mpsClient *mps.Client) *DeliveryService {
	return &DeliveryService{
		amsResolver: amsResolver,
		mpsClient:   mpsClient,
	}
}

// NewDeliveryServiceLite creates a minimal delivery service for testing
func NewDeliveryServiceLite() *DeliveryService {
	return &DeliveryService{}
}

// DeliverabilityResult represents the result of a deliverability check
type DeliverabilityResult struct {
	// Deliverable indicates if eRačun can be sent to this recipient
	Deliverable bool `json:"deliverable"`

	// Reason provides a human-readable explanation
	Reason string `json:"reason,omitempty"`

	// ReasonCode is a machine-readable code for UI handling
	ReasonCode string `json:"reason_code,omitempty"`

	// RecipientOIB is the OIB that was checked
	RecipientOIB string `json:"recipient_oib"`

	// AMSURL is the MPS URL found in AMS (if discovered)
	AMSURL string `json:"ams_url,omitempty"`

	// ASEndpoint is the AS4 endpoint URL (if MPS lookup succeeded)
	ASEndpoint string `json:"as_endpoint,omitempty"`

	// AccessPointOIB is the OIB of the access point (if different from recipient)
	AccessPointOIB string `json:"access_point_oib,omitempty"`

	// CanUseFallback indicates if fallback (paper/eIzvještavanje) is available
	CanUseFallback bool `json:"can_use_fallback"`

	// CheckedAt is when the check was performed
	CheckedAt time.Time `json:"checked_at"`

	// Environment indicates which AMS environment was queried
	Environment ams.Environment `json:"environment"`
}

// Reason codes for deliverability results
const (
	ReasonCodeReady              = "READY"
	ReasonCodeMissingOIB         = "MISSING_OIB"
	ReasonCodeAMSNotFound        = "AMS_NOT_FOUND"
	ReasonCodeAMSQueryError      = "AMS_QUERY_ERROR"
	ReasonCodeMPSNotFound        = "MPS_NOT_FOUND"
	ReasonCodeMPSQueryError      = "MPS_QUERY_ERROR"
	ReasonCodeNetworkError       = "NETWORK_ERROR"
	ReasonCodeCircuitBreakerOpen = "CIRCUIT_BREAKER_OPEN"
)

// CheckDeliverability checks if a recipient can receive eRačun
// by performing AMS lookup and optionally MPS endpoint lookup.
func (s *DeliveryService) CheckDeliverability(ctx context.Context, recipientOIB string, lookupMPS bool) (*DeliverabilityResult, error) {
	if s.amsResolver == nil {
		return &DeliverabilityResult{
			Deliverable:    false,
			Reason:         "AMS resolver not configured",
			ReasonCode:     ReasonCodeAMSQueryError,
			RecipientOIB:   recipientOIB,
			CanUseFallback: false,
			CheckedAt:      time.Now(),
		}, nil
	}

	result := &DeliverabilityResult{
		RecipientOIB:   recipientOIB,
		CanUseFallback: true, // Fallback is always an option for non-discoverable recipients
		CheckedAt:      time.Now(),
		Environment:    s.amsResolver.GetConfig().Environment,
	}

	// Validate OIB
	if recipientOIB == "" {
		result.Deliverable = false
		result.Reason = "Recipient OIB is required for eRačun delivery"
		result.ReasonCode = ReasonCodeMissingOIB
		result.CanUseFallback = false
		return result, nil
	}

	// Step 1: AMS Lookup - discover the recipient's MPS URL
	amsURL, err := s.amsResolver.Lookup(recipientOIB)
	if err != nil {
		result.Deliverable = false
		result.CanUseFallback = true

		// Handle specific error types
		switch e := err.(type) {
		case *apperrors.ErrAMSNotFound:
			result.Reason = fmt.Sprintf("Recipient (OIB: %s) is not registered in AMS", recipientOIB)
			result.ReasonCode = ReasonCodeAMSNotFound
		case *apperrors.ErrAMSInvalidIdentifier:
			result.Reason = fmt.Sprintf("Invalid OIB format: %s", e.Reason)
			result.ReasonCode = ReasonCodeMissingOIB
			result.CanUseFallback = false
		case *apperrors.ErrAMSDNSQuery:
			result.Reason = fmt.Sprintf("DNS query failed: %s", e.Message)
			result.ReasonCode = ReasonCodeNetworkError
		case *apperrors.ErrAMSInvalidResponse:
			result.Reason = fmt.Sprintf("Invalid AMS response: %s", e.Message)
			result.ReasonCode = ReasonCodeAMSQueryError
		default:
			result.Reason = fmt.Sprintf("AMS lookup failed: %v", err)
			result.ReasonCode = ReasonCodeAMSQueryError
		}
		return result, nil
	}

	result.AMSURL = amsURL

	// If MPS lookup is not requested, we've confirmed discoverability
	if !lookupMPS {
		result.Deliverable = true
		result.Reason = "Recipient is discoverable in AMS"
		result.ReasonCode = ReasonCodeReady
		return result, nil
	}

	// Step 2: MPS Lookup - get the AS4 endpoint
	if s.mpsClient == nil {
		result.Deliverable = true
		result.Reason = "Recipient is discoverable in AMS (MPS lookup not configured)"
		result.ReasonCode = ReasonCodeReady
		return result, nil
	}

	endpointInfo, err := s.mpsClient.LookupEndpoint(ctx, amsURL)
	if err != nil {
		result.Deliverable = false
		result.CanUseFallback = true

		// Handle specific error types
		switch e := err.(type) {
		case *mps.ErrMPSCircuitBreakerOpen:
			result.Reason = "MPS service temporarily unavailable (circuit breaker open)"
			result.ReasonCode = ReasonCodeCircuitBreakerOpen
		case *mps.ErrMPSNotFound:
			result.Reason = "Recipient found in AMS but metadata not available at MPS"
			result.ReasonCode = ReasonCodeMPSNotFound
		case *mps.ErrMPSInvalidResponse:
			result.Reason = "Recipient found in AMS but metadata format is invalid"
			result.ReasonCode = ReasonCodeMPSQueryError
		case *mps.ErrMPSLookup:
			result.Reason = fmt.Sprintf("MPS lookup failed: %s", e.Message)
			result.ReasonCode = ReasonCodeMPSQueryError
		case *mps.ErrMPSInvalidURL:
			result.Reason = "Invalid MPS URL configuration"
			result.ReasonCode = ReasonCodeMPSQueryError
			result.CanUseFallback = false
		case *mps.ErrMPSTimeout:
			result.Reason = "MPS request timed out - please try again"
			result.ReasonCode = ReasonCodeNetworkError
		default:
			result.Reason = fmt.Sprintf("MPS lookup failed: %v", err)
			result.ReasonCode = ReasonCodeMPSQueryError
		}
		return result, nil
	}

	result.Deliverable = true
	result.ASEndpoint = endpointInfo.GetAS4Endpoint()
	result.AccessPointOIB = endpointInfo.GetAccessPointOIB()
	result.Reason = "Recipient can receive eRačun via AS4"
	result.ReasonCode = ReasonCodeReady

	return result, nil
}

// CheckInvoiceDeliverability checks if an invoice can be sent as eRačun
// This combines business rule validation with recipient discovery
func (s *DeliveryService) CheckInvoiceDeliverability(ctx context.Context, invoice *models.Invoice, invoiceService *InvoiceService) (*DeliverabilityResult, []error, error) {
	result := &DeliverabilityResult{
		RecipientOIB:   invoice.Customer.OIB,
		CanUseFallback: true,
		CheckedAt:      time.Now(),
	}

	// First, validate the invoice itself
	var validationErrors []error
	if invoiceService != nil {
		validationErrors = invoiceService.ValidateForSend(invoice)
	} else {
		// Basic validation if no service provided
		validationErrors = s.basicInvoiceValidation(invoice)
	}

	// Check if customer is domestic (only domestic recipients need AMS lookup)
	if !invoice.CustomerIsDomestic() {
		result.Deliverable = true
		result.Reason = "International recipient (no AMS check required)"
		result.ReasonCode = ReasonCodeReady
		return result, validationErrors, nil
	}

	// For domestic recipients, perform AMS discovery
	deliverability, err := s.CheckDeliverability(ctx, invoice.Customer.OIB, true)
	if err != nil {
		return nil, validationErrors, fmt.Errorf("deliverability check failed: %w", err)
	}

	// Merge validation results
	deliverability.RecipientOIB = invoice.Customer.OIB

	// Even if invoice is valid, it can only be sent as eRačun if recipient is discoverable
	if len(validationErrors) > 0 {
		deliverability.Deliverable = false
		deliverability.Reason = "Invoice validation failed"
		deliverability.ReasonCode = "VALIDATION_FAILED"
	}

	return deliverability, validationErrors, nil
}

// QuickCanSend performs a fast check if an invoice can be sent as eRačun
// Returns (canSend, reason)
func (s *DeliveryService) QuickCanSend(ctx context.Context, recipientOIB string) (bool, string) {
	result, err := s.CheckDeliverability(ctx, recipientOIB, false)
	if err != nil {
		return false, fmt.Sprintf("Unable to check deliverability: %v", err)
	}

	if !result.Deliverable && result.CanUseFallback {
		return false, fmt.Sprintf("%s (fallback available)", result.Reason)
	}

	return result.Deliverable, result.Reason
}

// GetASEndpoint returns the AS4 endpoint for a recipient
// Returns empty string if not discoverable
func (s *DeliveryService) GetASEndpoint(ctx context.Context, recipientOIB string) (string, error) {
	result, err := s.CheckDeliverability(ctx, recipientOIB, true)
	if err != nil {
		return "", err
	}

	if !result.Deliverable {
		return "", fmt.Errorf("recipient not deliverable: %s", result.Reason)
	}

	return result.ASEndpoint, nil
}

// SetEnvironment switches the AMS environment (demo/prod)
func (s *DeliveryService) SetEnvironment(env ams.Environment) {
	if s.amsResolver != nil {
		s.amsResolver.SetConfig(&ams.Config{
			Environment:        env,
			CacheTTL:           s.amsResolver.GetConfig().CacheTTL,
			NegativeCacheTTL:   s.amsResolver.GetConfig().NegativeCacheTTL,
			DNSQueryTimeout:    s.amsResolver.GetConfig().DNSQueryTimeout,
		})
	}
}

// ClearCache clears the AMS resolver cache
func (s *DeliveryService) ClearCache() {
	if s.amsResolver != nil {
		s.amsResolver.ClearCache()
	}
}

// basicInvoiceValidation performs basic invoice validation when InvoiceService is not available
func (s *DeliveryService) basicInvoiceValidation(invoice *models.Invoice) []error {
	var errors []error

	if invoice.Customer.OIB == "" {
		errors = append(errors, fmt.Errorf("customer OIB is required"))
	}

	if len(invoice.Lines) == 0 {
		errors = append(errors, fmt.Errorf("at least one line item is required"))
	}

	if !invoice.HasKPDComplete() {
		errors = append(errors, fmt.Errorf("all line items must have KPD codes"))
	}

	return errors
}
