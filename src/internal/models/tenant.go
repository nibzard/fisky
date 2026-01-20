package models

import (
	"time"
)

// Tenant represents a company/organization in the system.
// In Croatia, each tenant is identified by their OIB (Osobni identifikacijski broj).
type Tenant struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	OIB       string    `json:"oib" db:"oib"` // OIB is unique identifier for Croatian companies/individuals

	// Address
	Street   string `json:"street,omitempty" db:"street"`
	StreetNo string `json:"street_no,omitempty" db:"street_no"`
	City     string `json:"city,omitempty" db:"city"`
	PostalCode string `json:"postal_code,omitempty" db:"postal_code"`
	Country  string `json:"country,omitempty" db:"country"` // Default: HR

	// VAT Status
	VATStatus    VATStatus `json:"vat_status" db:"vat_status"`
	VATNumber    string    `json:"vat_number,omitempty" db:"vat_number"`

	// Invoice numbering configuration
	InvoiceNumberingConfig InvoiceNumberingConfig `json:"invoice_numbering_config" db:"invoice_numbering_config"`

	// Environment
	Environment Environment `json:"environment" db:"environment"` // demo or prod

	// Status
	Status TenantStatus `json:"status" db:"status"`

	// Metadata
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// VATStatus represents the VAT status of a tenant
type VATStatus string

const (
	VATStatusVATPayer     VATStatus = "vat_payer"      // PDV obveznik
	VATStatusNonVATPayer  VATStatus = "non_vat_payer"  // Nije PDV obveznik
	VATStatusExempt       VATStatus = "exempt"         // Oslobođen
)

// Environment represents the tenant environment (demo or production)
type Environment string

const (
	EnvironmentDemo Environment = "demo"
	EnvironmentProd Environment = "prod"
)

// TenantStatus represents the current status of a tenant
type TenantStatus string

const (
	TenantStatusActive    TenantStatus = "active"
	TenantStatusSuspended TenantStatus = "suspended"
	TenantStatusDeleted   TenantStatus = "deleted"
)

// InvoiceNumberingConfig defines how invoice numbers are generated for a tenant
type InvoiceNumberingConfig struct {
	Prefix        string `json:"prefix" db:"prefix"`                   // e.g., "INV-"
	SequenceStart int    `json:"sequence_start" db:"sequence_start"`   // Starting number
	PerYearReset  bool   `json:"per_year_reset" db:"per_year_reset"`   // Reset sequence each year
	Padding       int    `json:"padding" db:"padding"`                 // Zero-padding (e.g., 4 = 0001)
}

// DefaultInvoiceNumberingConfig returns sensible defaults for invoice numbering
func DefaultInvoiceNumberingConfig() InvoiceNumberingConfig {
	return InvoiceNumberingConfig{
		Prefix:        "",
		SequenceStart: 1,
		PerYearReset:  true,
		Padding:       4,
	}
}

// IsActive returns true if the tenant is active
func (t *Tenant) IsActive() bool {
	return t.Status == TenantStatusActive && t.DeletedAt == nil
}

// IsDemo returns true if this is a demo environment tenant
func (t *Tenant) IsDemo() bool {
	return t.Environment == EnvironmentDemo
}
