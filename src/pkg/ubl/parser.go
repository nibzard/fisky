package ubl

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fisky/src/internal/models"
)

// Parser handles parsing of UBL 2.1 documents into the canonical model.
// It supports parsing Invoice and CreditNote documents.
type Parser struct {
	strictMode bool // If true, returns errors for missing mandatory fields
}

// NewParser creates a new UBL parser.
func NewParser() *Parser {
	return &Parser{
		strictMode: false, // Default: be lenient for inbound data
	}
}

// NewStrictParser creates a parser that enforces all mandatory fields.
func NewStrictParser() *Parser {
	return &Parser{
		strictMode: true,
	}
}

// ParseResult contains the result of parsing UBL into the canonical model.
type ParseResult struct {
	// Invoice is the parsed canonical invoice
	Invoice *models.Invoice

	// Warnings contains non-fatal issues discovered during parsing
	Warnings []ParseWarning

	// OriginalXML is the original UBL XML (for reference)
	OriginalXML []byte

	// DocumentType is the type of UBL document parsed
	DocumentType string
}

// ParseWarning represents a non-fatal issue during parsing.
type ParseWarning struct {
	Code    string // e.g., "MISSING_FIELD", "INVALID_VALUE"
	Field   string // The affected field
	Message string // Human-readable description
}

// ParseInvoice parses UBL 2.1 Invoice XML into the canonical model.
// The original XML is preserved in the ParseResult.
func (p *Parser) ParseInvoice(ublXML []byte) (*ParseResult, error) {
	result := &ParseResult{
		OriginalXML: ublXML,
		DocumentType: "Invoice",
		Warnings: make([]ParseWarning, 0),
	}

	// Parse UBL structure
	var ublInvoice UBLInvoice
	if err := xml.Unmarshal(ublXML, &ublInvoice); err != nil {
		return nil, fmt.Errorf("failed to parse UBL Invoice XML: %w", err)
	}

	// Convert to canonical model
	result.Invoice = p.mapUBLToCanonical(&ublInvoice, result)

	return result, nil
}

// ParseCreditNote parses UBL 2.1 CreditNote XML into the canonical model.
func (p *Parser) ParseCreditNote(ublXML []byte) (*ParseResult, error) {
	result := &ParseResult{
		OriginalXML: ublXML,
		DocumentType: "CreditNote",
		Warnings: make([]ParseWarning, 0),
	}

	// Parse UBL structure
	var ublCreditNote UBLCreditNote
	if err := xml.Unmarshal(ublXML, &ublCreditNote); err != nil {
		return nil, fmt.Errorf("failed to parse UBL CreditNote XML: %w", err)
	}

	// Convert to canonical model
	result.Invoice = p.mapCreditNoteToCanonical(&ublCreditNote, result)

	return result, nil
}

