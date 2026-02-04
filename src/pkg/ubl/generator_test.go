package ubl

import (
	"encoding/xml"
	"testing"
	"time"

	"fisky/src/internal/models"
)

func TestGenerateInvoice_BasicStructure(t *testing.T) {
	generator := NewGenerator(GetDefaultProfile())

	// Create a minimal test invoice
	now := time.Now()
	dueDate := now.AddDate(0, 0, 30)

	invoice := &models.Invoice{
		ID:              "test-001",
		TenantID:        "tenant-1",
		Direction:       models.InvoiceDirectionOutbound,
		Type:            models.InvoiceTypeStandard,
		InvoiceNumber:   "INV-2024-001",
		IssueDate:       now,
		DueDate:         &dueDate,
		Currency:        "EUR",
		Supplier: models.Party{
			OIB: "12345678901",
			Name: "Test Supplier d.o.o.",
			Address: models.Address{
				Street:     "Ilica 1",
				StreetNo:   "1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
				CountryCode: "HR",
			},
			Contact: models.Contact{
				Email: "supplier@test.hr",
				Phone: "+38512345678",
			},
			VATNumber: "HR12345678901",
		},
		Customer: models.Party{
			OIB: "98765432109",
			Name: "Test Customer d.o.o.",
			Address: models.Address{
				Street:     "Vukovarska 1",
				StreetNo:   "1",
				City:       "Zagreb",
				PostalCode: "10000",
				Country:    "HR",
				CountryCode: "HR",
			},
			Contact: models.Contact{
				Email: "customer@test.hr",
			},
		},
		PaymentTerms: models.PaymentTerms{
			Means: "bank_transfer",
			Terms: "NET 30",
			BankAccount: models.PaymentBankAccount{
				IBAN:     "HR1223400000000010001",
				BIC:      "PBZGHR2X",
				BankName: "Privredna banka Zagreb",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Consulting services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   100.00,
				NetAmount:   1000.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   1000.00,
			NetAmount:   1000.00,
			TaxTotal:    250.00,
			GrossAmount: 1250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1000.00,
				TaxAmount:     250.00,
			},
		},
	}

	// Generate XML
	output, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("GenerateInvoice() failed: %v", err)
	}

	// Check XML declaration
	if !stringContains(string(output), "<?xml") {
		t.Error("XML output should start with XML declaration")
	}

	// Parse the XML to verify structure
	var ublInvoice UBLInvoice
	err = xml.Unmarshal(output, &ublInvoice)
	if err != nil {
		t.Fatalf("Failed to unmarshal generated XML: %v", err)
	}

	// Verify required fields
	if ublInvoice.ID != "INV-2024-001" {
		t.Errorf("Expected ID 'INV-2024-001', got '%s'", ublInvoice.ID)
	}

	if ublInvoice.InvoiceTypeCode != "380" {
		t.Errorf("Expected InvoiceTypeCode '380' for standard invoice, got '%s'", ublInvoice.InvoiceTypeCode)
	}

	if ublInvoice.DocumentCurrencyCode != "EUR" {
		t.Errorf("Expected DocumentCurrencyCode 'EUR', got '%s'", ublInvoice.DocumentCurrencyCode)
	}

	// Verify supplier party
	if ublInvoice.AccountingSupplierParty == nil {
		t.Fatal("AccountingSupplierParty is missing")
	}

	supplier := ublInvoice.AccountingSupplierParty.Party
	if len(supplier.PartyIdentification) == 0 {
		t.Error("Supplier PartyIdentification is missing")
	} else {
		if supplier.PartyIdentification[0].ID.Value != "12345678901" {
			t.Errorf("Expected supplier OIB '12345678901', got '%s'", supplier.PartyIdentification[0].ID.Value)
		}
		if supplier.PartyIdentification[0].ID.SchemeID != "9934" {
			t.Errorf("Expected SchemeID '9934' for OIB, got '%s'", supplier.PartyIdentification[0].ID.SchemeID)
		}
	}

	// Verify customer party
	if ublInvoice.AccountingCustomerParty == nil {
		t.Fatal("AccountingCustomerParty is missing")
	}

	customer := ublInvoice.AccountingCustomerParty.Party
	if len(customer.PartyIdentification) == 0 {
		t.Error("Customer PartyIdentification is missing")
	} else {
		if customer.PartyIdentification[0].ID.Value != "98765432109" {
			t.Errorf("Expected customer OIB '98765432109', got '%s'", customer.PartyIdentification[0].ID.Value)
		}
	}

	// Verify invoice line with KPD code
	if len(ublInvoice.InvoiceLine) == 0 {
		t.Fatal("InvoiceLine is missing")
	}

	line := ublInvoice.InvoiceLine[0]
	if line.ID != "1" {
		t.Errorf("Expected line ID '1', got '%s'", line.ID)
	}

	if line.Item.SellersItemIdentification == nil {
		t.Error("KPD code should be in SellersItemIdentification")
	} else if line.Item.SellersItemIdentification.ID.Value != "620000" {
		t.Errorf("Expected KPD code '620000', got '%s'", line.Item.SellersItemIdentification.ID.Value)
	}

	// Verify KPD in AdditionalItemProperty
	foundKPDProperty := false
	for _, prop := range line.Item.AdditionalItemProperty {
		if prop.Name == "KPD" && prop.Value == "620000" {
			foundKPDProperty = true
			break
		}
	}
	if !foundKPDProperty {
		t.Error("KPD code should be in AdditionalItemProperty")
	}

	// Verify tax breakdown
	if len(ublInvoice.TaxTotal) == 0 {
		t.Fatal("TaxTotal is missing")
	}

	if ublInvoice.TaxTotal[0].TaxAmount != "250.00" {
		t.Errorf("Expected tax total '250.00', got '%s'", ublInvoice.TaxTotal[0].TaxAmount)
	}

	// Verify monetary total
	total := ublInvoice.LegalMonetaryTotal
	if total.LineExtensionAmount != "1000.00" {
		t.Errorf("Expected LineExtensionAmount '1000.00', got '%s'", total.LineExtensionAmount)
	}
	if total.TaxInclusiveAmount != "1250.00" {
		t.Errorf("Expected TaxInclusiveAmount '1250.00', got '%s'", total.TaxInclusiveAmount)
	}
	if total.PayableAmount != "1250.00" {
		t.Errorf("Expected PayableAmount '1250.00', got '%s'", total.PayableAmount)
	}

	// Verify payment means
	if len(ublInvoice.PaymentMeans) == 0 {
		t.Fatal("PaymentMeans is missing")
	}

	if ublInvoice.PaymentMeans[0].PayeeFinancialAccount == nil {
		t.Error("PayeeFinancialAccount is missing")
	} else if ublInvoice.PaymentMeans[0].PayeeFinancialAccount.ID.Value != "HR1223400000000010001" {
		t.Errorf("Expected IBAN 'HR1223400000000010001', got '%s'", ublInvoice.PaymentMeans[0].PayeeFinancialAccount.ID.Value)
	}

	t.Logf("Generated XML:\n%s", string(output))
}

