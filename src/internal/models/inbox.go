package models

import "time"

// InboxStatus represents the UI-facing status buckets for inbound invoices.
type InboxStatus string

const (
	InboxStatusNew      InboxStatus = "new"
	InboxStatusDueSoon  InboxStatus = "due_soon"
	InboxStatusOverdue  InboxStatus = "overdue"
	InboxStatusAccepted InboxStatus = "accepted"
	InboxStatusRejected InboxStatus = "rejected"
)

// InboxItem is a simplified view of an inbound invoice for the inbox UI.
type InboxItem struct {
	ID            string         `json:"id"`
	TenantID      string         `json:"tenant_id"`
	InvoiceNumber string         `json:"invoice_number"`
	SupplierName  string         `json:"supplier_name"`
	SupplierOIB   string         `json:"supplier_oib"`
	IssueDate     time.Time      `json:"issue_date"`
	DueDate       *time.Time     `json:"due_date,omitempty"`
	Amount        float64        `json:"amount"`
	Currency      string         `json:"currency"`
	Status        InboxStatus    `json:"status"`
	DeliveryStatus DeliveryStatus `json:"delivery_status"`
}