// mapUBLToCanonical converts a UBL Invoice to the canonical Invoice model.
func (p *Parser) mapUBLToCanonical(ublInv *UBLInvoice, result *ParseResult) *models.Invoice {
	inv := &models.Invoice{
		Direction:            models.InvoiceDirectionInbound,
		InvoiceNumber:        ublInv.ID,
		Type:                 p.mapInvoiceType(ublInv.InvoiceTypeCode),
		Currency:             ublInv.DocumentCurrencyCode,
		StatusDelivery:       models.DeliveryStatusReceived,
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
		StatusReporting:      models.ReportingStatusNone,
		Lines:                make([]models.InvoiceLine, 0),
		TaxBreakdown:         make([]models.TaxBreakdown, 0),
		Allowances:           make([]models.AllowanceCharge, 0),
		Charges:              make([]models.AllowanceCharge, 0),
	}

	// Parse issue date
	if issueDate, err := parseUBLDate(ublInv.IssueDate); err != nil {
		if p.strictMode {
			result.Warnings = append(result.Warnings, ParseWarning{
				Code:    "INVALID_DATE",
				Field:   "IssueDate",
				Message: fmt.Sprintf("Invalid issue date '%s': %v", ublInv.IssueDate, err),
			})
		}
		inv.IssueDate = time.Now() // Fallback to current date
	} else {
		inv.IssueDate = issueDate
	}

	// Parse due date
	if ublInv.DueDate != "" {
		if dueDate, err := parseUBLDate(ublInv.DueDate); err == nil {
			inv.DueDate = &dueDate
		} else if p.strictMode {
			result.Warnings = append(result.Warnings, ParseWarning{
				Code:    "INVALID_DATE",
				Field:   "DueDate",
				Message: fmt.Sprintf("Invalid due date '%s': %v", ublInv.DueDate, err),
			})
		}
	}

	// Map supplier (sender/seller)
	if ublInv.AccountingSupplierParty != nil {
		inv.Supplier = p.mapParty(ublInv.AccountingSupplierParty.Party, result)
	}

	// Map customer (recipient/buyer)
	if ublInv.AccountingCustomerParty != nil {
		inv.Customer = p.mapParty(ublInv.AccountingCustomerParty.Party, result)
	}

	// Map payment means
	if len(ublInv.PaymentMeans) > 0 {
		p.mapPaymentMeans(ublInv.PaymentMeans[0], inv, result)
	}

	// Map payment terms
	if len(ublInv.PaymentTerms) > 0 && ublInv.PaymentTerms[0].Note != "" {
		inv.PaymentTerms.Terms = ublInv.PaymentTerms[0].Note
	}

	// Map buyer reference (purchase order)
	if ublInv.BuyerReference != "" {
		inv.PurchaseOrderRef = ublInv.BuyerReference
	}

	// Map totals
	p.mapTotals(ublInv.LegalMonetaryTotal, inv, result)

	// Map tax breakdown
	p.mapTaxBreakdown(ublInv.TaxTotal, inv, result)

	// Map invoice lines
	for i, ublLine := range ublInv.InvoiceLine {
		line := p.mapInvoiceLine(ublLine, i+1, result)
		inv.Lines = append(inv.Lines, line)
	}

	// Map document-level allowances and charges
	for _, ublAC := range ublInv.AllowanceCharge {
		ac := p.mapAllowanceCharge(ublAC, result)
		if ac.IsAllowance {
			inv.Allowances = append(inv.Allowances, ac)
		} else {
			inv.Charges = append(inv.Charges, ac)
		}
	}

	// Map notes
	if len(ublInv.Note) > 0 {
		inv.Note = strings.Join(ublInv.Note, "; ")
	}

	// Calculate totals to ensure consistency
	p.calculateInvoiceTotals(inv)

	return inv
}

// mapCreditNoteToCanonical converts a UBL CreditNote to the canonical model.
func (p *Parser) mapCreditNoteToCanonical(ublCN *UBLCreditNote, result *ParseResult) *models.Invoice {
	inv := &models.Invoice{
		Direction:            models.InvoiceDirectionInbound,
		InvoiceNumber:        ublCN.ID,
		Type:                 models.InvoiceTypeCreditNote,
		Currency:             ublCN.DocumentCurrencyCode,
		StatusDelivery:       models.DeliveryStatusReceived,
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
		StatusReporting:      models.ReportingStatusNone,
		Lines:                make([]models.InvoiceLine, 0),
		TaxBreakdown:         make([]models.TaxBreakdown, 0),
	}

	// Parse issue date
	if issueDate, err := parseUBLDate(ublCN.IssueDate); err == nil {
		inv.IssueDate = issueDate
	}

	// Map supplier
	if ublCN.AccountingSupplierParty != nil {
		inv.Supplier = p.mapParty(ublCN.AccountingSupplierParty.Party, result)
	}

	// Map customer
	if ublCN.AccountingCustomerParty != nil {
		inv.Customer = p.mapParty(ublCN.AccountingCustomerParty.Party, result)
	}

	// Map totals
	p.mapTotals(ublCN.LegalMonetaryTotal, inv, result)

	// Map tax breakdown
	p.mapTaxBreakdown(ublCN.TaxTotal, inv, result)

	// Map credit note lines
	for i, ublLine := range ublCN.CreditNoteLine {
		line := p.mapCreditNoteLine(ublLine, i+1, result)
		inv.Lines = append(inv.Lines, line)
	}

	// Map notes
	if len(ublCN.Note) > 0 {
		inv.Note = strings.Join(ublCN.Note, "; ")
	}

	// Calculate totals
	p.calculateInvoiceTotals(inv)

	return inv
}

