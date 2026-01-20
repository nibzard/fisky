package service

import (
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

func TestCreateInvoice(t *testing.T) {
	service := NewInvoiceService()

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
	service := NewInvoiceService()

	invoice := createValidTestInvoice()

	errs := service.ValidateForSend(invoice)
	if errs != nil {
		t.Errorf("expected no validation errors, got %v", errs)
	}
}

func TestValidateForSend_MissingSupplierName(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.Supplier.Name = ""

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing supplier name")
	}
}

func TestValidateForSend_MissingSupplierOIB(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.Supplier.OIB = ""

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing supplier OIB")
	}
}

func TestValidateForSend_MissingCustomerOIB_Domestic(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.Customer.OIB = ""
	invoice.Customer.Address.Country = "HR" // Croatia

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing customer OIB (domestic)")
	}
}

func TestValidateForSend_MissingDueDate(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing due date")
	}
}

func TestValidateForSend_NoLineItems(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.Lines = []models.InvoiceLine{}

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for no line items")
	}
}

func TestValidateForSend_MissingKPDCode(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.Lines[0].KPDCode = ""

	errs := service.ValidateForSend(invoice)
	if errs == nil {
		t.Error("expected validation error for missing KPD code")
	}
}

func TestValidateForFiscalization_Valid(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.Totals = service.CalculateTotals(invoice)

	err := service.ValidateForFiscalization(invoice)
	if err != nil {
		t.Errorf("expected no fiscalization validation error, got %v", err)
	}
}

func TestValidateForFiscalization_MissingDueDate(t *testing.T) {
	service := NewInvoiceService()

	invoice := createValidTestInvoice()
	invoice.DueDate = nil

	err := service.ValidateForFiscalization(invoice)
	if err == nil {
		t.Error("expected fiscalization validation error for missing due date")
	}
}

func TestValidateForFiscalization_MissingKPD(t *testing.T) {
	service := NewInvoiceService()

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
	service := NewInvoiceService()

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
	service := NewInvoiceService()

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
	service := NewInvoiceService()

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

func TestIsValidKPD(t *testing.T) {
	service := NewInvoiceService()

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
