package models

import (
	"fmt"
	"time"
)

// FiscalizationDataset represents the data required for Croatian fiscalization
// as specified in Zakon o fiskalizaciji (NN 89/25) and Porezna technical specifications.
//
// The dataset is extracted from an invoice and submitted to the fiscalization web service.
// Both issuer and recipient must fiscalize each eRačun (invoice) with different timing rules:
// - Issuer: at time of issuing (self-billing: latest 5 working days after issue)
// - Recipient: within 5 working days of receipt
type FiscalizationDataset struct {
	// Header information
	InvoiceNumber     string    `json:"invoice_number"`
	InvoiceType       InvoiceType `json:"invoice_type"`
	IssueDate         time.Time `json:"issue_date"`
	DueDate           time.Time `json:"due_date"`

	// Issuer (supplier) information
	IssuerOIB         string    `json:"issuer_oib"`
	IssuerName        string    `json:"issuer_name"`

	// Recipient (customer) information
	RecipientOIB      string    `json:"recipient_oib"`
	RecipientName     string    `json:"recipient_name"`

	// Currency and exchange rate
	Currency          string    `json:"currency"`
	ExchangeRate      float64   `json:"exchange_rate,omitempty"` // Required if currency != EUR

	// Taxable amounts by VAT category and rate
	// Per Croatian fiscalization law, 12 categories are tracked
	TaxBreakdown      []FiscalizationTaxBreakdown `json:"tax_breakdown"`

	// Total amounts
	TotalNetAmount    float64   `json:"total_net_amount"`
	TotalTaxAmount    float64   `json:"total_tax_amount"`
	TotalGrossAmount  float64   `json:"total_gross_amount"`

	// Payment information
	PaymentMeans      string    `json:"payment_means"`
	BankAccount       string    `json:"bank_account,omitempty"`      // IBAN or local account
	VirtualAccount    string    `json:"virtual_account,omitempty"`   // Croatian model 2 reference

	// KPD codes - one per line item (mandatory for eRačun)
	LineKPDs          []FiscalizationLineKPD `json:"line_kpds"`

	// Special flags
	IsReverseCharge   bool      `json:"is_reverse_charge"`
	IsIntraEU         bool      `json:"is_intra_eu"`
	IsSelfBilling     bool      `json:"is_self_billing"`

	// Operator information (who is submitting)
	OperatorOIB       string    `json:"operator_oib"`

	// Timestamps
	CreatedAt         time.Time `json:"created_at"`
}

// FiscalizationTaxBreakdown represents taxable amounts and tax per VAT category/rate
// Croatian fiscalization tracks 12 specific categories:
// - 25%, 13%, 5%, 0%, exempt, reverse charge, intra-EU, etc.
type FiscalizationTaxBreakdown struct {
	// VAT category (per EN 16931)
	Category VATCategory `json:"category"`

	// VAT rate percentage (e.g., 25.0, 13.0, 5.0, 0.0)
	Rate float64 `json:"rate"`

	// Taxable base amount (net amount subject to this VAT rate)
	TaxableAmount float64 `json:"taxable_amount"`

	// Tax amount (calculated as taxable_amount * rate / 100)
	TaxAmount float64 `json:"tax_amount"`
}

// FiscalizationLineKPD represents a single line item's KPD classification
// KPD (Klasifikacija proizvoda i usluga) is the Croatian classification of products and services
// 6-digit code, mandatory per line item for eRačun compliance
type FiscalizationLineKPD struct {
	LineNumber    int     `json:"line_number"`    // Line position in invoice
	KPDCode       string  `json:"kpd_code"`       // 6-digit KPD code
	NetAmount     float64 `json:"net_amount"`     // Net amount for this line
	Description   string  `json:"description"`    // Item description (for audit)
}

// FiscalizationRequest represents a fiscalization web service request
// This is the structure that will be serialized and sent to Porezna's fiscalization WS
type FiscalizationRequest struct {
	// Header
	RequestID      string    `json:"request_id"`       // Unique request ID
	Timestamp      time.Time `json:"timestamp"`        // Request timestamp

	// Dataset
	Dataset        *FiscalizationDataset `json:"dataset"`

	// Certificate reference (for signing)
	CertificateID  string    `json:"certificate_id"`   // ID of cert to sign with

	// Environment
	Environment    string    `json:"environment"`      // "demo" or "production"
}