// mapParty converts a UBL Party to the canonical Party model.
func (p *Parser) mapParty(ublParty Party, result *ParseResult) models.Party {
	party := models.Party{
		Name: getFirstPartyName(ublParty.PartyName),
	}

	// Extract OIB from party identification (ISO6523 format)
	for _, ident := range ublParty.PartyIdentification {
		if ident.ID.SchemeID == "9934" || strings.Contains(ident.ID.SchemeID, "OIB") {
			party.OIB = ident.ID.Value
		}
		if ident.ID.SchemeID == "0088" && party.GLN == "" {
			party.GLN = ident.ID.Value
		}
	}

	// Map address
	if ublParty.PostalAddress.Country.IdentificationCode != "" {
		party.Address.Country = ublParty.PostalAddress.Country.IdentificationCode
		party.Address.CountryCode = ublParty.PostalAddress.Country.IdentificationCode
	}
	if ublParty.PostalAddress.CityName != "" {
		party.Address.City = ublParty.PostalAddress.CityName
	}
	if ublParty.PostalAddress.PostalZone != "" {
		party.Address.PostalCode = ublParty.PostalAddress.PostalZone
	}
	if ublParty.PostalAddress.StreetName != "" {
		party.Address.Street = ublParty.PostalAddress.StreetName
	}
	if ublParty.PostalAddress.CountrySubEntity != "" {
		party.Address.Region = ublParty.PostalAddress.CountrySubEntity
	}
	if len(ublParty.PostalAddress.AddressLine) > 0 {
		party.Address.Street2 = ublParty.PostalAddress.AddressLine[0].Line
	}

	// Extract VAT number from tax scheme
	for _, taxScheme := range ublParty.PartyTaxScheme {
		if taxScheme.CompanyID != "" {
			party.VATNumber = taxScheme.CompanyID
		}
	}

	// Extract legal entity info
	for _, legalEntity := range ublParty.PartyLegalEntity {
		if legalEntity.RegistrationName != "" && party.Name == "" {
			party.Name = legalEntity.RegistrationName
		}
		if legalEntity.CompanyID != "" && party.OIB == "" {
			party.OIB = legalEntity.CompanyID
		}
	}

	// Map contact information
	if len(ublParty.Contact) > 0 {
		contact := ublParty.Contact[0]
		party.Contact.Email = contact.ElectronicMail
		party.Contact.Phone = contact.Telephone
		if contact.Name != "" {
			party.Contact.ContactName = contact.Name
		}
	}

	// Warn if OIB is missing
	if party.OIB == "" && p.strictMode {
		result.Warnings = append(result.Warnings, ParseWarning{
			Code:    "MISSING_OIB",
			Field:   "Party.OIB",
			Message: fmt.Sprintf("Party '%s' is missing OIB identifier", party.Name),
		})
	}

	return party
}

// mapPaymentMeans maps UBL PaymentMeans to the canonical Payment model.
func (p *Parser) mapPaymentMeans(ublPM PaymentMeans, inv *models.Invoice, result *ParseResult) {
	// Payment means code
	if ublPM.PaymentMeansCode != "" {
		inv.PaymentTerms.Means = ublPM.PaymentMeansCode
	} else if ublPM.Code != "" {
		inv.PaymentTerms.Means = ublPM.Code
	}

	// Payment reference
	if ublPM.PaymentID != "" {
		inv.PaymentTerms.Reference = ublPM.PaymentID
	}

	// Bank account
	if ublPM.PayeeFinancialAccount != nil {
		inv.PaymentTerms.BankAccount.IBAN = ublPM.PayeeFinancialAccount.ID.Value
		if ublPM.PayeeFinancialAccount.Name != "" {
			inv.PaymentTerms.BankAccount.BankName = ublPM.PayeeFinancialAccount.Name
		}
		if ublPM.PayeeFinancialAccount.FinancialInstitutionBranch != nil {
			inv.PaymentTerms.BankAccount.BIC = ublPM.PayeeFinancialAccount.FinancialInstitutionBranch.ID.Value
		}
	}

	// Virtual account (payment mandate - Croatian specific)
	if ublPM.PaymentMandate != nil {
		inv.PaymentTerms.VirtualAccount = ublPM.PaymentMandate.ID.Value
	}
}

// mapTotals maps UBL LegalMonetaryTotal to the canonical InvoiceTotals.
func (p *Parser) mapTotals(ublTotal LegalMonetaryTotal, inv *models.Invoice, result *ParseResult) {
	if lineTotal, err := parseUBLAmount(ublTotal.LineExtensionAmount); err == nil {
		inv.Totals.LineTotal = lineTotal
	}
	if taxTotal, err := parseUBLAmount(ublTotal.TaxInclusiveAmount); err == nil {
		inv.Totals.GrossAmount = taxTotal
	}
	if taxExclusive, err := parseUBLAmount(ublTotal.TaxExclusiveAmount); err == nil {
		inv.Totals.NetAmount = taxExclusive
	}
	if allowanceTotal, err := parseUBLAmount(ublTotal.AllowanceTotalAmount); err == nil && allowanceTotal > 0 {
		inv.Totals.AllowanceTotal = allowanceTotal
	}
	if chargeTotal, err := parseUBLAmount(ublTotal.ChargeTotalAmount); err == nil && chargeTotal > 0 {
		inv.Totals.ChargeTotal = chargeTotal
	}
	if payableAmount, err := parseUBLAmount(ublTotal.PayableAmount); err == nil {
		inv.Totals.DueAmount = payableAmount
	}
}

