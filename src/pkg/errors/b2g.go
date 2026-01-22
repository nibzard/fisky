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
	ValidationErrors  []string
}

func (e *ErrB2GInvalidInvoice) Error() string {
	if len(e.ValidationErrors) == 1 {
		return fmt.Sprintf("B2G invoice %s is invalid: %s", e.SupplierInvoiceID, e.ValidationErrors[0])
	}
	return fmt.Sprintf("B2G invoice %s is invalid: %d errors", e.SupplierInvoiceID, len(e.ValidationErrors))
}

// Errors returns the list of errors
func (e *ErrB2GInvalidInvoice) Errors() []string {
	return e.ValidationErrors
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

// ErrB2GWorkflowAlreadyStarted is returned when a workflow is already in progress
type ErrB2GWorkflowAlreadyStarted struct {
	TenantID    string
	CurrentStep string
}

func (e *ErrB2GWorkflowAlreadyStarted) Error() string {
	return fmt.Sprintf("B2G registration workflow already in progress for tenant %s (current step: %s)", e.TenantID, e.CurrentStep)
}

// IsErrB2GWorkflowAlreadyStarted checks if an error is ErrB2GWorkflowAlreadyStarted
func IsErrB2GWorkflowAlreadyStarted(err error) bool {
	_, ok := err.(*ErrB2GWorkflowAlreadyStarted)
	return ok
}

// ErrB2GWorkflowNotFound is returned when no workflow exists for the tenant
type ErrB2GWorkflowNotFound struct {
	TenantID string
}

func (e *ErrB2GWorkflowNotFound) Error() string {
	return fmt.Sprintf("no B2G registration workflow found for tenant %s", e.TenantID)
}

// IsErrB2GWorkflowNotFound checks if an error is ErrB2GWorkflowNotFound
func IsErrB2GWorkflowNotFound(err error) bool {
	_, ok := err.(*ErrB2GWorkflowNotFound)
	return ok
}

// ErrB2GInvalidWorkflowStep is returned when trying to transition to an invalid step
type ErrB2GInvalidWorkflowStep struct {
	CurrentStep string
	NextStep    string
}

func (e *ErrB2GInvalidWorkflowStep) Error() string {
	return fmt.Sprintf("invalid B2G workflow transition from %s to %s", e.CurrentStep, e.NextStep)
}

// IsErrB2GInvalidWorkflowStep checks if an error is ErrB2GInvalidWorkflowStep
func IsErrB2GInvalidWorkflowStep(err error) bool {
	_, ok := err.(*ErrB2GInvalidWorkflowStep)
	return ok
}

// ErrB2GDocumentNotFound is returned when a document is not found
type ErrB2GDocumentNotFound struct {
	ID       string
	TenantID string
	DocType  string
}

func (e *ErrB2GDocumentNotFound) Error() string {
	if e.ID != "" {
		return fmt.Sprintf("B2G document not found: %s", e.ID)
	}
	if e.DocType != "" {
		return fmt.Sprintf("B2G document not found for tenant %s, type %s", e.TenantID, e.DocType)
	}
	return fmt.Sprintf("B2G document not found for tenant %s", e.TenantID)
}

// IsErrB2GDocumentNotFound checks if an error is ErrB2GDocumentNotFound
func IsErrB2GDocumentNotFound(err error) bool {
	_, ok := err.(*ErrB2GDocumentNotFound)
	return ok
}

// ErrB2GDocumentAlreadyExists is returned when a document of the same type already exists
type ErrB2GDocumentAlreadyExists struct {
	TenantID string
	DocType  string
}

func (e *ErrB2GDocumentAlreadyExists) Error() string {
	return fmt.Sprintf("B2G document of type %s already exists for tenant %s", e.DocType, e.TenantID)
}

// IsErrB2GDocumentAlreadyExists checks if an error is ErrB2GDocumentAlreadyExists
func IsErrB2GDocumentAlreadyExists(err error) bool {
	_, ok := err.(*ErrB2GDocumentAlreadyExists)
	return ok
}

// ErrB2GInvalidDocument is returned when a document fails validation
type ErrB2GInvalidDocument struct {
	DocType string
	Reason  string
}

func (e *ErrB2GInvalidDocument) Error() string {
	return fmt.Sprintf("invalid B2G document %s: %s", e.DocType, e.Reason)
}

// IsErrB2GInvalidDocument checks if an error is ErrB2GInvalidDocument
func IsErrB2GInvalidDocument(err error) bool {
	_, ok := err.(*ErrB2GInvalidDocument)
	return ok
}

// ErrB2GDocumentUploadFailed is returned when document upload to OSPD fails
type ErrB2GDocumentUploadFailed struct {
	DocID  string
	Reason string
}

func (e *ErrB2GDocumentUploadFailed) Error() string {
	return fmt.Sprintf("failed to upload B2G document %s to OSPD: %s", e.DocID, e.Reason)
}

// IsErrB2GDocumentUploadFailed checks if an error is ErrB2GDocumentUploadFailed
func IsErrB2GDocumentUploadFailed(err error) bool {
	_, ok := err.(*ErrB2GDocumentUploadFailed)
	return ok
}

// ErrB2GOSPDUploadFailed is returned when the OSPD upload operation fails
type ErrB2GOSPDUploadFailed struct {
	Reason string
}

func (e *ErrB2GOSPDUploadFailed) Error() string {
	return fmt.Sprintf("OSPD upload failed: %s", e.Reason)
}

// IsErrB2GOSPDUploadFailed checks if an error is ErrB2GOSPDUploadFailed
func IsErrB2GOSPDUploadFailed(err error) bool {
	_, ok := err.(*ErrB2GOSPDUploadFailed)
	return ok
}
