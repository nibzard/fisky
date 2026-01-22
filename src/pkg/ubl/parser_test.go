package ubl

import (
	"testing"
	"time"

	"fisky/src/internal/models"
)

// TestParser_ParseValidInvoice tests parsing a valid UBL Invoice.
func TestParser_ParseValidInvoice(t *testing.T) {
	parser := NewParser()

	ublXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-2024-001</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:DueDate>2024-02-15</cbc:DueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cbc:BuyerReference>PO-12345</cbc:BuyerReference>
  <cac:AccountingSupplierParty>
    <cac:Party>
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
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
      <cac:PartyTaxScheme>
        <cbc:CompanyID>HR99999999999</cbc:CompanyID>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:PartyTaxScheme>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Test Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cbc:StreetName>Vlaška 1</cbc:StreetName>
        <cbc:CityName>Zagreb</cbc:CityName>
        <cbc:PostalZone>10000</cbc:PostalZone>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
      <cac:Contact>
        <cbc:ElectronicMail>customer@example.com</cbc:ElectronicMail>
        <cbc:Telephone>+38511234567</cbc:Telephone>
      </cac:Contact>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:PaymentMeans>
    <cbc:PaymentMeansCode>30</cbc:PaymentMeansCode>
    <cbc:PaymentID>REF-001</cbc:PaymentID>
    <cac:PayeeFinancialAccount>
      <cbc:ID>HR1723400009111111111</cbc:ID>
      <cbc:Name>Bank name</cbc:Name>
    </cac:PayeeFinancialAccount>
  </cac:PaymentMeans>
  <cac:PaymentTerms>
    <cbc:Note>Payment due within 30 days</cbc:Note>
  </cac:PaymentTerms>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">100.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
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
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Consulting services</cbc:Description>
      <cbc:Name>Consulting</cbc:Name>
      <cac:ClassifiedTaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
        <cac:TaxScheme>
          <cbc:ID>VAT</cbc:ID>
        </cac:TaxScheme>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>692000</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`)

	result, err := parser.ParseInvoice(ublXML)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify result structure
	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	if result.DocumentType != "Invoice" {
		t.Errorf("Expected DocumentType=Invoice, got: %s", result.DocumentType)
	}

	if len(result.OriginalXML) == 0 {
		t.Error("Expected OriginalXML to be preserved")
	}

	// Verify invoice basic fields
	inv := result.Invoice
	if inv.InvoiceNumber != "INV-2024-001" {
		t.Errorf("Expected InvoiceNumber=INV-2024-001, got: %s", inv.InvoiceNumber)
	}

	if inv.Type != models.InvoiceTypeStandard {
		t.Errorf("Expected Type=standard, got: %s", inv.Type)
	}

	if inv.Currency != "EUR" {
		t.Errorf("Expected Currency=EUR, got: %s", inv.Currency)
	}

	if inv.Direction != models.InvoiceDirectionInbound {
		t.Errorf("Expected Direction=inbound, got: %s", inv.Direction)
	}

	// Verify dates
	expectedIssueDate := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	if !inv.IssueDate.Equal(expectedIssueDate) {
		t.Errorf("Expected IssueDate=%v, got: %v", expectedIssueDate, inv.IssueDate)
	}

	if inv.DueDate == nil {
		t.Error("Expected DueDate to be set")
	} else {
		expectedDueDate := time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC)
		if !inv.DueDate.Equal(expectedDueDate) {
			t.Errorf("Expected DueDate=%v, got: %v", expectedDueDate, *inv.DueDate)
		}
	}

	// Verify supplier
	if inv.Supplier.Name != "Test Supplier d.o.o." {
		t.Errorf("Expected Supplier.Name=Test Supplier d.o.o., got: %s", inv.Supplier.Name)
	}

	if inv.Supplier.OIB != "99999999999" {
		t.Errorf("Expected Supplier.OIB=99999999999, got: %s", inv.Supplier.OIB)
	}

	if inv.Supplier.Address.City != "Zagreb" {
		t.Errorf("Expected Supplier.Address.City=Zagreb, got: %s", inv.Supplier.Address.City)
	}

	if inv.Supplier.VATNumber != "HR99999999999" {
		t.Errorf("Expected Supplier.VATNumber=HR99999999999, got: %s", inv.Supplier.VATNumber)
	}

	// Verify customer
	if inv.Customer.Name != "Test Customer d.o.o." {
		t.Errorf("Expected Customer.Name=Test Customer d.o.o., got: %s", inv.Customer.Name)
	}

	if inv.Customer.OIB != "12345678901" {
		t.Errorf("Expected Customer.OIB=12345678901, got: %s", inv.Customer.OIB)
	}

	if inv.Customer.Contact.Email != "customer@example.com" {
		t.Errorf("Expected Customer.Contact.Email=customer@example.com, got: %s", inv.Customer.Contact.Email)
	}

	// Verify payment
	if inv.PaymentTerms.Means != "30" {
		t.Errorf("Expected Payment.Means=30, got: %s", inv.PaymentTerms.Means)
	}

	if inv.PaymentTerms.Reference != "REF-001" {
		t.Errorf("Expected Payment.Reference=REF-001, got: %s", inv.PaymentTerms.Reference)
	}

	if inv.PaymentTerms.BankAccount.IBAN != "HR1723400009111111111" {
		t.Errorf("Expected Payment.BankAccount.IBAN=HR1723400009111111111, got: %s", inv.PaymentTerms.BankAccount.IBAN)
	}

	if inv.PaymentTerms.Terms != "Payment due within 30 days" {
		t.Errorf("Expected Payment.Terms='Payment due within 30 days', got: %s", inv.PaymentTerms.Terms)
	}

	// Verify purchase order reference
	if inv.PurchaseOrderRef != "PO-12345" {
		t.Errorf("Expected PurchaseOrderRef=PO-12345, got: %s", inv.PurchaseOrderRef)
	}

	// Verify totals
	if inv.Totals.LineTotal != 100.00 {
		t.Errorf("Expected Totals.LineTotal=100.00, got: %.2f", inv.Totals.LineTotal)
	}

	if inv.Totals.NetAmount != 100.00 {
		t.Errorf("Expected Totals.NetAmount=100.00, got: %.2f", inv.Totals.NetAmount)
	}

	if inv.Totals.TaxTotal != 25.00 {
		t.Errorf("Expected Totals.TaxTotal=25.00, got: %.2f", inv.Totals.TaxTotal)
	}

	if inv.Totals.GrossAmount != 125.00 {
		t.Errorf("Expected Totals.GrossAmount=125.00, got: %.2f", inv.Totals.GrossAmount)
	}

	// Verify tax breakdown
	if len(inv.TaxBreakdown) != 1 {
		t.Fatalf("Expected 1 tax breakdown entry, got: %d", len(inv.TaxBreakdown))
	}

	if inv.TaxBreakdown[0].Category != models.VATCategoryStandard {
		t.Errorf("Expected TaxBreakdown[0].Category=S, got: %s", inv.TaxBreakdown[0].Category)
	}

	if inv.TaxBreakdown[0].Rate != 25.0 {
		t.Errorf("Expected TaxBreakdown[0].Rate=25.0, got: %.2f", inv.TaxBreakdown[0].Rate)
	}

	// Verify lines
	if len(inv.Lines) != 1 {
		t.Fatalf("Expected 1 line, got: %d", len(inv.Lines))
	}

	line := inv.Lines[0]
	if line.ID != 1 {
		t.Errorf("Expected Lines[0].ID=1, got: %d", line.ID)
	}

	if line.Description != "Consulting services" {
		t.Errorf("Expected Lines[0].Description=Consulting services, got: %s", line.Description)
	}

	if line.Quantity != 1 {
		t.Errorf("Expected Lines[0].Quantity=1, got: %.2f", line.Quantity)
	}

	if line.Unit != "EA" {
		t.Errorf("Expected Lines[0].Unit=EA, got: %s", line.Unit)
	}

	if line.UnitPrice != 100.00 {
		t.Errorf("Expected Lines[0].UnitPrice=100.00, got: %.2f", line.UnitPrice)
	}

	if line.NetAmount != 100.00 {
		t.Errorf("Expected Lines[0].NetAmount=100.00, got: %.2f", line.NetAmount)
	}

	if line.KPDCode != "692000" {
		t.Errorf("Expected Lines[0].KPDCode=692000, got: %s", line.KPDCode)
	}

	if line.VATCategory != models.VATCategoryStandard {
		t.Errorf("Expected Lines[0].VATCategory=S, got: %s", line.VATCategory)
	}

	if line.VATRate != 25.0 {
		t.Errorf("Expected Lines[0].VATRate=25.0, got: %.2f", line.VATRate)
	}
}

// TestParser_ParseInvoiceWithAllowancesCharges tests parsing invoices with allowances and charges.
func TestParser_ParseInvoiceWithAllowancesCharges(t *testing.T) {
	parser := NewParser()

	ublXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-2024-002</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Supplier d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:AllowanceCharge>
    <cbc:ChargeIndicator>false</cbc:ChargeIndicator>
    <cbc:AllowanceChargeReasonCode>95</cbc:AllowanceChargeReasonCode>
    <cbc:AllowanceChargeReason>Early payment discount</cbc:AllowanceChargeReason>
    <cbc:MultiplierFactorNumeric>5.0</cbc:MultiplierFactorNumeric>
    <cbc:BaseAmount currencyID="EUR">1000.00</cbc:BaseAmount>
    <cbc:Amount currencyID="EUR">50.00</cbc:Amount>
  </cac:AllowanceCharge>
  <cac:AllowanceCharge>
    <cbc:ChargeIndicator>true</cbc:ChargeIndicator>
    <cbc:AllowanceChargeReasonCode>AA</cbc:AllowanceChargeReasonCode>
    <cbc:AllowanceChargeReason>Shipping fee</cbc:AllowanceChargeReason>
    <cbc:Amount currencyID="EUR">15.00</cbc:Amount>
  </cac:AllowanceCharge>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">242.50</cbc:TaxAmount>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">1000.00</cbc:LineExtensionAmount>
    <cbc:AllowanceTotalAmount currencyID="EUR">50.00</cbc:AllowanceTotalAmount>
    <cbc:ChargeTotalAmount currencyID="EUR">15.00</cbc:ChargeTotalAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">965.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">1207.50</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">1207.50</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">1000.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Product</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">1000.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`)

	result, err := parser.ParseInvoice(ublXML)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	inv := result.Invoice

	// Verify allowances
	if len(inv.Allowances) != 1 {
		t.Fatalf("Expected 1 allowance, got: %d", len(inv.Allowances))
	}

	allowance := inv.Allowances[0]
	if !allowance.IsAllowance {
		t.Error("Expected allowance.IsAllowance=true")
	}

	if allowance.ReasonCode != "95" {
		t.Errorf("Expected allowance.ReasonCode=95, got: %s", allowance.ReasonCode)
	}

	if allowance.Reason != "Early payment discount" {
		t.Errorf("Expected allowance.Reason='Early payment discount', got: %s", allowance.Reason)
	}

	if allowance.Percentage != 5.0 {
		t.Errorf("Expected allowance.Percentage=5.0, got: %.2f", allowance.Percentage)
	}

	if allowance.Amount != 50.00 {
		t.Errorf("Expected allowance.Amount=50.00, got: %.2f", allowance.Amount)
	}

	// Verify charges
	if len(inv.Charges) != 1 {
		t.Fatalf("Expected 1 charge, got: %d", len(inv.Charges))
	}

	charge := inv.Charges[0]
	if charge.IsAllowance {
		t.Error("Expected charge.IsAllowance=false")
	}

	if charge.Reason != "Shipping fee" {
		t.Errorf("Expected charge.Reason='Shipping fee', got: %s", charge.Reason)
	}

	if charge.Amount != 15.00 {
		t.Errorf("Expected charge.Amount=15.00, got: %.2f", charge.Amount)
	}

	// Verify totals include allowances and charges
	if inv.Totals.AllowanceTotal != 50.00 {
		t.Errorf("Expected Totals.AllowanceTotal=50.00, got: %.2f", inv.Totals.AllowanceTotal)
	}

	if inv.Totals.ChargeTotal != 15.00 {
		t.Errorf("Expected Totals.ChargeTotal=15.00, got: %.2f", inv.Totals.ChargeTotal)
	}

	if inv.Totals.NetAmount != 965.00 {
		t.Errorf("Expected Totals.NetAmount=965.00, got: %.2f", inv.Totals.NetAmount)
	}
}

