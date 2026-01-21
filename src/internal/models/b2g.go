package models

import "time"

// B2GMessageType represents the type of B2G message being sent
type B2GMessageType string

const (
	// B2GMessageEcho is the echo/test message type (9999)
	B2GMessageEcho B2GMessageType = "9999"
	// B2GMessageEchoAck is the echo acknowledgment response (10000)
	B2GMessageEchoAck B2GMessageType = "10000"
	// B2GMessageSendInvoice is for sending outgoing invoices (9001)
	B2GMessageSendInvoice B2GMessageType = "9001"
	// B2GMessageSendInvoiceAck is the acknowledgment for sending invoices (9002)
	B2GMessageSendInvoiceAck B2GMessageType = "9002"
	// B2GMessageGetStatus is for retrieving invoice status (9011)
	B2GMessageGetStatus B2GMessageType = "9011"
	// B2GMessageGetStatusAck is the acknowledgment for status requests (9012)
	B2GMessageGetStatusAck B2GMessageType = "9012"
)

// B2GAckStatus represents the acknowledgment status from FINA
type B2GAckStatus string

const (
	// B2GAckStatusAccepted indicates the message was received and accepted
	B2GAckStatusAccepted B2GAckStatus = "ACCEPTED"
	// B2GAckStatusMessageNotValid indicates the XML message is invalid
	B2GAckStatusMessageNotValid B2GAckStatus = "MSG_NOT_VALID"
	// B2GAckStatusSystemError indicates a system error occurred
	B2GAckStatusSystemError B2GAckStatus = "SYSTEM_ERROR"
)

// B2GAckStatusCode represents the numeric acknowledgment status code
type B2GAckStatusCode int

const (
	B2GAckStatusCodeAccepted          B2GAckStatusCode = 10 // Message Received
	B2GAckStatusCodeInvalidXML        B2GAckStatusCode = 90 // Invalid XML message
	B2GAckStatusCodeInvalidSignature  B2GAckStatusCode = 91 // Invalid message signature
	B2GAckStatusCodeSystemError       B2GAckStatusCode = 99 // Web service system error
)

// String returns the string representation of the acknowledgment status code
func (s B2GAckStatusCode) String() string {
	switch s {
	case B2GAckStatusCodeAccepted:
		return "Message Received"
	case B2GAckStatusCodeInvalidXML:
		return "Invalid XML message"
	case B2GAckStatusCodeInvalidSignature:
		return "Invalid message signature"
	case B2GAckStatusCodeSystemError:
		return "Web service system error"
	default:
		return "Unknown status code"
	}
}

// B2GDocumentStatus represents the status of a B2G invoice document
type B2GDocumentStatus struct {
	StatusCode        string    `json:"statusCode"`                  // Status code in B2G e-Invoice system
	StatusText        string    `json:"statusText"`                  // Description of status codes
	StatusTimestamp   time.Time `json:"statusTimestamp"`             // Timestamp status in the system
	Note              string    `json:"note,omitempty"`              // Status note (e.g., reason for rejection)
	PartialAmount     float64   `json:"partialAmount,omitempty"`     // Amount of partially paid invoice
	DocumentCurrency  string    `json:"documentCurrency,omitempty"`  // Currency of the partially paid invoice amount
}

// B2GInvoice represents a B2G (Business-to-Government) invoice
type B2GInvoice struct {
	ID                string              `json:"id"`                           // Internal ID
	TenantID          string              `json:"tenantId"`                     // Tenant ID
	InvoiceID         string              `json:"invoiceId"`                    // Canonical invoice ID
	SupplierInvoiceID string              `json:"supplierInvoiceId"`            // Invoice identifier in sender system
	FinaInvoiceID     string              `json:"finaInvoiceId,omitempty"`      // Invoice Identifier in B2G e-Invoice system
	SupplierID        string              `json:"supplierId"`                   // Issuer identifier (OIB) - (9934:12345678909)
	AdditionalSupplierID string           `json:"additionalSupplierId,omitempty"` // Additional issuer identifier (GLN, JUS, ...)
	BuyerID           string              `json:"buyerId"`                      // Invoice recipient identifier in the system (OIB)
	AdditionalBuyerID string              `json:"additionalBuyerId,omitempty"`  // Additional invoice recipient identifier
	MessageID         string              `json:"messageId"`                    // FINA message ID
	InvoiceTimestamp  *time.Time          `json:"invoiceTimestamp,omitempty"`   // Timestamp of invoice in the system
	DocumentStatus    *B2GDocumentStatus  `json:"documentStatus,omitempty"`      // Current document status
	LastError         string              `json:"lastError,omitempty"`           // Last error received from FINA
	CreatedAt         time.Time           `json:"createdAt"`
	UpdatedAt         time.Time           `json:"updatedAt"`
}

