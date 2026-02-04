package service

import (
	"context"
	"math"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

func TestCreateInvoice(t *testing.T) {
	service := NewInvoiceServiceLite()

	tenantID := "tenant_123"
	createdBy := "user_456"

	// Test creating outbound invoice
	outbound := service.CreateInvoice(tenantID, models.InvoiceDirectionOutbound, createdBy)

	if outbound.ID == "" {
		t.Error("expected invoice ID to be set")
	}
	if outbound.TenantID != tenantID {
		t.Errorf("expected tenant ID %s, got %s", tenantID, outbound.TenantID)
	}
	if outbound.Direction != models.InvoiceDirectionOutbound {
		t.Error("expected outbound direction")
	}
	if outbound.StatusDelivery != models.DeliveryStatusDraft {
		t.Error("expected draft status")
	}
	if outbound.Currency != "EUR" {
		t.Errorf("expected currency EUR, got %s", outbound.Currency)
	}
	if outbound.CreatedBy != createdBy {
		t.Errorf("expected created by %s, got %s", createdBy, outbound.CreatedBy)
	}

	// Test creating inbound invoice
	inbound := service.CreateInvoice(tenantID, models.InvoiceDirectionInbound, createdBy)
	if inbound.Direction != models.InvoiceDirectionInbound {
		t.Error("expected inbound direction")
	}
}

func TestValidateForSend_ValidInvoice(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors, got %v", errs)
	}
}

func TestValidateForSend_MissingSupplierName(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Supplier.Name = ""

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing supplier name")
	}
}

func TestValidateForSend_MissingSupplierOIB(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Supplier.OIB = ""

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing supplier OIB")
	}
}

func TestValidateForSend_MissingCustomerOIB_Domestic(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Customer.OIB = ""
	invoice.Customer.Address.Country = "HR" // Croatia

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing customer OIB (domestic)")
	}
}

func TestValidateForSend_MissingDueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing due date")
	}
}

func TestValidateForSend_NoLineItems(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Lines = []models.InvoiceLine{}

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for no line items")
	}
}

func TestValidateForSend_MissingKPDCode(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Lines[0].KPDCode = ""

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing KPD code")
	}
}

func TestValidateForSend_InvalidTotals(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Totals.GrossAmount = invoice.Totals.GrossAmount + 10

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for invalid totals")
	}
}

func TestValidateForSend_MissingTaxBreakdown(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.TaxBreakdown = nil

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing tax breakdown")
	}
}

func TestValidateForFiscalization_Valid(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Totals = service.CalculateTotals(invoice)

	err := service.ValidateForFiscalization(invoice)
	if err != nil {
		t.Errorf("expected no fiscalization validation error, got %v", err)
	}
}

func TestValidateForFiscalization_MissingDueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	err := service.ValidateForFiscalization(invoice)
	if err == nil {
		t.Error("expected fiscalization validation error for missing due date")
	}
}

func TestValidateForFiscalization_MissingKPD(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Lines[0].KPDCode = ""

	err := service.ValidateForFiscalization(invoice)
	if err == nil {
		t.Error("expected fiscalization validation error for missing KPD")
	}
	if err != errors.ErrKPDRequired {
		t.Errorf("expected ErrKPDRequired, got %v", err)
	}
}

func TestCalculateTotals(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	totals := service.CalculateTotals(invoice)

	// Line total: 100 * 10 = 1000
	expectedLineTotal := 1000.0
	if totals.LineTotal != expectedLineTotal {
		t.Errorf("expected line total %.2f, got %.2f", expectedLineTotal, totals.LineTotal)
	}

	// VAT: 1000 * 0.25 = 250
	expectedTaxTotal := 250.0
	if totals.TaxTotal != expectedTaxTotal {
		t.Errorf("expected tax total %.2f, got %.2f", expectedTaxTotal, totals.TaxTotal)
	}

	// Net: 1000
	expectedNetAmount := 1000.0
	if totals.NetAmount != expectedNetAmount {
		t.Errorf("expected net amount %.2f, got %.2f", expectedNetAmount, totals.NetAmount)
	}

	// Gross: 1000 + 250 = 1250
	expectedGrossAmount := 1250.0
	if totals.GrossAmount != expectedGrossAmount {
		t.Errorf("expected gross amount %.2f, got %.2f", expectedGrossAmount, totals.GrossAmount)
	}

	// Check tax breakdown
	if len(invoice.TaxBreakdown) != 1 {
		t.Errorf("expected 1 tax breakdown entry, got %d", len(invoice.TaxBreakdown))
	} else {
		tb := invoice.TaxBreakdown[0]
		if tb.Category != models.VATCategoryStandard {
			t.Errorf("expected VAT category S, got %s", tb.Category)
		}
		if tb.Rate != 25.0 {
			t.Errorf("expected VAT rate 25.0, got %.2f", tb.Rate)
		}
	}
}