func TestGenerateInvoice_CreditNote(t *testing.T) {
	generator := NewGenerator(GetDefaultProfile())

	invoice := &models.Invoice{
		ID:              "cn-001",
		TenantID:        "tenant-1",
		Direction:       models.InvoiceDirectionOutbound,
		Type:            models.InvoiceTypeCreditNote,
		InvoiceNumber:   "CN-2024-001",
		IssueDate:       time.Now(),
		Currency:        "EUR",
		Supplier: models.Party{
			OIB: "12345678901",
			Name: "Test Supplier d.o.o.",
			Address: models.Address{
				City:    "Zagreb",
				Country: "HR",
			},
		},
		Customer: models.Party{
			OIB: "98765432109",
			Name: "Test Customer d.o.o.",
			Address: models.Address{
				City:    "Zagreb",
				Country: "HR",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Credit for returned goods",
				Quantity:    -1,
				Unit:        "EA",
				UnitPrice:   50.00,
				NetAmount:   -50.00,
				KPDCode:     "471000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   -50.00,
			NetAmount:   -50.00,
			TaxTotal:    -12.50,
			GrossAmount: -62.50,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: -50.00,
				TaxAmount:     -12.50,
			},
		},
	}

	output, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("GenerateInvoice() failed: %v", err)
	}

	var ublInvoice UBLInvoice
	err = xml.Unmarshal(output, &ublInvoice)
	if err != nil {
		t.Fatalf("Failed to unmarshal generated XML: %v", err)
	}

	// Credit note should have type code 381
	if ublInvoice.InvoiceTypeCode != "381" {
		t.Errorf("Expected InvoiceTypeCode '381' for credit note, got '%s'", ublInvoice.InvoiceTypeCode)
	}
}

