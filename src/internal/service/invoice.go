package service

import (
	"fmt"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// InvoiceService handles invoice business logic and validation.
// It ensures that all invoices comply with Croatian eRačun requirements
// and EN 16931 standards.
type InvoiceService struct{}

// NewInvoiceService creates a new invoice service
func NewInvoiceService() *InvoiceService {
	return &InvoiceService{}
}

// CreateInvoice creates a new draft invoice
func (s *InvoiceService) CreateInvoice(tenantID string, direction models.InvoiceDirection, createdBy string) *models.Invoice {
	now := time.Now()
	return &models.Invoice{
		ID:              generateInvoiceID(),
		TenantID:        tenantID,
		Direction:       direction,
		Type:            models.InvoiceTypeStandard,
		IssueDate:       now,
		Currency:        "EUR",
		StatusDelivery:  models.DeliveryStatusDraft,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		StatusReporting: models.ReportingStatusNone,
		CreatedAt:       now,
		UpdatedAt:       now,
		CreatedBy:       createdBy,
		Lines:           []models.InvoiceLine{},
	}
}

// ValidateForSend checks if an invoice is ready to send as eRačun
// Returns a list of validation errors, or nil if the invoice is valid
func (s *InvoiceService) ValidateForSend(invoice *models.Invoice) []error {
	var validationErrors []error

	// Check: invoice must be in draft or ready to send status
	if invoice.StatusDelivery != models.DeliveryStatusDraft &&
	   invoice.StatusDelivery != models.DeliveryStatusReadyToSend {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("status", "invoice must be in draft status to send", ""))
	}

	// Check: supplier information
	if invoice.Supplier.Name == "" {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("supplier.name", "supplier name is required", ""))
	}
	if invoice.Supplier.OIB == "" {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("supplier.oib", "supplier OIB is required", ""))
	}
	if !s.isValidAddress(&invoice.Supplier.Address) {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("supplier.address", "supplier address is incomplete", ""))
	}

	// Check: customer information
	if invoice.Customer.Name == "" {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("customer.name", "customer name is required", ""))
	}

	// For domestic invoices, OIB is mandatory
	if invoice.CustomerIsDomestic() && invoice.Customer.OIB == "" {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("customer.oib", "customer OIB is required for domestic invoices", ""))
	}

	// Check: dates
	if invoice.IssueDate.IsZero() {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("issue_date", "issue date is required", ""))
	}

	// Due date is mandatory for fiscalization
	if !invoice.HasDueDate() {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("due_date", "due date is required for fiscalization", ""))
	}

	// Check: at least one line item
	if len(invoice.Lines) == 0 {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("lines", "at least one line item is required", ""))
	}

	// Validate each line item
	for i, line := range invoice.Lines {
		if err := s.validateLine(&line, i); err != nil {
			validationErrors = append(validationErrors, err)
		}
	}

	// Check: all lines have KPD codes (mandatory for eRačun)
	if !invoice.HasKPDComplete() {
		validationErrors = append(validationErrors,
			errors.NewInvoiceValidationError("lines", "all line items must have KPD codes for eRačun compliance", ""))
	}

	// Check: totals are consistent
	if err := s.validateTotals(invoice); err != nil {
		validationErrors = append(validationErrors, err)
	}

	if len(validationErrors) > 0 {
		return validationErrors
	}
	return nil
}

// ValidateForFiscalization checks if an invoice is ready for fiscalization
func (s *InvoiceService) ValidateForFiscalization(invoice *models.Invoice) error {
	// Must have a due date
	if !invoice.HasDueDate() {
		return errors.NewInvoiceValidationError("due_date", "due date is required for fiscalization dataset", "fiscalization")
	}

	// Must have supplier OIB
	if invoice.Supplier.OIB == "" {
		return errors.NewInvoiceValidationError("supplier.oib", "supplier OIB is required for fiscalization", "fiscalization")
	}

	// Must have customer OIB for domestic invoices
	if invoice.CustomerIsDomestic() && invoice.Customer.OIB == "" {
		return errors.NewInvoiceValidationError("customer.oib", "customer OIB is required for fiscalization", "fiscalization")
	}

	// All lines must have KPD codes
	if !invoice.HasKPDComplete() {
		return errors.ErrKPDRequired
	}

	// Must have tax breakdown
	if len(invoice.TaxBreakdown) == 0 {
		return errors.NewInvoiceValidationError("tax_breakdown", "tax breakdown is required for fiscalization", "fiscalization")
	}

	// Must have valid totals
	if invoice.Totals.NetAmount <= 0 {
		return errors.NewInvoiceValidationError("totals", "net amount must be positive", "fiscalization")
	}

	return nil
}

