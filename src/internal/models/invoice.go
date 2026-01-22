package models

import (
	"time"
)

// Invoice represents the canonical invoice data model for both outbound and inbound invoices.
// This model is the source of truth for all invoice operations and serves as the basis
// for UBL/CII XML generation and parsing.
//
// Per Croatian eRačun requirements:
// - Every line item must have a KPD code (6-digit classification)
// - Due date is mandatory (used in fiscalization dataset)
// - Buyer OIB is mandatory for domestic invoices
// - The invoice must comply with EN 16931 standard
type Invoice struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Direction: outbound (issued by tenant) or inbound (received by tenant)
	Direction InvoiceDirection `json:"direction" db:"direction"`

	// Invoice number (tenant-specific, per numbering scheme)
	InvoiceNumber string `json:"invoice_number" db:"invoice_number"`

	// Invoice type (standard, credit note, etc.)
	Type InvoiceType `json:"type" db:"type"`

	// Issue date: when the invoice was issued
	// Note: Croatian law distinguishes between issue date and invoice date
	IssueDate time.Time `json:"issue_date" db:"issue_date"`

	// Invoice date: the date shown on the invoice (may differ from issue date)
	InvoiceDate *time.Time `json:"invoice_date,omitempty" db:"invoice_date"`

	// Due date: when payment is due (mandatory for fiscalization)
	DueDate *time.Time `json:"due_date,omitempty" db:"due_date"`

	// Currency code (ISO 4217, e.g., EUR, USD)
	Currency string `json:"currency" db:"currency"`

	// Supplier (issuer) information - always populated
	Supplier Party `json:"supplier" db:"supplier"`

	// Customer (recipient) information - always populated
	Customer Party `json:"customer" db:"customer"`

	// Payment terms and instructions
	Payment Payment `json:"payment" db:"payment"`

	// Line items (goods and/or services)
	// Each line MUST have a KPD code for eRačun compliance
	Lines []InvoiceLine `json:"lines" db:"lines"`

	// Totals (calculated deterministically from lines)
	Totals InvoiceTotals `json:"totals" db:"totals"`

	// Tax breakdown (VAT by category and rate)
	TaxBreakdown []TaxBreakdown `json:"tax_breakdown,omitempty" db:"tax_breakdown"`

	// Allowances and charges (document level)
	Allowances []AllowanceCharge `json:"allowances,omitempty" db:"allowances"`
	Charges    []AllowanceCharge `json:"charges,omitempty" db:"charges"`

	// Attachments (e.g., delivery notes, time sheets)
	Attachments []Attachment `json:"attachments,omitempty" db:"attachments"`

	// Notes (free text)
	Note string `json:"note,omitempty" db:"note"`

	// Status fields for various pipelines
	StatusDelivery          DeliveryStatus `json:"status_delivery" db:"status_delivery"`
	StatusFiscalizationIssuer FiscalizationStatus `json:"status_fiscalization_issuer" db:"status_fiscalization_issuer"`
	StatusFiscalizationRecipient FiscalizationStatus `json:"status_fiscalization_recipient,omitempty" db:"status_fiscalization_recipient"`
	StatusReporting         ReportingStatus `json:"status_reporting" db:"status_reporting"`

	// Tracking identifier for end-to-end tracking across AS4 network
	TrackingIdentifier string `json:"tracking_identifier,omitempty" db:"tracking_identifier"`

	// External references
	PurchaseOrderRef string `json:"purchase_order_ref,omitempty" db:"purchase_order_ref"`
	SalesOrderRef    string `json:"sales_order_ref,omitempty" db:"sales_order_ref"`

	// Metadata
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`

	// Fiscalization
	IssuerFiscalizationID    string `json:"issuer_fiscalization_id,omitempty" db:"issuer_fiscalization_id"`
	RecipientFiscalizationID string `json:"recipient_fiscalization_id,omitempty" db:"recipient_fiscalization_id"`

	// Fallback flow (when recipient not in AMS)
	FallbackReason       string     `json:"fallback_reason,omitempty" db:"fallback_reason"`               // Why fallback was triggered
	FallbackMethod       string     `json:"fallback_method,omitempty" db:"fallback_method"`               // e.g., "paper", "pdf_email"
	FallbackIssuedAt     *time.Time `json:"fallback_issued_at,omitempty" db:"fallback_issued_at"`         // When fallback was issued
	eIzvjestavanjeID     string     `json:"eizvjestavanje_id,omitempty" db:"eizvjestavanje_id"`           // eIzvještavanje submission ID
	ConvertedToERacunAt  *time.Time `json:"converted_to_eracun_at,omitempty" db:"converted_to_eracun_at"` // When converted from fallback to eRačun
	ConversionNote       string     `json:"conversion_note,omitempty" db:"conversion_note"`               // Notes about the conversion

	// User who created/last modified
	CreatedBy string `json:"created_by" db:"created_by"`
	UpdatedBy string `json:"updated_by,omitempty" db:"updated_by"`
}

// InvoiceDirection indicates whether this is an outbound (sent) or inbound (received) invoice
type InvoiceDirection string

const (
	// InvoiceDirectionOutbound means the tenant issued this invoice
	InvoiceDirectionOutbound InvoiceDirection = "outbound"
	// InvoiceDirectionInbound means the tenant received this invoice
	InvoiceDirectionInbound InvoiceDirection = "inbound"
)

// InvoiceType represents the type of invoice document
type InvoiceType string

const (
	// InvoiceTypeStandard is a standard commercial invoice
	InvoiceTypeStandard InvoiceType = "standard"
	// InvoiceTypeCreditNote is a credit note (refunds/corrections)
	InvoiceTypeCreditNote InvoiceType = "credit_note"
	// InvoiceTypeDebitNote is a debit note (additional charges)
	InvoiceTypeDebitNote InvoiceType = "debit_note"
	// InvoiceTypeSelfBilling is a self-billed invoice (buyer issues on behalf of supplier)
	InvoiceTypeSelfBilling InvoiceType = "self_billing"
	// InvoiceTypeProforma is a proforma invoice (preliminary, not legal)
	InvoiceTypeProforma InvoiceType = "proforma"
)

// Party represents a company or individual involved in the invoice transaction
type Party struct {
	// OIB (Osobni identifikacijski broj) - Croatian identifier
	// Mandatory for domestic invoices
	OIB string `json:"oib,omitempty"`

	// Name (company or individual name)
	Name string `json:"name"`

	// Address information
	Address Address `json:"address"`

	// Contact information
	Contact Contact `json:"contact,omitempty"`

	// Additional identifiers
	// GLN (Global Location Number) - optional but useful for B2G
	GLN string `json:"gln,omitempty"`

	// VAT number (may differ from OIB for foreign entities)
	VATNumber string `json:"vat_number,omitempty"`

	// VAT status
	VATStatus VATStatus `json:"vat_status,omitempty"`
}

// Address represents a postal address
type Address struct {
	Street     string `json:"street,omitempty"`
	StreetNo   string `json:"street_no,omitempty"`
	Street2    string `json:"street2,omitempty"`    // Additional address line
	City       string `json:"city,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	Region     string `json:"region,omitempty"`     // State/Province/County
	Country    string `json:"country,omitempty"`    // ISO 3166-1 alpha-2 (e.g., HR, DE)
	CountryCode string `json:"country_code,omitempty"` // Same as Country, for clarity
}

