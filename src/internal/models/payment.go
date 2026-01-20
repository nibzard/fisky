package models

import (
	"time"
)

// Payment represents a payment record for an outbound invoice.
// This tracks when invoices are paid for monthly payment reporting to Porezna.
type Payment struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Invoice reference
	InvoiceID string `json:"invoice_id" db:"invoice_id"`

	// Payment amount (may be partial)
	Amount float64 `json:"amount" db:"amount"`

	// Payment date
	PaidAt time.Time `json:"paid_at" db:"paid_at"`

	// Payment method (bank_transfer, card, cash, etc.)
	Method string `json:"method,omitempty" db:"method"`

	// Payment reference (transaction ID, check number, etc.)
	Reference string `json:"reference,omitempty" db:"reference"`

	// Bank account used for receiving payment
	BankAccount string `json:"bank_account,omitempty" db:"bank_account"`

	// Payer reference (who made the payment)
	PayerName string `json:"payer_name,omitempty" db:"payer_name"`
	PayerOIB  string `json:"payer_oib,omitempty" db:"payer_oib"`

	// Whether this payment has been reported to Porezna
	Reported     bool      `json:"reported" db:"reported"`
	ReportedAt   *time.Time `json:"reported_at,omitempty" db:"reported_at"`
	ReportingPeriod string  `json:"reporting_period,omitempty" db:"reporting_period"` // Format: "2026-01"

	// Notes
	Notes string `json:"notes,omitempty" db:"notes"`

	// User who recorded the payment
	RecordedBy string `json:"recorded_by" db:"recorded_by"`

	// Metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// PaymentRepositoryFilter defines filtering options for listing payments
type PaymentRepositoryFilter struct {
	InvoiceID        string
	Reported         *bool
	ReportingPeriod  string
	PaidFrom         *time.Time
	PaidTo           *time.Time
	IncludeDeleted   bool
	Limit            int
	Offset           int
}

// MarkReported marks the payment as reported for the given period
func (p *Payment) MarkReported(period string) {
	p.Reported = true
	p.ReportingPeriod = period
	now := time.Now()
	p.ReportedAt = &now
}
