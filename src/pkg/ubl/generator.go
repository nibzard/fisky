package ubl

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fisky/src/internal/models"
)

// Generator generates UBL 2.1 Invoice XML from the canonical invoice model.
// It supports profile versioning for different countries and national extensions.
type Generator struct {
	profile *Profile
}

// NewGenerator creates a new UBL generator with the specified profile
func NewGenerator(profile *Profile) *Generator {
	if profile == nil {
		profile = GetDefaultProfile()
	}
	return &Generator{
		profile: profile,
	}
}

// NewGeneratorForEnvironment creates a generator for demo or production environment
func NewGeneratorForEnvironment(demo bool) (*Generator, error) {
	profile, err := defaultRegistry.GetForEnvironment(demo)
	if err != nil {
		return nil, err
	}
	return NewGenerator(profile), nil
}

// GenerateInvoice generates a UBL 2.1 Invoice XML from the canonical invoice model
func (g *Generator) GenerateInvoice(invoice *models.Invoice) ([]byte, error) {
	ublInvoice := g.mapToUBLInvoice(invoice)

	// Marshal to XML with proper indentation
	output, err := xml.MarshalIndent(ublInvoice, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal UBL invoice: %w", err)
	}

	// Add XML declaration
	output = append([]byte(xml.Header), output...)

	return output, nil
}

// mapToUBLInvoice converts the canonical invoice model to UBL structure
func (g *Generator) mapToUBLInvoice(inv *models.Invoice) *UBLInvoice {
	ubl := &UBLInvoice{
		XMLNS: UBLNamespace(g.profile.Namespaces),
		CustomizationID: g.profile.CustomizationID,
		ProfileID: g.profile.ProfileID,
		ID: inv.InvoiceNumber,
		IssueDate: formatDate(inv.IssueDate),
		InvoiceTypeCode: invoiceTypeCode(inv.Type),
		DocumentCurrencyCode: inv.Currency,
		BuyerReference: inv.PurchaseOrderRef,
	}

	// Invoice date (if different from issue date)
	if inv.InvoiceDate != nil {
		ubl.InvoiceTypeCode = invoiceTypeCode(inv.Type)
	}

	// Due date
	if inv.DueDate != nil {
		ubl.DueDate = formatDate(*inv.DueDate)
	}

	// Supplier (seller)
	ubl.AccountingSupplierParty = &AccountingSupplierParty{
		Party: g.mapParty(inv.Supplier, true),
	}

	// Customer (buyer)
	ubl.AccountingCustomerParty = &AccountingCustomerParty{
		Party: g.mapParty(inv.Customer, false),
	}

	// Payment means
	ubl.PaymentMeans = g.mapPaymentMeans(inv)

	// Payment terms
	if inv.PaymentTerms.Terms != "" {
		ubl.PaymentTerms = []PaymentTerms{
			{Note: inv.PaymentTerms.Terms},
		}
	}

	// Tax total
	ubl.TaxTotal = g.mapTaxTotal(inv)

	// Legal monetary total
	ubl.LegalMonetaryTotal = g.mapLegalMonetaryTotal(inv)

	// Invoice lines
	ubl.InvoiceLine = make([]InvoiceLine, 0, len(inv.Lines))
	for _, line := range inv.Lines {
		ubl.InvoiceLine = append(ubl.InvoiceLine, g.mapInvoiceLine(line))
	}

	// Allowances and charges (document level)
	for _, allowance := range inv.Allowances {
		ubl.AllowanceCharge = append(ubl.AllowanceCharge, g.mapAllowanceCharge(allowance))
	}
	for _, charge := range inv.Charges {
		ubl.AllowanceCharge = append(ubl.AllowanceCharge, g.mapAllowanceCharge(charge))
	}

	// Note
	if inv.Note != "" {
		ubl.Note = []string{inv.Note}
	}

	return ubl
}

// mapParty converts a Party to UBL Party structure
func (g *Generator) mapParty(party models.Party, isSupplier bool) Party {
	p := Party{
		PartyName: []PartyName{
			{Name: party.Name},
		},
		PostalAddress: g.mapAddress(party.Address),
	}

	// Party identification (OIB with ISO6523 identifier)
	if party.OIB != "" {
		p.PartyIdentification = []PartyIdentification{
			{
				ID: ID{
					Value: party.OIB,
					SchemeID: "9934", // ISO6523 code for OIB
				},
			},
		}
	}

	// Party legal entity
	p.PartyLegalEntity = []PartyLegalEntity{
		{
			RegistrationName: party.Name,
		},
	}

	// VAT number
	if party.VATNumber != "" {
		p.PartyTaxScheme = []PartyTaxScheme{
			{
				CompanyID: party.VATNumber,
				TaxScheme: TaxScheme{
					ID: ID{Value: "VAT"},
				},
			},
		}
	}

	// Contact information
	if party.Contact.Email != "" || party.Contact.Phone != "" {
		p.Contact = []Contact{
			{
				ElectronicMail: party.Contact.Email,
				Telephone: party.Contact.Phone,
				Name: party.Contact.ContactName,
			},
		}
	}

	return p
}

