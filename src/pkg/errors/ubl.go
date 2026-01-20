package errors

import (
	"fmt"
)

// ErrUBLGeneration represents an error during UBL XML generation
type ErrUBLGeneration struct {
	Field   string
	Message string
}

func (e *ErrUBLGeneration) Error() string {
	return fmt.Sprintf("UBL generation error for field '%s': %s", e.Field, e.Message)
}

// NewUBLGenerationError creates a new UBL generation error
func NewUBLGenerationError(field, message string) *ErrUBLGeneration {
	return &ErrUBLGeneration{
		Field:   field,
		Message: message,
	}
}

// ErrInvalidProfile represents an error with an invalid profile configuration
type ErrInvalidProfile struct {
	ProfileID string
	Message   string
}

func (e *ErrInvalidProfile) Error() string {
	return fmt.Sprintf("invalid profile '%s': %s", e.ProfileID, e.Message)
}

// NewInvalidProfileError creates a new invalid profile error
func NewInvalidProfileError(profileID, message string) *ErrInvalidProfile {
	return &ErrInvalidProfile{
		ProfileID: profileID,
		Message:   message,
	}
}

// ErrUnsupportedInvoiceType represents an error for unsupported invoice types
type ErrUnsupportedInvoiceType struct {
	InvoiceType string
}

func (e *ErrUnsupportedInvoiceType) Error() string {
	return fmt.Sprintf("unsupported invoice type: %s", e.InvoiceType)
}

// NewUnsupportedInvoiceTypeError creates a new unsupported invoice type error
func NewUnsupportedInvoiceTypeError(invoiceType string) *ErrUnsupportedInvoiceType {
	return &ErrUnsupportedInvoiceType{
		InvoiceType: invoiceType,
	}
}
