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

// ErrUBLValidation represents an error during UBL validation
type ErrUBLValidation struct {
	Code     string
	Category string
	Field    string
	Message  string
}

func (e *ErrUBLValidation) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error [%s] in field '%s': %s", e.Code, e.Field, e.Message)
	}
	return fmt.Sprintf("validation error [%s]: %s", e.Code, e.Message)
}

// NewValidationError creates a new UBL validation error
func NewValidationError(code, category, field, message string) *ErrUBLValidation {
	return &ErrUBLValidation{
		Code:     code,
		Category: category,
		Field:    field,
		Message:  message,
	}
}

// ErrSchemaValidation represents an error during XSD schema validation
type ErrSchemaValidation struct {
	LineNumber int
	Column     int
	Message    string
}

func (e *ErrSchemaValidation) Error() string {
	if e.LineNumber > 0 {
		return fmt.Sprintf("schema validation error at line %d, column %d: %s", e.LineNumber, e.Column, e.Message)
	}
	return fmt.Sprintf("schema validation error: %s", e.Message)
}

// NewSchemaValidationError creates a new schema validation error
func NewSchemaValidationError(message string) *ErrSchemaValidation {
	return &ErrSchemaValidation{
		Message: message,
	}
}

// NewSchemaValidationErrorWithLocation creates a new schema validation error with location
func NewSchemaValidationErrorWithLocation(line, column int, message string) *ErrSchemaValidation {
	return &ErrSchemaValidation{
		LineNumber: line,
		Column:     column,
		Message:    message,
	}
}
