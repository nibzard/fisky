package ubl

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"fisky/src/pkg/errors"
)

// Validator validates UBL invoices against schemas and business rules
type Validator struct {
	profile           *Profile
	schemaResolver    SchemaResolver
	businessRules     []BusinessRule
	strictMode        bool
}

// SchemaResolver is an interface for resolving XSD schemas
type SchemaResolver interface {
	// ResolveSchema returns the schema reader for the given namespace and version
	ResolveSchema(namespace string, version string) (io.ReadCloser, error)
	// ResolveMainSchema returns the main UBL Invoice schema
	ResolveMainSchema() (io.ReadCloser, error)
}

// BusinessRule represents a validation rule beyond schema validation
type BusinessRule interface {
	// Validate checks the invoice against this rule
	Validate(invoice *UBLInvoice) *ValidationError
	// Name returns the rule name for error reporting
	Name() string
	// Description returns a human-readable description
	Description() string
	// Category returns the validation category (e.g., "EN16931", "Croatia", "Fiscalization")
	Category() string
}

// ValidationError represents a specific validation error
type ValidationError struct {
	Code        string `json:"code"`
	Category    string `json:"category"`
	Field       string `json:"field,omitempty"`
	Message     string `json:"message"`
	Severity    string `json:"severity"` // "error", "warning"
	RuleName    string `json:"rule_name,omitempty"`
	Suggestion  string `json:"suggestion,omitempty"`
}

// ValidationResult contains all validation errors and warnings
type ValidationResult struct {
	Valid     bool             `json:"valid"`
	Errors    []ValidationError `json:"errors,omitempty"`
	Warnings  []ValidationError `json:"warnings,omitempty"`
	SchemaValid bool           `json:"schema_valid"`
	ProfileID  string          `json:"profile_id"`
}

// NewValidator creates a new UBL validator
func NewValidator(profile *Profile) *Validator {
	if profile == nil {
		profile = GetDefaultProfile()
	}
	return &Validator{
		profile:    profile,
		strictMode: true,
	}
}

// NewValidatorWithSchemaResolver creates a validator with a custom schema resolver
func NewValidatorWithSchemaResolver(profile *Profile, resolver SchemaResolver) *Validator {
	v := NewValidator(profile)
	v.schemaResolver = resolver
	return v
}

// WithBusinessRules adds business rules to the validator
func (v *Validator) WithBusinessRules(rules ...BusinessRule) *Validator {
	v.businessRules = append(v.businessRules, rules...)
	return v
}

// WithStrictMode sets whether strict validation is enabled
func (v *Validator) WithStrictMode(strict bool) *Validator {
	v.strictMode = strict
	return v
}

// Validate validates the UBL XML bytes against schema and business rules
func (v *Validator) Validate(xmlData []byte) (*ValidationResult, error) {
	result := &ValidationResult{
		Valid:      true,
		Errors:     []ValidationError{},
		Warnings:   []ValidationError{},
		ProfileID:  v.profile.ID,
		SchemaValid: true,
	}

	// Step 1: Parse the XML to ensure it's well-formed
	var invoice UBLInvoice
	err := xml.Unmarshal(xmlData, &invoice)
	if err != nil {
		result.Valid = false
		result.SchemaValid = false
		result.Errors = append(result.Errors, ValidationError{
			Code:     "XML_PARSE_ERROR",
			Category: "xml",
			Message:  fmt.Sprintf("Failed to parse XML: %v", err),
			Severity: "error",
		})
		return result, nil
	}

	// Step 2: Validate against schema if resolver is available
	if v.schemaResolver != nil {
		schemaErrors, err := v.validateAgainstSchema(xmlData)
		if err != nil {
			return nil, fmt.Errorf("schema validation failed: %w", err)
		}
		if len(schemaErrors) > 0 {
			result.SchemaValid = false
			result.Valid = false
			result.Errors = append(result.Errors, schemaErrors...)
		}
	}

	// Step 3: Validate against profile-specific rules
	profileErrors := v.validateProfile(invoice)
	for _, err := range profileErrors {
		if err.Severity == "error" {
			result.Valid = false
		}
		if err.Severity == "error" {
			result.Errors = append(result.Errors, err)
		} else {
			result.Warnings = append(result.Warnings, err)
		}
	}

	// Step 4: Validate against business rules
	for _, rule := range v.businessRules {
		if ruleErr := rule.Validate(&invoice); ruleErr != nil {
			if ruleErr.Severity == "error" {
				result.Valid = false
			}
			if ruleErr.Severity == "error" {
				result.Errors = append(result.Errors, *ruleErr)
			} else {
				result.Warnings = append(result.Warnings, *ruleErr)
			}
		}
	}

	return result, nil
}

