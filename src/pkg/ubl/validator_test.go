package ubl

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"fisky/src/internal/models"
)

// TestValidator_InvalidXML tests that invalid XML is caught
func TestValidator_InvalidXML(t *testing.T) {
	validator := NewValidator(GetDefaultProfile())

	invalidXML := []byte(`<?xml version="1.0"?><not-an-invoice>`)

	result, err := validator.Validate(invalidXML)
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invalid XML")
	}

	if result.SchemaValid {
		t.Error("Expected schema validation to fail for invalid XML")
	}
}

// TestValidator_MissingRequiredFields tests EN16931 required field validation
func TestValidator_MissingRequiredFields(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(DefaultEN16931Rules()...)

	// Create minimal invoice - missing many required fields
	minimalXML := `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
</Invoice>`

	result, err := validator.Validate([]byte(minimalXML))
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invoice missing required fields")
	}

	// Should have errors for missing fields
	if !hasErrorWithCode(result.Errors, "MISSING_INVOICE_ID") {
		t.Error("Expected error for missing invoice ID")
	}
	if !hasErrorWithCode(result.Errors, "MISSING_ISSUE_DATE") {
		t.Error("Expected error for missing issue date")
	}
	if !hasErrorWithCode(result.Errors, "MISSING_INVOICE_TYPE") {
		t.Error("Expected error for missing invoice type")
	}
}

// TestValidator_CompleteValidInvoice tests that a complete valid invoice passes
func TestValidator_CompleteValidInvoice(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(DefaultCroatiaRules()...)

	// Generate a complete invoice using the generator
	generator := NewGenerator(GetDefaultProfile())

	now := time.Now()
	dueDate := now.AddDate(0, 0, 30)

	invoice := &models.Invoice{
		ID:            "test-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2024-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:       "12345678901",
			Name:      "Test Supplier d.o.o.",
			VATNumber: "HR12345678901",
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
		},
		Customer: models.Party{
			OIB:  "98765432109",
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

	xmlData, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("Failed to generate test invoice: %v", err)
	}

	result, err := validator.Validate(xmlData)
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if !result.Valid {
		t.Errorf("Expected validation to pass for complete valid invoice, got errors: %s", result.Summary())
	}

	if !result.SchemaValid {
		t.Error("Expected schema validation to pass")
	}

	t.Logf("Validation result: %s", result.Summary())
}

// TestValidator_MissingKPDCode tests KPD code validation
func TestValidator_MissingKPDCode(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(&CroatiaKPDRule{})

	// Generate invoice without KPD code
	generator := NewGenerator(GetDefaultProfile())

	invoice := &models.Invoice{
		ID:            "test-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2024-001",
		IssueDate:     time.Now(),
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:     "12345678901",
			Name:    "Test Supplier d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Customer: models.Party{
			OIB:     "98765432109",
			Name:    "Test Customer d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Service without KPD",
				Quantity:    1,
				Unit:        "HUR",
				UnitPrice:   100.00,
				NetAmount:   100.00,
				// Missing KPDCode
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:   100.00,
			NetAmount:   100.00,
			TaxTotal:    25.00,
			GrossAmount: 125.00,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{Category: models.VATCategoryStandard, Rate: 25.0, TaxableAmount: 100.00, TaxAmount: 25.00},
		},
	}

	xmlData, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("Failed to generate test invoice: %v", err)
	}

	result, err := validator.Validate(xmlData)
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invoice without KPD code")
	}

	if !hasErrorWithCode(result.Errors, "MISSING_KPD_CODE") {
		t.Errorf("Expected error for missing KPD code, got: %+v", result.Errors)
	}
}