// mapTaxBreakdown maps UBL TaxTotal to the canonical TaxBreakdown.
func (p *Parser) mapTaxBreakdown(ublTaxTotals []TaxTotal, inv *models.Invoice, result *ParseResult) {
	for _, ublTaxTotal := range ublTaxTotals {
		for _, subtotal := range ublTaxTotal.TaxSubtotal {
			taxableAmount, _ := parseUBLAmount(subtotal.TaxableAmount)
			taxAmount, _ := parseUBLAmount(subtotal.TaxAmount)

			vatCategory := models.VATCategoryStandard
			if subtotal.TaxCategory.ID.Value != "" {
				vatCategory = models.VATCategory(subtotal.TaxCategory.ID.Value)
			}

			vatRate := 0.0
			if subtotal.TaxCategory.Percent != "" {
				if rate, err := parseUBLAmount(subtotal.TaxCategory.Percent); err == nil {
					vatRate = rate
				}
			}

			inv.TaxBreakdown = append(inv.TaxBreakdown, models.TaxBreakdown{
				Category:      vatCategory,
				Rate:          vatRate,
				TaxableAmount: taxableAmount,
				TaxAmount:     taxAmount,
			})
		}
	}
}

// mapInvoiceLine maps a UBL InvoiceLine to the canonical InvoiceLine.
func (p *Parser) mapInvoiceLine(ublLine InvoiceLine, lineID int, result *ParseResult) models.InvoiceLine {
	line := models.InvoiceLine{
		ID:          lineID,
		Description: getFirstDescription(ublLine.Item.Description),
		Quantity:    parseUBLQuantity(ublLine.InvoicedQuantity.Value),
		Unit:        ublLine.InvoicedQuantity.UnitCode,
		Allowances:  make([]models.AllowanceCharge, 0),
		Charges:     make([]models.AllowanceCharge, 0),
	}

	// Use name as description fallback
	if line.Description == "" && ublLine.Item.Name != "" {
		line.Description = ublLine.Item.Name
	}

	// Parse unit price
	if unitPrice, err := parseUBLAmount(ublLine.Price.PriceAmount.Value); err == nil {
		line.UnitPrice = unitPrice
	}

	// Parse net amount
	if netAmount, err := parseUBLAmount(ublLine.LineExtensionAmount); err == nil {
		line.NetAmount = netAmount
	}

	// Map VAT category and rate
	if len(ublLine.Item.ClassifiedTaxCategory) > 0 {
		taxCat := ublLine.Item.ClassifiedTaxCategory[0]
		line.VATCategory = models.VATCategory(taxCat.ID.Value)
		if taxCat.Percent != "" {
			if rate, err := parseUBLAmount(taxCat.Percent); err == nil {
				line.VATRate = rate
			}
		}
	}

	// Extract KPD code from AdditionalItemProperty
	for _, prop := range ublLine.Item.AdditionalItemProperty {
		if prop.Name == "KPD" || strings.Contains(strings.ToUpper(prop.Name), "KPD") {
			line.KPDCode = strings.TrimSpace(prop.Value)
		}
	}

	// Also try to get KPD from SellersItemIdentification (ISO 6523)
	if line.KPDCode == "" && ublLine.Item.SellersItemIdentification != nil {
		ident := ublLine.Item.SellersItemIdentification.ID.Value
		// KPD codes are 6 digits
		if len(ident) == 6 && isNumeric(ident) {
			line.KPDCode = ident
		}
	}

	// Map item identifiers
	if ublLine.Item.BuyersItemIdentification != nil {
		line.BuyerItemID = ublLine.Item.BuyersItemIdentification.ID.Value
	}
	if ublLine.Item.SellersItemIdentification != nil && line.KPDCode != ublLine.Item.SellersItemIdentification.ID.Value {
		line.SupplierItemID = ublLine.Item.SellersItemIdentification.ID.Value
	}

	// Map line-level allowances and charges
	for _, ublAC := range ublLine.AllowanceCharge {
		ac := p.mapAllowanceCharge(ublAC, result)
		if ac.IsAllowance {
			line.Allowances = append(line.Allowances, ac)
		} else {
			line.Charges = append(line.Charges, ac)
		}
	}

	// Map service period
	if ublLine.InvoicePeriod != nil {
		if startDate, err := parseUBLDate(ublLine.InvoicePeriod.StartDate); err == nil {
			if endDate, err2 := parseUBLDate(ublLine.InvoicePeriod.EndDate); err2 == nil {
				line.ServicePeriod = &models.DatePeriod{
					StartDate: startDate,
					EndDate:   endDate,
				}
			}
		}
	}

	return line
}