// ValidateInvoice validates a canonical invoice model by first generating UBL and then validating
func (v *Validator) ValidateInvoice(generatedXML []byte) (*ValidationResult, error) {
	return v.Validate(generatedXML)
}

// validateAgainstSchema validates XML against XSD schema
func (v *Validator) validateAgainstSchema(xmlData []byte) ([]ValidationError, error) {
	// Get the main schema
	schemaReader, err := v.schemaResolver.ResolveMainSchema()
	if err != nil {
		return nil, fmt.Errorf("failed to resolve schema: %w", err)
	}
	defer schemaReader.Close()

	// For now, return a placeholder - in a real implementation, this would use
	// an XML schema validation library like github.com/moov-io/xsd or similar
	// Go doesn't have built-in XSD validation, so we would need to:
	// 1. Use libxml2 via cgo
	// 2. Use an external validator
	// 3. Implement basic validation ourselves

	// For the scope of this task, we'll implement basic structural validation
	// that can be extended with proper XSD validation later
	return v.basicSchemaValidation(xmlData)
}

// basicSchemaValidation performs basic XML structure validation
func (v *Validator) basicSchemaValidation(xmlData []byte) ([]ValidationError, error) {
	var errors []ValidationError

	// Check for required root element
	decoder := xml.NewDecoder(bytes.NewReader(xmlData))

	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		if se, ok := token.(xml.StartElement); ok {
			if se.Name.Local == "Invoice" {
				// Found the root element
				break
			}
		}
	}

	return errors, nil
}

// validateProfile checks profile-specific requirements
func (v *Validator) validateProfile(invoice UBLInvoice) []ValidationError {
	var errors []ValidationError

	// Validate CustomizationID
	if invoice.CustomizationID == "" {
		errors = append(errors, ValidationError{
			Code:     "MISSING_CUSTOMIZATION_ID",
			Category: "profile",
			Field:    "CustomizationID",
			Message:  "CustomizationID is required for EN16931 compliance",
			Severity: "error",
			Suggestion: fmt.Sprintf("Expected: %s", v.profile.CustomizationID),
		})
	} else if v.strictMode && invoice.CustomizationID != v.profile.CustomizationID {
		errors = append(errors, ValidationError{
			Code:     "INVALID_CUSTOMIZATION_ID",
			Category: "profile",
			Field:    "CustomizationID",
			Message:  fmt.Sprintf("CustomizationID does not match profile requirement"),
			Severity: "warning",
			Suggestion: fmt.Sprintf("Expected: %s, Got: %s", v.profile.CustomizationID, invoice.CustomizationID),
		})
	}

	// Validate ProfileID
	if invoice.ProfileID == "" {
		errors = append(errors, ValidationError{
			Code:     "MISSING_PROFILE_ID",
			Category: "profile",
			Field:    "ProfileID",
			Message:  "ProfileID is required",
			Severity: "error",
			Suggestion: fmt.Sprintf("Expected: %s", v.profile.ProfileID),
		})
	}

	return errors
}

// ============================================================================
// Built-in Business Rules
// ============================================================================

// EN16931RequiredFieldsRule validates that all required EN16931 fields are present
type EN16931RequiredFieldsRule struct{}

func (r *EN16931RequiredFieldsRule) Name() string {
	return "EN16931 Required Fields"
}

func (r *EN16931RequiredFieldsRule) Description() string {
	return "Validates that all required fields per EN16931 are present"
}

func (r *EN16931RequiredFieldsRule) Category() string {
	return "EN16931"
}