// B2GRegistration represents the registration status for B2G invoicing
type B2GRegistration struct {
	ID                string    `json:"id"`                         // Internal ID
	TenantID          string    `json:"tenantId"`                   // Tenant ID
	SupplierID        string    `json:"supplierId"`                 // Issuer identifier (OIB)
	AdditionalID      string    `json:"additionalId,omitempty"`     // Additional issuer identifier (GLN, JUS, ...)
	IsRegistered      bool      `json:"isRegistered"`               // Whether registered with FINA
	CertificateSerial string    `json:"certificateSerial,omitempty"` // Certificate serial number
	RegistrationDate  *time.Time `json:"registrationDate,omitempty"` // When registration was completed
	LastTestDate      *time.Time `json:"lastTestDate,omitempty"`     // Last successful test connection
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// B2GMessage represents the base structure for B2G messages to/from FINA
type B2GMessage struct {
	MessageID         string `json:"messageId"`         // Unique message number
	SupplierID        string `json:"supplierId"`        // Issuer identifier (OIB) - (9934:12345678909)
	AdditionalID      string `json:"additionalId,omitempty"` // Additional issuer identifier (GLN, JUS, ...)
	MessageType       B2GMessageType `json:"messageType"`    // Message type
	MessageAttributes string `json:"messageAttributes,omitempty"` // Message attributes
}

// B2GEchoRequest represents an echo message for testing connectivity
type B2GEchoRequest struct {
	B2GMessage
	Echo string `json:"echo"` // Text content
}

// B2GEchoResponse represents the echo response from FINA
type B2GEchoResponse struct {
	MessageAckID string       `json:"messageAckId"` // Unique message number to which the response refers
	AckStatus    B2GAckStatus `json:"ackStatus"`    // Response status
	AckStatusCode B2GAckStatusCode `json:"ackStatusCode"` // System status code
	AckStatusText string       `json:"ackStatusText"` // System status description
	Echo         string       `json:"echo"`          // Echoed text content
}

// B2GSendInvoiceRequest represents a request to send a B2G invoice
type B2GSendInvoiceRequest struct {
	B2GMessage
	XMLStandard           string `json:"xmlStandard"`                     // Standard XML document (UBL or CII)
	SpecificationIdentifier string `json:"specificationIdentifier"`       // urn:cen.eu:en16931:2017
	SupplierInvoiceID     string `json:"supplierInvoiceId"`               // Invoice identifier in sender system
	BuyerID               string `json:"buyerId"`                         // Invoice recipient identifier in the system (OIB)
	AdditionalBuyerID     string `json:"additionalBuyerId,omitempty"`     // Additional invoice recipient identifier
	InvoiceEnvelope       string `json:"invoiceEnvelope,omitempty"`       // Envelope of e-Invoice according to UBL schema (Base64)
	CreditNoteEnvelope    string `json:"creditNoteEnvelope,omitempty"`    // Envelope of e-Approval according to UBL schema (Base64)
}

// B2GSendInvoiceResponse represents the response from sending a B2G invoice
type B2GSendInvoiceResponse struct {
	MessageAckID            string         `json:"messageAckId"`            // Unique message number to which the response refers
	AckStatus               B2GAckStatus   `json:"ackStatus"`               // Response status
	AckStatusCode           B2GAckStatusCode `json:"ackStatusCode"`           // System status code
	AckStatusText           string         `json:"ackStatusText"`           // System status description
	CorrectInvoice          *B2GInvoiceAck `json:"correctInvoice,omitempty"` // Correct outgoing invoice
	IncorrectInvoice        *B2GInvoiceError `json:"incorrectInvoice,omitempty"` // Incorrect outbound invoice
}

// B2GInvoiceAck represents the acknowledgment data for a correctly received invoice
type B2GInvoiceAck struct {
	SupplierInvoiceID string     `json:"supplierInvoiceId"` // Invoice identifier in sender system
	InvoiceID         string     `json:"invoiceId"`         // Invoice Identifier in B2G e-Invoice system
	InvoiceTimestamp  time.Time  `json:"invoiceTimestamp"`  // Time of the invoice receipt in the system
}

// B2GInvoiceError represents the error data for an incorrectly received invoice
type B2GInvoiceError struct {
	SupplierInvoiceID string `json:"supplierInvoiceId"` // Invoice identifier in sender system
	ErrorCode         string `json:"errorCode"`         // Error code of invalid outbound invoice separated by delimiter
	ErrorMessage      string `json:"errorMessage"`      // Error description of incorrect outbound invoice
}

// B2GGetStatusRequest represents a request to get B2G invoice status
type B2GGetStatusRequest struct {
	B2GMessage
	SupplierInvoiceID string  `json:"supplierInvoiceId"`           // Invoice identifier in sender system
	InvoiceYear       int     `json:"invoiceYear"`                 // The year of the invoice in the sender's system
	DocumentCurrencyCode *string `json:"documentCurrencyCode,omitempty"` // true/false currency print of the partially paid invoice amount
}

// B2GGetStatusResponse represents the response from getting B2G invoice status
type B2GGetStatusResponse struct {
	MessageAckID       string              `json:"messageAckId"`       // Unique message number to which the response refers
	AckStatus          B2GAckStatus        `json:"ackStatus"`          // Response status
	AckStatusCode      B2GAckStatusCode    `json:"ackStatusCode"`      // System status code
	AckStatusText      string              `json:"ackStatusText"`      // System status description
	SupplierID         string              `json:"supplierId"`         // Invoice sender identifier in the e-Invoice system
	AdditionalID       string              `json:"additionalId,omitempty"` // Additional issuer identifier
	InvoiceID          string              `json:"invoiceId"`          // Account Identifier in e-Invoice
	SupplierInvoiceID  string              `json:"supplierInvoiceId"`  // Invoice identifier in the sender system
	InvoiceTimestamp   time.Time           `json:"invoiceTimestamp"`   // Timestamp of invoice in the B2G e-Invoice system
	DocumentStatus     *B2GDocumentStatus  `json:"documentStatus"`     // System status of B2G e-Invoice
}
