package errors

import (
	"fmt"
	"time"
)

// Fiscalization-related errors

// ErrFiscalizationInvoiceNotReady is returned when invoice is not ready for fiscalization
type ErrFiscalizationInvoiceNotReady struct {
	InvoiceID    string
	MissingField string
	Reason       string
}

func (e *ErrFiscalizationInvoiceNotReady) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("invoice not ready for fiscalization: %s - %s", e.InvoiceID, e.Reason)
	}
	if e.MissingField != "" {
		return fmt.Sprintf("invoice not ready for fiscalization: %s - missing required field: %s", e.InvoiceID, e.MissingField)
	}
	return fmt.Sprintf("invoice not ready for fiscalization: %s", e.InvoiceID)
}

func (e *ErrFiscalizationInvoiceNotReady) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationInvoiceNotReady)
	return ok
}

// ErrFiscalizationMissingDueDate is returned when invoice lacks required due date
type ErrFiscalizationMissingDueDate struct {
	InvoiceID string
}

func (e *ErrFiscalizationMissingDueDate) Error() string {
	return fmt.Sprintf("invoice missing due date required for fiscalization: %s", e.InvoiceID)
}

func (e *ErrFiscalizationMissingDueDate) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationMissingDueDate)
	return ok
}

// ErrFiscalizationIncompleteKPD is returned when not all lines have KPD codes
type ErrFiscalizationIncompleteKPD struct {
	InvoiceID    string
	MissingLines []int // Line numbers missing KPD
}

func (e *ErrFiscalizationIncompleteKPD) Error() string {
	return fmt.Sprintf("invoice incomplete KPD codes: %s - missing KPD on lines %v", e.InvoiceID, e.MissingLines)
}

func (e *ErrFiscalizationIncompleteKPD) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationIncompleteKPD)
	return ok
}

// ErrFiscalizationMissingCustomerOIB is returned when domestic invoice lacks customer OIB
type ErrFiscalizationMissingCustomerOIB struct {
	InvoiceID string
}

func (e *ErrFiscalizationMissingCustomerOIB) Error() string {
	return fmt.Sprintf("domestic invoice missing customer OIB required for fiscalization: %s", e.InvoiceID)
}

func (e *ErrFiscalizationMissingCustomerOIB) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationMissingCustomerOIB)
	return ok
}

// ErrFiscalizationCertificateNotAvailable is returned when no active fiscalization certificate is available
type ErrFiscalizationCertificateNotAvailable struct {
	TenantID string
	Reason   string
}

func (e *ErrFiscalizationCertificateNotAvailable) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("fiscalization certificate not available for tenant %s: %s", e.TenantID, e.Reason)
	}
	return fmt.Sprintf("fiscalization certificate not available for tenant %s", e.TenantID)
}

func (e *ErrFiscalizationCertificateNotAvailable) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationCertificateNotAvailable)
	return ok
}

// ErrFiscalizationDatasetExtraction is returned when dataset extraction fails
type ErrFiscalizationDatasetExtraction struct {
	InvoiceID string
	Field     string
	Reason    string
}

func (e *ErrFiscalizationDatasetExtraction) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("fiscalization dataset extraction failed for %s: field %s - %s", e.InvoiceID, e.Field, e.Reason)
	}
	return fmt.Sprintf("fiscalization dataset extraction failed for %s: %s", e.InvoiceID, e.Reason)
}

func (e *ErrFiscalizationDatasetExtraction) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationDatasetExtraction)
	return ok
}

// ErrFiscalizationRequestFailed is returned when the fiscalization WS request fails
type ErrFiscalizationRequestFailed struct {
	RequestID   string
	StatusCode  int
	Reason      string
	IsTransient bool // true if retryable
}

func (e *ErrFiscalizationRequestFailed) Error() string {
	if e.StatusCode > 0 {
		return fmt.Sprintf("fiscalization request failed: %s - HTTP %d - %s", e.RequestID, e.StatusCode, e.Reason)
	}
	return fmt.Sprintf("fiscalization request failed: %s - %s", e.RequestID, e.Reason)
}

func (e *ErrFiscalizationRequestFailed) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationRequestFailed)
	return ok
}

// ErrFiscalizationRejected is returned when Porezna rejects the fiscalization
type ErrFiscalizationRejected struct {
	RequestID     string
	InvoiceNumber string
	RejectReason  string
	JIR           string // Porezna's identifier
}

func (e *ErrFiscalizationRejected) Error() string {
	return fmt.Sprintf("fiscalization rejected for invoice %s: %s (JIR: %s)", e.InvoiceNumber, e.RejectReason, e.JIR)
}

func (e *ErrFiscalizationRejected) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationRejected)
	return ok
}

// ErrFiscalizationTimeout is returned when the fiscalization WS times out
type ErrFiscalizationTimeout struct {
	RequestID string
	Timeout   time.Duration
}

func (e *ErrFiscalizationTimeout) Error() string {
	return fmt.Sprintf("fiscalization timeout: %s after %v", e.RequestID, e.Timeout)
}

func (e *ErrFiscalizationTimeout) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationTimeout)
	return ok
}

// ErrFiscalizationInvalidResponse is returned when the response cannot be parsed
type ErrFiscalizationInvalidResponse struct {
	RequestID string
	Reason    string
}

