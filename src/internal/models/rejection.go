package models

import (
	"fmt"
	"time"
)

// RejectionReason represents the structured reason for rejecting an inbound invoice.
// These codes are used for UBL ApplicationResponse and monthly rejection reporting.
type RejectionReason string

const (
	// RejectionReasonUnrecognizedInvoice: The invoice is not recognized (never ordered)
	RejectionReasonUnrecognizedInvoice RejectionReason = "UNRECOGNIZED_INVOICE"

	// RejectionReasonGoodsNotReceived: Goods or services were not received
	RejectionReasonGoodsNotReceived RejectionReason = "GOODS_NOT_RECEIVED"

	// RejectionReasonGoodsDamaged: Goods received are damaged or defective
	RejectionReasonGoodsDamaged RejectionReason = "GOODS_DAMAGED"

	// RejectionReasonWrongQuantity: Quantity or amount is incorrect
	RejectionReasonWrongQuantity RejectionReason = "WRONG_QUANTITY"

	// RejectionReasonWrongPrice: Unit price or total amount is incorrect
	RejectionReasonWrongPrice RejectionReason = "WRONG_PRICE"

	// RejectionReasonDuplicate: Duplicate of a previously received invoice
	RejectionReasonDuplicate RejectionReason = "DUPLICATE"

	// RejectionReasonLateDelivery: Invoice received after agreed deadline
	RejectionReasonLateDelivery RejectionReason = "LATE_DELIVERY"

	// RejectionReasonMissingDocuments: Required supporting documents are missing
	RejectionReasonMissingDocuments RejectionReason = "MISSING_DOCUMENTS"

	// RejectionReasonIncorrectDetails: Supplier/customer details, OIB, or address are incorrect
	RejectionReasonIncorrectDetails RejectionReason = "INCORRECT_DETAILS"

	// RejectionReasonVATDiscrepancy: VAT calculation or category is incorrect
	RejectionReasonVATDiscrepancy RejectionReason = "VAT_DISCREPANCY"

	// RejectionReasonNotAgreed: No purchase order or agreement exists for this invoice
	RejectionReasonNotAgreed RejectionReason = "NOT_AGREED"

	// RejectionReasonOther: Other reason (requires free text explanation)
	RejectionReasonOther RejectionReason = "OTHER"
)

// Description returns a human-readable description of the rejection reason
func (r RejectionReason) Description() string {
	switch r {
	case RejectionReasonUnrecognizedInvoice:
		return "Invoice is not recognized - no corresponding order or agreement"
	case RejectionReasonGoodsNotReceived:
		return "Goods or services have not been received"
	case RejectionReasonGoodsDamaged:
		return "Goods received are damaged, defective, or not as specified"
	case RejectionReasonWrongQuantity:
		return "Quantity or amount billed is incorrect"
	case RejectionReasonWrongPrice:
		return "Unit price or total amount is incorrect"
	case RejectionReasonDuplicate:
		return "This is a duplicate of a previously received invoice"
	case RejectionReasonLateDelivery:
		return "Invoice submitted after agreed deadline"
	case RejectionReasonMissingDocuments:
		return "Required supporting documents are missing"
	case RejectionReasonIncorrectDetails:
		return "Supplier/customer details, OIB, or address are incorrect"
	case RejectionReasonVATDiscrepancy:
		return "VAT calculation or category is incorrect"
	case RejectionReasonNotAgreed:
		return "No purchase order or agreement exists for this invoice"
	case RejectionReasonOther:
		return "Other reason - see notes for details"
	default:
		return "Unknown rejection reason"
	}
}

// ResponseCode returns the UNCL 4343 response code for UBL ApplicationResponse
func (r RejectionReason) ResponseCode() string {
	switch r {
	case RejectionReasonUnrecognizedInvoice:
		return "RE" // Rejected
	case RejectionReasonGoodsNotReceived:
		return "RE" // Rejected
	case RejectionReasonGoodsDamaged:
		return "RE" // Rejected
	case RejectionReasonWrongQuantity:
		return "AM" // Amendment requested
	case RejectionReasonWrongPrice:
		return "AM" // Amendment requested
	case RejectionReasonDuplicate:
		return "RE" // Rejected
	case RejectionReasonLateDelivery:
		return "RE" // Rejected
	case RejectionReasonMissingDocuments:
		return "AQ" // Additional information requested
	case RejectionReasonIncorrectDetails:
		return "AM" // Amendment requested
	case RejectionReasonVATDiscrepancy:
		return "AM" // Amendment requested
	case RejectionReasonNotAgreed:
		return "RE" // Rejected
	case RejectionReasonOther:
		return "RE" // Rejected
	default:
		return "RE" // Default to rejected
	}
}

// RequiresText returns true if this rejection reason requires additional text explanation
func (r RejectionReason) RequiresText() bool {
	switch r {
	case RejectionReasonOther, RejectionReasonUnrecognizedInvoice, RejectionReasonGoodsDamaged:
		return true
	}
	return false
}