func TestGenerateInvoice_WithAllowancesAndCharges(t *testing.T) {
	generator := NewGenerator(GetDefaultProfile())

	now := time.Now()
	dueDate := now.AddDate(0, 0, 15)

	invoice := &models.Invoice{
		ID:              "inv-002",
		TenantID:        "tenant-1",
		Direction:       models.InvoiceDirectionOutbound,
		Type:            models.InvoiceTypeStandard,
		InvoiceNumber:   "INV-2024-002",
		IssueDate:       now,
		DueDate:         &dueDate,
		Currency:        "EUR",
		Supplier: models.Party{
			OIB:     "12345678901",
			Name:    "Test Supplier d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR"},
		},
		Customer: models.Party{
			OIB:     "98765432109",
			Name:    "Test Customer d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Service A",
				Quantity:    5,
				Unit:        "HUR",
				UnitPrice:   100.00,
				NetAmount:   500.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Allowances: []models.AllowanceCharge{
			{
				IsAllowance: true,
				ReasonCode:  "95",
				Reason:      "Early payment discount",
				Percentage:  2.0,
				Amount:      10.00,
				BaseAmount:  500.00,
			},
		},
		Charges: []models.AllowanceCharge{
			{
				IsAllowance: false,
				ReasonCode:  "AA",
				Reason:      "Express delivery",
				Amount:      25.00,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:     500.00,
			AllowanceTotal: 10.00,
			ChargeTotal:   25.00,
			NetAmount:     515.00,
			TaxTotal:      128.75,
			GrossAmount:   643.75,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 515.00,
				TaxAmount:     128.75,
			},
		},
	}

	output, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("GenerateInvoice() failed: %v", err)
	}

	var ublInvoice UBLInvoice
	err = xml.Unmarshal(output, &ublInvoice)
	if err != nil {
		t.Fatalf("Failed to unmarshal generated XML: %v", err)
	}

	// Verify allowances and charges
	if len(ublInvoice.AllowanceCharge) == 0 {
		t.Error("AllowanceCharge at document level is missing")
	} else {
		// First should be allowance (false for allowance)
		if ublInvoice.AllowanceCharge[0].ChargeIndicator != "false" {
			t.Errorf("Expected ChargeIndicator 'false' for allowance, got '%s'", ublInvoice.AllowanceCharge[0].ChargeIndicator)
		}
		if ublInvoice.AllowanceCharge[0].Amount != "10.00" {
			t.Errorf("Expected allowance amount '10.00', got '%s'", ublInvoice.AllowanceCharge[0].Amount)
		}
	}

	// Verify monetary total includes allowance and charge
	total := ublInvoice.LegalMonetaryTotal
	if total.AllowanceTotalAmount != "10.00" {
		t.Errorf("Expected AllowanceTotalAmount '10.00', got '%s'", total.AllowanceTotalAmount)
	}
	if total.ChargeTotalAmount != "25.00" {
		t.Errorf("Expected ChargeTotalAmount '25.00', got '%s'", total.ChargeTotalAmount)
	}

	t.Logf("Generated XML:\n%s", string(output))
}

func TestProfileRegistry(t *testing.T) {
	registry := NewProfileRegistry()

	// Test getting default profile
	profile := registry.GetDefault()
	if profile == nil {
		t.Fatal("Default profile should not be nil")
	}

	// Test getting specific profile
	croatiaProfile, err := registry.Get("croatia-eracun-1.0")
	if err != nil {
		t.Fatalf("Failed to get Croatia profile: %v", err)
	}

	if croatiaProfile.CountryCode != "HR" {
		t.Errorf("Expected CountryCode 'HR', got '%s'", croatiaProfile.CountryCode)
	}

	// Test getting non-existent profile
	_, err = registry.Get("non-existent")
	if err == nil {
		t.Error("Expected error for non-existent profile")
	}

	// Test environment-based profile selection
	demoProfile, err := registry.GetForEnvironment(true)
	if err != nil {
		t.Fatalf("Failed to get demo profile: %v", err)
	}

	if demoProfile.ID != "croatia-eracun-demo-1.0" {
		t.Errorf("Expected demo profile ID 'croatia-eracun-demo-1.0', got '%s'", demoProfile.ID)
	}

	prodProfile, err := registry.GetForEnvironment(false)
	if err != nil {
		t.Fatalf("Failed to get production profile: %v", err)
	}

	if prodProfile.ID != "croatia-eracun-1.0" {
		t.Errorf("Expected production profile ID 'croatia-eracun-1.0', got '%s'", prodProfile.ID)
	}
}