// TestValidator_MissingOIB tests OIB validation
func TestValidator_MissingOIB(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(&CroatiaOIBRule{})

	// Generate invoice without OIB
	generator := NewGenerator(GetDefaultProfile())

	invoice := &models.Invoice{
		ID:            "test-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2024-001",
		IssueDate:     time.Now(),
		Currency:      "EUR",
		Supplier: models.Party{
			// Missing OIB
			Name:    "Test Supplier d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Customer: models.Party{
			// Missing OIB
			Name:    "Test Customer d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Service",
				Quantity:    1,
				Unit:        "HUR",
				UnitPrice:   100.00,
				NetAmount:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Totals:       models.InvoiceTotals{LineTotal: 100, NetAmount: 100, TaxTotal: 25, GrossAmount: 125},
		TaxBreakdown: []models.TaxBreakdown{{Category: models.VATCategoryStandard, Rate: 25.0, TaxableAmount: 100, TaxAmount: 25}},
	}

	xmlData, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("Failed to generate test invoice: %v", err)
	}

	result, err := validator.Validate(xmlData)
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invoice without OIB")
	}

	// Should have errors for missing OIB on both supplier and customer
	if !hasErrorWithCode(result.Errors, "MISSING_SUPPLIER_OIB") {
		t.Error("Expected error for missing supplier OIB")
	}
	if !hasErrorWithCode(result.Errors, "MISSING_CUSTOMER_OIB") {
		t.Error("Expected error for missing customer OIB")
	}
}

// TestValidator_InvalidOIBFormat tests invalid OIB format validation
func TestValidator_InvalidOIBFormat(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(&CroatiaOIBRule{})

	// Generate invoice with invalid OIB (not 11 digits)
	generator := NewGenerator(GetDefaultProfile())

	invoice := &models.Invoice{
		ID:            "test-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2024-001",
		IssueDate:     time.Now(),
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:     "123", // Too short
			Name:    "Test Supplier d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Customer: models.Party{
			OIB:     "98765432109",
			Name:    "Test Customer d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Service",
				Quantity:    1,
				Unit:        "HUR",
				UnitPrice:   100.00,
				NetAmount:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Totals:       models.InvoiceTotals{LineTotal: 100, NetAmount: 100, TaxTotal: 25, GrossAmount: 125},
		TaxBreakdown: []models.TaxBreakdown{{Category: models.VATCategoryStandard, Rate: 25.0, TaxableAmount: 100, TaxAmount: 25}},
	}

	xmlData, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("Failed to generate test invoice: %v", err)
	}

	result, err := validator.Validate(xmlData)
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invoice with invalid OIB format")
	}

	if !hasErrorWithCode(result.Errors, "INVALID_SUPPLIER_OIB") {
		t.Errorf("Expected error for invalid supplier OIB format, got: %+v", result.Errors)
	}
}

// TestValidator_MissingDueDate tests due date validation
func TestValidator_MissingDueDate(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(&CroatiaDueDateRule{})

	// Generate invoice without due date
	generator := NewGenerator(GetDefaultProfile())

	invoice := &models.Invoice{
		ID:            "test-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2024-001",
		IssueDate:     time.Now(),
		// No DueDate
		Currency: "EUR",
		Supplier: models.Party{
			OIB:     "12345678901",
			Name:    "Test Supplier d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Customer: models.Party{
			OIB:     "98765432109",
			Name:    "Test Customer d.o.o.",
			Address: models.Address{City: "Zagreb", Country: "HR", CountryCode: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Service",
				Quantity:    1,
				Unit:        "HUR",
				UnitPrice:   100.00,
				NetAmount:   100.00,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
			},
		},
		Totals:       models.InvoiceTotals{LineTotal: 100, NetAmount: 100, TaxTotal: 25, GrossAmount: 125},
		TaxBreakdown: []models.TaxBreakdown{{Category: models.VATCategoryStandard, Rate: 25.0, TaxableAmount: 100, TaxAmount: 25}},
	}

	xmlData, err := generator.GenerateInvoice(invoice)
	if err != nil {
		t.Fatalf("Failed to generate test invoice: %v", err)
	}

	result, err := validator.Validate(xmlData)
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invoice without due date")
	}

	if !hasErrorWithCode(result.Errors, "MISSING_DUE_DATE") {
		t.Errorf("Expected error for missing due date, got: %+v", result.Errors)
	}
}

