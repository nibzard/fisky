package errors

import "fmt"

var (
	// Payment-related errors
	ErrPaymentNotFound       = New(ErrorCodeNotFound, "payment not found", "")
	ErrPaymentAlreadyReported = New(ErrorCodeConflict, "payment already reported", "")
	ErrPaymentInvalidAmount  = New(ErrorCodeInvalid, "payment amount must be positive", "")
)

// NewPaymentNotFoundError creates an error for a missing payment
func NewPaymentNotFoundError(id string) *Error {
	return &Error{
		Code:    ErrorCodeNotFound,
		Message: "payment not found",
		Details: map[string]interface{}{"payment_id": id},
	}
}

// NewPaymentValidationError creates an error for payment validation failures
func NewPaymentValidationError(field, reason string) *Error {
	return &Error{
		Code:    ErrorCodeInvalid,
		Message: fmt.Sprintf("payment validation failed: %s", reason),
		Details: map[string]interface{}{"field": field},
	}
}