// mapCreditNoteLine maps a UBL CreditNoteLine to the canonical InvoiceLine.
func (p *Parser) mapCreditNoteLine(ublLine CreditNoteLine, lineID int, result *ParseResult) models.InvoiceLine {
	line := models.InvoiceLine{
		ID:          lineID,
		Description: getFirstDescription(ublLine.Item.Description),
		Quantity:    parseUBLQuantity(ublLine.CreditedQuantity.Value),
		Unit:        ublLine.CreditedQuantity.UnitCode,
	}

	// Use name as description fallback
	if line.Description == "" && ublLine.Item.Name != "" {
		line.Description = ublLine.Item.Name
	}

	// Parse amounts
	if allowedAmount, err := parseUBLAmount(ublLine.LineExtensionAmount); err == nil {
		line.NetAmount = allowedAmount
	}

	// Map VAT
	if len(ublLine.Item.ClassifiedTaxCategory) > 0 {
		taxCat := ublLine.Item.ClassifiedTaxCategory[0]
		line.VATCategory = models.VATCategory(taxCat.ID.Value)
		if taxCat.Percent != "" {
			if rate, err := parseUBLAmount(taxCat.Percent); err == nil {
				line.VATRate = rate
			}
		}
	}

	return line
}

// mapAllowanceCharge maps a UBL AllowanceCharge to the canonical model.
func (p *Parser) mapAllowanceCharge(ublAC AllowanceCharge, result *ParseResult) models.AllowanceCharge {
	ac := models.AllowanceCharge{
		IsAllowance: ublAC.ChargeIndicator == "false",
	}

	// Parse amount
	if amount, err := parseUBLAmount(ublAC.Amount); err == nil {
		ac.Amount = amount
	}

	// Parse reason
	if ublAC.AllowanceChargeReason != "" {
		ac.Reason = ublAC.AllowanceChargeReason
	}
	if ublAC.AllowanceChargeReasonCode != "" {
		ac.ReasonCode = ublAC.AllowanceChargeReasonCode
	}

	// Parse percentage
	if ublAC.MultiplierFactorNumeric != "" {
		if percentage, err := parseUBLAmount(ublAC.MultiplierFactorNumeric); err == nil {
			ac.Percentage = percentage
		}
	}

	// Parse base amount
	if ublAC.BaseAmount != "" {
		if baseAmount, err := parseUBLAmount(ublAC.BaseAmount); err == nil {
			ac.BaseAmount = baseAmount
		}
	}

	// Map VAT category for the allowance/charge
	if ublAC.TaxCategory != nil {
		ac.VATCategory = models.VATCategory(ublAC.TaxCategory.ID.Value)
		if ublAC.TaxCategory.Percent != "" {
			if rate, err := parseUBLAmount(ublAC.TaxCategory.Percent); err == nil {
				ac.VATRate = rate
			}
		}
	}

	return ac
}

// calculateInvoiceTotals calculates and updates invoice totals from lines and allowances/charges.
// This ensures the canonical model has consistent totals even if source data had discrepancies.
func (p *Parser) calculateInvoiceTotals(inv *models.Invoice) {
	// Calculate line total
	lineTotal := 0.0
	for _, line := range inv.Lines {
		lineTotal += line.NetAmount
	}
	inv.Totals.LineTotal = lineTotal

	// Calculate allowance total
	allowanceTotal := 0.0
	for _, ac := range inv.Allowances {
		allowanceTotal += ac.Amount
	}
	inv.Totals.AllowanceTotal = allowanceTotal

	// Calculate charge total
	chargeTotal := 0.0
	for _, ac := range inv.Charges {
		chargeTotal += ac.Amount
	}
	inv.Totals.ChargeTotal = chargeTotal

	// Calculate net amount
	inv.Totals.NetAmount = lineTotal - allowanceTotal + chargeTotal

	// Calculate tax total from breakdown
	taxTotal := 0.0
	for _, tax := range inv.TaxBreakdown {
		taxTotal += tax.TaxAmount
	}
	inv.Totals.TaxTotal = taxTotal

	// Calculate gross amount
	inv.Totals.GrossAmount = inv.Totals.NetAmount + taxTotal

	// Set due amount to gross amount if not already set
	if inv.Totals.DueAmount == 0 {
		inv.Totals.DueAmount = inv.Totals.GrossAmount
	}
}