func (e *ErrFiscalizationInvalidResponse) Error() string {
	return fmt.Sprintf("fiscalization invalid response: %s - %s", e.RequestID, e.Reason)
}

func (e *ErrFiscalizationInvalidResponse) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationInvalidResponse)
	return ok
}

// ErrFiscalizationPermanentFailure is returned when retries should be aborted
type ErrFiscalizationPermanentFailure struct {
	InvoiceID string
	Reason    string
}

func (e *ErrFiscalizationPermanentFailure) Error() string {
	return fmt.Sprintf("fiscalization permanent failure for %s: %s (retries aborted)", e.InvoiceID, e.Reason)
}

func (e *ErrFiscalizationPermanentFailure) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationPermanentFailure)
	return ok
}

// ErrFiscalizationMaxRetriesExceeded is returned when retry limit is reached
type ErrFiscalizationMaxRetriesExceeded struct {
	InvoiceID    string
	AttemptCount int
	LastError    string
}

func (e *ErrFiscalizationMaxRetriesExceeded) Error() string {
	return fmt.Sprintf("fiscalization max retries exceeded for %s after %d attempts: %s", e.InvoiceID, e.AttemptCount, e.LastError)
}

func (e *ErrFiscalizationMaxRetriesExceeded) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationMaxRetriesExceeded)
	return ok
}

// ErrFiscalizationRecipientDeadlineMissed is returned when recipient fiscalization SLA is violated
type ErrFiscalizationRecipientDeadlineMissed struct {
	InvoiceID   string
	Deadline    time.Time
	MissedAt    time.Time
	DaysOverdue int
}

func (e *ErrFiscalizationRecipientDeadlineMissed) Error() string {
	return fmt.Sprintf("recipient fiscalization deadline missed for %s: deadline was %s, missed by %d days", e.InvoiceID, e.Deadline.Format(time.RFC3339), e.DaysOverdue)
}

func (e *ErrFiscalizationRecipientDeadlineMissed) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationRecipientDeadlineMissed)
	return ok
}

// ErrFiscalizationIssuerDeadlineMissed is returned when issuer fiscalization deadline is violated.
// Applies to self-billing invoices where issuer fiscalization must occur within 5 working days.
type ErrFiscalizationIssuerDeadlineMissed struct {
	InvoiceID   string
	Deadline    time.Time
	MissedAt    time.Time
	DaysOverdue int
}

func (e *ErrFiscalizationIssuerDeadlineMissed) Error() string {
	return fmt.Sprintf("issuer fiscalization deadline missed for %s: deadline was %s, missed by %d days", e.InvoiceID, e.Deadline.Format(time.RFC3339), e.DaysOverdue)
}

func (e *ErrFiscalizationIssuerDeadlineMissed) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationIssuerDeadlineMissed)
	return ok
}

// ErrFiscalizationInvalidTaxBreakdown is returned when VAT breakdown is inconsistent
type ErrFiscalizationInvalidTaxBreakdown struct {
	InvoiceID        string
	ExpectedTotal    float64
	ActualTotal      float64
	Explanation      string
}

func (e *ErrFiscalizationInvalidTaxBreakdown) Error() string {
	if e.Explanation != "" {
		return fmt.Sprintf("invalid VAT breakdown for %s: %s", e.InvoiceID, e.Explanation)
	}
	return fmt.Sprintf("invalid VAT breakdown for %s: expected tax total %.2f, got %.2f", e.InvoiceID, e.ExpectedTotal, e.ActualTotal)
}

func (e *ErrFiscalizationInvalidTaxBreakdown) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationInvalidTaxBreakdown)
	return ok
}

// ErrFiscalizationInvalidCurrency is returned when currency handling is invalid
type ErrFiscalizationInvalidCurrency struct {
	InvoiceID      string
	Currency       string
	ExchangeRate   float64
	Reason         string
}

func (e *ErrFiscalizationInvalidCurrency) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("invalid currency for fiscalization %s: %s - %s", e.InvoiceID, e.Currency, e.Reason)
	}
	return fmt.Sprintf("invalid currency for fiscalization %s: %s (exchange rate: %.4f)", e.InvoiceID, e.Currency, e.ExchangeRate)
}

func (e *ErrFiscalizationInvalidCurrency) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationInvalidCurrency)
	return ok
}

// ErrFiscalizationInvalidInvoice is returned when invoice type is invalid for the fiscalization operation
type ErrFiscalizationInvalidInvoice struct {
	InvoiceID string
	Reason    string
}

func (e *ErrFiscalizationInvalidInvoice) Error() string {
	return fmt.Sprintf("invalid invoice for fiscalization: %s - %s", e.InvoiceID, e.Reason)
}

func (e *ErrFiscalizationInvalidInvoice) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationInvalidInvoice)
	return ok
}

// ErrFiscalizationNotFound is returned when a fiscalization record cannot be found
type ErrFiscalizationNotFound struct {
	TenantID        string
	FiscalizationID string
	Type            string // "issuer" or "recipient"
}

func (e *ErrFiscalizationNotFound) Error() string {
	return fmt.Sprintf("fiscalization not found: tenant=%s id=%s type=%s", e.TenantID, e.FiscalizationID, e.Type)
}

func (e *ErrFiscalizationNotFound) Is(target error) bool {
	_, ok := target.(*ErrFiscalizationNotFound)
	return ok
}