func TestInvoiceTypeCode(t *testing.T) {
	tests := []struct {
		name     string
		invoiceType models.InvoiceType
		expected string
	}{
		{"Standard", models.InvoiceTypeStandard, "380"},
		{"Credit Note", models.InvoiceTypeCreditNote, "381"},
		{"Debit Note", models.InvoiceTypeDebitNote, "384"},
		{"Self Billing", models.InvoiceTypeSelfBilling, "389"},
		{"Proforma", models.InvoiceTypeProforma, "325"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := invoiceTypeCode(tt.invoiceType)
			if result != tt.expected {
				t.Errorf("invoiceTypeCode(%v) = %s; want %s", tt.invoiceType, result, tt.expected)
			}
		})
	}
}

func TestPaymentMeansCode(t *testing.T) {
	tests := []struct {
		name     string
		means    string
		expected string
	}{
		{"Bank Transfer", "bank_transfer", "30"},
		{"Wire", "wire", "30"},
		{"Card", "card", "48"},
		{"Credit Card", "credit card", "48"},
		{"Cash", "cash", "31"},
		{"Direct Debit", "direct_debit", "49"},
		{"Unknown", "unknown", "30"}, // defaults to bank transfer
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := paymentMeansCode(tt.means)
			if result != tt.expected {
				t.Errorf("paymentMeansCode(%s) = %s; want %s", tt.means, result, tt.expected)
			}
		})
	}
}

func TestVATCategories(t *testing.T) {
	generator := NewGenerator(GetDefaultProfile())

	testCases := []struct {
		name       string
		category   models.VATCategory
		rate       float64
	}{
		{"Standard Rate", models.VATCategoryStandard, 25.0},
		{"Zero Rate", models.VATCategoryZero, 0.0},
		{"Exempt", models.VATCategoryExempt, 0.0},
		{"Reverse Charge", models.VATCategoryReverseCharge, 0.0},
		{"Intra EU", models.VATCategoryIntraEU, 0.0},
		{"Outside Scope", models.VATCategoryOutsideScope, 0.0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			invoice := &models.Invoice{
				ID:              "test",
				TenantID:        "tenant-1",
				Direction:       models.InvoiceDirectionOutbound,
				Type:            models.InvoiceTypeStandard,
				InvoiceNumber:   "TEST-001",
				IssueDate:       time.Now(),
				Currency:        "EUR",
				Supplier:        models.Party{OIB: "123", Name: "S", Address: models.Address{City: "Z", Country: "HR"}},
				Customer:        models.Party{OIB: "456", Name: "C", Address: models.Address{City: "Z", Country: "HR"}},
				Lines:           []models.InvoiceLine{{ID: 1, Description: "Test", Quantity: 1, UnitPrice: 100, NetAmount: 100, KPDCode: "620000", VATCategory: tc.category, VATRate: tc.rate}},
				Totals:          models.InvoiceTotals{LineTotal: 100, NetAmount: 100, TaxTotal: 0, GrossAmount: 100},
				TaxBreakdown:    []models.TaxBreakdown{{Category: tc.category, Rate: tc.rate, TaxableAmount: 100, TaxAmount: 0}},
			}

			output, err := generator.GenerateInvoice(invoice)
			if err != nil {
				t.Fatalf("GenerateInvoice() failed: %v", err)
			}

			var ublInvoice UBLInvoice
			err = xml.Unmarshal(output, &ublInvoice)
			if err != nil {
				t.Fatalf("Failed to unmarshal generated XML: %v", err)
			}

			if len(ublInvoice.InvoiceLine) == 0 {
				t.Fatal("No invoice lines found")
			}

			line := ublInvoice.InvoiceLine[0]
			if len(line.Item.ClassifiedTaxCategory) == 0 {
				t.Fatal("No classified tax category found")
			}

			taxCat := line.Item.ClassifiedTaxCategory[0]
			if taxCat.ID.Value != string(tc.category) {
				t.Errorf("Expected tax category ID '%s', got '%s'", tc.category, taxCat.ID.Value)
			}

			t.Logf("VAT Category '%s' (ID: %s) with rate %.2f mapped successfully", tc.name, taxCat.ID.Value, tc.rate)
		})
	}
}