func TestCalculateTotals_MultipleLines(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	// Add another line with different VAT rate
	invoice.Lines = append(invoice.Lines, models.InvoiceLine{
		ID:          2,
		Description: "Service B",
		Quantity:    5,
		UnitPrice:   200,
		KPDCode:     "620200",
		VATCategory: models.VATCategoryZero,
		VATRate:     0,
		NetAmount:   1000, // 5 * 200
	})

	totals := service.CalculateTotals(invoice)

	expectedLineTotal := 2000.0 // 1000 + 1000
	if totals.LineTotal != expectedLineTotal {
		t.Errorf("expected line total %.2f, got %.2f", expectedLineTotal, totals.LineTotal)
	}

	expectedTaxTotal := 250.0 // Only first line has VAT
	if totals.TaxTotal != expectedTaxTotal {
		t.Errorf("expected tax total %.2f, got %.2f", expectedTaxTotal, totals.TaxTotal)
	}

	// Should have 2 tax breakdown entries
	if len(invoice.TaxBreakdown) != 2 {
		t.Errorf("expected 2 tax breakdown entries, got %d", len(invoice.TaxBreakdown))
	}
}

func TestCalculateTotals_WithAllowances(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Allowances = []models.AllowanceCharge{
		{
			IsAllowance: true,
			Amount:      50,
		},
	}

	totals := service.CalculateTotals(invoice)

	expectedAllowanceTotal := 50.0
	if totals.AllowanceTotal != expectedAllowanceTotal {
		t.Errorf("expected allowance total %.2f, got %.2f", expectedAllowanceTotal, totals.AllowanceTotal)
	}

	expectedNetAmount := 950.0 // 1000 - 50
	if totals.NetAmount != expectedNetAmount {
		t.Errorf("expected net amount %.2f, got %.2f", expectedNetAmount, totals.NetAmount)
	}
}

func TestCalculateTotals_VATRoundingPerCategory(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Lines = []models.InvoiceLine{
		{
			ID:          1,
			Description: "Micro item A",
			Quantity:    1,
			Unit:        "EA",
			UnitPrice:   0.01,
			KPDCode:     "620200",
			VATCategory: models.VATCategoryStandard,
			VATRate:     25,
			NetAmount:   0.01,
		},
		{
			ID:          2,
			Description: "Micro item B",
			Quantity:    1,
			Unit:        "EA",
			UnitPrice:   0.01,
			KPDCode:     "620200",
			VATCategory: models.VATCategoryStandard,
			VATRate:     25,
			NetAmount:   0.01,
		},
		{
			ID:          3,
			Description: "Micro item C",
			Quantity:    1,
			Unit:        "EA",
			UnitPrice:   0.01,
			KPDCode:     "620200",
			VATCategory: models.VATCategoryStandard,
			VATRate:     25,
			NetAmount:   0.01,
		},
	}

	totals := service.CalculateTotals(invoice)

	if !invoiceAmountsEqual(totals.LineTotal, 0.03) {
		t.Errorf("expected line total 0.03, got %.4f", totals.LineTotal)
	}
	if !invoiceAmountsEqual(totals.TaxTotal, 0.01) {
		t.Errorf("expected tax total 0.01, got %.4f", totals.TaxTotal)
	}

	if len(invoice.TaxBreakdown) != 1 {
		t.Fatalf("expected 1 tax breakdown entry, got %d", len(invoice.TaxBreakdown))
	}
	breakdown := invoice.TaxBreakdown[0]
	if !invoiceAmountsEqual(breakdown.TaxableAmount, 0.03) {
		t.Errorf("expected taxable amount 0.03, got %.4f", breakdown.TaxableAmount)
	}
	if !invoiceAmountsEqual(breakdown.TaxAmount, 0.01) {
		t.Errorf("expected tax amount 0.01, got %.4f", breakdown.TaxAmount)
	}

	perLineTax := 0.0
	for _, line := range invoice.Lines {
		perLineTax += roundCurrency(line.NetAmount * (line.VATRate / 100))
	}
	if invoiceAmountsEqual(perLineTax, totals.TaxTotal) {
		t.Errorf("expected per-line VAT %.2f to differ from total VAT %.2f", perLineTax, totals.TaxTotal)
	}
}

