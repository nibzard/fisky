package pdf

import (
	"testing"
	"time"

	"fisky/src/internal/models"
)

func TestRenderer_Render_ValidInvoice(t *testing.T) {
	renderer := NewRenderer()

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-001",
		IssueDate:     time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Currency:      "EUR",
		Supplier: models.Party{
			Name: "ABC d.o.o.",
			OIB:  "12345678901",
			Address: models.Address{
				Street:     "Ilica 1",
				StreetNo:   "1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			Name: "XYZ d.o.o.",
			OIB:  "98765432109",
			Address: models.Address{
				Street:     "Vukovarska 1",
				StreetNo:   "1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		PaymentTerms: models.PaymentTerms{
			Terms: "NET 30",
			BankAccount: models.PaymentBankAccount{
				IBAN: "HR12XXXXXXXXXXXXXXX",
				BIC:  "ZABAHR2X",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Web development services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   50.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   500.00,
			},
			{
				ID:          2,
				Description: "Hosting services",
				Quantity:    1,
				Unit:        "EA",
				UnitPrice:   100.00,
				KPDCode:     "631100",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   100.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:     600.00,
			NetAmount:     600.00,
			TaxTotal:      150.00,
			GrossAmount:   750.00,
			DueAmount:     750.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 600.00,
				TaxAmount:     150.00,
			},
		},
		TrackingIdentifier: "tracking-123",
		CreatedBy:          "user-1",
	}

	pdf, err := renderer.Render(invoice)

	if err != nil {
		t.Fatalf("Render() failed = %v", err)
	}

	if len(pdf) == 0 {
		t.Fatal("Render() returned empty PDF")
	}

	// Check that PDF header is present
	pdfStr := string(pdf)
	if pdfStr[:5] != "%PDF-" {
		t.Errorf("PDF should start with '%%PDF-', got: %s", pdfStr[:5])
	}

	// Check that invoice number is in the PDF
	if !contains(pdfStr, "2024-001") {
		t.Errorf("PDF should contain invoice number '2024-001'")
	}

	// Check that supplier name is in the PDF
	if !contains(pdfStr, "ABC d.o.o.") {
		t.Errorf("PDF should contain supplier name 'ABC d.o.o.'")
	}

	// Check that KPD codes are included
	if !contains(pdfStr, "620000") || !contains(pdfStr, "631100") {
		t.Errorf("PDF should contain KPD codes for line items")
	}

	// Check total amount
	if !contains(pdfStr, "750.00 EUR") {
		t.Errorf("PDF should contain total amount '750.00 EUR'")
	}
}

func TestRenderer_Render_CreditNote(t *testing.T) {
	renderer := NewRenderer()

	dueDate := time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC)
	invoice := &models.Invoice{
		ID:            "CN-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeCreditNote,
		InvoiceNumber: "2024-CN-001",
		IssueDate:     time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			Name: "ABC d.o.o.",
			OIB:  "12345678901",
			Address: models.Address{
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			Name: "XYZ d.o.o.",
			OIB:  "98765432109",
			Address: models.Address{
				City:       "Split",
				PostalCode: "21000",
				Country:    "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Refund for services",
				Quantity:    1,
				UnitPrice:   -200.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   -200.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   -200.00,
			NetAmount:   -200.00,
			TaxTotal:    -50.00,
			GrossAmount: -250.00,
			DueAmount:   -250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: -200.00,
				TaxAmount:     -50.00,
			},
		},
		CreatedBy: "user-1",
	}

	pdf, err := renderer.Render(invoice)

	if err != nil {
		t.Fatalf("Render() failed = %v", err)
	}

	if len(pdf) == 0 {
		t.Fatal("Render() returned empty PDF")
	}

	pdfStr := string(pdf)

	// Should show "CREDIT NOTE" instead of "INVOICE"
	if !contains(pdfStr, "CREDIT NOTE") {
		t.Errorf("Credit note PDF should contain 'CREDIT NOTE'")
	}
}

func TestRenderer_Render_InboundInvoice(t *testing.T) {
	renderer := NewRenderer()

	invoice := &models.Invoice{
		ID:            "IB-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionInbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "SUP-2024-123",
		IssueDate:     time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		Currency:      "EUR",
		Supplier: models.Party{
			Name: "Supplier Ltd",
			OIB:  "11111111111",
			Address: models.Address{
				City:    "Rijeka",
				Country: "HR",
			},
		},
		Customer: models.Party{
			Name: "Our Company d.o.o.",
			OIB:  "12345678901",
			Address: models.Address{
				City:    "Zagreb",
				Country: "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Office supplies",
				Quantity:    5,
				UnitPrice:   20.00,
				KPDCode:     "449000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   100.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   100.00,
			NetAmount:   100.00,
			TaxTotal:    25.00,
			GrossAmount: 125.00,
			DueAmount:   125.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 100.00,
				TaxAmount:     25.00,
			},
		},
		TrackingIdentifier: "inbound-track-456",
		CreatedBy:          "system",
	}

	pdf, err := renderer.Render(invoice)

	if err != nil {
		t.Fatalf("Render() failed = %v", err)
	}

	if len(pdf) == 0 {
		t.Fatal("Render() returned empty PDF")
	}

	pdfStr := string(pdf)

	// Should contain the supplier's invoice number
	if !contains(pdfStr, "SUP-2024-123") {
		t.Errorf("Inbound PDF should contain supplier's invoice number")
	}

	// Should contain tracking identifier
	if !contains(pdfStr, "inbound-track-456") {
		t.Errorf("Inbound PDF should contain tracking identifier")
	}
}

