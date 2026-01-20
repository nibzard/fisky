package service

import (
	"fmt"
	"strings"

	"fisky/src/pkg/errors"
	ublerrors "fisky/src/pkg/ubl"
)

// ExplanationService provides human-readable explanations for validation errors.
// It works offline without AI, using predefined templates and mappings.
// This supports the "Explain validation errors" assistant feature for mobile/web UI.
type ExplanationService struct {
	// language determines the language for explanations ("en", "hr", etc.)
	language string
}

// NewExplanationService creates a new explanation service
func NewExplanationService() *ExplanationService {
	return &ExplanationService{
		language: "en",
	}
}

// WithLanguage sets the language for explanations
func (s *ExplanationService) WithLanguage(lang string) *ExplanationService {
	s.language = lang
	return s
}

// FieldExplanation provides a detailed explanation for a specific validation error
type FieldExplanation struct {
	// Field is the field path (e.g., "customer.oib", "lines[0].kpd_code")
	Field string `json:"field"`
	// Message is a human-readable explanation of the error
	Message string `json:"message"`
	// Severity indicates impact ("error", "warning")
	Severity string `json:"severity"`
	// Suggestion provides actionable next steps
	Suggestion string `json:"suggestion,omitempty"`
	// Code is the error code for reference
	Code string `json:"code"`
	// Category groups related errors (e.g., "EN16931", "Croatia", "Fiscalization")
	Category string `json:"category"`
	// FieldLabel is a localized label for the field
	FieldLabel string `json:"field_label,omitempty"`
	// DocumentationURL links to documentation (optional)
	DocumentationURL string `json:"documentation_url,omitempty"`
}

// ExplainErrors converts a slice of validation errors into human-readable explanations
func (s *ExplanationService) ExplainErrors(errs []error) []FieldExplanation {
	var explanations []FieldExplanation

	for _, err := range errs {
		explanation := s.explainError(err)
		if explanation != nil {
			explanations = append(explanations, *explanation)
		}
	}

	return explanations
}

// ExplainValidationError converts a UBL ValidationResult into explanations
func (s *ExplanationService) ExplainValidationError(result *ublerrors.ValidationResult) []FieldExplanation {
	var explanations []FieldExplanation

	for _, e := range result.Errors {
		explanations = append(explanations, FieldExplanation{
			Field:    e.Field,
			Message:  s.translateMessage(e.Message),
			Severity: e.Severity,
			Suggestion: s.translateSuggestion(e.Suggestion),
			Code:     e.Code,
			Category: e.Category,
		})
	}

	for _, w := range result.Warnings {
		explanations = append(explanations, FieldExplanation{
			Field:    w.Field,
			Message:  s.translateMessage(w.Message),
			Severity: w.Severity,
			Suggestion: s.translateSuggestion(w.Suggestion),
			Code:     w.Code,
			Category: w.Category,
		})
	}

	return explanations
}

// ExplainSendReadiness converts SendReadiness status into explanations
func (s *ExplanationService) ExplainSendReadiness(readiness SendReadiness) []FieldExplanation {
	var explanations []FieldExplanation

	// Explain missing fields
	for _, field := range readiness.Missing {
		explanation := s.explainMissingField(field)
		explanations = append(explanations, explanation)
	}

	// Explain invalid fields
	for _, field := range readiness.Invalid {
		explanation := s.explainInvalidField(field)
		explanations = append(explanations, explanation)
	}

	// Explain warnings
	for _, warning := range readiness.Warnings {
		explanation := s.explainWarning(warning)
		explanations = append(explanations, explanation)
	}

	return explanations
}

// GetFieldPointer returns a UI selector/path for a given field
// This helps the UI navigate to the exact field that needs attention
func (s *ExplanationService) GetFieldPointer(field string) string {
	// Convert dot notation to array indices for UI navigation
	// e.g., "lines[0].description" -> ["lines", 0, "description"]
	parts := strings.Split(field, ".")
	var pointers []string

	for _, part := range parts {
		if strings.Contains(part, "[") {
			// Handle array notation like "lines[0]"
			base := part[:strings.Index(part, "[")]
			index := part[strings.Index(part, "[")+1 : strings.Index(part, "]")]
			pointers = append(pointers, base, index)
		} else {
			pointers = append(pointers, part)
		}
	}

	return strings.Join(pointers, "/")
}