func TestKPDCodeMapping(t *testing.T) {
	generator := NewGenerator(GetDefaultProfile())

	kpdCodes := []string{
		"620000", // Consulting services
		"471000", // Clothing
		"551000", // Accommodation
		"301000", // Food products
	}

	for _, kpd := range kpdCodes {
		t.Run("KPD_"+kpd, func(t *testing.T) {
			invoice := &models.Invoice{
				ID:              "test",
				TenantID:        "tenant-1",
				Direction:       models.InvoiceDirectionOutbound,
				Type:            models.InvoiceTypeStandard,
				InvoiceNumber:   "TEST-001",
				IssueDate:       time.Now(),
				Currency:        "EUR",
				Supplier:        models.Party{OIB: "123", Name: "S", Address: models.Address{City: "Z", Country: "HR"}},
				Customer:        models.Party{OIB: "456", Name: "C", Address: models.Address{City: "Z", Country: "HR"}},
				Lines:           []models.InvoiceLine{{ID: 1, Description: "Test", Quantity: 1, UnitPrice: 100, NetAmount: 100, KPDCode: kpd, VATCategory: models.VATCategoryStandard, VATRate: 25.0}},
				Totals:          models.InvoiceTotals{LineTotal: 100, NetAmount: 100, TaxTotal: 25, GrossAmount: 125},
				TaxBreakdown:    []models.TaxBreakdown{{Category: models.VATCategoryStandard, Rate: 25.0, TaxableAmount: 100, TaxAmount: 25}},
			}

			output, err := generator.GenerateInvoice(invoice)
			if err != nil {
				t.Fatalf("GenerateInvoice() failed: %v", err)
			}

			var ublInvoice UBLInvoice
			err = xml.Unmarshal(output, &ublInvoice)
			if err != nil {
				t.Fatalf("Failed to unmarshal generated XML: %v", err)
			}

			line := ublInvoice.InvoiceLine[0]
			if line.Item.SellersItemIdentification == nil {
				t.Errorf("KPD code should be in SellersItemIdentification for KPD %s", kpd)
			} else if line.Item.SellersItemIdentification.ID.Value != kpd {
				t.Errorf("Expected KPD code '%s', got '%s'", kpd, line.Item.SellersItemIdentification.ID.Value)
			}

			// Check AdditionalItemProperty
			foundKPDProperty := false
			for _, prop := range line.Item.AdditionalItemProperty {
				if prop.Name == "KPD" && prop.Value == kpd {
					foundKPDProperty = true
					break
				}
			}
			if !foundKPDProperty {
				t.Errorf("KPD code should be in AdditionalItemProperty for KPD %s", kpd)
			}
		})
	}
}

func TestMultipleTaxCategories(t *testing.T) {
	generator := NewGenerator(GetDefaultProfile())

	invoice := &models.Invoice{
		ID:              "test",
		TenantID:        "tenant-1",
		Direction:       models.InvoiceDirectionOutbound,
		Type:            models.InvoiceTypeStandard,
		InvoiceNumber:   "TEST-001",
		IssueDate:       time.Now(),
		Currency:        "EUR",
		Supplier:        models.Party{OIB: "123", Name: "S", Address: models.Address{City: "Z", Country: "HR"}},
		Customer:        models.Party{OIB: "456", Name: "C", Address: models.Address{City: "Z", Country: "HR"}},
		Lines: []models.InvoiceLine{
			{ID: 1, Description: "Standard rate item", Quantity: 1, UnitPrice: 100, NetAmount: 100, KPDCode: "620000", VATCategory: models.VATCategoryStandard, VATRate: 25.0},
			{ID: 2, Description: "Zero rate item", Quantity: 1, UnitPrice: 50, NetAmount: 50, KPDCode: "471000", VATCategory: models.VATCategoryZero, VATRate: 0.0},
			{ID: 3, Description: "Exempt item", Quantity: 1, UnitPrice: 75, NetAmount: 75, KPDCode: "551000", VATCategory: models.VATCategoryExempt, VATRate: 0.0},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   225.00,
			NetAmount:   225.00,
			TaxTotal:    25.00,
			GrossAmount: 250.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{Category: models.VATCategoryStandard, Rate: 25.0, TaxableAmount: 100.00, TaxAmount: 25.00},
			{Category: models.VATCategoryZero, Rate: 0.0, TaxableAmount: 50.00, TaxAmount: 0.00},
			{Category: models.VATCategoryExempt, Rate: 0.0, TaxableAmount: 75.00, TaxAmount: 0.00},
		},
	}

	output, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("GenerateInvoice() failed: %v", err)
	}

	var ublInvoice UBLInvoice
	err = xml.Unmarshal(output, &ublInvoice)
	if err != nil {
		t.Fatalf("Failed to unmarshal generated XML: %v", err)
	}

	// Verify multiple tax subtotals
	if len(ublInvoice.TaxTotal) == 0 {
		t.Fatal("TaxTotal is missing")
	}

	if len(ublInvoice.TaxTotal[0].TaxSubtotal) != 3 {
		t.Errorf("Expected 3 tax subtotals, got %d", len(ublInvoice.TaxTotal[0].TaxSubtotal))
	}

	t.Logf("Generated XML with multiple tax categories:\n%s", string(output))
}

func stringContains(s string, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