// TestParser_ParseInvoiceWithMultipleTaxRates tests parsing invoices with multiple tax rates.
func TestParser_ParseInvoiceWithMultipleTaxRates(t *testing.T) {
	parser := NewParser()

	ublXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-2024-003</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Supplier d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">47.50</cbc:TaxAmount>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">100.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
      </cac:TaxCategory>
    </cac:TaxSubtotal>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">100.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">5.00</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>5.0</cbc:Percent>
      </cac:TaxCategory>
    </cac:TaxSubtotal>
    <cac:TaxSubtotal>
      <cbc:TaxableAmount currencyID="EUR">50.00</cbc:TaxableAmount>
      <cbc:TaxAmount currencyID="EUR">17.50</cbc:TaxAmount>
      <cac:TaxCategory>
        <cbc:ID schemeID="UNCL5305">S</cbc:ID>
        <cbc:Percent>35.0</cbc:Percent>
      </cac:TaxCategory>
    </cac:TaxSubtotal>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">250.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">250.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">297.50</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">297.50</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Standard rate item</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
  <cac:InvoiceLine>
    <cbc:ID>2</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Reduced rate item</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>5.0</cbc:Percent>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
  <cac:InvoiceLine>
    <cbc:ID>3</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">50.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Special rate item</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>35.0</cbc:Percent>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">50.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`)

	result, err := parser.ParseInvoice(ublXML)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	inv := result.Invoice

	// Verify tax breakdown has 3 entries
	if len(inv.TaxBreakdown) != 3 {
		t.Fatalf("Expected 3 tax breakdown entries, got: %d", len(inv.TaxBreakdown))
	}

	// Verify each tax entry
	expectedTaxes := []struct {
		category models.VATCategory
		rate     float64
		taxable  float64
		tax      float64
	}{
		{models.VATCategoryStandard, 25.0, 100.00, 25.00},
		{models.VATCategoryStandard, 5.0, 100.00, 5.00},
		{models.VATCategoryStandard, 35.0, 50.00, 17.50},
	}

	for i, expected := range expectedTaxes {
		if i >= len(inv.TaxBreakdown) {
			t.Errorf("Missing tax breakdown entry %d", i)
			continue
		}

		actual := inv.TaxBreakdown[i]
		if actual.Category != expected.category {
			t.Errorf("TaxBreakdown[%d].Category: expected %s, got %s", i, expected.category, actual.Category)
		}
		if actual.Rate != expected.rate {
			t.Errorf("TaxBreakdown[%d].Rate: expected %.2f, got %.2f", i, expected.rate, actual.Rate)
		}
		if actual.TaxableAmount != expected.taxable {
			t.Errorf("TaxBreakdown[%d].TaxableAmount: expected %.2f, got %.2f", i, expected.taxable, actual.TaxableAmount)
		}
		if actual.TaxAmount != expected.tax {
			t.Errorf("TaxBreakdown[%d].TaxAmount: expected %.2f, got %.2f", i, expected.tax, actual.TaxAmount)
		}
	}

	// Verify total tax
	if inv.Totals.TaxTotal != 47.50 {
		t.Errorf("Expected Totals.TaxTotal=47.50, got: %.2f", inv.Totals.TaxTotal)
	}
}

// TestParser_ParseInvoiceWithEuropeanDecimalFormat tests parsing with European decimal format.
func TestParser_ParseInvoiceWithEuropeanDecimalFormat(t *testing.T) {
	parser := NewParser()

	// Use European decimal comma format
	ublXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-2024-004</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Supplier d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">25,00</cbc:TaxAmount>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">100,00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">100,00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">125,00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">125,00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100,00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Product</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25,00</cbc:Percent>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100,00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`)

	result, err := parser.ParseInvoice(ublXML)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	inv := result.Invoice

	// Verify amounts were parsed correctly (European comma to decimal)
	if inv.Totals.LineTotal != 100.00 {
		t.Errorf("Expected Totals.LineTotal=100.00, got: %.2f", inv.Totals.LineTotal)
	}

	if inv.Totals.TaxTotal != 25.00 {
		t.Errorf("Expected Totals.TaxTotal=25.00, got: %.2f", inv.Totals.TaxTotal)
	}

	if inv.Lines[0].VATRate != 25.0 {
		t.Errorf("Expected Lines[0].VATRate=25.0, got: %.2f", inv.Lines[0].VATRate)
	}
}