// explainError converts a single error into an explanation
func (s *ExplanationService) explainError(err error) *FieldExplanation {
	switch e := err.(type) {
	case *errors.InvoiceValidationError:
		return s.explainInvoiceValidationError(e)
	case *errors.KPDValidationError:
		return s.explainKPDValidationError(e)
	case *errors.OIBValidationError:
		return s.explainOIBValidationError(e)
	case *errors.CustomerValidationError:
		return s.explainCustomerValidationError(e)
	case *ublerrors.ValidationError:
		return s.explainUBLValidationError(e)
	default:
		// Handle standard error types
		return s.explainStandardError(err)
	}
}

// explainInvoiceValidationError provides explanations for invoice validation errors
func (s *ExplanationService) explainInvoiceValidationError(err *errors.InvoiceValidationError) *FieldExplanation {
	explanation := &FieldExplanation{
		Field:    err.Field,
		Severity: "error",
		Category: "invoice",
	}

	// Map field paths to user-friendly labels
	explanation.FieldLabel = s.getFieldLabel(err.Field)

	// Provide specific explanations based on field
	switch {
	case strings.HasPrefix(err.Field, "supplier"):
		explanation = s.explainSupplierField(err, explanation)
	case strings.HasPrefix(err.Field, "customer"):
		explanation = s.explainCustomerField(err, explanation)
	case strings.HasPrefix(err.Field, "lines"):
		explanation = s.explainLinesField(err, explanation)
	case strings.Contains(err.Field, "date"):
		explanation = s.explainDateField(err, explanation)
	case strings.Contains(err.Field, "totals"):
		explanation = s.explainTotalsField(err, explanation)
	case strings.Contains(err.Field, "tax"):
		explanation = s.explainTaxField(err, explanation)
	default:
		explanation.Message = err.Message
		explanation.Suggestion = s.getDefaultSuggestion(err.Field)
	}

	return explanation
}

// explainKPDValidationError provides explanations for KPD validation errors
func (s *ExplanationService) explainKPDValidationError(err *errors.KPDValidationError) *FieldExplanation {
	field := fmt.Sprintf("lines[%d].kpd_code", err.LineID)

	return &FieldExplanation{
		Field:        field,
		FieldLabel:   "Line " + fmt.Sprintf("%d", err.LineID+1) + " KPD Code",
		Message:      "The KPD (Classifikacijski sustav proizvoda i usluga) code is required for eRačun compliance.",
		Severity:     "error",
		Code:         "INVALID_KPD_CODE",
		Category:     "Croatia",
		Suggestion:   err.Reason,
		DocumentationURL: "https://porezna.gov.hr/oib/kodovi-aktivnosti/",
	}
}

// explainOIBValidationError provides explanations for OIB validation errors
func (s *ExplanationService) explainOIBValidationError(err *errors.OIBValidationError) *FieldExplanation {
	message := fmt.Sprintf("OIB (Osobni identifikacijski broj) %s is invalid.", err.OIB)
	if err.CheckDigit > 0 {
		message += fmt.Sprintf(" The check digit should be %d.", err.CheckDigit)
	}

	return &FieldExplanation{
		Field:        "oib",
		FieldLabel:   "OIB (Personal Identification Number)",
		Message:      message,
		Severity:     "error",
		Code:         "INVALID_OIB",
		Category:     "Croatia",
		Suggestion:   "Verify the OIB with the customer or use the official OIB validation service.",
		DocumentationURL: "https://porezna.gov.hr/oib/",
	}
}

