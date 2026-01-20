package ai

import (
	"fmt"
)

// Error types for AI data minimization and residency enforcement.

// ErrMinimizationViolation is returned when data minimization requirements are violated.
type ErrMinimizationViolation struct {
	Field   string
	Reason  string
	Details map[string]interface{}
}

func (e *ErrMinimizationViolation) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("data minimization violation on field '%s': %s", e.Field, e.Reason)
	}
	return fmt.Sprintf("data minimization violation on field '%s'", e.Field)
}

// NewMinimizationViolation creates a new minimization violation error.
func NewMinimizationViolation(field, reason string) *ErrMinimizationViolation {
	return &ErrMinimizationViolation{
		Field:   field,
		Reason:  reason,
		Details: make(map[string]interface{}),
	}
}

// ErrResidencyViolation is returned when AI residency requirements are violated.
type ErrResidencyViolation struct {
	Provider string
	Reason   string
	Endpoint string
}

func (e *ErrResidencyViolation) Error() string {
	if e.Endpoint != "" {
		return fmt.Sprintf("AI residency violation: provider '%s' at '%s' - %s", e.Provider, e.Endpoint, e.Reason)
	}
	return fmt.Sprintf("AI residency violation: provider '%s' - %s", e.Provider, e.Reason)
}

// NewResidencyViolation creates a new residency violation error.
func NewResidencyViolation(provider, reason string) *ErrResidencyViolation {
	return &ErrResidencyViolation{
		Provider: provider,
		Reason:   reason,
	}
}

// ErrProviderNotRegistered is returned when an AI provider is not found.
type ErrProviderNotRegistered struct {
	Provider string
}

func (e *ErrProviderNotRegistered) Error() string {
	return fmt.Sprintf("AI provider '%s' is not registered", e.Provider)
}

// NewProviderNotRegistered creates a new provider not registered error.
func NewProviderNotRegistered(provider string) *ErrProviderNotRegistered {
	return &ErrProviderNotRegistered{
		Provider: provider,
	}
}

// ErrRequestTypeNotSupported is returned when an AI request type is not supported.
type ErrRequestTypeNotSupported struct {
	RequestType AIRequestType
}

func (e *ErrRequestTypeNotSupported) Error() string {
	return fmt.Sprintf("AI request type '%s' is not supported", e.RequestType)
}

// NewRequestTypeNotSupported creates a new request type not supported error.
func NewRequestTypeNotSupported(requestType AIRequestType) *ErrRequestTypeNotSupported {
	return &ErrRequestTypeNotSupported{
		RequestType: requestType,
	}
}

// ErrFullDataAccessDenied is returned when full data access is denied.
type ErrFullDataAccessDenied struct {
	Reason string
}

func (e *ErrFullDataAccessDenied) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("full data access denied: %s", e.Reason)
	}
	return "full data access denied"
}

// NewFullDataAccessDenied creates a new full data access denied error.
func NewFullDataAccessDenied(reason string) *ErrFullDataAccessDenied {
	return &ErrFullDataAccessDenied{
		Reason: reason,
	}
}
