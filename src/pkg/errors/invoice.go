package errors

import (
	"errors"
	"fmt"
)

var (
	// Invoice validation errors
	ErrInvoiceNotFound        = errors.New("invoice not found")
	ErrInvoiceInvalid         = errors.New("invoice validation failed")
	ErrInvoiceDeleted         = errors.New("invoice is deleted")
	ErrInvoiceAlreadySent     = errors.New("invoice already sent")
	ErrInvoiceNotEditable     = errors.New("invoice cannot be edited in current state")
	ErrInvalidInvoiceNumber   = errors.New("invalid invoice number")
	ErrDuplicateInvoiceNumber = errors.New("invoice number already exists")

	// Numbering errors
	ErrNumberingSchemeInvalid = errors.New("invoice numbering scheme is invalid")
	ErrNumberingGapDetected   = errors.New("gap detected in invoice numbering sequence")
	ErrNumberingSequenceExhausted = errors.New("invoice numbering sequence exhausted")
	ErrNumberingYearMismatch  = errors.New("invoice number year does not match issue date")

	// KPD errors
	ErrKPDRequired      = errors.New("KPD code is required for eRačun compliance")
	ErrKPDInvalidLength = errors.New("KPD code must be 6 digits")
	ErrKPDInvalid       = errors.New("KPD code is invalid")

	// Party errors
	ErrPartyMissing      = errors.New("party information is required")
	ErrOIBRequired       = errors.New("OIB is required for domestic invoices")
	ErrOIBInvalid        = errors.New("OIB is invalid")
	ErrAddressRequired   = errors.New("address is required")

	// Date errors
	ErrIssueDateRequired    = errors.New("issue date is required")
	ErrDueDateRequired      = errors.New("due date is required for fiscalization")
	ErrInvalidDateRange     = errors.New("invalid date range")
	ErrInvoiceDateAfterDue = errors.New("invoice date cannot be after due date")

	// Line item errors
	ErrLineItemRequired      = errors.New("at least one line item is required")
	ErrLineInvalidQuantity   = errors.New("line item quantity must be positive")
	ErrLineInvalidUnitPrice  = errors.New("line item unit price cannot be negative")
	ErrLineInvalidVATRate    = errors.New("line item VAT rate is invalid")
	ErrLineDescriptionRequired = errors.New("line item description is required")

	// Totals errors
	ErrTotalsMismatch    = errors.New("calculated totals do not match provided totals")
	ErrVATCalculation    = errors.New("VAT calculation error")
	ErrNegativeAmount    = errors.New("amount cannot be negative")

	// Delivery errors
	ErrRecipientNotDiscoverable = errors.New("recipient not discoverable in AMS")
	ErrDeliveryFailed           = errors.New("invoice delivery failed")
	ErrAS4Error                 = errors.New("AS4 gateway error")

	// Fallback errors
	ErrFallbackNotApplicable    = errors.New("fallback is not applicable for this invoice")
	ErrFallbackAlreadyInitiated = errors.New("fallback has already been initiated")
	ErrFallbackInvalidStatus    = errors.New("invoice cannot enter fallback flow from current status")

	// Fiscalization errors
	ErrFiscalizationRequired = errors.New("fiscalization is required")
	ErrFiscalizationFailed   = errors.New("fiscalization failed")
	ErrCertificateRequired   = errors.New("certificate required for fiscalization")
	ErrCertificateExpired    = errors.New("certificate has expired")
	ErrFiscalizationSLA      = errors.New("fiscalization SLA exceeded")

	// Reporting errors
	ErrReportingFailed    = errors.New("reporting failed")
	ErrReportDeadlineMissed = errors.New("monthly report deadline missed")
)

// Additional invoice error types for accept/reject operations

// ErrInvoiceNotFound is returned when an invoice cannot be found
type ErrInvoiceNotFound struct {
	InvoiceID string
	Err       error
}

func (e *ErrInvoiceNotFound) Error() string {
	return fmt.Sprintf("invoice not found: %s", e.InvoiceID)
}

func (e *ErrInvoiceNotFound) Unwrap() error {
	return e.Err
}

// ErrInvoiceNotAcceptable is returned when an invoice cannot be accepted
type ErrInvoiceNotAcceptable struct {
	InvoiceID string
	Status    string
	Reason    string
}

func (e *ErrInvoiceNotAcceptable) Error() string {
	if e.Status != "" {
		return fmt.Sprintf("invoice %s not acceptable (status: %s): %s", e.InvoiceID, e.Status, e.Reason)
	}
	return fmt.Sprintf("invoice %s not acceptable: %s", e.InvoiceID, e.Reason)
}

// InvoiceValidationError represents a detailed validation error
type InvoiceValidationError struct {
	Field   string
	Message string
	Context string
}

func (e *InvoiceValidationError) Error() string {
	if e.Context != "" {
		return fmt.Sprintf("invoice validation failed on %s: %s (context: %s)", e.Field, e.Message, e.Context)
	}
	return fmt.Sprintf("invoice validation failed on %s: %s", e.Field, e.Message)
}

// NewInvoiceValidationError creates a new invoice validation error
func NewInvoiceValidationError(field, message, context string) *InvoiceValidationError {
	return &InvoiceValidationError{
		Field:   field,
		Message: message,
		Context: context,
	}
}

// InvoiceError wraps an error with invoice context
type InvoiceError struct {
	Err        error
	InvoiceID  string
	TenantID   string
	InvoiceNumber string
	Context    string
}

func (e *InvoiceError) Error() string {
	if e.InvoiceNumber != "" {
		return fmt.Sprintf("invoice %s (tenant %s): %s: %v", e.InvoiceNumber, e.TenantID, e.Context, e.Err)
	}
	return fmt.Sprintf("invoice %s (tenant %s): %s: %v", e.InvoiceID, e.TenantID, e.Context, e.Err)
}

func (e *InvoiceError) Unwrap() error {
	return e.Err
}

// NewInvoiceError creates a new invoice-scoped error
func NewInvoiceError(invoiceID, tenantID, invoiceNumber, context string, err error) *InvoiceError {
	return &InvoiceError{
		Err:        err,
		InvoiceID:  invoiceID,
		TenantID:   tenantID,
		InvoiceNumber: invoiceNumber,
		Context:    context,
	}
}

// IsInvoiceError checks if an error is an InvoiceError
func IsInvoiceError(err error) bool {
	_, ok := err.(*InvoiceError)
	return ok
}

// KPDValidationError represents a KPD code validation error
type KPDValidationError struct {
	KPDCode  string
	LineID   int
	Reason   string
}

func (e *KPDValidationError) Error() string {
	return fmt.Sprintf("KPD validation failed on line %d: code '%s': %s", e.LineID, e.KPDCode, e.Reason)
}

// NewKPDValidationError creates a new KPD validation error
func NewKPDValidationError(kpdCode string, lineID int, reason string) *KPDValidationError {
	return &KPDValidationError{
		KPDCode: kpdCode,
		LineID:  lineID,
		Reason:  reason,
	}
}
