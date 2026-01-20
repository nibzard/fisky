package models

import (
	"time"
)

// Customer represents a customer in a tenant's customer directory.
// The customer directory stores frequently used customer information
// to streamline invoice creation and ensure OIB validation.
type Customer struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// OIB (Osobni identifikacijski broj) - Croatian identifier
	// Mandatory for domestic customers, optional for foreign
	OIB string `json:"oib,omitempty" db:"oib"`

	// Name (company or individual name)
	Name string `json:"name" db:"name"`

	// Address information
	Address Address `json:"address" db:"address"`

	// Contact information
	Contact Contact `json:"contact,omitempty" db:"contact"`

	// Additional identifiers
	// GLN (Global Location Number) - optional but useful for B2G
	GLN string `json:"gln,omitempty" db:"gln"`

	// VAT number (may differ from OIB for foreign entities)
	VATNumber string `json:"vat_number,omitempty" db:"vat_number"`

	// VAT status
	VATStatus VATStatus `json:"vat_status,omitempty" db:"vat_status"`

	// Customer type (business vs individual)
	CustomerType CustomerType `json:"customer_type" db:"customer_type"`

	// Customer status
	Status CustomerStatus `json:"status" db:"status"`

	// Payment terms (e.g., "NET 30", "due on receipt")
	PaymentTerms string `json:"payment_terms,omitempty" db:"payment_terms"`

	// Default payment means (how payment is typically made)
	// Common values: bank_transfer, card, cash, etc.
	DefaultPaymentMeans string `json:"default_payment_means,omitempty" db:"default_payment_means"`

	// Default bank account for payments (from customer's perspective)
	// This is where the tenant would send money if needed
	BankAccount *BankAccount `json:"bank_account,omitempty" db:"bank_account"`

	// Default currency for invoices to this customer
	DefaultCurrency string `json:"default_currency,omitempty" db:"default_currency"`

	// Notes about this customer
	Notes string `json:"notes,omitempty" db:"notes"`

	// Metadata
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`

	// User who created/last modified
	CreatedBy string `json:"created_by" db:"created_by"`
	UpdatedBy string `json:"updated_by,omitempty" db:"updated_by"`
}

// CustomerType represents whether the customer is a business or individual
type CustomerType string

const (
	// CustomerTypeBusiness represents a company/business entity
	CustomerTypeBusiness CustomerType = "business"
	// CustomerTypeIndividual represents an individual person
	CustomerTypeIndividual CustomerType = "individual"
)

// CustomerStatus represents the current status of a customer
type CustomerStatus string

const (
	// CustomerStatusActive means the customer can be used in new invoices
	CustomerStatusActive CustomerStatus = "active"
	// CustomerStatusInactive means the customer is not available for new invoices
	CustomerStatusInactive CustomerStatus = "inactive"
	// CustomerStatusBlocked means the customer is blocked (e.g., payment issues)
	CustomerStatusBlocked CustomerStatus = "blocked"
)

// IsActive returns true if the customer is active
func (c *Customer) IsActive() bool {
	return c.Status == CustomerStatusActive && c.DeletedAt == nil
}

// IsDomestic returns true if the customer is in Croatia (based on address country)
func (c *Customer) IsDomestic() bool {
	return c.Address.Country == "HR" || c.Address.Country == "" || c.Address.CountryCode == "HR" || c.Address.CountryCode == ""
}

// RequiresOIB returns true if OIB is required for this customer
// OIB is required for domestic customers per Croatian eRačun rules
func (c *Customer) RequiresOIB() bool {
	return c.IsDomestic()
}

// HasValidOIB returns true if the customer has a valid Croatian OIB
// OIB validation: 11 digits, passes ISO 7064 Mod 11-10 checksum
func (c *Customer) HasValidOIB() bool {
	return ValidateOIB(c.OIB)
}

// ToParty converts this customer to a Party for use in invoices
func (c *Customer) ToParty() Party {
	return Party{
		OIB:       c.OIB,
		Name:      c.Name,
		Address:   c.Address,
		Contact:   c.Contact,
		GLN:       c.GLN,
		VATNumber: c.VATNumber,
		VATStatus: c.VATStatus,
	}
}

// ValidateOIB validates a Croatian OIB (Osobni identifikacijski broj).
// OIB is an 11-digit number that passes ISO 7064 Mod 11-10 checksum.
//
// This is a centralized validation function used across the system.
// Returns true if OIB is valid, false otherwise.
func ValidateOIB(oib string) bool {
	// Empty OIB is valid for foreign customers
	if oib == "" {
		return true
	}

	// OIB must be 11 digits
	if len(oib) != 11 {
		return false
	}

	// All characters must be digits
	for _, c := range oib {
		if c < '0' || c > '9' {
			return false
		}
	}

	// Validate checksum using ISO 7064 Mod 11-10
	// The last digit is the check digit
	var remainder int
	for i := 0; i < 10; i++ {
		digit := int(oib[i] - '0')
		remainder += digit
		remainder = remainder % 10
		if remainder == 0 {
			remainder = 10
		}
		remainder *= 2
		remainder = remainder % 11
	}

	checkDigit := 11 - remainder
	if checkDigit == 10 {
		checkDigit = 0
	}

	return checkDigit == int(oib[10]-'0')
}

// IsOIBFormatValid checks if OIB has correct format (11 digits) without validating checksum
func IsOIBFormatValid(oib string) bool {
	if oib == "" {
		return true
	}

	if len(oib) != 11 {
		return false
	}

	for _, c := range oib {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}