func TestIsValidKPD(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Valid 6-digit codes
	validCodes := []string{"000000", "123456", "999999"}
	for _, code := range validCodes {
		if !service.isValidKPD(code) {
			t.Errorf("expected %s to be valid KPD code", code)
		}
	}

	// Invalid codes
	invalidCodes := []string{"", "12345", "1234567", "abcdef", "12 345", "12.345"}
	for _, code := range invalidCodes {
		if service.isValidKPD(code) {
			t.Errorf("expected %s to be invalid KPD code", code)
		}
	}
}

func TestInvoice_HasKPDComplete(t *testing.T) {
	invoice := &models.Invoice{
		Lines: []models.InvoiceLine{
			{KPDCode: "123456"},
			{KPDCode: "654321"},
		},
	}

	if !invoice.HasKPDComplete() {
		t.Error("expected HasKPDComplete to return true")
	}

	invoice.Lines[1].KPDCode = ""
	if invoice.HasKPDComplete() {
		t.Error("expected HasKPDComplete to return false with missing KPD")
	}

	invoice.Lines = []models.InvoiceLine{}
	if invoice.HasKPDComplete() {
		t.Error("expected HasKPDComplete to return false with no lines")
	}
}

func TestInvoice_CustomerIsDomestic(t *testing.T) {
	invoice := &models.Invoice{}

	// Default (empty country) should be domestic (Croatia)
	if !invoice.CustomerIsDomestic() {
		t.Error("expected empty country to be domestic (Croatia)")
	}

	invoice.Customer.Address.Country = "HR"
	if !invoice.CustomerIsDomestic() {
		t.Error("expected HR to be domestic")
	}

	invoice.Customer.Address.Country = "DE"
	if invoice.CustomerIsDomestic() {
		t.Error("expected DE to be foreign")
	}
}

// Helper function to create a valid test invoice
func createValidTestInvoice() *models.Invoice {
	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour) // 30 days from now

	return &models.Invoice{
		ID:        "inv_123",
		TenantID:  "tenant_456",
		Direction: models.InvoiceDirectionOutbound,
		Type:      models.InvoiceTypeStandard,
		IssueDate: now,
		DueDate:   &dueDate,
		Currency:  "EUR",
		Supplier: models.Party{
			Name: "Supplier d.o.o.",
			OIB:  "12345678901",
			Address: models.Address{
				Street:     "Ilica 1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			Name: "Customer d.o.o.",
			OIB:  "98765432109",
			Address: models.Address{
				Street:     "Vukovarska 1",
				City:       "Split",
				PostalCode: "21000",
				Country:    "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Consulting services",
				Quantity:    100,
				Unit:        "HUR",
				UnitPrice:   10,
				KPDCode:     "620200",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25,
				NetAmount:   1000,
			},
		},
		StatusDelivery:          models.DeliveryStatusDraft,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		StatusReporting:         models.ReportingStatusNone,
		Totals: models.InvoiceTotals{
			LineTotal:   1000,
			NetAmount:   1000,
			TaxTotal:    250,
			GrossAmount: 1250,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25,
				TaxableAmount: 1000,
				TaxAmount:     250,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: "user_123",
	}
}

// ============================================================================
// Mobile-First Flow Tests
// ============================================================================

func TestCheckSendReadiness_ValidInvoice(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	readiness := service.CheckSendReadiness(invoice, true)

	if !readiness.Ready {
		t.Errorf("expected invoice to be ready, got: %s", readiness.Reason)
	}
	if !readiness.CanSendER {
		t.Error("expected invoice to be sendable as eRačun")
	}
	if len(readiness.Missing) > 0 {
		t.Errorf("expected no missing fields, got: %v", readiness.Missing)
	}
}

func TestCheckSendReadiness_MissingCustomerOIB(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Customer.OIB = ""

	readiness := service.CheckSendReadiness(invoice, true)

	if readiness.Ready {
		t.Error("expected invoice to not be ready")
	}
	if readiness.CanSendER {
		t.Error("expected eRačun to be disabled")
	}
	if !invoiceContains(readiness.Missing, "customer.oib") {
		t.Errorf("expected customer.oib in missing fields, got: %v", readiness.Missing)
	}
}

func TestCheckSendReadiness_NotDiscoverableInAMS(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	readiness := service.CheckSendReadiness(invoice, false)

	// Invoice is ready but cannot send as eRačun
	if !readiness.Ready {
		t.Error("expected invoice to be ready")
	}
	if readiness.CanSendER {
		t.Error("expected eRačun to be disabled when not discoverable")
	}
	if !invoiceContains(readiness.Warnings, "customer not discoverable in AMS") {
		t.Errorf("expected AMS warning, got: %v", readiness.Warnings)
	}
}

func TestCheckSendReadiness_MissingDueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	readiness := service.CheckSendReadiness(invoice, true)

	if readiness.Ready {
		t.Error("expected invoice to not be ready")
	}
	if !invoiceContains(readiness.Missing, "due_date") {
		t.Errorf("expected due_date in missing fields, got: %v", readiness.Missing)
	}
}