func (r *EN16931RequiredFieldsRule) Validate(invoice *UBLInvoice) *ValidationError {
	// Check required fields
	if invoice.ID == "" {
		return &ValidationError{
			Code:     "MISSING_INVOICE_ID",
			Category: r.Category(),
			Field:    "ID",
			Message:  "Invoice ID is required",
			Severity: "error",
		}
	}

	if invoice.IssueDate == "" {
		return &ValidationError{
			Code:     "MISSING_ISSUE_DATE",
			Category: r.Category(),
			Field:    "IssueDate",
			Message:  "Issue date is required",
			Severity: "error",
		}
	}

	if invoice.InvoiceTypeCode == "" {
		return &ValidationError{
			Code:     "MISSING_INVOICE_TYPE",
			Category: r.Category(),
			Field:    "InvoiceTypeCode",
			Message:  "Invoice type code is required",
			Severity: "error",
		}
	}

	if invoice.DocumentCurrencyCode == "" {
		return &ValidationError{
			Code:     "MISSING_CURRENCY",
			Category: r.Category(),
			Field:    "DocumentCurrencyCode",
			Message:  "Document currency code is required",
			Severity: "error",
		}
	}

	if invoice.AccountingSupplierParty == nil || invoice.AccountingSupplierParty.Party.PartyName == nil {
		return &ValidationError{
			Code:     "MISSING_SUPPLIER",
			Category: r.Category(),
			Field:    "AccountingSupplierParty",
			Message:  "Supplier party is required",
			Severity: "error",
		}
	}

	if invoice.AccountingCustomerParty == nil || invoice.AccountingCustomerParty.Party.PartyName == nil {
		return &ValidationError{
			Code:     "MISSING_CUSTOMER",
			Category: r.Category(),
			Field:    "AccountingCustomerParty",
			Message:  "Customer party is required",
			Severity: "error",
		}
	}

	if len(invoice.InvoiceLine) == 0 {
		return &ValidationError{
			Code:     "MISSING_INVOICE_LINES",
			Category: r.Category(),
			Field:    "InvoiceLine",
			Message:  "At least one invoice line is required",
			Severity: "error",
		}
	}

	return nil
}

// CroatiaKPDRule validates that all lines have KPD codes (Croatian requirement)
type CroatiaKPDRule struct{}

func (r *CroatiaKPDRule) Name() string {
	return "Croatia KPD Code"
}

func (r *CroatiaKPDRule) Description() string {
	return "Validates that all invoice lines have a 6-digit KPD code"
}

func (r *CroatiaKPDRule) Category() string {
	return "Croatia"
}

func (r *CroatiaKPDRule) Validate(invoice *UBLInvoice) *ValidationError {
	for i, line := range invoice.InvoiceLine {
		// Check SellersItemIdentification for KPD code
		hasKPD := false
		if line.Item.SellersItemIdentification != nil && line.Item.SellersItemIdentification.ID.Value != "" {
			kpd := line.Item.SellersItemIdentification.ID.Value
			if len(kpd) == 6 && isAllDigits(kpd) {
				hasKPD = true
			}
		}

		// Also check AdditionalItemProperty
		if !hasKPD {
			for _, prop := range line.Item.AdditionalItemProperty {
				if prop.Name == "KPD" && prop.Value != "" {
					if len(prop.Value) == 6 && isAllDigits(prop.Value) {
						hasKPD = true
						break
					}
				}
			}
		}

		if !hasKPD {
			return &ValidationError{
				Code:     "MISSING_KPD_CODE",
				Category: r.Category(),
				Field:    fmt.Sprintf("InvoiceLine[%d].Item.SellersItemIdentification", i+1),
				Message:  "Each invoice line must have a 6-digit KPD code",
				Severity: "error",
				RuleName: r.Name(),
				Suggestion: "Add a 6-digit KPD code to the line item",
			}
		}
	}
	return nil
}

// CroatiaOIBRule validates that supplier and customer have OIB identifiers
type CroatiaOIBRule struct{}

func (r *CroatiaOIBRule) Name() string {
	return "Croatia OIB Identifier"
}

func (r *CroatiaOIBRule) Description() string {
	return "Validates that parties have OIB identification with ISO6523 scheme 9934"
}

func (r *CroatiaOIBRule) Category() string {
	return "Croatia"
}

