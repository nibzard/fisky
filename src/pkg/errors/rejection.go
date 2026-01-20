package errors

import (
	"fmt"

	"fisky/src/internal/models"
)

// ErrInvalidRejectionReason is returned when an invalid rejection reason is provided
type ErrInvalidRejectionReason struct {
	Reason models.RejectionReason
}

func (e *ErrInvalidRejectionReason) Error() string {
	return fmt.Sprintf("invalid rejection reason: %s", e.Reason)
}

// ErrRejectionRequiresNotes is returned when a rejection reason requires additional notes
type ErrRejectionRequiresNotes struct {
	Reason models.RejectionReason
}

func (e *ErrRejectionRequiresNotes) Error() string {
	return fmt.Sprintf("rejection reason %s requires additional notes", e.Reason)
}

// ErrInvoiceNotRejectable is returned when an invoice cannot be rejected
type ErrInvoiceNotRejectable struct {
	InvoiceID string
	Status    models.DeliveryStatus
	Direction models.InvoiceDirection
}

func (e *ErrInvoiceNotRejectable) Error() string {
	return fmt.Sprintf("invoice %s cannot be rejected: status=%s, direction=%s",
		e.InvoiceID, e.Status, e.Direction)
}

// ErrRejectionAlreadyExists is returned when a rejection already exists for an invoice
type ErrRejectionAlreadyExists struct {
	InvoiceID  string
	RejectionID string
}

func (e *ErrRejectionAlreadyExists) Error() string {
	return fmt.Sprintf("rejection already exists for invoice %s: %s",
		e.InvoiceID, e.RejectionID)
}

// ErrResponseSendFailed is returned when sending the ApplicationResponse fails
type ErrResponseSendFailed struct {
	InvoiceID string
	Err       error
}

func (e *ErrResponseSendFailed) Error() string {
	return fmt.Sprintf("failed to send rejection response for invoice %s: %v",
		e.InvoiceID, e.Err)
}

func (e *ErrResponseSendFailed) Unwrap() error {
	return e.Err
}