func TestCheckSendReadiness_NoLines(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Lines = []models.InvoiceLine{}

	readiness := service.CheckSendReadiness(invoice, true)

	if readiness.Ready {
		t.Error("expected invoice to not be ready")
	}
	if !invoiceContains(readiness.Missing, "lines") {
		t.Errorf("expected lines in missing fields, got: %v", readiness.Missing)
	}
}

func TestCheckSendReadiness_InvalidTotals(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.Totals.NetAmount = invoice.Totals.NetAmount + 5

	readiness := service.CheckSendReadiness(invoice, true)

	if readiness.Ready {
		t.Error("expected invoice to not be ready")
	}
	if !invoiceContains(readiness.Invalid, "totals") {
		t.Errorf("expected totals in invalid fields, got: %v", readiness.Invalid)
	}
}

func TestCheckSendReadiness_InvalidTaxBreakdown(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.TaxBreakdown = []models.TaxBreakdown{
		{
			Category:      models.VATCategoryStandard,
			Rate:          25,
			TaxableAmount: 500,
			TaxAmount:     125,
		},
	}

	readiness := service.CheckSendReadiness(invoice, true)

	if readiness.Ready {
		t.Error("expected invoice to not be ready")
	}
	if !invoiceContains(readiness.Invalid, "tax_breakdown") {
		t.Errorf("expected tax_breakdown in invalid fields, got: %v", readiness.Invalid)
	}
}

func TestAddCustomLine(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := &models.Invoice{
		Lines: []models.InvoiceLine{},
	}

	line := models.InvoiceLine{
		Description: "Test Service",
		Quantity:    5,
		UnitPrice:   100,
		KPDCode:     "620200",
		VATCategory: models.VATCategoryStandard,
		VATRate:     25,
	}

	err := service.AddCustomLine(invoice, line)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(invoice.Lines) != 1 {
		t.Errorf("expected 1 line, got %d", len(invoice.Lines))
	}

	if invoice.Lines[0].NetAmount != 500 {
		t.Errorf("expected net amount 500, got %.2f", invoice.Lines[0].NetAmount)
	}

	if invoice.Totals.LineTotal != 500 {
		t.Errorf("expected line total 500, got %.2f", invoice.Totals.LineTotal)
	}
}

func TestAddCustomLine_MissingKPD(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := &models.Invoice{
		Lines: []models.InvoiceLine{},
	}

	line := models.InvoiceLine{
		Description: "Test Service",
		Quantity:    5,
		UnitPrice:   100,
		KPDCode:     "", // Missing KPD
		VATCategory: models.VATCategoryStandard,
		VATRate:     25,
	}

	err := service.AddCustomLine(invoice, line)
	if err == nil {
		t.Error("expected error for missing KPD code")
	}
}

func TestAddCustomLine_InvalidKPD(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := &models.Invoice{
		Lines: []models.InvoiceLine{},
	}

	line := models.InvoiceLine{
		Description: "Test Service",
		Quantity:    5,
		UnitPrice:   100,
		KPDCode:     "12345", // Only 5 digits
		VATCategory: models.VATCategoryStandard,
		VATRate:     25,
	}

	err := service.AddCustomLine(invoice, line)
	if err == nil {
		t.Error("expected error for invalid KPD code")
	}
}

