package mps

import (
	"fmt"
)

// ErrMPSLookup represents an error during MPS lookup
type ErrMPSLookup struct {
	MPSURL  string
	Message string
}

func (e *ErrMPSLookup) Error() string {
	return fmt.Sprintf("MPS lookup failed for '%s': %s", e.MPSURL, e.Message)
}

// NewMPSLookupError creates a new MPS lookup error
func NewMPSLookupError(mpsURL, message string) *ErrMPSLookup {
	return &ErrMPSLookup{
		MPSURL:  mpsURL,
		Message: message,
	}
}

// ErrMPSNotFound represents an error when metadata is not found at MPS
type ErrMPSNotFound struct {
	MPSURL string
}

func (e *ErrMPSNotFound) Error() string {
	return fmt.Sprintf("recipient metadata not found at MPS: %s", e.MPSURL)
}

// NewMPSNotFoundError creates a new MPS not found error
func NewMPSNotFoundError(mpsURL string) *ErrMPSNotFound {
	return &ErrMPSNotFound{
		MPSURL: mpsURL,
	}
}

// ErrMPSInvalidResponse represents an error when the MPS response is invalid
type ErrMPSInvalidResponse struct {
	Message string
}

func (e *ErrMPSInvalidResponse) Error() string {
	return fmt.Sprintf("invalid MPS response: %s", e.Message)
}

// NewMPSInvalidResponseError creates a new invalid response error
func NewMPSInvalidResponseError(message string) *ErrMPSInvalidResponse {
	return &ErrMPSInvalidResponse{
		Message: message,
	}
}

// ErrMPSUnavailable represents an error when MPS is unavailable
type ErrMPSUnavailable struct {
	MPSURL string
}

func (e *ErrMPSUnavailable) Error() string {
	return fmt.Sprintf("MPS service unavailable: %s", e.MPSURL)
}

// NewMPSUnavailableError creates a new MPS unavailable error
func NewMPSUnavailableError(mpsURL string) *ErrMPSUnavailable {
	return &ErrMPSUnavailable{
		MPSURL: mpsURL,
	}
}

// ErrMPSCircuitBreakerOpen represents an error when the circuit breaker is open
type ErrMPSCircuitBreakerOpen struct {
	MPSURL string
}

func (e *ErrMPSCircuitBreakerOpen) Error() string {
	return fmt.Sprintf("circuit breaker is open for MPS endpoint: %s", e.MPSURL)
}

// NewMPSCircuitBreakerOpenError creates a new circuit breaker open error
func NewMPSCircuitBreakerOpenError(mpsURL string) *ErrMPSCircuitBreakerOpen {
	return &ErrMPSCircuitBreakerOpen{
		MPSURL: mpsURL,
	}
}

// ErrMPSInvalidURL represents an error for invalid MPS URLs
type ErrMPSInvalidURL struct {
	URL string
}

func (e *ErrMPSInvalidURL) Error() string {
	return fmt.Sprintf("invalid MPS URL: %s", e.URL)
}

// NewMPSInvalidURLError creates a new invalid URL error
func NewMPSInvalidURLError(url string) *ErrMPSInvalidURL {
	return &ErrMPSInvalidURL{
		URL: url,
	}
}

// ErrMPSTimeout represents an error when MPS request times out
type ErrMPSTimeout struct {
	MPSURL string
}

func (e *ErrMPSTimeout) Error() string {
	return fmt.Sprintf("MPS request timed out: %s", e.MPSURL)
}

// NewMPSTimeoutError creates a new timeout error
func NewMPSTimeoutError(mpsURL string) *ErrMPSTimeout {
	return &ErrMPSTimeout{
		MPSURL: mpsURL,
	}
}