// mapAddress converts an Address to UBL Address structure
func (g *Generator) mapAddress(addr models.Address) Address {
	a := Address{
		Country: Country{
			IdentificationCode: addr.CountryCode,
		},
	}

	if addr.Street != "" {
		street := addr.Street
		if addr.StreetNo != "" {
			street += " " + addr.StreetNo
		}
		a.StreetName = street
	}

	if addr.City != "" {
		a.CityName = addr.City
	}

	if addr.PostalCode != "" {
		a.PostalZone = addr.PostalCode
	}

	if addr.Region != "" {
		a.CountrySubEntity = addr.Region
	}

	if addr.Street2 != "" {
		a.AddressLine = []AddressLine{
			{Line: addr.Street2},
		}
	}

	return a
}

// mapPaymentMeans converts Payment information to UBL PaymentMeans
func (g *Generator) mapPaymentMeans(inv *models.Invoice) []PaymentMeans {
	pm := PaymentMeans{
		PaymentMeansCode: paymentMeansCode(inv.PaymentTerms.Means),
	}

	if inv.PaymentTerms.Reference != "" {
		pm.PaymentID = inv.PaymentTerms.Reference
	}

	// Payment means channel (bank transfer)
	// PaymentMeansCode is already set above; no need to set again
	if inv.PaymentTerms.BankAccount.IBAN != "" || inv.PaymentTerms.BankAccount.AccountNumber != "" {
		// PaymentMeansCode already set from payment means
	}

	// Payee financial account (bank account)
	if inv.PaymentTerms.BankAccount.IBAN != "" {
		pm.PayeeFinancialAccount = &PayeeFinancialAccount{
			ID: ID{Value: inv.PaymentTerms.BankAccount.IBAN},
			Name: inv.PaymentTerms.BankAccount.BankName,
		}
	}

	if inv.PaymentTerms.BankAccount.BIC != "" {
		pm.PayeeFinancialAccount.FinancialInstitutionBranch = &FinancialInstitutionBranch{
			ID: ID{Value: inv.PaymentTerms.BankAccount.BIC},
		}
	}

	// Virtual account reference (Croatian specific)
	if inv.PaymentTerms.VirtualAccount != "" {
		pm.PaymentMandate = &PaymentMandate{
			ID: ID{Value: inv.PaymentTerms.VirtualAccount},
		}
	}

	return []PaymentMeans{pm}
}

// mapTaxTotal converts tax breakdown to UBL TaxTotal
func (g *Generator) mapTaxTotal(inv *models.Invoice) []TaxTotal {
	taxTotal := TaxTotal{
		TaxAmount: formatAmount(inv.Totals.TaxTotal),
	}

	// Tax subtotal by category and rate
	for _, tax := range inv.TaxBreakdown {
		subtotal := TaxSubtotal{
			TaxableAmount: formatAmount(tax.TaxableAmount),
			TaxAmount: formatAmount(tax.TaxAmount),
			TaxCategory: TaxCategory{
				ID: ID{Value: string(tax.Category)},
				Percent: formatPercent(tax.Rate),
				TaxScheme: TaxScheme{
					ID: ID{Value: "VAT"},
				},
			},
		}
		taxTotal.TaxSubtotal = append(taxTotal.TaxSubtotal, subtotal)
	}

	return []TaxTotal{taxTotal}
}

// mapLegalMonetaryTotal converts invoice totals to UBL LegalMonetaryTotal
func (g *Generator) mapLegalMonetaryTotal(inv *models.Invoice) LegalMonetaryTotal {
	return LegalMonetaryTotal{
		LineExtensionAmount: formatAmount(inv.Totals.LineTotal),
		TaxExclusiveAmount: formatAmount(inv.Totals.NetAmount),
		TaxInclusiveAmount: formatAmount(inv.Totals.GrossAmount),
		PayableAmount: formatAmount(inv.Totals.GrossAmount),
		AllowanceTotalAmount: formatAmountIfNonZero(inv.Totals.AllowanceTotal),
		ChargeTotalAmount: formatAmountIfNonZero(inv.Totals.ChargeTotal),
	}
}