// Rejection represents a rejection of an inbound invoice.
// This model stores the rejection details and links to the original invoice.
type Rejection struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant ID
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Invoice ID being rejected
	InvoiceID string `json:"invoice_id" db:"invoice_id"`

	// InboundMessage ID that delivered this invoice
	InboundMessageID string `json:"inbound_message_id,omitempty" db:"inbound_message_id"`

	// Original AS4 message ID for the invoice being rejected
	OriginalMessageID string `json:"original_message_id,omitempty" db:"original_message_id"`

	// Rejection reason code
	Reason RejectionReason `json:"reason" db:"reason"`

	// Additional explanation (required for certain reason codes)
	Notes string `json:"notes,omitempty" db:"notes"`

	// Whether an ApplicationResponse was sent back to the sender
	ResponseSent bool `json:"response_sent" db:"response_sent"`

	// ID of the AS4 message containing the ApplicationResponse
	ResponseMessageID string `json:"response_message_id,omitempty" db:"response_message_id"`

	// Tracking identifier for the rejection message
	ResponseTrackingIdentifier string `json:"response_tracking_identifier,omitempty" db:"response_tracking_identifier"`

	// Storage location for the ApplicationResponse XML
	ResponseLocation string `json:"response_location,omitempty" db:"response_location"`

	// Hash of the ApplicationResponse XML for evidence
	ResponseHash string `json:"response_hash,omitempty" db:"response_hash"`

	// Hash algorithm used for the response evidence
	ResponseHashAlgo string `json:"response_hash_algo,omitempty" db:"response_hash_algo"`

	// Whether this rejection is queued for monthly reporting
	QueuedForReporting bool `json:"queued_for_reporting" db:"queued_for_reporting"`

	// The reporting period this rejection belongs to (format: YYYY-MM)
	ReportingPeriod string `json:"reporting_period,omitempty" db:"reporting_period"`

	// User who rejected the invoice
	RejectedBy string `json:"rejected_by" db:"rejected_by"`

	// Timestamps
	RejectedAt    time.Time  `json:"rejected_at" db:"rejected_at"`
	ResponseSentAt *time.Time `json:"response_sent_at,omitempty" db:"response_sent_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// RejectionStatus represents the current state of a rejection
type RejectionStatus string

const (
	// RejectionStatusPending means the rejection is pending response message sending
	RejectionStatusPending RejectionStatus = "pending"
	// RejectionStatusSent means the ApplicationResponse was sent
	RejectionStatusSent RejectionStatus = "sent"
	// RejectionStatusFailed means sending the response failed
	RejectionStatusFailed RejectionStatus = "failed"
	// RejectionStatusReported means the rejection was included in monthly report
	RejectionStatusReported RejectionStatus = "reported"
)

// IsPending returns true if the rejection response has not been sent yet
func (r *Rejection) IsPending() bool {
	return !r.ResponseSent
}

// NeedsReporting returns true if this rejection needs to be included in monthly report
func (r *Rejection) NeedsReporting() bool {
	return !r.QueuedForReporting
}

// MarkResponsePrepared records the generated rejection response evidence
func (r *Rejection) MarkResponsePrepared(messageID, trackingID, location, hash, hashAlgo string) {
	r.ResponseMessageID = messageID
	r.ResponseTrackingIdentifier = trackingID
	r.ResponseLocation = location
	r.ResponseHash = hash
	r.ResponseHashAlgo = hashAlgo
	now := time.Now()
	r.UpdatedAt = now
}

// MarkResponseSent marks the rejection response as sent
func (r *Rejection) MarkResponseSent() {
	r.ResponseSent = true
	now := time.Now()
	r.ResponseSentAt = &now
	r.UpdatedAt = now
}

// MarkReported marks the rejection as included in the monthly report
func (r *Rejection) MarkReported(period string) {
	r.QueuedForReporting = true
	r.ReportingPeriod = period
	r.UpdatedAt = time.Now()
}

// ValidRejectionReasons returns a list of all valid rejection reasons
func ValidRejectionReasons() []RejectionReason {
	return []RejectionReason{
		RejectionReasonUnrecognizedInvoice,
		RejectionReasonGoodsNotReceived,
		RejectionReasonGoodsDamaged,
		RejectionReasonWrongQuantity,
		RejectionReasonWrongPrice,
		RejectionReasonDuplicate,
		RejectionReasonLateDelivery,
		RejectionReasonMissingDocuments,
		RejectionReasonIncorrectDetails,
		RejectionReasonVATDiscrepancy,
		RejectionReasonNotAgreed,
		RejectionReasonOther,
	}
}

// ValidateRejection validates that a rejection reason and notes are complete
func ValidateRejection(reason RejectionReason, notes string) error {
	valid := false
	for _, r := range ValidRejectionReasons() {
		if r == reason {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("invalid rejection reason: %s", reason)
	}

	if reason.RequiresText() && notes == "" {
		return fmt.Errorf("rejection reason %s requires additional notes", reason)
	}

	return nil
}