// explainCustomerValidationError provides explanations for customer validation errors
func (s *ExplanationService) explainCustomerValidationError(err *errors.CustomerValidationError) *FieldExplanation {
	explanation := &FieldExplanation{
		Field:    err.Field,
		Severity: "error",
		Category: "customer",
	}

	if strings.Contains(err.Field, "oib") {
		explanation.FieldLabel = "Customer OIB"
		explanation.Message = "The customer's OIB is required for domestic eRačun."
		explanation.Code = "MISSING_CUSTOMER_OIB"
		if err.OIB != "" {
			explanation.Message = fmt.Sprintf("OIB '%s' is invalid.", err.OIB)
			explanation.Code = "INVALID_CUSTOMER_OIB"
		}
		explanation.Suggestion = "Enter the customer's 11-digit OIB or verify the existing value."
	} else {
		explanation.Message = err.Message
		explanation.FieldLabel = s.getFieldLabel(err.Field)
	}

	return explanation
}

// explainUBLValidationError provides explanations for UBL validation errors
func (s *ExplanationService) explainUBLValidationError(err *ublerrors.ValidationError) *FieldExplanation {
	return &FieldExplanation{
		Field:    err.Field,
		Message:  s.translateMessage(err.Message),
		Severity: err.Severity,
		Code:     err.Code,
		Category: err.Category,
		Suggestion: s.translateSuggestion(err.Suggestion),
	}
}

// explainStandardError handles generic errors
func (s *ExplanationService) explainStandardError(err error) *FieldExplanation {
	return &FieldExplanation{
		Message:  err.Error(),
		Severity: "error",
		Category: "general",
	}
}

// Helper methods for specific field types

func (s *ExplanationService) explainSupplierField(err *errors.InvoiceValidationError, exp *FieldExplanation) *FieldExplanation {
	if strings.Contains(err.Field, "name") {
		exp.FieldLabel = "Supplier Name"
		exp.Message = "Your company name is required on all invoices."
		exp.Suggestion = "Enter your company's registered legal name."
		exp.Code = "MISSING_SUPPLIER_NAME"
	} else if strings.Contains(err.Field, "oib") {
		exp.FieldLabel = "Supplier OIB"
		exp.Message = "Your company's OIB is required for fiscalization."
		exp.Suggestion = "Enter your company's 11-digit OIB."
		exp.Code = "MISSING_SUPPLIER_OIB"
	} else if strings.Contains(err.Field, "address") {
		exp.FieldLabel = "Supplier Address"
		exp.Message = "Your company's address is required for invoices."
		exp.Suggestion = "Enter at least city and country."
		exp.Code = "MISSING_SUPPLIER_ADDRESS"
	}
	return exp
}

func (s *ExplanationService) explainCustomerField(err *errors.InvoiceValidationError, exp *FieldExplanation) *FieldExplanation {
	if strings.Contains(err.Field, "name") {
		exp.FieldLabel = "Customer Name"
		exp.Message = "Customer name is required."
		exp.Suggestion = "Enter the customer's company or personal name."
		exp.Code = "MISSING_CUSTOMER_NAME"
	} else if strings.Contains(err.Field, "oib") {
		exp.FieldLabel = "Customer OIB"
		exp.Message = "Customer OIB is required for domestic eRačun."
		exp.Suggestion = "Enter the customer's 11-digit OIB. For foreign customers, leave blank."
		exp.Code = "MISSING_CUSTOMER_OIB"
	}
	return exp
}

func (s *ExplanationService) explainLinesField(err *errors.InvoiceValidationError, exp *FieldExplanation) *FieldExplanation {
	if strings.Contains(err.Message, "KPD") {
		exp.FieldLabel = "Line Item KPD Codes"
		exp.Message = "Each line item must have a KPD code for Croatian eRačun compliance."
		exp.Suggestion = "Select the appropriate KPD code from the catalog or enter a 6-digit code."
		exp.Code = "MISSING_LINE_KPDS"
	} else if strings.Contains(err.Message, "required") {
		exp.FieldLabel = "Line Items"
		exp.Message = "At least one line item is required."
		exp.Suggestion = "Add a product or service to the invoice."
		exp.Code = "MISSING_LINE_ITEMS"
	}
	return exp
}