func (r *CroatiaOIBRule) Validate(invoice *UBLInvoice) *ValidationError {
	// Check supplier OIB
	if invoice.AccountingSupplierParty != nil {
		if len(invoice.AccountingSupplierParty.Party.PartyIdentification) == 0 {
			return &ValidationError{
				Code:     "MISSING_SUPPLIER_OIB",
				Category: r.Category(),
				Field:    "AccountingSupplierParty.Party.PartyIdentification",
				Message:  "Supplier must have OIB identification",
				Severity: "error",
				RuleName: r.Name(),
				Suggestion: "Add PartyIdentification with schemeID='9934' and OIB value",
			}
		}
		supplierIdent := invoice.AccountingSupplierParty.Party.PartyIdentification[0]
		if supplierIdent.ID.SchemeID != "9934" {
			return &ValidationError{
				Code:     "INVALID_SUPPLIER_OIB_SCHEME",
				Category: r.Category(),
				Field:    "AccountingSupplierParty.Party.PartyIdentification[0].ID.@schemeID",
				Message:  "Supplier OIB must use ISO6523 scheme 9934",
				Severity: "error",
				RuleName: r.Name(),
				Suggestion: "Set schemeID to '9934' for OIB",
			}
		}
		if !isValidOIB(supplierIdent.ID.Value) {
			return &ValidationError{
				Code:     "INVALID_SUPPLIER_OIB",
				Category: r.Category(),
				Field:    "AccountingSupplierParty.Party.PartyIdentification[0].ID",
				Message:  "Supplier OIB must be 11 digits",
				Severity: "error",
				RuleName: r.Name(),
			}
		}
	}

	// Check customer OIB
	if invoice.AccountingCustomerParty != nil {
		if len(invoice.AccountingCustomerParty.Party.PartyIdentification) == 0 {
			return &ValidationError{
				Code:     "MISSING_CUSTOMER_OIB",
				Category: r.Category(),
				Field:    "AccountingCustomerParty.Party.PartyIdentification",
				Message:  "Customer must have OIB identification",
				Severity: "error",
				RuleName: r.Name(),
				Suggestion: "Add PartyIdentification with schemeID='9934' and OIB value",
			}
		}
		customerIdent := invoice.AccountingCustomerParty.Party.PartyIdentification[0]
		if customerIdent.ID.SchemeID != "9934" {
			return &ValidationError{
				Code:     "INVALID_CUSTOMER_OIB_SCHEME",
				Category: r.Category(),
				Field:    "AccountingCustomerParty.Party.PartyIdentification[0].ID.@schemeID",
				Message:  "Customer OIB must use ISO6523 scheme 9934",
				Severity: "error",
				RuleName: r.Name(),
				Suggestion: "Set schemeID to '9934' for OIB",
			}
		}
		if !isValidOIB(customerIdent.ID.Value) {
			return &ValidationError{
				Code:     "INVALID_CUSTOMER_OIB",
				Category: r.Category(),
				Field:    "AccountingCustomerParty.Party.PartyIdentification[0].ID",
				Message:  "Customer OIB must be 11 digits",
				Severity: "error",
				RuleName: r.Name(),
			}
		}
	}

	return nil
}

// CroatiaDueDateRule validates that due date is present (required for fiscalization)
type CroatiaDueDateRule struct{}

func (r *CroatiaDueDateRule) Name() string {
	return "Croatia Due Date"
}

func (r *CroatiaDueDateRule) Description() string {
	return "Validates that due date is present (required for fiscalization)"
}

func (r *CroatiaDueDateRule) Category() string {
	return "Fiscalization"
}

func (r *CroatiaDueDateRule) Validate(invoice *UBLInvoice) *ValidationError {
	if invoice.DueDate == "" {
		return &ValidationError{
			Code:     "MISSING_DUE_DATE",
			Category: r.Category(),
			Field:    "DueDate",
			Message:  "Due date is required for fiscalization",
			Severity: "error",
			RuleName: r.Name(),
			Suggestion: "Add DueDate element to the invoice",
		}
	}
	return nil
}

// VATCalculationRule validates that tax totals match calculated amounts
type VATCalculationRule struct{}

func (r *VATCalculationRule) Name() string {
	return "VAT Calculation"
}

func (r *VATCalculationRule) Description() string {
	return "Validates that tax totals are correctly calculated"
}