// Contact represents contact information
type Contact struct {
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	ContactName string `json:"contact_name,omitempty"` // Name of contact person
	Department  string `json:"department,omitempty"`    // Department (e.g., "Accounts Payable")
}

// Payment represents payment terms and instructions
type Payment struct {
	// Payment means (how payment is made)
	// Common values: cash, card, bank_transfer, direct_debit, etc.
	Means string `json:"means,omitempty"`

	// Payment terms (e.g., "NET 30", "due on receipt")
	Terms string `json:"terms,omitempty"`

	// Bank account for payment
	BankAccount PaymentBankAccount `json:"bank_account,omitempty"`

	// Virtual account reference (used for payment matching in Croatia)
	VirtualAccount string `json:"virtual_account,omitempty"`

	// Payment reference number
	Reference string `json:"reference,omitempty"`
}

// PaymentBankAccount represents bank account details for invoice payment
// This is distinct from models.BankAccount which is for tenant bank accounts
type PaymentBankAccount struct {
	IBAN          string `json:"iban,omitempty"`                     // IBAN
	BIC           string `json:"bic,omitempty"`                      // BIC/SWIFT
	AccountNumber string `json:"account_number,omitempty"`           // Local account number
	BankName      string `json:"bank_name,omitempty"`                // Bank name
	BankAddress   *Address `json:"bank_address,omitempty"`            // Bank address
	Currency      string `json:"currency,omitempty"`                 // Account currency
}