func TestUpdateLine(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := &models.Invoice{
		Lines: []models.InvoiceLine{
			{
				Description: "Original",
				Quantity:    1,
				UnitPrice:   100,
				KPDCode:     "620200",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25,
				NetAmount:   100,
			},
		},
	}

	updates := models.InvoiceLine{
		Description: "Updated",
		Quantity:    2,
		UnitPrice:   150,
		KPDCode:     "620201",
		VATCategory: models.VATCategoryStandard,
		VATRate:     25,
	}

	err := service.UpdateLine(invoice, 0, updates)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if invoice.Lines[0].Description != "Updated" {
		t.Errorf("expected description 'Updated', got '%s'", invoice.Lines[0].Description)
	}

	if invoice.Lines[0].NetAmount != 300 {
		t.Errorf("expected net amount 300, got %.2f", invoice.Lines[0].NetAmount)
	}
}

func TestRemoveLine(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := &models.Invoice{
		Lines: []models.InvoiceLine{
			{Description: "Line 1", Quantity: 1, UnitPrice: 100, KPDCode: "620200", VATCategory: models.VATCategoryStandard, VATRate: 25, NetAmount: 100},
			{Description: "Line 2", Quantity: 2, UnitPrice: 200, KPDCode: "620201", VATCategory: models.VATCategoryStandard, VATRate: 25, NetAmount: 400},
		},
		Totals: models.InvoiceTotals{LineTotal: 500, NetAmount: 500, TaxTotal: 125, GrossAmount: 625},
	}

	err := service.RemoveLine(invoice, 0)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(invoice.Lines) != 1 {
		t.Errorf("expected 1 line after removal, got %d", len(invoice.Lines))
	}

	if invoice.Lines[0].Description != "Line 2" {
		t.Errorf("expected 'Line 2' to remain, got '%s'", invoice.Lines[0].Description)
	}

	if invoice.Lines[0].ID != 1 {
		t.Errorf("expected line ID to be renumbered to 1, got %d", invoice.Lines[0].ID)
	}
}

func TestSetDueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	now := time.Now()
	invoice := &models.Invoice{
		IssueDate: now,
	}

	service.SetDueDate(invoice, 30)

	if invoice.DueDate == nil {
		t.Error("expected due date to be set")
	}

	expectedDays := 30
	actualDays := int(invoice.DueDate.Sub(invoice.IssueDate).Hours() / 24)
	if actualDays != expectedDays {
		t.Errorf("expected due date in %d days, got %d", expectedDays, actualDays)
	}
}

func TestQuickCreate(t *testing.T) {
	service := NewInvoiceServiceLite()

	supplier := &models.Party{
		Name: "Test Company d.o.o.",
		OIB:  "12345678901",
		Address: models.Address{
			City:    "Zagreb",
			Country: "HR",
		},
	}

	invoice, err := service.QuickCreate(context.Background(), "tenant_123", supplier, "user_456")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if invoice.ID == "" {
		t.Error("expected invoice ID to be set")
	}

	if invoice.TenantID != "tenant_123" {
		t.Errorf("expected tenant ID tenant_123, got %s", invoice.TenantID)
	}

	if invoice.StatusDelivery != models.DeliveryStatusDraft {
		t.Error("expected draft status")
	}

	if invoice.Supplier.Name != "Test Company d.o.o." {
		t.Errorf("expected supplier name 'Test Company d.o.o.', got '%s'", invoice.Supplier.Name)
	}
}

func TestSendReadiness_NextAction(t *testing.T) {
	service := NewInvoiceServiceLite()

	tests := []struct {
		name         string
		invoice      *models.Invoice
		discoverable bool
		expectAction string
	}{
		{
			name:         "ready to send",
			invoice:      createValidTestInvoice(),
			discoverable: true,
			expectAction: "Review and send",
		},
		{
			name: "missing fields",
			invoice: func() *models.Invoice {
				inv := createValidTestInvoice()
				inv.Customer.OIB = ""
				return inv
			}(),
			discoverable: true,
			expectAction: "Complete required fields",
		},
		{
			name: "not discoverable in AMS",
			invoice: func() *models.Invoice {
				inv := createValidTestInvoice()
				inv.Customer.Address.Country = "HR"
				return inv
			}(),
			discoverable: false,
			expectAction: "Fallback to paper invoice",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			readiness := service.CheckSendReadiness(tt.invoice, tt.discoverable)
			if readiness.NextAction != tt.expectAction {
				t.Errorf("expected next action '%s', got '%s'", tt.expectAction, readiness.NextAction)
			}
		})
	}
}