func TestRenderer_Render_NilInvoice(t *testing.T) {
	renderer := NewRenderer()

	_, err := renderer.Render(nil)

	if err == nil {
		t.Fatal("Render(nil) should return error")
	}

	if err.Error() != "invoice cannot be nil" {
		t.Errorf("Expected error 'invoice cannot be nil', got: %v", err)
	}
}

func TestRenderer_Render_VirtualAccount(t *testing.T) {
	renderer := NewRenderer()

	invoice := &models.Invoice{
		ID:            "INV-002",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-002",
		IssueDate:     time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Currency:      "HRK",
		Supplier: models.Party{
			Name: "ABC d.o.o.",
			OIB:  "12345678901",
			Address: models.Address{
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			Name: "XYZ d.o.o.",
			OIB:  "98765432109",
			Address: models.Address{
				City:       "Osijek",
				PostalCode: "31000",
				Country:    "HR",
			},
		},
		PaymentTerms: models.PaymentTerms{
			Terms:         "due on receipt",
			VirtualAccount: "HR12-0000000000000-00001",
			Reference:      "2024-002",
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Consulting",
				Quantity:    5,
				UnitPrice:   200.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   1000.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   1000.00,
			NetAmount:   1000.00,
			TaxTotal:    250.00,
			GrossAmount: 1250.00,
			DueAmount:   1250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1000.00,
				TaxAmount:     250.00,
			},
		},
		CreatedBy: "user-1",
	}

	pdf, err := renderer.Render(invoice)

	if err != nil {
		t.Fatalf("Render() failed = %v", err)
	}

	pdfStr := string(pdf)

	// Should contain virtual account (Croatia-specific payment reference)
	if !contains(pdfStr, "Virtual Account") {
		t.Errorf("PDF should contain virtual account label")
	}

	if !contains(pdfStr, "HR12-0000000000000-00001") {
		t.Errorf("PDF should contain virtual account number")
	}

	if !contains(pdfStr, "Reference: 2024-002") {
		t.Errorf("PDF should contain payment reference")
	}
}

func TestRenderer_Render_MultipleVATCategories(t *testing.T) {
	renderer := NewRenderer()

	invoice := &models.Invoice{
		ID:            "INV-003",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-003",
		IssueDate:     time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Currency:      "EUR",
		Supplier: models.Party{
			Name: "ABC d.o.o.",
			OIB:  "12345678901",
			Address: models.Address{
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
			},
		},
		Customer: models.Party{
			Name: "EU Customer GmbH",
			VATNumber: "DE123456789",
			Address: models.Address{
				City:    "Berlin",
				Country: "DE",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Standard rate service",
				Quantity:    1,
				UnitPrice:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   100.00,
			},
			{
				ID:          2,
				Description: "Zero rated item",
				Quantity:    1,
				UnitPrice:   50.00,
				KPDCode:     "449000",
				VATCategory: models.VATCategoryZero,
				VATRate:     0.0,
				NetAmount:   50.00,
			},
			{
				ID:          3,
				Description: "Exempt service",
				Quantity:    1,
				UnitPrice:   75.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryExempt,
				VATRate:     0.0,
				NetAmount:   75.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   225.00,
			NetAmount:   225.00,
			TaxTotal:    25.00,
			GrossAmount: 250.00,
			DueAmount:   250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 100.00,
				TaxAmount:     25.00,
			},
			{
				Category:      models.VATCategoryZero,
				Rate:          0.0,
				TaxableAmount: 50.00,
				TaxAmount:     0.00,
			},
			{
				Category:      models.VATCategoryExempt,
				Rate:          0.0,
				TaxableAmount: 75.00,
				TaxAmount:     0.00,
			},
		},
		CreatedBy: "user-1",
	}

	pdf, err := renderer.Render(invoice)

	if err != nil {
		t.Fatalf("Render() failed = %v", err)
	}

	pdfStr := string(pdf)

	// Should show VAT breakdown section
	if !contains(pdfStr, "VAT Breakdown") {
		t.Errorf("PDF should contain VAT breakdown section")
	}

	// Should include all three categories
	if !contains(pdfStr, "S 25%%") {
		t.Errorf("PDF should show standard rate (S 25%%)")
	}
	if !contains(pdfStr, "Z 0%%") {
		t.Errorf("PDF should show zero rate (Z 0%%)")
	}
	if !contains(pdfStr, "E 0%%") {
		t.Errorf("PDF should show exempt rate (E 0%%)")
	}
}

func TestRenderer_Render_DisclaimerPresent(t *testing.T) {
	renderer := NewRenderer()

	invoice := &models.Invoice{
		ID:            "INV-004",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-004",
		IssueDate:     time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Currency:      "EUR",
		Supplier: models.Party{
			Name: "ABC d.o.o.",
			Address: models.Address{
				City: "Zagreb",
			},
		},
		Customer: models.Party{
			Name: "XYZ d.o.o.",
			Address: models.Address{
				City: "Split",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Service",
				Quantity:    1,
				UnitPrice:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   100.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   100.00,
			NetAmount:   100.00,
			TaxTotal:    25.00,
			GrossAmount: 125.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 100.00,
				TaxAmount:     25.00,
			},
		},
		CreatedBy: "user-1",
	}

	pdf, err := renderer.Render(invoice)

	if err != nil {
		t.Fatalf("Render() failed = %v", err)
	}

	pdfStr := string(pdf)

	// Should contain disclaimer about PDF being view-only
	if !contains(pdfStr, "structured electronic invoice") {
		t.Errorf("PDF should contain disclaimer about eRačun being legally binding")
	}

	// Should contain generation date
	if !contains(pdfStr, "Generated:") {
		t.Errorf("PDF should contain generation timestamp")
	}
}

// Helper function for string contains check
func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