// InvoiceLine represents a single line item on an invoice
type InvoiceLine struct {
	// Line number (1-indexed)
	ID int `json:"id"`

	// Description of goods or services
	Description string `json:"description"`

	// Quantity
	Quantity float64 `json:"quantity"`

	// Unit of measure (e.g., EA, HUR, KGM)
	Unit string `json:"unit,omitempty"`

	// Unit price (before tax)
	UnitPrice float64 `json:"unit_price"`

	// KPD code (Klasifikacija proizvoda i usluga / Classification of Products and Services)
	// 6-digit code, MANDATORY for eRačun compliance
	// Must be set for all lines except invoice-level summary lines
	KPDCode string `json:"kpd_code,omitempty"`

	// VAT category and rate for this line
	VATCategory VATCategory `json:"vat_category"`
	VATRate     float64     `json:"vat_rate"` // Percentage (e.g., 25.0 for 25%)

	// Line item amount (quantity * unit price)
	NetAmount float64 `json:"net_amount"`

	// Allowances and charges (line level)
	Allowances []AllowanceCharge `json:"allowances,omitempty"`
	Charges    []AllowanceCharge `json:"charges,omitempty"`

	// Item identifiers (for catalog matching)
	ItemID        string `json:"item_id,omitempty"`        // Internal catalog ID
	SupplierItemID string `json:"supplier_item_id,omitempty"` // Supplier's item code
	BuyerItemID    string `json:"buyer_item_id,omitempty"`    // Buyer's item code

	// Period for service lines (e.g., "2026-01-01 to 2026-01-31")
	ServicePeriod *DatePeriod `json:"service_period,omitempty"`

	// Delivery details for goods lines
	DeliveryLocation *Address `json:"delivery_location,omitempty"`
	DeliveryDate     *time.Time `json:"delivery_date,omitempty"`
}

// VATCategory represents the VAT category per EN 16931
type VATCategory string

const (
	// VATCategoryStandard: Standard rate
	VATCategoryStandard VATCategory = "S"
	// VATCategoryZero: Zero rate
	VATCategoryZero VATCategory = "Z"
	// VATCategoryExempt: Exempt from VAT
	VATCategoryExempt VATCategory = "E"
	// VATCategoryReverseCharge: Reverse charge (buyer accounts for VAT)
	VATCategoryReverseCharge VATCategory = "AE"
	// VATCategoryIntraEU: Intra-community supply
	VATCategoryIntraEU VATCategory = "K"
	// VATCategoryOutsideScope: Outside the scope of VAT
	VATCategoryOutsideScope VATCategory = "O"
)

// DatePeriod represents a date range
type DatePeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// AllowanceCharge represents a discount or charge at document or line level
type AllowanceCharge struct {
	// true = allowance (discount), false = charge (fee)
	IsAllowance bool `json:"is_allowance"`

	// Reason code (UNCL 5189)
	ReasonCode string `json:"reason_code,omitempty"`

	// Reason description
	Reason string `json:"reason,omitempty"`

	// Percentage (if applied as percentage of base amount)
	Percentage float64 `json:"percentage,omitempty"`

	// Amount (fixed amount or calculated amount)
	Amount float64 `json:"amount"`

	// Base amount (for percentage-based allowances/charges)
	BaseAmount float64 `json:"base_amount,omitempty"`

	// VAT category for this allowance/charge
	VATCategory VATCategory `json:"vat_category,omitempty"`
	VATRate     float64     `json:"vat_rate,omitempty"`
}

