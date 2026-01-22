package service

import (
	"testing"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	ublerrors "fisky/src/pkg/ubl"
)

func TestExplanationService_ExplainErrors(t *testing.T) {
	service := NewExplanationService()

	tests := []struct {
		name    string
		errs    []error
		wantLen int
	}{
		{
			name:    "nil errors",
			errs:    nil,
			wantLen: 0,
		},
		{
			name:    "empty errors",
			errs:    []error{},
			wantLen: 0,
		},
		{
			name: "invoice validation error",
			errs: []error{
				errors.NewInvoiceValidationError("customer.oib", "customer OIB is required", ""),
			},
			wantLen: 1,
		},
		{
			name: "KPD validation error",
			errs: []error{
				errors.NewKPDValidationError("", 0, "KPD code is required"),
			},
			wantLen: 1,
		},
		{
			name: "OIB validation error",
			errs: []error{
				errors.NewOIBValidationError("123", "invalid length"),
			},
			wantLen: 1,
		},
		{
			name: "customer validation error",
			errs: []error{
				errors.NewCustomerValidationError("name", "name is required", ""),
			},
			wantLen: 1,
		},
		{
			name: "multiple mixed errors",
			errs: []error{
				errors.NewInvoiceValidationError("customer.name", "name is required", ""),
				errors.NewKPDValidationError("123456", 1, "invalid KPD"),
				errors.NewOIBValidationError("123", "invalid length"),
			},
			wantLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.ExplainErrors(tt.errs)
			if len(got) != tt.wantLen {
				t.Errorf("ExplainErrors() returned %d explanations, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestExplanationService_ExplainInvoiceValidationError(t *testing.T) {
	service := NewExplanationService()

	tests := []struct {
		name          string
		err           *errors.InvoiceValidationError
		wantField     string
		wantCode      string
		wantSeverity  string
		wantLabel     string
		wantMessageOK bool
	}{
		{
			name: "missing supplier name",
			err:  errors.NewInvoiceValidationError("supplier.name", "supplier name is required", ""),
			wantField:    "supplier.name",
			wantCode:     "MISSING_SUPPLIER_NAME",
			wantSeverity: "error",
			wantLabel:    "Supplier Name",
			wantMessageOK: true,
		},
		{
			name: "missing supplier OIB",
			err:  errors.NewInvoiceValidationError("supplier.oib", "supplier OIB is required", ""),
			wantField:    "supplier.oib",
			wantCode:     "MISSING_SUPPLIER_OIB",
			wantSeverity: "error",
			wantLabel:    "Supplier OIB",
			wantMessageOK: true,
		},
		{
			name: "missing customer OIB",
			err:  errors.NewInvoiceValidationError("customer.oib", "customer OIB is required for domestic invoices", ""),
			wantField:    "customer.oib",
			wantCode:     "MISSING_CUSTOMER_OIB",
			wantSeverity: "error",
			wantLabel:    "Customer OIB",
			wantMessageOK: true,
		},
		{
			name: "missing due date",
			err:  errors.NewInvoiceValidationError("due_date", "due date is required for fiscalization", ""),
			wantField:    "due_date",
			wantCode:     "MISSING_DUE_DATE",
			wantSeverity: "error",
			wantLabel:    "Due Date",
			wantMessageOK: true,
		},
		{
			name: "missing line items",
			err:  errors.NewInvoiceValidationError("lines", "at least one line item is required", ""),
			wantField:    "lines",
			wantCode:     "MISSING_LINE_ITEMS",
			wantSeverity: "error",
			wantLabel:    "Line Items",
			wantMessageOK: true,
		},
		{
			name: "KPD codes required",
			err:  errors.NewInvoiceValidationError("lines", "all line items must have KPD codes for eRačun compliance", ""),
			wantField:    "lines",
			wantCode:     "MISSING_LINE_KPDS",
			wantSeverity: "error",
			wantLabel:    "Line Item KPD Codes",
			wantMessageOK: true,
		},
		{
			name: "totals mismatch",
			err:  errors.NewInvoiceValidationError("totals.net_amount", "calculated net amount does not match", ""),
			wantField:    "totals.net_amount",
			wantCode:     "TOTALS_MISMATCH",
			wantSeverity: "error",
			wantLabel:    "Invoice Totals",
			wantMessageOK: true,
		},
		{
			name: "invalid tax breakdown",
			err:  errors.NewInvoiceValidationError("tax_breakdown", "tax breakdown is required", ""),
			wantField:    "tax_breakdown",
			wantCode:     "INVALID_TAX_BREAKDOWN",
			wantSeverity: "error",
			wantLabel:    "VAT/Tax Breakdown",
			wantMessageOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			explanations := service.ExplainErrors([]error{tt.err})
			if len(explanations) != 1 {
				t.Fatalf("ExplainErrors() returned %d explanations, want 1", len(explanations))
			}

			got := explanations[0]
			if got.Field != tt.wantField {
				t.Errorf("Field = %q, want %q", got.Field, tt.wantField)
			}
			if got.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", got.Code, tt.wantCode)
			}
			if got.Severity != tt.wantSeverity {
				t.Errorf("Severity = %q, want %q", got.Severity, tt.wantSeverity)
			}
			if got.FieldLabel != tt.wantLabel {
				t.Errorf("FieldLabel = %q, want %q", got.FieldLabel, tt.wantLabel)
			}
			if got.Message == "" && tt.wantMessageOK {
				t.Errorf("Message should not be empty")
			}
			if got.Suggestion == "" && tt.wantMessageOK {
				t.Errorf("Suggestion should not be empty")
			}
		})
	}
}

func TestExplanationService_ExplainKPDValidationError(t *testing.T) {
	service := NewExplanationService()

	err := errors.NewKPDValidationError("ABC123", 2, "KPD code must be 6 digits")
	explanations := service.ExplainErrors([]error{err})

	if len(explanations) != 1 {
		t.Fatalf("ExplainErrors() returned %d explanations, want 1", len(explanations))
	}

	got := explanations[0]
	if got.Field != "lines[2].kpd_code" {
		t.Errorf("Field = %q, want 'lines[2].kpd_code'", got.Field)
	}
	if got.Code != "INVALID_KPD_CODE" {
		t.Errorf("Code = %q, want 'INVALID_KPD_CODE'", got.Code)
	}
	if got.Severity != "error" {
		t.Errorf("Severity = %q, want 'error'", got.Severity)
	}
	if got.Category != "Croatia" {
		t.Errorf("Category = %q, want 'Croatia'", got.Category)
	}
	if got.Suggestion == "" {
		t.Errorf("Suggestion should not be empty")
	}
	if got.Message == "" {
		t.Errorf("Message should not be empty")
	}
}

func TestExplanationService_ExplainOIBValidationError(t *testing.T) {
	service := NewExplanationService()

	t.Run("basic OIB error", func(t *testing.T) {
		err := errors.NewOIBValidationError("123", "invalid length")
		explanations := service.ExplainErrors([]error{err})

		if len(explanations) != 1 {
			t.Fatalf("ExplainErrors() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Field != "oib" {
			t.Errorf("Field = %q, want 'oib'", got.Field)
		}
		if got.Code != "INVALID_OIB" {
			t.Errorf("Code = %q, want 'INVALID_OIB'", got.Code)
		}
		if got.FieldLabel != "OIB (Personal Identification Number)" {
			t.Errorf("FieldLabel = %q, want 'OIB (Personal Identification Number)'", got.FieldLabel)
		}
	})

	t.Run("OIB error with check digit", func(t *testing.T) {
		err := errors.NewOIBValidationErrorWithCheckDigit("12345678901", "checksum failed", 5)
		explanations := service.ExplainErrors([]error{err})

		if len(explanations) != 1 {
			t.Fatalf("ExplainErrors() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Severity != "error" {
			t.Errorf("Severity = %q, want 'error'", got.Severity)
		}
		if got.Message == "" {
			t.Errorf("Message should not be empty")
		}
		if got.Suggestion == "" {
			t.Errorf("Suggestion should not be empty")
		}
	})
}

func TestExplanationService_ExplainSendReadiness(t *testing.T) {
	service := NewExplanationService()

	t.Run("missing supplier fields", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Missing: []string{"supplier.name", "supplier.oib"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 2 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 2", len(explanations))
		}

		if explanations[0].Code != "MISSING_SUPPLIER_NAME" {
			t.Errorf("First explanation Code = %q, want 'MISSING_SUPPLIER_NAME'", explanations[0].Code)
		}
		if explanations[1].Code != "MISSING_SUPPLIER_OIB" {
			t.Errorf("Second explanation Code = %q, want 'MISSING_SUPPLIER_OIB'", explanations[1].Code)
		}
	})

	t.Run("missing customer OIB", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Missing: []string{"customer.oib"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Code != "MISSING_CUSTOMER_OIB" {
			t.Errorf("Code = %q, want 'MISSING_CUSTOMER_OIB'", got.Code)
		}
		if got.FieldLabel != "Customer OIB" {
			t.Errorf("FieldLabel = %q, want 'Customer OIB'", got.FieldLabel)
		}
	})

	t.Run("missing due date", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Missing: []string{"due_date"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Code != "MISSING_DUE_DATE" {
			t.Errorf("Code = %q, want 'MISSING_DUE_DATE'", got.Code)
		}
	})

	t.Run("missing line items", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Missing: []string{"lines"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Code != "MISSING_LINE_ITEMS" {
			t.Errorf("Code = %q, want 'MISSING_LINE_ITEMS'", got.Code)
		}
	})

	t.Run("missing KPD codes", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Missing: []string{"line KPD codes"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Code != "MISSING_LINE_KPDS" {
			t.Errorf("Code = %q, want 'MISSING_LINE_KPDS'", got.Code)
		}
	})

	t.Run("invalid totals", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Invalid: []string{"totals"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Code != "TOTALS_MISMATCH" {
			t.Errorf("Code = %q, want 'TOTALS_MISMATCH'", got.Code)
		}
	})

	t.Run("invalid tax breakdown", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Invalid: []string{"tax_breakdown"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Code != "INVALID_TAX_BREAKDOWN" {
			t.Errorf("Code = %q, want 'INVALID_TAX_BREAKDOWN'", got.Code)
		}
	})

	t.Run("AMS warning", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:    true,
			CanSendER: false,
			Warnings:  []string{"customer not discoverable in AMS"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 1 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 1", len(explanations))
		}

		got := explanations[0]
		if got.Severity != "warning" {
			t.Errorf("Severity = %q, want 'warning'", got.Severity)
		}
		if got.Code != "RECIPIENT_NOT_IN_AMS" {
			t.Errorf("Code = %q, want 'RECIPIENT_NOT_IN_AMS'", got.Code)
		}
	})

	t.Run("combined missing and invalid", func(t *testing.T) {
		readiness := SendReadiness{
			Ready:   false,
			Missing: []string{"customer.name", "customer.oib"},
			Invalid: []string{"totals"},
		}

		explanations := service.ExplainSendReadiness(readiness)

		if len(explanations) != 3 {
			t.Fatalf("ExplainSendReadiness() returned %d explanations, want 3", len(explanations))
		}
	})
}

func TestExplanationService_ExplainValidationError(t *testing.T) {
	service := NewExplanationService()

	t.Run("UBL validation errors", func(t *testing.T) {
		result := &ublerrors.ValidationResult{
			Valid: false,
			Errors: []ublerrors.ValidationError{
				{
					Code:     "MISSING_INVOICE_ID",
					Category: "EN16931",
					Field:    "ID",
					Message:  "Invoice ID is required",
					Severity: "error",
				},
				{
					Code:     "MISSING_KPD_CODE",
					Category: "Croatia",
					Field:    "InvoiceLine[1].Item.SellersItemIdentification",
					Message:  "Each invoice line must have a 6-digit KPD code",
					Severity: "error",
					RuleName: "Croatia KPD Code",
					Suggestion: "Add a 6-digit KPD code to the line item",
				},
			},
			Warnings: []ublerrors.ValidationError{
				{
					Code:     "INVALID_CUSTOMIZATION_ID",
					Category: "profile",
					Field:    "CustomizationID",
					Message:  "CustomizationID does not match profile requirement",
					Severity: "warning",
				},
			},
		}

		explanations := service.ExplainValidationError(result)

		if len(explanations) != 3 {
			t.Fatalf("ExplainValidationError() returned %d explanations, want 3", len(explanations))
		}

		// Check first error
		if explanations[0].Code != "MISSING_INVOICE_ID" {
			t.Errorf("First explanation Code = %q, want 'MISSING_INVOICE_ID'", explanations[0].Code)
		}
		if explanations[0].Category != "EN16931" {
			t.Errorf("First explanation Category = %q, want 'EN16931'", explanations[0].Category)
		}

		// Check second error
		if explanations[1].Code != "MISSING_KPD_CODE" {
			t.Errorf("Second explanation Code = %q, want 'MISSING_KPD_CODE'", explanations[1].Code)
		}
		if explanations[1].Category != "Croatia" {
			t.Errorf("Second explanation Category = %q, want 'Croatia'", explanations[1].Category)
		}

		// Check warning
		if explanations[2].Severity != "warning" {
			t.Errorf("Third explanation Severity = %q, want 'warning'", explanations[2].Severity)
		}
	})
}

func TestExplanationService_GetFieldPointer(t *testing.T) {
	service := NewExplanationService()

	tests := []struct {
		name     string
		field    string
		expected string
	}{
		{
			name:     "simple field",
			field:    "customer.name",
			expected: "customer/name",
		},
		{
			name:     "array field",
			field:    "lines[0].description",
			expected: "lines/0/description",
		},
		{
			name:     "nested array field",
			field:    "lines[2].item.additional_property[0].value",
			expected: "lines/2/item/additional_property/0/value",
		},
		{
			name:     "single segment",
			field:    "oib",
			expected: "oib",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.GetFieldPointer(tt.field)
			if got != tt.expected {
				t.Errorf("GetFieldPointer() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestExplanationService_GetQuickSummary(t *testing.T) {
	service := NewExplanationService()

	t.Run("no errors", func(t *testing.T) {
		summary := service.GetQuickSummary([]FieldExplanation{})
		if summary != "Invoice is valid" {
			t.Errorf("GetQuickSummary() = %q, want 'Invoice is valid'", summary)
		}
	})

	t.Run("only errors", func(t *testing.T) {
		explanations := []FieldExplanation{
			{Severity: "error"},
			{Severity: "error"},
			{Severity: "error"},
		}
		summary := service.GetQuickSummary(explanations)
		if summary != "3 error(s) must be fixed" {
			t.Errorf("GetQuickSummary() = %q, want '3 error(s) must be fixed'", summary)
		}
	})

	t.Run("only warnings", func(t *testing.T) {
		explanations := []FieldExplanation{
			{Severity: "warning"},
			{Severity: "warning"},
		}
		summary := service.GetQuickSummary(explanations)
		if summary != "2 warning(s) to review" {
			t.Errorf("GetQuickSummary() = %q, want '2 warning(s) to review'", summary)
		}
	})

	t.Run("mixed errors and warnings", func(t *testing.T) {
		explanations := []FieldExplanation{
			{Severity: "error"},
			{Severity: "error"},
			{Severity: "warning"},
		}
		summary := service.GetQuickSummary(explanations)
		if summary != "2 error(s) and 1 warning(s) need attention" {
			t.Errorf("GetQuickSummary() = %q, want '2 error(s) and 1 warning(s) need attention'", summary)
		}
	})
}

func TestExplanationService_GroupByCategory(t *testing.T) {
	service := NewExplanationService()

	explanations := []FieldExplanation{
		{Category: "Croatia", Code: "MISSING_KPD"},
		{Category: "EN16931", Code: "MISSING_ID"},
		{Category: "Croatia", Code: "MISSING_OIB"},
		{Category: "invoice", Code: "MISSING_NAME"},
		{Category: "EN16931", Code: "INVALID_VAT"},
	}

	grouped := service.GroupByCategory(explanations)

	if len(grouped) != 3 {
		t.Errorf("GroupByCategory() returned %d groups, want 3", len(grouped))
	}

	if len(grouped["Croatia"]) != 2 {
		t.Errorf("Croatia group has %d items, want 2", len(grouped["Croatia"]))
	}

	if len(grouped["EN16931"]) != 2 {
		t.Errorf("EN16931 group has %d items, want 2", len(grouped["EN16931"]))
	}

	if len(grouped["invoice"]) != 1 {
		t.Errorf("invoice group has %d items, want 1", len(grouped["invoice"]))
	}
}

func TestExplanationService_WithLanguage(t *testing.T) {
	service := NewExplanationService()

	// Test that language setting is stored
	service = service.WithLanguage("hr")
	if service.language != "hr" {
		t.Errorf("WithLanguage() did not set language, got %q, want 'hr'", service.language)
	}
}

// Integration test: Explain real invoice validation errors
func TestExplanationService_Integration(t *testing.T) {
	service := NewExplanationService()

	// Simulate validating an invoice with multiple issues
	invoiceService := NewInvoiceServiceLite()
	invoice := invoiceService.CreateInvoice("tenant-1", models.InvoiceDirectionOutbound, "user-1")

	// Don't fill in any fields - should have many validation errors
	validationErrors := invoiceService.ValidateForSend(invoice)

	if validationErrors == nil {
		t.Fatal("Expected validation errors from empty invoice, but got none - this indicates a test setup or validation logic issue")
	}

	// Explain the errors
	explanations := service.ExplainErrors(validationErrors)

	if len(explanations) == 0 {
		t.Fatal("ExplainErrors() returned no explanations")
	}

	// Verify all explanations have required fields
	for i, exp := range explanations {
		if exp.Field == "" && exp.Code == "" {
			t.Errorf("Explanation %d has no Field or Code", i)
		}
		if exp.Message == "" {
			t.Errorf("Explanation %d has no Message", i)
		}
		if exp.Severity == "" {
			t.Errorf("Explanation %d has no Severity", i)
		}
		if exp.Category == "" {
			t.Errorf("Explanation %d has no Category", i)
		}
	}

	// Check we get a summary
	summary := service.GetQuickSummary(explanations)
	if summary == "Invoice is valid" {
		t.Error("GetQuickSummary() returned 'valid' for invalid invoice")
	}

	// Check grouping
	grouped := service.GroupByCategory(explanations)
	if len(grouped) == 0 {
		t.Error("GroupByCategory() returned no groups")
	}
}