// Helper function to check if a string slice contains a value
func invoiceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func invoiceAmountsEqual(expected, actual float64) bool {
	return math.Abs(expected-actual) < 0.00001
}

// ============================================================================
// Regression Tests for Date Handling
// These tests ensure proper handling of IssueDate, InvoiceDate, and DueDate
// per Croatian eRačun requirements.
// ============================================================================

func TestDate_IssueDateRequired(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Test that IssueDate is required for validation
	invoice := createValidTestInvoice()
	invoice.IssueDate = time.Time{} // Zero time

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for zero issue date")
	}

	// Check the error mentions issue_date
	for _, err := range errs {
		if invoiceContains(err.Error(), "issue_date") {
			return
		}
	}
	t.Error("expected issue_date in validation errors")
}

func TestDate_DueDateRequiredForSend(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for nil due date")
	}

	// Check the error mentions due_date
	for _, err := range errs {
		if invoiceContains(err.Error(), "due_date") {
			return
		}
	}
	t.Error("expected due_date in validation errors")
}

func TestDate_DueDateRequiredForFiscalization(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	err := service.ValidateForFiscalization(invoice)
	if err == nil {
		t.Error("expected fiscalization validation error for nil due date")
	}

	if !invoiceContains(err.Error(), "due_date") {
		t.Errorf("expected due_date in fiscalization error, got: %v", err)
	}
}

func TestDate_InvoiceDateOptional(t *testing.T) {
	service := NewInvoiceServiceLite()

	// InvoiceDate is optional - invoice should validate without it
	invoice := createValidTestInvoice()
	invoice.InvoiceDate = nil

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors with nil InvoiceDate, got: %v", errs)
	}
}

func TestDate_InvoiceDateCanBeDifferentFromIssueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Croatian law allows InvoiceDate to differ from IssueDate
	// (e.g., invoice issued today but dated for last month for accounting purposes)
	now := time.Now().Truncate(time.Second)
	lastMonth := now.AddDate(0, -1, 0)

	invoice := createValidTestInvoice()
	invoice.IssueDate = now
	invoice.InvoiceDate = &lastMonth

	// Should validate without errors
	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors when InvoiceDate differs from IssueDate, got: %v", errs)
	}

	// Both dates should be preserved
	if invoice.InvoiceDate == nil {
		t.Error("expected InvoiceDate to be preserved")
	}
	if !invoice.InvoiceDate.Equal(lastMonth) {
		t.Errorf("expected InvoiceDate to be %v, got %v", lastMonth, *invoice.InvoiceDate)
	}
}

func TestDate_DueDateCanBeFuture(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Due date in the future is normal and valid
	invoice := createValidTestInvoice()
	futureDue := time.Now().Add(90 * 24 * time.Hour) // 90 days from now
	invoice.DueDate = &futureDue

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors for future due date, got: %v", errs)
	}

	err := service.ValidateForFiscalization(invoice)
	if err != nil {
		t.Errorf("expected no fiscalization error for future due date, got: %v", err)
	}
}

func TestDate_DueDateInPastIsAllowed(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Due date in the past is allowed (overdue invoices exist)
	invoice := createValidTestInvoice()
	pastDue := time.Now().Add(-10 * 24 * time.Hour) // 10 days ago
	invoice.DueDate = &pastDue

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors for past due date, got: %v", errs)
	}

	err := service.ValidateForFiscalization(invoice)
	if err != nil {
		t.Errorf("expected no fiscalization error for past due date, got: %v", err)
	}
}

func TestDate_DueDateOnIssueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	// "Due on receipt" - due date same as issue date
	now := time.Now().Truncate(time.Second)
	invoice := createValidTestInvoice()
	invoice.IssueDate = now
	invoice.DueDate = &now

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors for due date same as issue date, got: %v", errs)
	}
}

func TestDate_DueDateBeforeIssueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Due date before issue date is unusual but may occur in corrections
	// The system should not block this as it may be legitimate (backdated corrections)
	now := time.Now().Truncate(time.Second)
	yesterday := now.Add(-24 * time.Hour)
	invoice := createValidTestInvoice()
	invoice.IssueDate = now
	invoice.DueDate = &yesterday

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors for due date before issue date (corrections), got: %v", errs)
	}
}