// CalculateTotals computes the invoice totals deterministically from line items
func (s *InvoiceService) CalculateTotals(invoice *models.Invoice) models.InvoiceTotals {
	totals := models.InvoiceTotals{}

	// Calculate line totals and tax breakdown
	taxByCategoryAndRate := make(map[string]*models.TaxBreakdown)

	for _, line := range invoice.Lines {
		// Sum line totals
		totals.LineTotal += line.NetAmount

		// Calculate line VAT
		lineVATAmount := line.NetAmount * (line.VATRate / 100)
		totals.TaxTotal += lineVATAmount

		// Track tax breakdown by category and rate
		key := fmt.Sprintf("%s_%.2f", line.VATCategory, line.VATRate)
		if tax, ok := taxByCategoryAndRate[key]; !ok {
			taxByCategoryAndRate[key] = &models.TaxBreakdown{
				Category:      line.VATCategory,
				Rate:          line.VATRate,
				TaxableAmount: line.NetAmount,
				TaxAmount:     lineVATAmount,
			}
		} else {
			tax.TaxableAmount += line.NetAmount
			tax.TaxAmount += lineVATAmount
		}
	}

	// Sum document-level allowances
	for _, allowance := range invoice.Allowances {
		totals.AllowanceTotal += allowance.Amount
	}

	// Sum document-level charges
	for _, charge := range invoice.Charges {
		totals.ChargeTotal += charge.Amount
	}

	// Calculate net amount (line total - allowances + charges)
	totals.NetAmount = totals.LineTotal - totals.AllowanceTotal + totals.ChargeTotal

	// Calculate gross amount (net + tax)
	totals.GrossAmount = totals.NetAmount + totals.TaxTotal

	// Build tax breakdown slice
	invoice.TaxBreakdown = make([]models.TaxBreakdown, 0, len(taxByCategoryAndRate))
	for _, tax := range taxByCategoryAndRate {
		invoice.TaxBreakdown = append(invoice.TaxBreakdown, *tax)
	}

	return totals
}

// CanSendAsERacun checks if the invoice can be sent as eRačun
// based on recipient discoverability in AMS
func (s *InvoiceService) CanSendAsERacun(invoice *models.Invoice, recipientDiscoverable bool) (bool, string) {
	// For domestic invoices, check if recipient is discoverable in AMS
	if invoice.CustomerIsDomestic() {
		if !recipientDiscoverable {
			return false, "recipient not discoverable in AMS - fallback to paper invoice required"
		}
	}

	// Validate invoice
	if validationErrors := s.ValidateForSend(invoice); validationErrors != nil {
		return false, fmt.Sprintf("invoice validation failed: %v", validationErrors)
	}

	return true, "ready to send as eRačun"
}

// SetReadyToSend marks the invoice as ready to send after validation
func (s *InvoiceService) SetReadyToSend(invoice *models.Invoice) error {
	if validationErrors := s.ValidateForSend(invoice); validationErrors != nil {
		return fmt.Errorf("validation failed: %v", validationErrors)
	}

	invoice.StatusDelivery = models.DeliveryStatusReadyToSend
	invoice.UpdatedAt = time.Now()

	return nil
}

// validateLine validates a single invoice line
func (s *InvoiceService) validateLine(line *models.InvoiceLine, index int) error {
	if line.Description == "" {
		return errors.NewInvoiceValidationError(
			fmt.Sprintf("lines[%d].description", index),
			"description is required",
			"",
		)
	}

	if line.Quantity <= 0 {
		return errors.NewInvoiceValidationError(
			fmt.Sprintf("lines[%d].quantity", index),
			"quantity must be positive",
			"",
		)
	}

	if line.UnitPrice < 0 {
		return errors.NewInvoiceValidationError(
			fmt.Sprintf("lines[%d].unit_price", index),
			"unit price cannot be negative",
			"",
		)
	}

	// Validate KPD code if present
	if line.KPDCode != "" && !s.isValidKPD(line.KPDCode) {
		return errors.NewKPDValidationError(line.KPDCode, index, "KPD code must be 6 digits")
	}

	// Validate VAT rate
	if line.VATRate < 0 || line.VATRate > 100 {
		return errors.NewInvoiceValidationError(
			fmt.Sprintf("lines[%d].vat_rate", index),
			"VAT rate must be between 0 and 100",
			"",
		)
	}

	return nil
}

// validateTotals checks if the provided totals match calculated totals
func (s *InvoiceService) validateTotals(invoice *models.Invoice) error {
	calculated := s.CalculateTotals(invoice)

	// Check if totals match (with small tolerance for floating point)
	const tolerance = 0.01

	if diff := calculated.NetAmount - invoice.Totals.NetAmount; diff > tolerance || diff < -tolerance {
		return errors.NewInvoiceValidationError("totals.net_amount",
			fmt.Sprintf("calculated net amount (%.2f) does not match provided (%.2f)", calculated.NetAmount, invoice.Totals.NetAmount),
			"",
		)
	}

	if diff := calculated.TaxTotal - invoice.Totals.TaxTotal; diff > tolerance || diff < -tolerance {
		return errors.NewInvoiceValidationError("totals.tax_total",
			fmt.Sprintf("calculated tax total (%.2f) does not match provided (%.2f)", calculated.TaxTotal, invoice.Totals.TaxTotal),
			"",
		)
	}

	if diff := calculated.GrossAmount - invoice.Totals.GrossAmount; diff > tolerance || diff < -tolerance {
		return errors.NewInvoiceValidationError("totals.gross_amount",
			fmt.Sprintf("calculated gross amount (%.2f) does not match provided (%.2f)", calculated.GrossAmount, invoice.Totals.GrossAmount),
			"",
		)
	}

	return nil
}

// isValidAddress checks if an address has the minimum required fields
func (s *InvoiceService) isValidAddress(addr *models.Address) bool {
	if addr == nil {
		return false
	}
	// For Croatia, we need at least city and country
	// Street and postal code are desirable but not strictly required
	return addr.City != "" && addr.Country != ""
}

// isValidKPD checks if a KPD code is valid (6 digits)
func (s *InvoiceService) isValidKPD(kpd string) bool {
	if len(kpd) != 6 {
		return false
	}
	for _, c := range kpd {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// generateInvoiceID generates a unique invoice ID
func generateInvoiceID() string {
	return fmt.Sprintf("inv_%d", time.Now().UnixNano())
}