// TestParser_ParseCreditNote tests parsing a UBL CreditNote.
func TestParser_ParseCreditNote(t *testing.T) {
	parser := NewParser()

	ublXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<CreditNote xmlns="urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"
            xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
            xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>CN-2024-001</cbc:ID>
  <cbc:IssueDate>2024-01-20</cbc:IssueDate>
  <cbc:InvoiceTypeCode>381</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Supplier d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">100.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">125.00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">125.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:CreditNoteLine>
    <cbc:ID>1</cbc:ID>
    <cbc:CreditedQuantity unitCode="EA">1</cbc:CreditedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Refund for returned goods</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
      </cac:ClassifiedTaxCategory>
    </cac:Item>
  </cac:CreditNoteLine>
</CreditNote>`)

	result, err := parser.ParseCreditNote(ublXML)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result.DocumentType != "CreditNote" {
		t.Errorf("Expected DocumentType=CreditNote, got: %s", result.DocumentType)
	}

	inv := result.Invoice

	if inv.InvoiceNumber != "CN-2024-001" {
		t.Errorf("Expected InvoiceNumber=CN-2024-001, got: %s", inv.InvoiceNumber)
	}

	if inv.Type != models.InvoiceTypeCreditNote {
		t.Errorf("Expected Type=credit_note, got: %s", inv.Type)
	}

	if inv.Direction != models.InvoiceDirectionInbound {
		t.Errorf("Expected Direction=inbound, got: %s", inv.Direction)
	}
}

// TestParser_PreservesOriginalXML tests that the original XML is preserved.
func TestParser_PreservesOriginalXML(t *testing.T) {
	parser := NewParser()

	originalXML := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cac="urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
  <cbc:ID>INV-TEST-001</cbc:ID>
  <cbc:IssueDate>2024-01-15</cbc:IssueDate>
  <cbc:InvoiceTypeCode>380</cbc:InvoiceTypeCode>
  <cbc:DocumentCurrencyCode>EUR</cbc:DocumentCurrencyCode>
  <cac:AccountingSupplierParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Test d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">99999999999</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingSupplierParty>
  <cac:AccountingCustomerParty>
    <cac:Party>
      <cac:PartyName>
        <cbc:Name>Customer d.o.o.</cbc:Name>
      </cac:PartyName>
      <cac:PostalAddress>
        <cac:Country>
          <cbc:IdentificationCode>HR</cbc:IdentificationCode>
        </cac:Country>
      </cac:PostalAddress>
      <cac:PartyIdentification>
        <cbc:ID schemeID="9934">12345678901</cbc:ID>
      </cac:PartyIdentification>
    </cac:Party>
  </cac:AccountingCustomerParty>
  <cac:TaxTotal>
    <cbc:TaxAmount currencyID="EUR">25.00</cbc:TaxAmount>
  </cac:TaxTotal>
  <cac:LegalMonetaryTotal>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cbc:TaxExclusiveAmount currencyID="EUR">100.00</cbc:TaxExclusiveAmount>
    <cbc:TaxInclusiveAmount currencyID="EUR">125.00</cbc:TaxInclusiveAmount>
    <cbc:PayableAmount currencyID="EUR">125.00</cbc:PayableAmount>
  </cac:LegalMonetaryTotal>
  <cac:InvoiceLine>
    <cbc:ID>1</cbc:ID>
    <cbc:InvoicedQuantity unitCode="EA">1</cbc:InvoicedQuantity>
    <cbc:LineExtensionAmount currencyID="EUR">100.00</cbc:LineExtensionAmount>
    <cac:Item>
      <cbc:Description>Service</cbc:Description>
      <cac:ClassifiedTaxCategory>
        <cbc:ID>S</cbc:ID>
        <cbc:Percent>25.0</cbc:Percent>
      </cac:ClassifiedTaxCategory>
      <cac:AdditionalItemProperty>
        <cbc:Name>KPD</cbc:Name>
        <cbc:Value>123456</cbc:Value>
      </cac:AdditionalItemProperty>
    </cac:Item>
    <cac:Price>
      <cbc:PriceAmount currencyID="EUR">100.00</cbc:PriceAmount>
    </cac:Price>
  </cac:InvoiceLine>
</Invoice>`)

	result, err := parser.ParseInvoice(originalXML)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result.OriginalXML) != len(originalXML) {
		t.Errorf("OriginalXML length mismatch: expected %d, got %d", len(originalXML), len(result.OriginalXML))
	}

	if string(result.OriginalXML) != string(originalXML) {
		t.Error("OriginalXML content does not match input")
	}
}