func TestDate_SetDueDateFromIssueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Test SetDueDate calculates correctly from issue date
	issueDate := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	invoice := &models.Invoice{
		IssueDate: issueDate,
	}

	// NET 30
	service.SetDueDate(invoice, 30)

	if invoice.DueDate == nil {
		t.Fatal("expected due date to be set")
	}

	expectedDue := time.Date(2026, 2, 14, 10, 30, 0, 0, time.UTC)
	if !invoice.DueDate.Equal(expectedDue) {
		t.Errorf("expected due date %v, got %v", expectedDue, *invoice.DueDate)
	}
}

func TestDate_SetDueDateVariousTerms(t *testing.T) {
	service := NewInvoiceServiceLite()

	tests := []struct {
		name           string
		daysFromNow    int
		expectedOffset int // days
	}{
		{"due on receipt", 0, 0},
		{"NET 7", 7, 7},
		{"NET 14", 14, 14},
		{"NET 15", 15, 15},
		{"NET 30", 30, 30},
		{"NET 60", 60, 60},
		{"NET 90", 90, 90},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issueDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			invoice := &models.Invoice{
				IssueDate: issueDate,
			}

			service.SetDueDate(invoice, tt.daysFromNow)

			if invoice.DueDate == nil {
				t.Fatal("expected due date to be set")
			}

			expectedDue := issueDate.AddDate(0, 0, tt.expectedOffset)
			if !invoice.DueDate.Equal(expectedDue) {
				t.Errorf("expected due date %v, got %v", expectedDue, *invoice.DueDate)
			}
		})
	}
}

func TestDate_SetDueDateUpdatesUpdatedAt(t *testing.T) {
	service := NewInvoiceServiceLite()

	originalTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	invoice := &models.Invoice{
		IssueDate: originalTime,
		UpdatedAt: originalTime,
	}

	// Advance time and set due date
	newTime := originalTime.Add(1 * time.Hour)
	time.Sleep(10 * time.Millisecond) // Ensure time difference

	service.SetDueDate(invoice, 30)

	if !invoice.UpdatedAt.After(originalTime) {
		t.Error("expected UpdatedAt to be updated when setting due date")
	}
}

func TestDate_MonthBoundaries(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Test due date calculation across month boundaries
	tests := []struct {
		name          string
		issueDate     time.Time
		days          int
		expectedDue   time.Time
	}{
		{
			name:      "Jan 31 + 30 days = Mar 2",
			issueDate: time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC),
			days:      30,
			expectedDue: time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "Feb 28 + 30 days = Mar 30",
			issueDate: time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC),
			days:      30,
			expectedDue: time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "Dec 31 + 30 days = Jan 30 (next year)",
			issueDate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			days:      30,
			expectedDue: time.Date(2027, 1, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "Leap year Feb 28 + 1 day = Feb 29",
			issueDate: time.Date(2028, 2, 28, 0, 0, 0, 0, time.UTC),
			days:      1,
			expectedDue: time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invoice := &models.Invoice{
				IssueDate: tt.issueDate,
			}

			service.SetDueDate(invoice, tt.days)

			if invoice.DueDate == nil {
				t.Fatal("expected due date to be set")
			}

			if !invoice.DueDate.Equal(tt.expectedDue) {
				t.Errorf("expected due date %v, got %v", tt.expectedDue, *invoice.DueDate)
			}
		})
	}
}

func TestDate_YearTransitions(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Test behavior around year boundaries
	tests := []struct {
		name          string
		issueDate     time.Time
		days          int
		expectedYear  int
		expectedMonth int
	}{
		{
			name:          "Dec 31 + 1 day = Jan 1 next year",
			issueDate:     time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
			days:          1,
			expectedYear:  2027,
			expectedMonth: 1,
		},
		{
			name:          "Dec 15 + 30 days = Jan 14 next year",
			issueDate:     time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC),
			days:          30,
			expectedYear:  2027,
			expectedMonth: 1,
		},
		{
			name:          "Nov 1 + 90 days = late January next year",
			issueDate:     time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			days:          90,
			expectedYear:  2027,
			expectedMonth: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invoice := &models.Invoice{
				IssueDate: tt.issueDate,
			}

			service.SetDueDate(invoice, tt.days)

			if invoice.DueDate == nil {
				t.Fatal("expected due date to be set")
			}

			if invoice.DueDate.Year() != tt.expectedYear {
				t.Errorf("expected year %d, got %d", tt.expectedYear, invoice.DueDate.Year())
			}
			if int(invoice.DueDate.Month()) != tt.expectedMonth {
				t.Errorf("expected month %d, got %d", tt.expectedMonth, invoice.DueDate.Month())
			}
		})
	}
}

func TestDate_CreateInvoiceSetsIssueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	beforeCreate := time.Now()
	invoice := service.CreateInvoice("tenant_123", models.InvoiceDirectionOutbound, "user_456")
	afterCreate := time.Now()

	if invoice.IssueDate.IsZero() {
		t.Error("expected IssueDate to be set on creation")
	}

	if invoice.IssueDate.Before(beforeCreate) || invoice.IssueDate.After(afterCreate) {
		t.Errorf("expected IssueDate to be between %v and %v, got %v", beforeCreate, afterCreate, invoice.IssueDate)
	}
}

func TestDate_CreateInvoiceNoDueDate(t *testing.T) {
	service := NewInvoiceServiceLite()

	invoice := service.CreateInvoice("tenant_123", models.InvoiceDirectionOutbound, "user_456")

	if invoice.DueDate != nil {
		t.Error("expected DueDate to be nil on creation (user must set)")
	}
}

func TestDate_InvoiceDatePersistence(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Test that InvoiceDate is properly preserved through validation
	customDate := time.Date(2025, 12, 25, 0, 0, 0, 0, time.UTC)
	invoice := createValidTestInvoice()
	invoice.InvoiceDate = &customDate

	// Validate should not modify InvoiceDate
	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("unexpected validation errors: %v", errs)
	}

	if invoice.InvoiceDate == nil {
		t.Error("expected InvoiceDate to be preserved after validation")
	}
	if !invoice.InvoiceDate.Equal(customDate) {
		t.Errorf("expected InvoiceDate %v, got %v", customDate, *invoice.InvoiceDate)
	}
}

func TestDate_AllThreeDatesDifferent(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Edge case: all three dates are different (may occur in corrections)
	issueDate := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	invoiceDate := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC) // Backdated for accounting
	dueDate := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)      // NET 30 from issue

	invoice := createValidTestInvoice()
	invoice.IssueDate = issueDate
	invoice.InvoiceDate = &invoiceDate
	invoice.DueDate = &dueDate

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors with all three dates different, got: %v", errs)
	}

	// Verify all dates are preserved
	if !invoice.IssueDate.Equal(issueDate) {
		t.Error("IssueDate was modified")
	}
	if invoice.InvoiceDate == nil || !invoice.InvoiceDate.Equal(invoiceDate) {
		t.Error("InvoiceDate was not preserved")
	}
	if invoice.DueDate == nil || !invoice.DueDate.Equal(dueDate) {
		t.Error("DueDate was not preserved")
	}
}

func TestDate_CheckSendReadinessWithDates(t *testing.T) {
	service := NewInvoiceServiceLite()

	// Test that send readiness checks work correctly with various date states
	tests := []struct {
		name        string
		setupInvoice func(*models.Invoice)
		expectReady bool
	}{
		{
			name: "all dates present",
			setupInvoice: func(inv *models.Invoice) {
				// Already set correctly in createValidTestInvoice
			},
			expectReady: true,
		},
		{
			name: "missing due date",
			setupInvoice: func(inv *models.Invoice) {
				inv.DueDate = nil
			},
			expectReady: false,
		},
		{
			name: "invoice date optional",
			setupInvoice: func(inv *models.Invoice) {
				inv.InvoiceDate = nil
			},
			expectReady: true,
		},
		{
			name: "invoice date different from issue date",
			setupInvoice: func(inv *models.Invoice) {
				pastDate := inv.IssueDate.Add(-30 * 24 * time.Hour)
				inv.InvoiceDate = &pastDate
			},
			expectReady: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invoice := createValidTestInvoice()
			tt.setupInvoice(invoice)

			readiness := service.CheckSendReadiness(invoice, true)
			if readiness.Ready != tt.expectReady {
				t.Errorf("expected ready=%v, got %v. Reason: %s", tt.expectReady, readiness.Ready, readiness.Reason)
			}
		})
	}
}