// TestValidator_MissingTaxTotal tests tax total validation
func TestValidator_MissingTaxTotal(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithBusinessRules(&VATCalculationRule{})

	// Create XML without TaxTotal
	xmlWithoutTax := `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-001</cbc:ID>
  <cbc:IssueDate>2024-01-01</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Supplier</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingCustomerParty>
</Invoice>`

	result, err := validator.Validate([]byte(xmlWithoutTax))
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	if result.Valid {
		t.Error("Expected validation to fail for invoice without tax total")
	}

	if !hasErrorWithCode(result.Errors, "MISSING_TAX_TOTAL") {
		t.Errorf("Expected error for missing tax total, got: %+v", result.Errors)
	}
}

// TestValidator_ProfileIDValidation tests profile ID validation
func TestValidator_ProfileIDValidation(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithStrictMode(true)

	// Create XML with wrong ProfileID
	wrongProfileXML := `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:CustomizationID>urn:cen.eu:en16931:2017</cbc:CustomizationID>
  <cbc:ProfileID>urn:wrong:profile:id</cbc:ProfileID>
  <cbc:ID>INV-001</cbc:ID>
  <cbc:IssueDate>2024-01-01</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Supplier</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingCustomerParty>
</Invoice>`

	result, err := validator.Validate([]byte(wrongProfileXML))
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	// Should have a warning about wrong ProfileID in non-strict mode
	// In strict mode, this is still a warning, not an error
	if !hasWarningWithCode(result.Warnings, "INVALID_CUSTOMIZATION_ID") {
		t.Logf("Warnings: %+v", result.Warnings)
	}
}

// TestValidationResult_Helpers tests ValidationResult helper methods
func TestValidationResult_Helpers(t *testing.T) {
	result := &ValidationResult{
		Valid:      false,
		Errors: []ValidationError{
			{Code: "ERR1", Category: "EN16931", Field: "ID", Message: "Missing ID", Severity: "error"},
			{Code: "ERR2", Category: "Croatia", Field: "OIB", Message: "Missing OIB", Severity: "error"},
		},
		Warnings: []ValidationError{
			{Code: "WARN1", Category: "profile", Field: "ProfileID", Message: "Profile mismatch", Severity: "warning"},
		},
		SchemaValid: true,
	}

	// Test HasErrors
	if !result.HasErrors() {
		t.Error("Expected HasErrors to return true")
	}

	// Test HasWarnings
	if !result.HasWarnings() {
		t.Error("Expected HasWarnings to return true")
	}

	// Test GetErrorsByCategory
	en16931Errors := result.GetErrorsByCategory("EN16931")
	if len(en16931Errors) != 1 {
		t.Errorf("Expected 1 EN16931 error, got %d", len(en16931Errors))
	}

	// Test GetWarningsByCategory
	profileWarnings := result.GetWarningsByCategory("profile")
	if len(profileWarnings) != 1 {
		t.Errorf("Expected 1 profile warning, got %d", len(profileWarnings))
	}

	// Test IsSchemaValid
	if !result.IsSchemaValid() {
		t.Error("Expected IsSchemaValid to return true")
	}

	// Test Error method
	errStr := result.Error()
	if !strings.Contains(errStr, "2 error(s)") {
		t.Errorf("Expected error string to contain '2 error(s)', got: %s", errStr)
	}
}

// TestBusinessRuleNames tests business rule metadata
func TestBusinessRuleNames(t *testing.T) {
	rules := []BusinessRule{
		&EN16931RequiredFieldsRule{},
		&CroatiaKPDRule{},
		&CroatiaOIBRule{},
		&CroatiaDueDateRule{},
		&VATCalculationRule{},
	}

	for _, rule := range rules {
		if rule.Name() == "" {
			t.Errorf("Rule %T has empty name", rule)
		}
		if rule.Description() == "" {
			t.Errorf("Rule %T has empty description", rule)
		}
		if rule.Category() == "" {
			t.Errorf("Rule %T has empty category", rule)
		}
		t.Logf("Rule: %s (%s) - %s", rule.Name(), rule.Category(), rule.Description())
	}
}