// InvoiceTotals represents the calculated totals for an invoice
type InvoiceTotals struct {
	// Line items total (net amount)
	LineTotal float64 `json:"line_total"`

	// Allowances total (subtract)
	AllowanceTotal float64 `json:"allowance_total"`

	// Charges total (add)
	ChargeTotal float64 `json:"charge_total"`

	// Net amount (line_total - allowance_total + charge_total)
	NetAmount float64 `json:"net_amount"`

	// Tax total (sum of all VAT)
	TaxTotal float64 `json:"tax_total"`

	// Gross amount (net + tax)
	GrossAmount float64 `json:"gross_amount"`

	// Paid amount (for partial payments)
	PaidAmount float64 `json:"paid_amount,omitempty"`

	// Amount due (gross - paid)
	DueAmount float64 `json:"due_amount,omitempty"`
}

// TaxBreakdown represents tax (VAT) breakdown by category and rate
type TaxBreakdown struct {
	// VAT category
	Category VATCategory `json:"category"`

	// VAT rate percentage
	Rate float64 `json:"rate"`

	// Taxable amount (net amount subject to this rate)
	TaxableAmount float64 `json:"taxable_amount"`

	// Tax amount
	TaxAmount float64 `json:"tax_amount"`
}

// Attachment represents a document attachment
type Attachment struct {
	// Attachment ID
	ID string `json:"id"`

	// File name
	FileName string `json:"file_name"`

	// MIME type
	MimeType string `json:"mime_type"`

	// File size in bytes
	Size int64 `json:"size"`

	// Storage location
	Location string `json:"location"`

	// Description
	Description string `json:"description,omitempty"`

	// Document type code (UNCL 1001)
	DocumentTypeCode string `json:"document_type_code,omitempty"`

	// Hash for integrity verification
	Hash     string `json:"hash,omitempty"`
	HashAlgo string `json:"hash_algo,omitempty"` // e.g., "SHA-256"
}

// DeliveryStatus represents the delivery status for outbound invoices
type DeliveryStatus string

const (
	DeliveryStatusDraft       DeliveryStatus = "draft"        // Not yet sent
	DeliveryStatusReadyToSend DeliveryStatus = "ready_to_send" // Validated, ready
	DeliveryStatusSending     DeliveryStatus = "sending"      // In transit
	DeliveryStatusSent        DeliveryStatus = "sent"         // Submitted to gateway
	DeliveryStatusDelivered   DeliveryStatus = "delivered"    // Receipt received
	DeliveryStatusFailed      DeliveryStatus = "failed"       // Permanent failure

	// Fallback delivery statuses (when recipient not in AMS)
	DeliveryStatusFallbackPending   DeliveryStatus = "fallback_pending"   // Queued for fallback
	DeliveryStatusFallbackIssued    DeliveryStatus = "fallback_issued"    // Fallback invoice issued
	DeliveryStatusFallbackReported  DeliveryStatus = "fallback_reported"  // eIzvještavanje submitted

	// Inbound delivery statuses
	DeliveryStatusReceived   DeliveryStatus = "received"   // Received via AS4
	DeliveryStatusProcessing DeliveryStatus = "processing" // Being processed
	DeliveryStatusAccepted   DeliveryStatus = "accepted"   // Accepted by recipient
	DeliveryStatusRejected   DeliveryStatus = "rejected"   // Rejected by recipient
)

// FiscalizationStatus represents the fiscalization status
type FiscalizationStatus string