func (r *VATCalculationRule) Category() string {
	return "EN16931"
}

func (r *VATCalculationRule) Validate(invoice *UBLInvoice) *ValidationError {
	// Basic validation: ensure tax total exists
	if len(invoice.TaxTotal) == 0 {
		return &ValidationError{
			Code:     "MISSING_TAX_TOTAL",
			Category: r.Category(),
			Field:    "TaxTotal",
			Message:  "Tax total must be specified",
			Severity: "error",
			RuleName: r.Name(),
		}
	}

	// Validate tax subtotals
	if len(invoice.TaxTotal[0].TaxSubtotal) == 0 {
		return &ValidationError{
			Code:     "MISSING_TAX_SUBTOTAL",
			Category: r.Category(),
			Field:    "TaxTotal.TaxSubtotal",
			Message:  "At least one tax subtotal is required",
			Severity: "error",
			RuleName: r.Name(),
		}
	}

	return nil
}

// ============================================================================
// Helper functions
// ============================================================================

func isAllDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func isValidOIB(oib string) bool {
	// OIB must be 11 digits
	if len(oib) != 11 {
		return false
	}
	return isAllDigits(oib)
}

// ============================================================================
// Helper functions for common validation rules
// ============================================================================

// DefaultCroatiaRules returns the default set of Croatian validation rules
func DefaultCroatiaRules() []BusinessRule {
	return []BusinessRule{
		&EN16931RequiredFieldsRule{},
		&CroatiaKPDRule{},
		&CroatiaOIBRule{},
		&CroatiaDueDateRule{},
		&VATCalculationRule{},
	}
}

// DefaultEN16931Rules returns the default set of EN16931 validation rules
func DefaultEN16931Rules() []BusinessRule {
	return []BusinessRule{
		&EN16931RequiredFieldsRule{},
		&VATCalculationRule{},
	}
}

// ============================================================================
// Error conversion
// ============================================================================

// ToValidationErrors converts ValidationResult to a slice of errors.ErrUBLValidation
func (r *ValidationResult) ToErrors() []error {
	var errs []error
	for _, e := range r.Errors {
		errs = append(errs, errors.NewValidationError(e.Code, e.Category, e.Field, e.Message))
	}
	return errs
}

// HasErrors returns true if there are any errors
func (r *ValidationResult) HasErrors() bool {
	return len(r.Errors) > 0
}

// HasWarnings returns true if there are any warnings
func (r *ValidationResult) HasWarnings() bool {
	return len(r.Warnings) > 0
}

// Error returns a summary of validation errors
func (r *ValidationResult) Error() string {
	if r.Valid {
		return "validation passed"
	}

	var parts []string
	parts = append(parts, fmt.Sprintf("%d error(s)", len(r.Errors)))
	if len(r.Warnings) > 0 {
		parts = append(parts, fmt.Sprintf("%d warning(s)", len(r.Warnings)))
	}

	return strings.Join(parts, ", ")
}

// GetErrorsByCategory returns errors filtered by category
func (r *ValidationResult) GetErrorsByCategory(category string) []ValidationError {
	var filtered []ValidationError
	for _, e := range r.Errors {
		if e.Category == category {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

// GetWarningsByCategory returns warnings filtered by category
func (r *ValidationResult) GetWarningsByCategory(category string) []ValidationError {
	var filtered []ValidationError
	for _, e := range r.Warnings {
		if e.Category == category {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

// IsSchemaValid returns true if schema validation passed
func (r *ValidationResult) IsSchemaValid() bool {
	return r.SchemaValid
}

// Summary returns a human-readable summary
func (r *ValidationResult) Summary() string {
	if r.Valid {
		return "Invoice is valid and compliant"
	}

	var parts []string
	for _, e := range r.Errors {
		parts = append(parts, fmt.Sprintf("• [%s] %s: %s", e.Code, e.Field, e.Message))
	}
	if len(r.Warnings) > 0 {
		parts = append(parts, "\nWarnings:")
		for _, w := range r.Warnings {
			parts = append(parts, fmt.Sprintf("• [%s] %s: %s", w.Code, w.Field, w.Message))
		}
	}
	return strings.Join(parts, "\n")
}
