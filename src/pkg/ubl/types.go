package ubl

import (
	"encoding/xml"
	"strings"
)

// UBLInvoice represents the root element of a UBL 2.1 Invoice
type UBLInvoice struct {
	XMLName xml.Name `xml:"Invoice"`
	XMLNS string `xml:"xmlns,attr"`
	CustomizationID string `xml:"CustomizationID"`
	ProfileID string `xml:"ProfileID"`
	ID string `xml:"ID"`
	IssueDate string `xml:"IssueDate"`
	DueDate string `xml:"DueDate,omitempty"`
	InvoiceTypeCode string `xml:"InvoiceTypeCode"`
	Note []string `xml:"Note,omitempty"`
	DocumentCurrencyCode string `xml:"DocumentCurrencyCode"`
	BuyerReference string `xml:"BuyerReference,omitempty"`
	AccountingSupplierParty *AccountingSupplierParty `xml:"AccountingSupplierParty"`
	AccountingCustomerParty *AccountingCustomerParty `xml:"AccountingCustomerParty"`
	PaymentMeans []PaymentMeans `xml:"PaymentMeans,omitempty"`
	PaymentTerms []PaymentTerms `xml:"PaymentTerms,omitempty"`
	TaxTotal []TaxTotal `xml:"TaxTotal"`
	LegalMonetaryTotal LegalMonetaryTotal `xml:"LegalMonetaryTotal"`
	InvoiceLine []InvoiceLine `xml:"InvoiceLine"`
	AllowanceCharge []AllowanceCharge `xml:"AllowanceCharge,omitempty"`
}

// AccountingSupplierParty represents the supplier/seller party
type AccountingSupplierParty struct {
	Party Party `xml:"Party"`
}

// AccountingCustomerParty represents the customer/buyer party
type AccountingCustomerParty struct {
	Party Party `xml:"Party"`
}

// Party represents a company or individual involved in the transaction
type Party struct {
	PartyIdentification []PartyIdentification `xml:"PartyIdentification,omitempty"`
	PartyName []PartyName `xml:"PartyName"`
	PostalAddress Address `xml:"PostalAddress"`
	PartyTaxScheme []PartyTaxScheme `xml:"PartyTaxScheme,omitempty"`
	PartyLegalEntity []PartyLegalEntity `xml:"PartyLegalEntity"`
	Contact []Contact `xml:"Contact,omitempty"`
}

// PartyIdentification identifies a party using a specific scheme (e.g., OIB with ISO6523)
type PartyIdentification struct {
	ID ID `xml:"ID"`
}

// PartyName is the name of the party
type PartyName struct {
	Name string `xml:"Name"`
}

// Address represents a postal address
type Address struct {
	AddressLine []AddressLine `xml:"AddressLine,omitempty"`
	StreetName string `xml:"StreetName,omitempty"`
	CityName string `xml:"CityName,omitempty"`
	PostalZone string `xml:"PostalZone,omitempty"`
	CountrySubEntity string `xml:"CountrySubEntity,omitempty"`
	Country Country `xml:"Country"`
}

// AddressLine is an additional address line
type AddressLine struct {
	Line string `xml:"Line"`
}

// Country represents a country
type Country struct {
	IdentificationCode string `xml:"IdentificationCode"`
}

// PartyTaxScheme represents tax information (e.g., VAT)
type PartyTaxScheme struct {
	CompanyID string `xml:"CompanyID,omitempty"`
	TaxScheme TaxScheme `xml:"TaxScheme"`
}

// TaxScheme defines the type of tax
type TaxScheme struct {
	ID ID `xml:"ID"`
}

// PartyLegalEntity represents the legal entity information
type PartyLegalEntity struct {
	RegistrationName string `xml:"RegistrationName"`
	CompanyID string `xml:"CompanyID,omitempty"`
}

// Contact represents contact information
type Contact struct {
	Telephone string `xml:"Telephone,omitempty"`
	ElectronicMail string `xml:"ElectronicMail,omitempty"`
	Name string `xml:"Name,omitempty"`
}

// PaymentMeans represents payment instructions
type PaymentMeans struct {
	Code string `xml:"PaymentMeansCode,omitempty"`
	PaymentMeansCode string `xml:"PaymentMeansCode,omitempty"`
	PaymentID string `xml:"PaymentID,omitempty"`
	PayeeFinancialAccount *PayeeFinancialAccount `xml:"PayeeFinancialAccount,omitempty"`
	PaymentMandate *PaymentMandate `xml:"PaymentMandate,omitempty"`
}

// PayeeFinancialAccount represents a bank account
type PayeeFinancialAccount struct {
	ID ID `xml:"ID"`
	Name string `xml:"Name,omitempty"`
	FinancialInstitutionBranch *FinancialInstitutionBranch `xml:"FinancialInstitutionBranch,omitempty"`
}

// FinancialInstitutionBranch represents a bank branch
type FinancialInstitutionBranch struct {
	ID ID `xml:"ID"`
}

// PaymentMandate represents a payment mandate (e.g., virtual account)
type PaymentMandate struct {
	ID ID `xml:"ID"`
}