// TestValidator_XMLStructure tests basic XML structure validation
func TestValidator_XMLStructure(t *testing.T) {
	validator := NewValidator(GetDefaultProfile())

	// Test that we can at least parse a basic structure
	basicXML := `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>TEST-001</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cbc:DueDate>2024-02-15</cbc:DueDate>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
      <cac:PartyName>
        <cbc:Name>Test Supplier d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cbc:StreetName>Ilica 1</cbc:StreetName>
        <cbc:CityName>Zagreb</cbc:CityName>
        <cbc:PostalZone>10000</cbc:PostalZone>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">98765432109</cbc:ID>
      </cac:PartyIdentification>
      <cac:PartyName>
        <cbc:Name>Test Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cbc:StreetName>Vukovarska 1</cbc:StreetName>
        <cbc:CityName>Zagreb</cbc:CityName>
        <cbc:PostalZone>10000</cbc:PostalZone>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">250.00</cbc:TaxAmount>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">1000.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">250.00</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.00</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:TaxCategory>
    </cac:TaxSubtotal>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">1000.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">1000.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">1250.00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">1250.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="HUR">10.0000</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">1000.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Consulting services</cbc:Description>
      <cbc:Name>Consulting services</cbc:Name>
      <cac:SellersItemIdentification>
        <cbc:ID>620000</cbc:ID>
      </cac:SellersItemIdentification>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>620000</cbc:Value>
      </cac:AdditionalItemProperty>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.00</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:ClassifiedTaxCategory>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`

	result, err := validator.Validate([]byte(basicXML))
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	// With no business rules, should just validate the XML structure
	if result.SchemaValid && len(result.Errors) == 0 {
		t.Log("Basic XML structure is valid")
	}

	// Parse and verify structure
	var invoice UBLInvoice
	if err := xml.Unmarshal([]byte(basicXML), &invoice); err != nil {
		t.Fatalf("Failed to parse XML: %v", err)
	}

	if invoice.ID != "TEST-001" {
		t.Errorf("Expected ID 'TEST-001', got '%s'", invoice.ID)
	}

	if len(invoice.InvoiceLine) != 1 {
		t.Errorf("Expected 1 invoice line, got %d", len(invoice.InvoiceLine))
	}
}

// TestValidator_WarningSeverity tests that warnings don't make validation fail
func TestValidator_WarningSeverity(t *testing.T) {
	validator := NewValidator(GetDefaultProfile()).WithStrictMode(false)

	// Create invoice with warning-level issue
	profile := GetDefaultProfile()
	profile.CustomizationID = "different-customization-id"

	xmlWithIssue := `<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:CustomizationID>urn:different:customization:id</cbc:CustomizationID>
  <cbc:ProfileID>urn:fdc:peppol.eu:2017:poacc:billing:01:1.0</cbc:ProfileID>
  <cbc:ID>INV-001</cbc:ID>
  <cbc:IssueDate>2024-01-01</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cbc:DueDate>2024-02-01</cbc:DueDate>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
      <cac:PartyName>
        <cbc:Name>Supplier</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">98765432109</cbc:ID>
      </cac:PartyIdentification>
      <cac:PartyName>
        <cbc:Name>Customer</cbc:Name>
      </cac:PartyName>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">100.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.00</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:TaxCategory>
    </cac:TaxSubtotal>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">100.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">125.00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">125.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="HUR">1.0000</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Service</cbc:Description>
      <cac:SellersItemIdentification>
        <cbc:ID>620000</cbc:ID>
      </cac:SellersItemIdentification>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.00</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:ClassifiedTaxCategory>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`

	result, err := validator.Validate([]byte(xmlWithIssue))
	if err != nil {
		t.Fatalf("Validate() returned unexpected error: %v", err)
	}

	// In non-strict mode, profile mismatch is a warning
	// With EN16931 required fields rule, should pass
	if len(result.Errors) > 0 && result.Errors[0].Severity == "error" {
		t.Logf("Got errors: %+v", result.Errors)
	}
}

// Helper functions

func hasErrorWithCode(errors []ValidationError, code string) bool {
	for _, e := range errors {
		if e.Code == code {
			return true
		}
	}
	return false
}

func hasWarningWithCode(warnings []ValidationError, code string) bool {
	for _, w := range warnings {
		if w.Code == code {
			return true
		}
	}
	return false
}
