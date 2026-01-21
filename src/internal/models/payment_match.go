package models

import "time"

// PaymentMatch represents a reconciled bank transaction matched to an invoice.
// This is used to generate payment report drafts from bank matches.
type PaymentMatch struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	InvoiceID    string    `json:"invoice_id"`
	Amount       float64   `json:"amount"`
	PaidAt       time.Time `json:"paid_at"`
	Method       string    `json:"method,omitempty"`
	Reference    string    `json:"reference,omitempty"`
	TransactionID string   `json:"transaction_id,omitempty"`
	BankAccount  string    `json:"bank_account,omitempty"`
	PayerName    string    `json:"payer_name,omitempty"`
	PayerOIB     string    `json:"payer_oib,omitempty"`
	MatchedAt    time.Time `json:"matched_at,omitempty"`
	MatchedBy    string    `json:"matched_by,omitempty"`
}