const (
	FiscalizationStatusPending   FiscalizationStatus = "pending"   // Not yet submitted
	FiscalizationStatusSubmitted FiscalizationStatus = "submitted" // Sent to Porezna
	FiscalizationStatusAccepted  FiscalizationStatus = "accepted"  // Accepted by Porezna
	FiscalizationStatusRejected  FiscalizationStatus = "rejected"  // Rejected by Porezna
	FiscalizationStatusRetrying  FiscalizationStatus = "retrying"  // Transient failure, retrying
)

// ReportingStatus represents the monthly reporting status
type ReportingStatus string

const (
	ReportingStatusNone                 ReportingStatus = "none"                  // No reporting needed
	ReportingStatusQueuedRejection      ReportingStatus = "queued_rejection"      // Queued for rejection report
	ReportingStatusReportedRejection    ReportingStatus = "reported_rejection"    // Reported
	ReportingStatusQueuedPayment        ReportingStatus = "queued_payment"        // Queued for payment report
	ReportingStatusReportedPayment      ReportingStatus = "reported_payment"      // Reported
	ReportingStatusQueuedFallbackERacun ReportingStatus = "queued_fallback_eracun" // Queued for "could not issue eRačun" report
	ReportingStatusReportedFallbackERacun ReportingStatus = "reported_fallback_eracun" // Reported
)

// IsDraft returns true if the invoice is in draft status
func (i *Invoice) IsDraft() bool {
	return i.StatusDelivery == DeliveryStatusDraft
}

// IsOutbound returns true if this is an outbound invoice
func (i *Invoice) IsOutbound() bool {
	return i.Direction == InvoiceDirectionOutbound
}

// IsInbound returns true if this is an inbound invoice
func (i *Invoice) IsInbound() bool {
	return i.Direction == InvoiceDirectionInbound
}

// IsCreditNote returns true if this is a credit note
func (i *Invoice) IsCreditNote() bool {
	return i.Type == InvoiceTypeCreditNote
}

// HasKPDComplete returns true if all lines have a KPD code
// This is mandatory for eRačun compliance
func (i *Invoice) HasKPDComplete() bool {
	for _, line := range i.Lines {
		if line.KPDCode == "" {
			return false
		}
	}
	return len(i.Lines) > 0
}

// RequiresFiscalization returns true if issuer fiscalization is required
func (i *Invoice) RequiresFiscalization() bool {
	return i.IsOutbound() && !i.IsDraft()
}

// RequiresRecipientFiscalization returns true if recipient fiscalization is required
func (i *Invoice) RequiresRecipientFiscalization() bool {
	return i.IsInbound() && i.StatusDelivery != DeliveryStatusDraft
}

// HasDueDate returns true if the invoice has a due date set
func (i *Invoice) HasDueDate() bool {
	return i.DueDate != nil
}

// CustomerIsDomestic returns true if the customer is in Croatia
func (i *Invoice) CustomerIsDomestic() bool {
	return i.Customer.Address.Country == "HR" || i.Customer.Address.Country == ""
}

// CustomerHasOIB returns true if the customer OIB is set
func (i *Invoice) CustomerHasOIB() bool {
	return i.Customer.OIB != ""
}

// IsFiscalized returns true if issuer fiscalization is complete
func (i *Invoice) IsFiscalized() bool {
	return i.StatusFiscalizationIssuer == FiscalizationStatusAccepted
}

// IsRecipientFiscalized returns true if recipient fiscalization is complete
func (i *Invoice) IsRecipientFiscalized() bool {
	return i.StatusFiscalizationRecipient == FiscalizationStatusAccepted
}

// InFallbackFlow returns true if this invoice is in the fallback flow
func (i *Invoice) InFallbackFlow() bool {
	return i.StatusDelivery == DeliveryStatusFallbackPending ||
		i.StatusDelivery == DeliveryStatusFallbackIssued ||
		i.StatusDelivery == DeliveryStatusFallbackReported
}

// CanConvertToERacun returns true if this invoice can be converted from fallback to eRačun
func (i *Invoice) CanConvertToERacun() bool {
	return i.StatusDelivery == DeliveryStatusFallbackIssued ||
		i.StatusDelivery == DeliveryStatusFallbackReported
}