func (s *ExplanationService) explainDateField(err *errors.InvoiceValidationError, exp *FieldExplanation) *FieldExplanation {
	if strings.Contains(err.Field, "due_date") {
		exp.FieldLabel = "Due Date"
		exp.Message = "The due date is required for Croatian fiscalization."
		exp.Suggestion = "Set a payment due date (e.g., 15 or 30 days from issue date)."
		exp.Code = "MISSING_DUE_DATE"
	} else if strings.Contains(err.Field, "issue_date") {
		exp.FieldLabel = "Issue Date"
		exp.Message = "The invoice issue date is required."
		exp.Suggestion = "The issue date defaults to today. Verify it's correct."
		exp.Code = "MISSING_ISSUE_DATE"
	}
	return exp
}

func (s *ExplanationService) explainTotalsField(err *errors.InvoiceValidationError, exp *FieldExplanation) *FieldExplanation {
	exp.FieldLabel = "Invoice Totals"
	exp.Message = "The calculated totals don't match the provided values."
	exp.Suggestion = "Recalculate the invoice totals or check line item amounts."
	exp.Code = "TOTALS_MISMATCH"
	return exp
}

func (s *ExplanationService) explainTaxField(err *errors.InvoiceValidationError, exp *FieldExplanation) *FieldExplanation {
	exp.FieldLabel = "VAT/Tax Breakdown"
	exp.Message = "The VAT breakdown is incomplete or invalid."
	exp.Suggestion = "Ensure each line item has a valid VAT category and rate."
	exp.Code = "INVALID_TAX_BREAKDOWN"
	return exp
}

// Helper methods for missing/invalid fields from SendReadiness

func (s *ExplanationService) explainMissingField(field string) FieldExplanation {
	exp := FieldExplanation{
		Field:    field,
		Severity: "error",
		Category: "missing",
	}

	switch field {
	case "supplier.name":
		exp.FieldLabel = "Supplier Name"
		exp.Message = "Your company name is missing."
		exp.Suggestion = "Enter your registered company name in settings."
		exp.Code = "MISSING_SUPPLIER_NAME"
	case "supplier.oib":
		exp.FieldLabel = "Supplier OIB"
		exp.Message = "Your company OIB is missing."
		exp.Suggestion = "Enter your 11-digit OIB in settings."
		exp.Code = "MISSING_SUPPLIER_OIB"
	case "customer.name":
		exp.FieldLabel = "Customer Name"
		exp.Message = "Customer name is missing."
		exp.Suggestion = "Enter the customer's name."
		exp.Code = "MISSING_CUSTOMER_NAME"
	case "customer.oib":
		exp.FieldLabel = "Customer OIB"
		exp.Message = "Customer OIB is missing for domestic invoice."
		exp.Suggestion = "Enter the customer's 11-digit OIB."
		exp.Code = "MISSING_CUSTOMER_OIB"
	case "due_date":
		exp.FieldLabel = "Due Date"
		exp.Message = "Payment due date is missing."
		exp.Suggestion = "Set when payment is due (e.g., 15, 30 days)."
		exp.Code = "MISSING_DUE_DATE"
	case "lines":
		exp.FieldLabel = "Line Items"
		exp.Message = "No products or services added."
		exp.Suggestion = "Add at least one line item."
		exp.Code = "MISSING_LINE_ITEMS"
	case "line KPD codes":
		exp.FieldLabel = "KPD Codes"
		exp.Message = "Some line items are missing KPD codes."
		exp.Suggestion = "Add the 6-digit KPD code to each line item."
		exp.Code = "MISSING_LINE_KPDS"
	default:
		exp.Message = fmt.Sprintf("'%s' is required.", field)
		exp.Suggestion = fmt.Sprintf("Complete the %s field.", field)
		exp.Code = "MISSING_FIELD"
	}

	return exp
}

