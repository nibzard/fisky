package models

import (
	"fmt"
	"time"
)

// InboundMessage represents a received AS4 message containing an eRačun.
// This model stores the raw AS4 message and extracted metadata for processing.
type InboundMessage struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy) - determined by recipient OIB lookup
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Message ID from AS4 headers
	MessageID string `json:"message_id" db:"message_id"`

	// Tracking identifier for end-to-end tracking
	TrackingIdentifier string `json:"tracking_identifier,omitempty" db:"tracking_identifier"`

	// Original sender (C1) in ISO6523 format
	// Format: iso6523-actorid-upis::9934:<OIB>
	OriginalSender string `json:"original_sender" db:"original_sender"`

	// Final recipient (C4) in ISO6523 format
	// Format: iso6523-actorid-upis::9934:<OIB>
	FinalRecipient string `json:"final_recipient" db:"final_recipient"`

	// Extracted OIBs from identifiers
	SenderOIB    string `json:"sender_oib" db:"sender_oib"`
	RecipientOIB string `json:"recipient_oib" db:"recipient_oib"`

	// Conversation ID links related messages
	ConversationID string `json:"conversation_id,omitempty" db:"conversation_id"`

	// Message type (Invoice, ApplicationResponse, etc.)
	MessageType string `json:"message_type" db:"message_type"`

	// Processing status
	Status InboundStatus `json:"status" db:"status"`

	// Error message if processing failed
	ErrorMessage string `json:"error_message,omitempty" db:"error_message"`

	// ID of the created invoice record (if processed)
	InvoiceID string `json:"invoice_id,omitempty" db:"invoice_id"`

	// Storage locations
	// RawAS4Message is the full AS4 MIME message
	RawAS4MessageLocation string `json:"raw_as4_message_location" db:"raw_as4_message_location"`

	// PayloadLocation is the extracted UBL XML payload
	PayloadLocation string `json:"payload_location" db:"payload_location"`

	// ReceiptLocation is the AS4 receipt/response sent back
	ReceiptLocation string `json:"receipt_location,omitempty" db:"receipt_location"`

	// Metadata
	ReceivedAt    time.Time  `json:"received_at" db:"received_at"`
	ProcessedAt   *time.Time `json:"processed_at,omitempty" db:"processed_at"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`

	// AS4-specific metadata
	FromPartyID   string `json:"from_party_id,omitempty" db:"from_party_id"`
	ToPartyID     string `json:"to_party_id,omitempty" db:"to_party_id"`
	FromRole      string `json:"from_role,omitempty" db:"from_role"`
	ToRole        string `json:"to_role,omitempty" db:"to_role"`
	Service       string `json:"service,omitempty" db:"service"`
	Action        string `json:"action,omitempty" db:"action"`

	// Hash for integrity verification
	Hash     string `json:"hash,omitempty" db:"hash"`
	HashAlgo string `json:"hash_algo,omitempty" db:"hash_algo"`
}

// InboundStatus represents the processing status of an inbound message
type InboundStatus string

const (
	// InboundStatusReceived means the message was received and stored
	InboundStatusReceived InboundStatus = "received"
	// InboundStatusValidated means the message passed validation
	InboundStatusValidated InboundStatus = "validated"
	// InboundStatusProcessing means the message is being parsed
	InboundStatusProcessing InboundStatus = "processing"
	// InboundStatusCompleted means the message was successfully processed
	InboundStatusCompleted InboundStatus = "completed"
	// InboundStatusFailed means processing failed with a permanent error
	InboundStatusFailed InboundStatus = "failed"
	// InboundStatusQuarantined means the message has validation issues and is quarantined
	InboundStatusQuarantined InboundStatus = "quarantined"
)

var inboundTransitions = map[InboundStatus]map[InboundStatus]struct{}{
	InboundStatusReceived: {
		InboundStatusValidated:  {},
		InboundStatusQuarantined: {},
		InboundStatusFailed:      {},
	},
	InboundStatusValidated: {
		InboundStatusProcessing: {},
		InboundStatusFailed:      {},
	},
	InboundStatusProcessing: {
		InboundStatusCompleted: {},
		InboundStatusFailed:     {},
	},
	InboundStatusCompleted:    {},
	InboundStatusFailed:       {},
	InboundStatusQuarantined: {
		InboundStatusProcessing: {}, // Can retry after quarantine review
		InboundStatusFailed:      {},
	},
}

// CanTransitionInbound reports whether an inbound status transition is allowed.
func CanTransitionInbound(from, to InboundStatus) bool {
	if from == to {
		return true
	}

	next, ok := inboundTransitions[from]
	if !ok {
		return false
	}

	_, ok = next[to]
	return ok
}

// TransitionInboundStatus updates the inbound status if the transition is allowed.
func (m *InboundMessage) TransitionInboundStatus(next InboundStatus) error {
	if !CanTransitionInbound(m.Status, next) {
		return fmt.Errorf("invalid inbound status transition: %s -> %s", m.Status, next)
	}

	m.Status = next
	now := time.Now()
	if next == InboundStatusCompleted {
		m.ProcessedAt = &now
	}
	return nil
}

// IsFailed returns true if the message processing failed
func (m *InboundMessage) IsFailed() bool {
	return m.Status == InboundStatusFailed
}

// IsCompleted returns true if the message was successfully processed
func (m *InboundMessage) IsCompleted() bool {
	return m.Status == InboundStatusCompleted
}

// IsQuarantined returns true if the message is quarantined
func (m *InboundMessage) IsQuarantined() bool {
	return m.Status == InboundStatusQuarantined
}

// GetSenderOIB extracts the OIB from the ISO6523 participant identifier
func (m *InboundMessage) GetSenderOIB() string {
	if m.SenderOIB != "" {
		return m.SenderOIB
	}
	return extractOIBFromParticipantID(m.OriginalSender)
}

// GetRecipientOIB extracts the OIB from the ISO6523 participant identifier
func (m *InboundMessage) GetRecipientOIB() string {
	if m.RecipientOIB != "" {
		return m.RecipientOIB
	}
	return extractOIBFromParticipantID(m.FinalRecipient)
}

// InboundInvoice represents an inbound invoice for the export service.
// This is a simplified view combining InboundMessage and Invoice data.
type InboundInvoice struct {
	ID              string
	TenantID        string
	InboundNumber   string
	Status          InboundStatus
	ReceivedAt      time.Time
	RejectionReason string
}

// extractOIBFromParticipantID extracts the OIB from an ISO6523 participant identifier
// Format: iso6523-actorid-upis::9934:<OIB>
func extractOIBFromParticipantID(identifier string) string {
	parts := splitString(identifier, "::")
	if len(parts) >= 2 {
		oibParts := splitString(parts[1], ":")
		if len(oibParts) >= 2 {
			return oibParts[1]
		}
	}
	return identifier
}

// splitString splits a string by a separator
func splitString(s, sep string) []string {
	if s == "" {
		return []string{}
	}

	var parts []string
	start := 0

	for {
		idx := indexOfString(s, sep, start)
		if idx == -1 {
			parts = append(parts, s[start:])
			break
		}
		parts = append(parts, s[start:idx])
		start = idx + len(sep)
	}

	return parts
}

// indexOfString finds the index of a substring starting from a position
func indexOfString(s, substr string, start int) int {
	if start >= len(s) {
		return -1
	}

	for i := start; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}

	return -1
}
