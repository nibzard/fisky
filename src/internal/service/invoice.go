package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// InvoiceService handles invoice business logic and validation.
// It ensures that all invoices comply with Croatian eRačun requirements
// and EN 16931 standards.
type InvoiceService struct {
	invoiceRepo InvoiceRepository
	productRepo ProductRepository
	isolation   *IsolationService
	auditLogger AuditLogger
}

// InvoiceRepository defines the database operations for invoices
type InvoiceRepository interface {
	Create(ctx context.Context, invoice *models.Invoice) error
	GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error)
	Update(ctx context.Context, invoice *models.Invoice) error
}

// NewInvoiceService creates a new invoice service
func NewInvoiceService(
	invoiceRepo InvoiceRepository,
	productRepo ProductRepository,
	isolation *IsolationService,
	auditLogger AuditLogger,
) *InvoiceService {
	return &InvoiceService{
		invoiceRepo: invoiceRepo,
		productRepo: productRepo,
		isolation:   isolation,
		auditLogger: auditLogger,
	}
}

// NewInvoiceServiceLite creates a minimal invoice service for testing
func NewInvoiceServiceLite() *InvoiceService {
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

	// Check: VAT breakdown is valid
	if err := s.validateTaxBreakdown(invoice); err != nil {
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

// CalculateTotals computes the invoice totals deterministically from line items.
// It also refreshes the invoice tax breakdown for downstream use.
func (s *InvoiceService) CalculateTotals(invoice *models.Invoice) models.InvoiceTotals {
	totals, breakdown := s.calculateTotals(invoice)
	invoice.TaxBreakdown = breakdown
	return totals
}

func (s *InvoiceService) calculateTotals(invoice *models.Invoice) (models.InvoiceTotals, []models.TaxBreakdown) {
	totals := models.InvoiceTotals{}

	taxByCategoryAndRate := make(map[string]*models.TaxBreakdown)

	for _, line := range invoice.Lines {
		lineNet := roundCurrency(line.NetAmount)
		totals.LineTotal += lineNet

		// Track tax breakdown by category and rate
		key := taxBreakdownKey(line.VATCategory, line.VATRate)
		if tax, ok := taxByCategoryAndRate[key]; !ok {
			taxByCategoryAndRate[key] = &models.TaxBreakdown{
				Category:      line.VATCategory,
				Rate:          line.VATRate,
				TaxableAmount: lineNet,
			}
		} else {
			tax.TaxableAmount += lineNet
		}
	}

	totals.LineTotal = roundCurrency(totals.LineTotal)

	// Sum document-level allowances
	for _, allowance := range invoice.Allowances {
		totals.AllowanceTotal += roundCurrency(allowance.Amount)
	}
	totals.AllowanceTotal = roundCurrency(totals.AllowanceTotal)

	// Sum document-level charges
	for _, charge := range invoice.Charges {
		totals.ChargeTotal += roundCurrency(charge.Amount)
	}
	totals.ChargeTotal = roundCurrency(totals.ChargeTotal)

	// Calculate net amount (line total - allowances + charges)
	totals.NetAmount = roundCurrency(totals.LineTotal - totals.AllowanceTotal + totals.ChargeTotal)

	// Build tax breakdown slice
	breakdown := make([]models.TaxBreakdown, 0, len(taxByCategoryAndRate))
	for _, tax := range taxByCategoryAndRate {
		tax.TaxableAmount = roundCurrency(tax.TaxableAmount)
		tax.TaxAmount = roundCurrency(tax.TaxableAmount * (tax.Rate / 100))
		totals.TaxTotal += tax.TaxAmount
		breakdown = append(breakdown, *tax)
	}

	totals.TaxTotal = roundCurrency(totals.TaxTotal)

	// Calculate gross amount (net + tax)
	totals.GrossAmount = roundCurrency(totals.NetAmount + totals.TaxTotal)

	return totals, breakdown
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

	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusReadyToSend); err != nil {
		return err
	}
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
	calculated, _ := s.calculateTotals(invoice)

	if !withinTolerance(calculated.NetAmount, invoice.Totals.NetAmount) {
		return errors.NewInvoiceValidationError("totals.net_amount",
			fmt.Sprintf("calculated net amount (%.2f) does not match provided (%.2f)", calculated.NetAmount, invoice.Totals.NetAmount),
			"",
		)
	}

	if !withinTolerance(calculated.TaxTotal, invoice.Totals.TaxTotal) {
		return errors.NewInvoiceValidationError("totals.tax_total",
			fmt.Sprintf("calculated tax total (%.2f) does not match provided (%.2f)", calculated.TaxTotal, invoice.Totals.TaxTotal),
			"",
		)
	}

	if !withinTolerance(calculated.GrossAmount, invoice.Totals.GrossAmount) {
		return errors.NewInvoiceValidationError("totals.gross_amount",
			fmt.Sprintf("calculated gross amount (%.2f) does not match provided (%.2f)", calculated.GrossAmount, invoice.Totals.GrossAmount),
			"",
		)
	}

	return nil
}

func (s *InvoiceService) validateTaxBreakdown(invoice *models.Invoice) error {
	if len(invoice.Lines) == 0 {
		return nil
	}

	if len(invoice.TaxBreakdown) == 0 {
		return errors.NewInvoiceValidationError("tax_breakdown", "tax breakdown is required", "")
	}

	_, expectedBreakdown := s.calculateTotals(invoice)
	expectedByKey := make(map[string]models.TaxBreakdown, len(expectedBreakdown))
	for _, entry := range expectedBreakdown {
		expectedByKey[taxBreakdownKey(entry.Category, entry.Rate)] = entry
	}

	if len(invoice.TaxBreakdown) != len(expectedByKey) {
		return errors.NewInvoiceValidationError("tax_breakdown", "tax breakdown entries do not match calculated VAT categories", "")
	}

	for _, entry := range invoice.TaxBreakdown {
		if entry.Category == "" {
			return errors.NewInvoiceValidationError("tax_breakdown.category", "VAT category is required", "")
		}

		expected, ok := expectedByKey[taxBreakdownKey(entry.Category, entry.Rate)]
		if !ok {
			return errors.NewInvoiceValidationError(
				"tax_breakdown",
				fmt.Sprintf("unexpected VAT category %s at rate %.2f", entry.Category, entry.Rate),
				"",
			)
		}

		if !withinTolerance(expected.TaxableAmount, entry.TaxableAmount) || !withinTolerance(expected.TaxAmount, entry.TaxAmount) {
			return errors.NewInvoiceValidationError("tax_breakdown", "tax breakdown amounts do not match calculated totals", "")
		}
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

const calculationTolerance = 0.01

func withinTolerance(expected, actual float64) bool {
	diff := expected - actual
	if diff < 0 {
		diff = -diff
	}
	return diff <= calculationTolerance
}

func roundCurrency(amount float64) float64 {
	return math.Round(amount*100) / 100
}

func taxBreakdownKey(category models.VATCategory, rate float64) string {
	return fmt.Sprintf("%s_%.2f", category, rate)
}

// generateInvoiceID generates a unique invoice ID
func generateInvoiceID() string {
	return fmt.Sprintf("inv_%d", time.Now().UnixNano())
}

// ============================================================================
// Mobile-First Invoice Creation Flow
// These methods are optimized for quick invoice creation on mobile devices
// targeting < 60 second completion time.
// ============================================================================

// SendReadiness represents the readiness state for sending an invoice
type SendReadiness struct {
	Ready          bool     `json:"ready"`
	CanSendER      bool     `json:"can_send_eracun"` // Can send as eRačun
	CanFallback    bool     `json:"can_fallback"`    // Can use fallback (paper/PDF + eIzvještavanje)
	FallbackReason string   `json:"fallback_reason,omitempty"` // Reason code for fallback
	Reason         string   `json:"reason,omitempty"`
	Missing        []string `json:"missing,omitempty"`   // Missing required fields
	Invalid        []string `json:"invalid,omitempty"`   // Invalid or inconsistent fields
	Warnings       []string `json:"warnings,omitempty"`  // Non-blocking issues
	NextAction     string   `json:"next_action,omitempty"` // Suggested next step
}

// CheckSendReadiness checks if an invoice is ready to send and returns detailed status
// This is used for the "compliance meter" UI in the mobile flow
func (s *InvoiceService) CheckSendReadiness(invoice *models.Invoice, recipientDiscoverable bool) SendReadiness {
	readiness := SendReadiness{
		Ready:     true,
		CanSendER: true,
		NextAction: "Review and send",
	}

	var missing []string
	var invalid []string
	var warnings []string

	// Check supplier information
	if invoice.Supplier.Name == "" {
		missing = append(missing, "supplier.name")
		readiness.Ready = false
	}
	if invoice.Supplier.OIB == "" {
		missing = append(missing, "supplier.oib")
		readiness.Ready = false
	}

	// Check customer information
	if invoice.Customer.Name == "" {
		missing = append(missing, "customer.name")
		readiness.Ready = false
	}

	// For domestic invoices, OIB is mandatory for eRačun
	if invoice.CustomerIsDomestic() {
		if invoice.Customer.OIB == "" {
			missing = append(missing, "customer.oib")
			readiness.Ready = false
			readiness.CanSendER = false
		}
		if !recipientDiscoverable {
			warnings = append(warnings, "customer not discoverable in AMS")
			readiness.CanSendER = false
		}
	}

	// Check dates
	if !invoice.HasDueDate() {
		missing = append(missing, "due_date")
		readiness.Ready = false
	}

	// Check line items
	if len(invoice.Lines) == 0 {
		missing = append(missing, "lines")
		readiness.Ready = false
	} else {
		// Check KPD completeness
		if !invoice.HasKPDComplete() {
			missing = append(missing, "line KPD codes")
			readiness.Ready = false
			readiness.CanSendER = false
		}

		if err := s.validateTotals(invoice); err != nil {
			invalid = append(invalid, "totals")
			readiness.Ready = false
			readiness.CanSendER = false
		}

		if err := s.validateTaxBreakdown(invoice); err != nil {
			invalid = append(invalid, "tax_breakdown")
			readiness.Ready = false
			readiness.CanSendER = false
		}
	}

	// Build reason and next action
	if !readiness.Ready {
		issues := append([]string{}, missing...)
		issues = append(issues, invalid...)
		if len(issues) > 0 {
			if len(missing) > 0 && len(invalid) > 0 {
				readiness.Reason = fmt.Sprintf("Missing or invalid fields: %s", formatList(issues))
			} else if len(invalid) > 0 {
				readiness.Reason = fmt.Sprintf("Invalid fields: %s", formatList(issues))
			} else {
				readiness.Reason = fmt.Sprintf("Missing required fields: %s", formatList(issues))
			}
			readiness.NextAction = "Complete required fields"
		}
	} else if !readiness.CanSendER {
		if len(warnings) > 0 {
			readiness.Reason = fmt.Sprintf("Cannot send as eRačun: %s", formatList(warnings))
			readiness.NextAction = "Fallback to paper invoice"
		}
	}

	readiness.Missing = missing
	readiness.Invalid = invalid
	readiness.Warnings = warnings
	return readiness
}

// AddLineFromCatalog adds a line item from the product catalog
// Returns the updated line for confirmation
func (s *InvoiceService) AddLineFromCatalog(ctx context.Context, invoice *models.Invoice, productID string, quantity float64) (*models.InvoiceLine, error) {
	// Validate tenant access
	if s.isolation != nil {
		if err := s.isolation.ValidateTenantAccess(ctx, invoice.TenantID); err != nil {
			return nil, err
		}
	}

	// Get product from catalog
	product, err := s.productRepo.GetByID(ctx, invoice.TenantID, productID)
	if err != nil {
		return nil, fmt.Errorf("product not found: %w", err)
	}

	// Convert to invoice line
	line := product.ToInvoiceLine()
	line.ID = len(invoice.Lines) + 1
	line.Quantity = quantity
	line.NetAmount = roundCurrency(quantity * line.UnitPrice)

	// Add to invoice
	invoice.Lines = append(invoice.Lines, *line)

	// Recalculate totals
	invoice.Totals = s.CalculateTotals(invoice)
	invoice.UpdatedAt = time.Now()

	return line, nil
}

// AddCustomLine adds a custom line item (not from catalog)
// All fields including KPD must be provided
func (s *InvoiceService) AddCustomLine(invoice *models.Invoice, line models.InvoiceLine) error {
	// Validate required fields
	if line.Description == "" {
		return errors.NewInvoiceValidationError("description", "line description is required", "")
	}
	if line.Quantity <= 0 {
		return errors.NewInvoiceValidationError("quantity", "quantity must be positive", "")
	}
	if line.UnitPrice < 0 {
		return errors.NewInvoiceValidationError("unit_price", "unit price cannot be negative", "")
	}
	if line.KPDCode == "" {
		return errors.NewKPDValidationError("", len(invoice.Lines), "KPD code is required")
	}
	if !s.isValidKPD(line.KPDCode) {
		return errors.NewKPDValidationError(line.KPDCode, len(invoice.Lines), "KPD code must be 6 digits")
	}

	// Set line ID and calculate net amount
	line.ID = len(invoice.Lines) + 1
	line.NetAmount = roundCurrency(line.Quantity * line.UnitPrice)

	// Add to invoice
	invoice.Lines = append(invoice.Lines, line)

	// Recalculate totals
	invoice.Totals = s.CalculateTotals(invoice)
	invoice.UpdatedAt = time.Now()

	return nil
}

// UpdateLine updates an existing line item
func (s *InvoiceService) UpdateLine(invoice *models.Invoice, lineIndex int, updates models.InvoiceLine) error {
	if lineIndex < 0 || lineIndex >= len(invoice.Lines) {
		return fmt.Errorf("line index %d out of range", lineIndex)
	}

	// Preserve the line ID
	updates.ID = lineIndex + 1
	updates.NetAmount = roundCurrency(updates.Quantity * updates.UnitPrice)

	// Validate KPD if provided
	if updates.KPDCode != "" && !s.isValidKPD(updates.KPDCode) {
		return errors.NewKPDValidationError(updates.KPDCode, lineIndex, "KPD code must be 6 digits")
	}

	// Update the line
	invoice.Lines[lineIndex] = updates

	// Recalculate totals
	invoice.Totals = s.CalculateTotals(invoice)
	invoice.UpdatedAt = time.Now()

	return nil
}

// RemoveLine removes a line item from the invoice
func (s *InvoiceService) RemoveLine(invoice *models.Invoice, lineIndex int) error {
	if lineIndex < 0 || lineIndex >= len(invoice.Lines) {
		return fmt.Errorf("line index %d out of range", lineIndex)
	}

	// Remove the line
	invoice.Lines = append(invoice.Lines[:lineIndex], invoice.Lines[lineIndex+1:]...)

	// Renumber lines
	for i := range invoice.Lines {
		invoice.Lines[i].ID = i + 1
	}

	// Recalculate totals
	invoice.Totals = s.CalculateTotals(invoice)
	invoice.UpdatedAt = time.Now()

	return nil
}

// SetDueDate sets the due date based on payment terms
// daysFromNow: number of days from issue date (e.g., 15, 30)
func (s *InvoiceService) SetDueDate(invoice *models.Invoice, daysFromNow int) {
	dueDate := invoice.IssueDate.AddDate(0, 0, daysFromNow)
	invoice.DueDate = &dueDate
	invoice.UpdatedAt = time.Now()
}

// QuickCreate creates a draft invoice with minimal data for quick start
// This is the entry point for the mobile-first flow
func (s *InvoiceService) QuickCreate(ctx context.Context, tenantID string, supplier *models.Party, createdBy string) (*models.Invoice, error) {
	// Validate tenant access
	if s.isolation != nil {
		if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
			return nil, err
		}
	}

	now := time.Now()

	invoice := &models.Invoice{
		ID:                       generateInvoiceID(),
		TenantID:                 tenantID,
		Direction:                models.InvoiceDirectionOutbound,
		Type:                     models.InvoiceTypeStandard,
		IssueDate:                now,
		Currency:                 "EUR",
		StatusDelivery:           models.DeliveryStatusDraft,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		StatusReporting:          models.ReportingStatusNone,
		CreatedAt:                now,
		UpdatedAt:                now,
		CreatedBy:                createdBy,
		Lines:                    []models.InvoiceLine{},
	}

	// Set supplier if provided
	if supplier != nil {
		invoice.Supplier = *supplier
	}

	return invoice, nil
}

// SaveDraft saves the invoice as a draft
func (s *InvoiceService) SaveDraft(ctx context.Context, invoice *models.Invoice, actorID string) error {
	// Validate tenant access
	if s.isolation != nil {
		if err := s.isolation.ValidateTenantAccess(ctx, invoice.TenantID); err != nil {
			return err
		}
		if err := s.isolation.RequireWriteAccess(ctx); err != nil {
			return err
		}
	}

	// Ensure it's in draft status
	if err := invoice.TransitionDeliveryStatus(models.DeliveryStatusDraft); err != nil {
		return err
	}
	invoice.UpdatedAt = time.Now()
	invoice.UpdatedBy = actorID

	// Calculate totals before saving
	invoice.Totals = s.CalculateTotals(invoice)

	// Save to repository
	if s.invoiceRepo != nil {
		if err := s.invoiceRepo.Create(ctx, invoice); err != nil {
			return fmt.Errorf("failed to save draft: %w", err)
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:     actorID,
			TenantID:    invoice.TenantID,
			Action:      models.AuditActionInvoiceCreated,
			TargetType:  "invoice",
			TargetID:    invoice.ID,
			Success:     true,
			Details: map[string]interface{}{
				"direction": invoice.Direction,
				"currency":  invoice.Currency,
				"lines":     len(invoice.Lines),
			},
		})
	}

	return nil
}

// formatList formats a slice of strings for display
func formatList(items []string) string {
	if len(items) == 0 {
		return ""
	}
	if len(items) == 1 {
		return items[0]
	}
	if len(items) == 2 {
		return items[0] + " and " + items[1]
	}

	result := ""
	for i, item := range items {
		if i > 0 {
			result += ", "
		}
		if i == len(items)-1 {
			result += "and "
		}
		result += item
	}
	return result
}