func (s *ExplanationService) explainInvalidField(field string) FieldExplanation {
	exp := FieldExplanation{
		Field:    field,
		Severity: "error",
		Category: "invalid",
	}

	switch field {
	case "totals":
		exp.FieldLabel = "Invoice Totals"
		exp.Message = "Calculated totals don't match."
		exp.Suggestion = "Check line item amounts and recalculate."
		exp.Code = "TOTALS_MISMATCH"
	case "tax_breakdown":
		exp.FieldLabel = "VAT Breakdown"
		exp.Message = "VAT breakdown doesn't match line items."
		exp.Suggestion = "Verify VAT rates on all line items."
		exp.Code = "INVALID_TAX_BREAKDOWN"
	default:
		exp.Message = fmt.Sprintf("'%s' has invalid data.", field)
		exp.Suggestion = "Review and correct the value."
		exp.Code = "INVALID_FIELD"
	}

	return exp
}

func (s *ExplanationService) explainWarning(warning string) FieldExplanation {
	exp := FieldExplanation{
		Field:    "",
		Severity: "warning",
		Category: "warning",
	}

	if strings.Contains(warning, "AMS") {
		exp.Message = "Recipient is not discoverable in the Access Point System (AMS)."
		exp.Suggestion = "You cannot send as eRačun. Use paper invoice fallback."
		exp.Code = "RECIPIENT_NOT_IN_AMS"
	} else {
		exp.Message = warning
	}

	return exp
}

// Helper methods

func (s *ExplanationService) getFieldLabel(field string) string {
	labels := map[string]string{
		"supplier.name":        "Supplier Name",
		"supplier.oib":         "Supplier OIB",
		"supplier.address":     "Supplier Address",
		"customer.name":        "Customer Name",
		"customer.oib":         "Customer OIB",
		"customer.address":     "Customer Address",
		"issue_date":           "Issue Date",
		"due_date":             "Due Date",
		"lines":                "Line Items",
		"totals":               "Invoice Totals",
		"tax_breakdown":        "VAT Breakdown",
	}

	if label, ok := labels[field]; ok {
		return label
	}

	// Convert snake_case or camelCase to Title Case
	return strings.Title(strings.ReplaceAll(strings.ReplaceAll(field, "_", ""), ".", " "))
}

func (s *ExplanationService) getDefaultSuggestion(field string) string {
	suggestions := map[string]string{
		"supplier.name":    "Enter your registered company name.",
		"supplier.oib":     "Enter your 11-digit OIB.",
		"customer.name":    "Enter the customer's name.",
		"customer.oib":     "Enter the customer's 11-digit OIB.",
		"issue_date":       "Verify the invoice date.",
		"due_date":         "Set the payment due date.",
		"lines":            "Add products or services to the invoice.",
		"totals":           "Review the invoice totals.",
		"tax_breakdown":    "Check VAT rates on line items.",
	}

	if suggestion, ok := suggestions[field]; ok {
		return suggestion
	}
	return "Please review and correct this field."
}

func (s *ExplanationService) translateMessage(msg string) string {
	// In a full implementation, this would use i18n catalogs
	// For now, return the message as-is
	return msg
}

func (s *ExplanationService) translateSuggestion(suggestion string) string {
	// In a full implementation, this would use i18n catalogs
	// For now, return the suggestion as-is
	return suggestion
}

// GetQuickSummary returns a one-line summary for a list of errors
func (s *ExplanationService) GetQuickSummary(explanations []FieldExplanation) string {
	if len(explanations) == 0 {
		return "Invoice is valid"
	}

	errorCount := 0
	warningCount := 0

	for _, e := range explanations {
		if e.Severity == "error" {
			errorCount++
		} else if e.Severity == "warning" {
			warningCount++
		}
	}

	if errorCount > 0 && warningCount > 0 {
		return fmt.Sprintf("%d error(s) and %d warning(s) need attention", errorCount, warningCount)
	} else if errorCount > 0 {
		return fmt.Sprintf("%d error(s) must be fixed", errorCount)
	} else if warningCount > 0 {
		return fmt.Sprintf("%d warning(s) to review", warningCount)
	}
	return "Review required"
}

// GroupByCategory groups explanations by category
func (s *ExplanationService) GroupByCategory(explanations []FieldExplanation) map[string][]FieldExplanation {
	grouped := make(map[string][]FieldExplanation)

	for _, e := range explanations {
		grouped[e.Category] = append(grouped[e.Category], e)
	}

	return grouped
}
