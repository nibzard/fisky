package errors

import (
	"fmt"
)

// B2G-related error types

// ErrB2GInvalidMessage is returned when the B2G message is invalid
type ErrB2GInvalidMessage struct {
	Field   string
	Message string
}

func (e *ErrB2GInvalidMessage) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("invalid B2G message: %s", e.Message)
	}
	return fmt.Sprintf("invalid B2G message: field %s is required", e.Field)
}

// IsErrB2GInvalidMessage checks if an error is ErrB2GInvalidMessage
func IsErrB2GInvalidMessage(err error) bool {
	_, ok := err.(*ErrB2GInvalidMessage)
	return ok
}

// ErrB2GInvalidSupplierID is returned when the supplier ID format is invalid
type ErrB2GInvalidSupplierID struct {
	SupplierID string
	Reason     string
}

func (e *ErrB2GInvalidSupplierID) Error() string {
	return fmt.Sprintf("invalid supplier ID format '%s': %s", e.SupplierID, e.Reason)
}

// IsErrB2GInvalidSupplierID checks if an error is ErrB2GInvalidSupplierID
func IsErrB2GInvalidSupplierID(err error) bool {
	_, ok := err.(*ErrB2GInvalidSupplierID)
	return ok
}

// ErrB2GInvalidBuyerID is returned when the buyer ID format is invalid
type ErrB2GInvalidBuyerID struct {
	BuyerID string
	Reason  string
}

func (e *ErrB2GInvalidBuyerID) Error() string {
	return fmt.Sprintf("invalid buyer ID format '%s': %s", e.BuyerID, e.Reason)
}

// IsErrB2GInvalidBuyerID checks if an error is ErrB2GInvalidBuyerID
func IsErrB2GInvalidBuyerID(err error) bool {
	_, ok := err.(*ErrB2GInvalidBuyerID)
	return ok
}

// ErrB2GNotRegistered is returned when the tenant is not registered for B2G
type ErrB2GNotRegistered struct {
	TenantID string
}

func (e *ErrB2GNotRegistered) Error() string {
	return fmt.Sprintf("tenant %s is not registered for B2G invoicing", e.TenantID)
}

// IsErrB2GNotRegistered checks if an error is ErrB2GNotRegistered
func IsErrB2GNotRegistered(err error) bool {
	_, ok := err.(*ErrB2GNotRegistered)
	return ok
}

// ErrB2GConnectionFailed is returned when the connection to FINA fails
type ErrB2GConnectionFailed struct {
	Reason string
	Err    error
}

func (e *ErrB2GConnectionFailed) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("B2G connection failed: %s: %v", e.Reason, e.Err)
	}
	return fmt.Sprintf("B2G connection failed: %s", e.Reason)
}

func (e *ErrB2GConnectionFailed) Unwrap() error {
	return e.Err
}

// IsErrB2GConnectionFailed checks if an error is ErrB2GConnectionFailed
func IsErrB2GConnectionFailed(err error) bool {
	_, ok := err.(*ErrB2GConnectionFailed)
	return ok
}

// ErrB2GMessageRejected is returned when FINA rejects the message
type ErrB2GMessageRejected struct {
	MessageID   string
	StatusCode  int
	StatusText  string
	ErrorCode   string
	Description string
}

func (e *ErrB2GMessageRejected) Error() string {
	if e.ErrorCode != "" {
		return fmt.Sprintf("B2G message %s rejected: [%d] %s - %s: %s", e.MessageID, e.StatusCode, e.StatusText, e.ErrorCode, e.Description)
	}
	return fmt.Sprintf("B2G message %s rejected: [%d] %s", e.MessageID, e.StatusCode, e.StatusText)
}

// IsErrB2GMessageRejected checks if an error is ErrB2GMessageRejected
func IsErrB2GMessageRejected(err error) bool {
	_, ok := err.(*ErrB2GMessageRejected)
	return ok
}

// ErrB2GInvalidInvoice is returned when the invoice XML is invalid
type ErrB2GInvalidInvoice struct {
	SupplierInvoiceID string
	Errors            []string
}

func (e *ErrB2GInvalidInvoice) Error() string {
	if len(e.Errors) == 1 {
		return fmt.Sprintf("B2G invoice %s is invalid: %s", e.SupplierInvoiceID, e.Errors[0])
	}
	return fmt.Sprintf("B2G invoice %s is invalid: %d errors", e.SupplierInvoiceID, len(e.Errors))
}

// Errors returns the list of errors
func (e *ErrB2GInvalidInvoice) Errors() []string {
	return e.Errors
}

// IsErrB2GInvalidInvoice checks if an error is ErrB2GInvalidInvoice
func IsErrB2GInvalidInvoice(err error) bool {
	_, ok := err.(*ErrB2GInvalidInvoice)
	return ok
}

// ErrB2GInvalidSignature is returned when the SOAP signature is invalid
type ErrB2GInvalidSignature struct {
	Reason string
}

func (e *ErrB2GInvalidSignature) Error() string {
	return fmt.Sprintf("B2G message signature validation failed: %s", e.Reason)
}

// IsErrB2GInvalidSignature checks if an error is ErrB2GInvalidSignature
func IsErrB2GInvalidSignature(err error) bool {
	_, ok := err.(*ErrB2GInvalidSignature)
	return ok
}

// ErrB2GSystemError is returned when FINA reports a system error
type ErrB2GSystemError struct {
	MessageID string
	Details   string
}

func (e *ErrB2GSystemError) Error() string {
	return fmt.Sprintf("B2G system error for message %s: %s", e.MessageID, e.Details)
}

// IsErrB2GSystemError checks if an error is ErrB2GSystemError
func IsErrB2GSystemError(err error) bool {
	_, ok := err.(*ErrB2GSystemError)
	return ok
}

// ErrB2GInvalidXMLStandard is returned when the XML standard is not supported
type ErrB2GInvalidXMLStandard struct {
	XMLStandard string
}

func (e *ErrB2GInvalidXMLStandard) Error() string {
	return fmt.Sprintf("unsupported XML standard: %s (must be UBL or CII)", e.XMLStandard)
}

// IsErrB2GInvalidXMLStandard checks if an error is ErrB2GInvalidXMLStandard
func IsErrB2GInvalidXMLStandard(err error) bool {
	_, ok := err.(*ErrB2GInvalidXMLStandard)
	return ok
}

// ErrB2GInvalidSpecification is returned when the specification identifier is invalid
type ErrB2GInvalidSpecification struct {
	SpecificationIdentifier string
}

func (e *ErrB2GInvalidSpecification) Error() string {
	return fmt.Sprintf("invalid specification identifier: %s", e.SpecificationIdentifier)
}

// IsErrB2GInvalidSpecification checks if an error is ErrB2GInvalidSpecification
func IsErrB2GInvalidSpecification(err error) bool {
	_, ok := err.(*ErrB2GInvalidSpecification)
	return ok
}

// ErrB2GInvoiceNotFound is returned when the invoice is not found
type ErrB2GInvoiceNotFound struct {
	SupplierInvoiceID string
	InvoiceYear       int
}

func (e *ErrB2GInvoiceNotFound) Error() string {
	return fmt.Sprintf("B2G invoice not found: supplier invoice ID %s, year %d", e.SupplierInvoiceID, e.InvoiceYear)
}

// IsErrB2GInvoiceNotFound checks if an error is ErrB2GInvoiceNotFound
func IsErrB2GInvoiceNotFound(err error) bool {
	_, ok := err.(*ErrB2GInvoiceNotFound)
	return ok
}
