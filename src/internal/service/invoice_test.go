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

	if !amountsEqual(totals.LineTotal, 0.03) {
		t.Errorf("expected line total 0.03, got %.4f", totals.LineTotal)
	}
	if !amountsEqual(totals.TaxTotal, 0.01) {
		t.Errorf("expected tax total 0.01, got %.4f", totals.TaxTotal)
	}

	if len(invoice.TaxBreakdown) != 1 {
		t.Fatalf("expected 1 tax breakdown entry, got %d", len(invoice.TaxBreakdown))
	}
	breakdown := invoice.TaxBreakdown[0]
	if !amountsEqual(breakdown.TaxableAmount, 0.03) {
		t.Errorf("expected taxable amount 0.03, got %.4f", breakdown.TaxableAmount)
	}
	if !amountsEqual(breakdown.TaxAmount, 0.01) {
		t.Errorf("expected tax amount 0.01, got %.4f", breakdown.TaxAmount)
	}

	perLineTax := 0.0
	for _, line := range invoice.Lines {
		perLineTax += roundCurrency(line.NetAmount * (line.VATRate / 100))
	}
	if amountsEqual(perLineTax, totals.TaxTotal) {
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
	if !contains(readiness.Missing, "customer.oib") {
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
	if !contains(readiness.Warnings, "customer not discoverable in AMS") {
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
	if !contains(readiness.Missing, "due_date") {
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
	if !contains(readiness.Missing, "lines") {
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
	if !contains(readiness.Invalid, "totals") {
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
	if !contains(readiness.Invalid, "tax_breakdown") {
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
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func amountsEqual(expected, actual float64) bool {
	return math.Abs(expected-actual) < 0.00001
}