// FiscalizationResponse represents the response from Porezna's fiscalization web service
type FiscalizationResponse struct {
	// Response identification
	ResponseID     string    `json:"response_id"`      // Porezna's response ID
	RequestID      string    `json:"request_id"`       // Matches request

	// Status
	IsAccepted     bool      `json:"is_accepted"`
	RejectReason   string    `json:"reject_reason,omitempty"`

	// Fiscalization identifiers
	FiscalizationID string   `json:"fiscalization_id,omitempty"` // Unique fiscalization ID
	JIR            string    `json:"jir,omitempty"`              // JIR (unique identifier)
	SerialNumber   string    `json:"serial_number,omitempty"`    // Serial number from Porezna

	// Timestamps
	ReceivedAt     time.Time `json:"received_at"`
	ProcessedAt    time.Time `json:"processed_at"`

	// Raw response (for audit/storage)
	RawResponse    string    `json:"raw_response,omitempty"`
}

// IssuerFiscalization represents issuer-side fiscalization state for an invoice
// This is stored with the invoice to track fiscalization status and retry logic
type IssuerFiscalization struct {
	ID            string `json:"id" db:"id"`
	TenantID      string `json:"tenant_id" db:"tenant_id"`
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`
	RequestID     string `json:"request_id,omitempty" db:"request_id"`

	// Status
	Status FiscalizationStatus `json:"status"`

	// Most recent attempt
	LastAttemptAt *time.Time `json:"last_attempt_at,omitempty"`
	NextRetryAt   *time.Time `json:"next_retry_at,omitempty"`
	AttemptCount  int        `json:"attempt_count"`

	// Latest response (if any)
	Response *FiscalizationResponse `json:"response,omitempty"`

	// Error state
	LastError        string `json:"last_error,omitempty"`
	PermanentFailure bool   `json:"permanent_failure"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RecipientFiscalization represents recipient-side fiscalization state for an inbound invoice
// Recipient fiscalization must occur within 5 working days of receipt
type RecipientFiscalization struct {
	ID            string `json:"id" db:"id"`
	TenantID      string `json:"tenant_id" db:"tenant_id"`
	InboxItemID   string `json:"inbox_item_id"`
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`
	RequestID     string `json:"request_id,omitempty" db:"request_id"`

	// Status
	Status FiscalizationStatus `json:"status"`

	// SLA tracking
	ReceivedAt   time.Time  `json:"received_at"`            // When invoice was received
	DeadlineAt   time.Time  `json:"deadline_at"`            // 5 working days later
	FiscalizedAt *time.Time `json:"fiscalized_at,omitempty"`

	// Retry state
	LastAttemptAt *time.Time `json:"last_attempt_at,omitempty"`
	AttemptCount  int        `json:"attempt_count"`

	// Response
	Response *FiscalizationResponse `json:"response,omitempty"`

	// Error state
	LastError        string `json:"last_error,omitempty"`
	PermanentFailure bool   `json:"permanent_failure"`

	// Timestamps
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RequiresIssuerFiscalization returns true if the invoice requires issuer fiscalization
func (i *Invoice) RequiresIssuerFiscalization() bool {
	return i.IsOutbound() && !i.IsDraft() && i.StatusFiscalizationIssuer != FiscalizationStatusAccepted
}

// RequiresRecipientFiscalization returns true if the invoice requires recipient fiscalization
func (i *Invoice) RequiresRecipientFiscalization() bool {
	return i.IsInbound() && i.StatusDelivery != DeliveryStatusDraft &&
		i.StatusFiscalizationRecipient != FiscalizationStatusAccepted
}

// FiscalizationDeadline calculates the deadline for recipient fiscalization
// (5 working days after receipt, excluding weekends and holidays)
func (r *RecipientFiscalization) FiscalizationDeadline() time.Time {
	return r.DeadlineAt
}

// IsOverdue returns true if recipient fiscalization is past the deadline
func (r *RecipientFiscalization) IsOverdue() bool {
	if r.Status == FiscalizationStatusAccepted {
		return false
	}
	return time.Now().After(r.DeadlineAt)
}

// IsSLARisk returns true if recipient fiscalization is nearing the deadline
func (r *RecipientFiscalization) IsSLARisk(threshold time.Duration) bool {
	if r.Status == FiscalizationStatusAccepted {
		return false
	}
	return time.Until(r.DeadlineAt) <= threshold
}

// CreateRecipientFiscalization creates a new recipient fiscalization record for an inbound invoice
func CreateRecipientFiscalization(
	inboxItemID, tenantID, invoiceID, invoiceNumber string,
	receivedAt, deadlineAt time.Time,
) *RecipientFiscalization {
	now := time.Now()
	return &RecipientFiscalization{
		ID:            generateRecipientFiscalizationID(),
		InboxItemID:   inboxItemID,
		TenantID:      tenantID,
		InvoiceID:     invoiceID,
		InvoiceNumber: invoiceNumber,
		Status:        FiscalizationStatusPending,
		ReceivedAt:    receivedAt,
		DeadlineAt:    deadlineAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// generateRecipientFiscalizationID generates a unique recipient fiscalization ID
func generateRecipientFiscalizationID() string {
	return fmt.Sprintf("rfc_%d", time.Now().UnixNano())
}