// mapInvoiceType maps UBL InvoiceTypeCode to canonical InvoiceType.
func (p *Parser) mapInvoiceType(typeCode string) models.InvoiceType {
	switch typeCode {
	case "380":
		return models.InvoiceTypeStandard
	case "381":
		return models.InvoiceTypeCreditNote
	case "384":
		return models.InvoiceTypeDebitNote
	case "389":
		return models.InvoiceTypeSelfBilling
	case "325":
		return models.InvoiceTypeProforma
	default:
		if p.strictMode {
			// Unknown invoice type - default to standard
		}
		return models.InvoiceTypeStandard
	}
}

// ============================================================================
// UBL CreditNote types (minimal definition for parsing)
// ============================================================================

// UBLCreditNote represents a UBL 2.1 CreditNote
type UBLCreditNote struct {
	XMLName                xml.Name                `xml:"CreditNote"`
	ID                     string                  `xml:"ID"`
	IssueDate              string                  `xml:"IssueDate"`
	DueDate                string                  `xml:"DueDate,omitempty"`
	InvoiceTypeCode        string                  `xml:"InvoiceTypeCode,omitempty"`
	Note                   []string                `xml:"Note,omitempty"`
	DocumentCurrencyCode   string                  `xml:"DocumentCurrencyCode"`
	AccountingSupplierParty *AccountingSupplierParty `xml:"AccountingSupplierParty"`
	AccountingCustomerParty *AccountingCustomerParty `xml:"AccountingCustomerParty"`
	PaymentMeans           []PaymentMeans          `xml:"PaymentMeans,omitempty"`
	PaymentTerms           []PaymentTerms          `xml:"PaymentTerms,omitempty"`
	TaxTotal               []TaxTotal              `xml:"TaxTotal"`
	LegalMonetaryTotal     LegalMonetaryTotal      `xml:"LegalMonetaryTotal"`
	CreditNoteLine         []CreditNoteLine        `xml:"CreditNoteLine"`
	AllowanceCharge        []AllowanceCharge       `xml:"AllowanceCharge,omitempty"`
}

// CreditNoteLine represents a line in a credit note
type CreditNoteLine struct {
	ID                  string                `xml:"ID"`
	CreditedQuantity    Quantity              `xml:"CreditedQuantity"`
	LineExtensionAmount string                `xml:"LineExtensionAmount"`
	Item                Item                  `xml:"Item"`
	Price               Price                 `xml:"Price,omitempty"`
	AllowanceCharge     []AllowanceCharge     `xml:"AllowanceCharge,omitempty"`
	InvoicePeriod       *InvoicePeriod        `xml:"InvoicePeriod,omitempty"`
}

// ============================================================================
// Helper functions
// ============================================================================

func getFirstPartyName(names []PartyName) string {
	if len(names) > 0 {
		return names[0].Name
	}
	return ""
}

func getFirstDescription(descs []string) string {
	if len(descs) > 0 {
		return descs[0]
	}
	return ""
}

func parseUBLDate(dateStr string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
		"02.01.2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

func parseUBLAmount(amountStr string) (float64, error) {
	amountStr = strings.TrimSpace(amountStr)
	amountStr = strings.ReplaceAll(amountStr, ",", ".") // Handle European decimal format

	var amount float64
	if _, err := fmt.Sscanf(amountStr, "%f", &amount); err != nil {
		return 0, fmt.Errorf("unable to parse amount: %s", amountStr)
	}
	return amount, nil
}

func parseUBLQuantity(quantityStr string) float64 {
	quantityStr = strings.TrimSpace(quantityStr)
	quantityStr = strings.ReplaceAll(quantityStr, ",", ".")

	var quantity float64
	if _, err := fmt.Sscanf(quantityStr, "%f", &quantity); err != nil {
		return 0
	}
	return quantity
}

func isNumeric(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}
