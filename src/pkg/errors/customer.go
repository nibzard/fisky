package errors

import (
	"errors"
	"fmt"
)

var (
	// Customer errors
	ErrCustomerNotFound        = errors.New("customer not found")
	ErrCustomerInactive        = errors.New("customer is inactive")
	ErrCustomerBlocked         = errors.New("customer is blocked")
	ErrCustomerDeleted         = errors.New("customer is deleted")
	ErrCustomerExists          = errors.New("customer with this OIB already exists")
	ErrInvalidCustomerID       = errors.New("invalid customer ID")
	ErrCustomerNameRequired    = errors.New("customer name is required")
	ErrInvalidCustomerType     = errors.New("invalid customer type")
	ErrInvalidCustomerStatus   = errors.New("invalid customer status")
	ErrCustomerHasInvoices     = errors.New("customer has associated invoices and cannot be deleted")

	// OIB errors
	ErrOIBInvalid    = errors.New("OIB is invalid")
	ErrOIBRequired   = errors.New("OIB is required for domestic customers")
	ErrOIBChecksum   = errors.New("OIB checksum validation failed")
	ErrOIBFormat     = errors.New("OIB must be 11 digits")

	// Customer address/contact errors
	ErrAddressRequired    = errors.New("address is required")
	ErrInvalidCountryCode = errors.New("invalid country code")
)

// CustomerError wraps an error with customer context
type CustomerError struct {
	Err        error
	CustomerID string
	TenantID   string
	OIB        string
	Context    string
}

func (e *CustomerError) Error() string {
	if e.TenantID != "" {
		if e.OIB != "" {
			return fmt.Sprintf("tenant %s customer %s (OIB: %s): %s: %v", e.TenantID, e.CustomerID, e.OIB, e.Context, e.Err)
		}
		return fmt.Sprintf("tenant %s customer %s: %s: %v", e.TenantID, e.CustomerID, e.Context, e.Err)
	}
	return fmt.Sprintf("customer %s: %s: %v", e.CustomerID, e.Context, e.Err)
}

func (e *CustomerError) Unwrap() error {
	return e.Err
}

// NewCustomerError creates a new customer-scoped error
func NewCustomerError(tenantID, customerID, context string, err error) *CustomerError {
	return &CustomerError{
		TenantID:  tenantID,
		CustomerID: customerID,
		Context:   context,
		Err:       err,
	}
}

// NewCustomerErrorWithOIB creates a new customer-scoped error with OIB context
func NewCustomerErrorWithOIB(tenantID, customerID, oib, context string, err error) *CustomerError {
	return &CustomerError{
		TenantID:  tenantID,
		CustomerID: customerID,
		OIB:       oib,
		Context:   context,
		Err:       err,
	}
}

// IsCustomerError checks if an error is a CustomerError
func IsCustomerError(err error) bool {
	_, ok := err.(*CustomerError)
	return ok
}

// CustomerValidationError represents a detailed customer validation error
type CustomerValidationError struct {
	Field   string
	Message string
	OIB     string
	Context string
}

func (e *CustomerValidationError) Error() string {
	if e.Context != "" {
		return fmt.Sprintf("customer validation failed on %s: %s (OIB: %s, context: %s)", e.Field, e.Message, e.OIB, e.Context)
	}
	if e.OIB != "" {
		return fmt.Sprintf("customer validation failed on %s: %s (OIB: %s)", e.Field, e.Message, e.OIB)
	}
	return fmt.Sprintf("customer validation failed on %s: %s", e.Field, e.Message)
}

// NewCustomerValidationError creates a new customer validation error
func NewCustomerValidationError(field, message, oib string) *CustomerValidationError {
	return &CustomerValidationError{
		Field:   field,
		Message: message,
		OIB:     oib,
	}
}

// NewCustomerValidationErrorWithContext creates a new customer validation error with context
func NewCustomerValidationErrorWithContext(field, message, oib, context string) *CustomerValidationError {
	return &CustomerValidationError{
		Field:   field,
		Message: message,
		OIB:     oib,
		Context: context,
	}
}

// OIBValidationError represents an OIB validation error with details
type OIBValidationError struct {
	OIB        string
	Reason     string
	CheckDigit int
}

func (e *OIBValidationError) Error() string {
	if e.CheckDigit > 0 {
		return fmt.Sprintf("OIB '%s' is invalid: %s (expected check digit: %d)", e.OIB, e.Reason, e.CheckDigit)
	}
	return fmt.Sprintf("OIB '%s' is invalid: %s", e.OIB, e.Reason)
}

// NewOIBValidationError creates a new OIB validation error
func NewOIBValidationError(oib, reason string) *OIBValidationError {
	return &OIBValidationError{
		OIB:    oib,
		Reason: reason,
	}
}

// NewOIBValidationErrorWithCheckDigit creates a new OIB validation error with expected check digit
func NewOIBValidationErrorWithCheckDigit(oib, reason string, checkDigit int) *OIBValidationError {
	return &OIBValidationError{
		OIB:        oib,
		Reason:     reason,
		CheckDigit: checkDigit,
	}
}