// mapInvoiceLine converts an invoice line to UBL InvoiceLine
func (g *Generator) mapInvoiceLine(line models.InvoiceLine) InvoiceLine {
	ublLine := InvoiceLine{
		ID: strconv.Itoa(line.ID),
		InvoicedQuantity: Quantity{
			UnitCode: line.Unit,
			Value: formatQuantity(line.Quantity),
		},
		LineExtensionAmount: formatAmount(line.NetAmount),
		Item: Item{
			Description: []string{line.Description},
			Name: line.Description,
			ClassifiedTaxCategory: []TaxCategory{
				{
					ID: ID{Value: string(line.VATCategory)},
					Percent: formatPercent(line.VATRate),
					TaxScheme: TaxScheme{
						ID: ID{Value: "VAT"},
					},
				},
			},
		},
		Price: Price{
			PriceAmount: PriceAmount{
				Value: formatAmount(line.UnitPrice),
			},
		},
	}

	// KPD code (Croatian national requirement)
	// Using SellersItemIdentification for KPD code
	if line.KPDCode != "" {
		ublLine.Item.SellersItemIdentification = &ItemIdentification{
			ID: ID{Value: line.KPDCode},
		}
		// Also add as additional item property for explicit KPD mapping
		ublLine.Item.AdditionalItemProperty = []AdditionalItemProperty{
			{
				Name: "KPD",
				Value: line.KPDCode,
			},
		}
	}

	// Line item allowances and charges
	for _, allowance := range line.Allowances {
		ublLine.AllowanceCharge = append(ublLine.AllowanceCharge, g.mapAllowanceCharge(allowance))
	}
	for _, charge := range line.Charges {
		ublLine.AllowanceCharge = append(ublLine.AllowanceCharge, g.mapAllowanceCharge(charge))
	}

	// Service period
	if line.ServicePeriod != nil {
		ublLine.InvoicePeriod = &InvoicePeriod{
			StartDate: formatDate(line.ServicePeriod.StartDate),
			EndDate: formatDate(line.ServicePeriod.EndDate),
		}
	}

	// Buyer item ID
	if line.BuyerItemID != "" {
		ublLine.Item.BuyersItemIdentification = &ItemIdentification{
			ID: ID{Value: line.BuyerItemID},
		}
	}

	// Supplier item ID (may override KPD)
	if line.SupplierItemID != "" {
		if ublLine.Item.SellersItemIdentification != nil {
			// Keep KPD in SellersItemIdentification, add supplier ID elsewhere
		} else {
			ublLine.Item.SellersItemIdentification = &ItemIdentification{
				ID: ID{Value: line.SupplierItemID},
			}
		}
	}

	return ublLine
}

// mapAllowanceCharge converts an AllowanceCharge to UBL structure
func (g *Generator) mapAllowanceCharge(ac models.AllowanceCharge) AllowanceCharge {
	ublAC := AllowanceCharge{
		ChargeIndicator: "false",
		Amount: formatAmount(ac.Amount),
	}

	if !ac.IsAllowance {
		ublAC.ChargeIndicator = "true"
	}

	if ac.ReasonCode != "" {
		ublAC.AllowanceChargeReasonCode = ac.ReasonCode
	}

	if ac.Reason != "" {
		ublAC.AllowanceChargeReason = ac.Reason
	}

	if ac.Percentage > 0 {
		ublAC.MultiplierFactorNumeric = formatPercent(ac.Percentage)
	}

	if ac.BaseAmount > 0 {
		ublAC.BaseAmount = formatAmount(ac.BaseAmount)
	}

	return ublAC
}

// ============================================================================
// Helper functions
// ============================================================================

// formatDate formats a time.Time as XML date (YYYY-MM-DD)
func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// formatAmount formats a monetary amount with 2 decimal places
func formatAmount(amount float64) string {
	return fmt.Sprintf("%.2f", amount)
}

// formatAmountIfNonZero returns formatted amount or empty string if zero
func formatAmountIfNonZero(amount float64) string {
	if amount == 0 {
		return ""
	}
	return formatAmount(amount)
}

// formatQuantity formats a quantity with up to 4 decimal places
func formatQuantity(qty float64) string {
	return fmt.Sprintf("%.4f", qty)
}

// formatPercent formats a percentage with 2 decimal places
func formatPercent(pct float64) string {
	return fmt.Sprintf("%.2f", pct)
}

// invoiceTypeCode returns the UNCL 1001 code for invoice type
func invoiceTypeCode(t models.InvoiceType) string {
	switch t {
	case models.InvoiceTypeStandard:
		return "380"
	case models.InvoiceTypeCreditNote:
		return "381"
	case models.InvoiceTypeDebitNote:
		return "384"
	case models.InvoiceTypeSelfBilling:
		return "389"
	case models.InvoiceTypeProforma:
		return "325"
	default:
		return "380"
	}
}

// paymentMeansCode returns the UNCL 4461 code for payment means
func paymentMeansCode(means string) string {
	// Normalize input
	means = strings.ToLower(strings.TrimSpace(means))

	switch means {
	case "card", "credit card", "debit card":
		return "48"
	case "bank_transfer", "transfer", "wire":
		return "30"
	case "direct_debit", "dd":
		return "49"
	case "cash":
		return "31"
	case "check", "cheque":
		return "32"
	default:
		return "30" // Default to bank transfer
	}
}