// PaymentTerms represents payment terms
type PaymentTerms struct {
	Note string `xml:"Note,omitempty"`
}

// TaxTotal represents tax totals
type TaxTotal struct {
	TaxAmount string `xml:"TaxAmount"`
	TaxSubtotal []TaxSubtotal `xml:"TaxSubtotal"`
}

// TaxSubtotal represents a tax subtotal by category/rate
type TaxSubtotal struct {
	TaxableAmount string `xml:"TaxableAmount"`
	TaxAmount string `xml:"TaxAmount"`
	TaxCategory TaxCategory `xml:"TaxCategory"`
}

// TaxCategory represents a tax category (VAT)
type TaxCategory struct {
	ID ID `xml:"ID"`
	Percent string `xml:"Percent,omitempty"`
	TaxExemptionReason string `xml:"TaxExemptionReason,omitempty"`
	TaxScheme TaxScheme `xml:"TaxScheme"`
}

// LegalMonetaryTotal represents the invoice totals
type LegalMonetaryTotal struct {
	LineExtensionAmount string `xml:"LineExtensionAmount"`
	TaxExclusiveAmount string `xml:"TaxExclusiveAmount"`
	TaxInclusiveAmount string `xml:"TaxInclusiveAmount"`
	AllowanceTotalAmount string `xml:"AllowanceTotalAmount,omitempty"`
	ChargeTotalAmount string `xml:"ChargeTotalAmount,omitempty"`
	PayableAmount string `xml:"PayableAmount"`
}

// InvoiceLine represents a line item on the invoice
type InvoiceLine struct {
	ID string `xml:"ID"`
	InvoicedQuantity Quantity `xml:"InvoicedQuantity"`
	LineExtensionAmount string `xml:"LineExtensionAmount"`
	Item Item `xml:"Item"`
	Price Price `xml:"Price"`
	AllowanceCharge []AllowanceCharge `xml:"AllowanceCharge,omitempty"`
	InvoicePeriod *InvoicePeriod `xml:"InvoicePeriod,omitempty"`
	ItemPriceExtension *ItemPriceExtension `xml:"ItemPriceExtension,omitempty"`
}

// Quantity represents a quantity with unit code
type Quantity struct {
	UnitCode string `xml:"unitCode,attr"`
	Value string `xml:",chardata"`
}

// Item represents a product or service
type Item struct {
	Description []string `xml:"Description,omitempty"`
	Name string `xml:"Name,omitempty"`
	BuyersItemIdentification *ItemIdentification `xml:"BuyersItemIdentification,omitempty"`
	SellersItemIdentification *ItemIdentification `xml:"SellersItemIdentification,omitempty"`
	ClassifiedTaxCategory []TaxCategory `xml:"ClassifiedTaxCategory"`
	AdditionalItemProperty []AdditionalItemProperty `xml:"AdditionalItemProperty,omitempty"`
}

// ItemIdentification identifies an item
type ItemIdentification struct {
	ID ID `xml:"ID"`
}

// AdditionalItemProperty represents additional item properties (e.g., KPD code)
type AdditionalItemProperty struct {
	Name string `xml:"Name"`
	Value string `xml:"Value"`
}

// Price represents pricing information
type Price struct {
	PriceAmount PriceAmount `xml:"PriceAmount"`
	AllowanceCharge []AllowanceCharge `xml:"AllowanceCharge,omitempty"`
}

// PriceAmount represents a price amount
type PriceAmount struct {
	Value string `xml:",chardata"`
	CurrencyID string `xml:"currencyID,attr,omitempty"`
}

// ItemPriceExtension represents price extensions
type ItemPriceExtension struct {
	TotalAmount string `xml:"TotalAmount,omitempty"`
}

// InvoicePeriod represents a time period
type InvoicePeriod struct {
	StartDate string `xml:"StartDate"`
	EndDate string `xml:"EndDate"`
}

// AllowanceCharge represents a discount or charge
type AllowanceCharge struct {
	ChargeIndicator string `xml:"ChargeIndicator"`
	AllowanceChargeReasonCode string `xml:"AllowanceChargeReasonCode,omitempty"`
	AllowanceChargeReason string `xml:"AllowanceChargeReason,omitempty"`
	MultiplierFactorNumeric string `xml:"MultiplierFactorNumeric,omitempty"`
	BaseAmount string `xml:"BaseAmount,omitempty"`
	Amount string `xml:"Amount"`
	TaxCategory *TaxCategory `xml:"TaxCategory,omitempty"`
}

// ID represents an identifier with an optional scheme
type ID struct {
	Value string `xml:",chardata"`
	SchemeID string `xml:"schemeID,attr,omitempty"`
}

// UBLNamespace constructs the xmlns attribute from namespaces
func UBLNamespace(ns Namespaces) string {
	parts := []string{
		ns.UBL,
		ns.CAC + " " + ns.CAC,
		ns.CBC + " " + ns.CBC,
	}

	for prefix, uri := range ns.Additional {
		parts = append(parts, prefix+" "+uri)
	}

	return strings.Join(parts, " ")
}
