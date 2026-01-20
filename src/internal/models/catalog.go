package models

import (
	"time"
)

// Product represents a product or service in a tenant's catalog.
// Catalog items are used to quickly populate invoice line items with
// pre-configured values including KPD codes, VAT rates, and pricing.
type Product struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Product type
	Type ProductType `json:"type" db:"type"`

	// Product code (internal identifier for the tenant's business)
	Code string `json:"code,omitempty" db:"code"`

	// Name (description of the product/service)
	Name string `json:"name" db:"name"`

	// Detailed description
	Description string `json:"description,omitempty" db:"description"`

	// KPD code (Klasifikacija proizvoda i usluga / Classification of Products and Services)
	// 6-digit code, MANDATORY for eRačun compliance
	// This is the default KPD code when this product is added to an invoice
	KPDCode string `json:"kpd_code" db:"kpd_code"`

	// Unit of measure (e.g., EA, HUR, KGM)
	Unit string `json:"unit,omitempty" db:"unit"`

	// Default unit price (can be overridden on invoice)
	UnitPrice float64 `json:"unit_price" db:"unit_price"`

	// Default VAT category and rate
	VATCategory VATCategory `json:"vat_category" db:"vat_category"`
	VATRate     float64     `json:"vat_rate" db:"vat_rate"` // Percentage (e.g., 25.0 for 25%)

	// Currency code (ISO 4217)
	Currency string `json:"currency" db:"currency"`

	// Status
	Status ProductStatus `json:"status" db:"status"`

	// Metadata
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`

	// User who created/last modified
	CreatedBy string `json:"created_by" db:"created_by"`
	UpdatedBy string `json:"updated_by,omitempty" db:"updated_by"`
}

// ProductType represents whether this is a product or service
type ProductType string

const (
	// ProductTypeProduct represents physical goods
	ProductTypeProduct ProductType = "product"
	// ProductTypeService represents services
	ProductTypeService ProductType = "service"
)

// ProductStatus represents the current status of a catalog item
type ProductStatus string

const (
	// ProductStatusActive means the product can be used in new invoices
	ProductStatusActive ProductStatus = "active"
	// ProductStatusInactive means the product is not available for new invoices
	ProductStatusInactive ProductStatus = "inactive"
	// ProductStatusDeleted means the product has been soft-deleted
	ProductStatusDeleted ProductStatus = "deleted"
)

// IsActive returns true if the product is active
func (p *Product) IsActive() bool {
	return p.Status == ProductStatusActive && p.DeletedAt == nil
}

// IsService returns true if this is a service type
func (p *Product) IsService() bool {
	return p.Type == ProductTypeService
}

// IsProduct returns true if this is a product type
func (p *Product) IsProduct() bool {
	return p.Type == ProductTypeProduct
}

// ToInvoiceLine converts this product to an invoice line with default values
func (p *Product) ToInvoiceLine() InvoiceLine {
	return InvoiceLine{
		Description: p.Name,
		Quantity:    1,
		Unit:        p.Unit,
		UnitPrice:   p.UnitPrice,
		KPDCode:     p.KPDCode,
		VATCategory: p.VATCategory,
		VATRate:     p.VATRate,
		NetAmount:   p.UnitPrice, // quantity * unit_price
		ItemID:      p.ID,
	}
}

// HasValidKPD returns true if the product has a valid 6-digit KPD code
func (p *Product) HasValidKPD() bool {
	if len(p.KPDCode) != 6 {
		return false
	}
	for _, c := range p.KPDCode {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
