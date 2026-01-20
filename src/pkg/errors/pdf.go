// Package errors provides PDF-related error types.
package errors

import "fmt"

// PDF-related errors

// ErrPDFGeneration indicates a failure during PDF generation
type ErrPDFGeneration struct {
	// Reason describes why PDF generation failed
	Reason string
	// InvoiceID is the invoice being rendered
	InvoiceID string
	// Cause is the underlying error
	Cause error
}

func (e *ErrPDFGeneration) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("PDF generation failed for invoice %s: %s: %v", e.InvoiceID, e.Reason, e.Cause)
	}
	return fmt.Sprintf("PDF generation failed for invoice %s: %s", e.InvoiceID, e.Reason)
}

func (e *ErrPDFGeneration) Unwrap() error {
	return e.Cause
}

// NewPDFGenerationError creates a new PDF generation error
func NewPDFGenerationError(invoiceID, reason string, cause error) *ErrPDFGeneration {
	return &ErrPDFGeneration{
		InvoiceID: invoiceID,
		Reason:    reason,
		Cause:     cause,
	}
}

// ErrInvalidTemplate indicates an issue with the PDF template
type ErrInvalidTemplate struct {
	// TemplateName is the name of the invalid template
	TemplateName string
	// Reason describes what's wrong with the template
	Reason string
}

func (e *ErrInvalidTemplate) Error() string {
	return fmt.Sprintf("invalid PDF template '%s': %s", e.TemplateName, e.Reason)
}

// NewInvalidTemplateError creates a new invalid template error
func NewInvalidTemplateError(templateName, reason string) *ErrInvalidTemplate {
	return &ErrInvalidTemplate{
		TemplateName: templateName,
		Reason:       reason,
	}
}

// ErrPDFFontMissing indicates a required font is not available
type ErrPDFFontMissing struct {
	// FontName is the missing font
	FontName string
}

func (e *ErrPDFFontMissing) Error() string {
	return fmt.Sprintf("required PDF font not available: %s", e.FontName)
}

// NewPDFFontMissingError creates a new font missing error
func NewPDFFontMissingError(fontName string) *ErrPDFFontMissing {
	return &ErrPDFFontMissing{FontName: fontName}
}

// ErrPDFStorage indicates a failure storing the generated PDF
type ErrPDFStorage struct {
	// Location where storage was attempted
	Location string
	// Cause is the underlying error
	Cause error
}

func (e *ErrPDFStorage) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("failed to store PDF at %s: %v", e.Location, e.Cause)
	}
	return fmt.Sprintf("failed to store PDF at %s", e.Location)
}

func (e *ErrPDFStorage) Unwrap() error {
	return e.Cause
}

// NewPDFStorageError creates a new PDF storage error
func NewPDFStorageError(location string, cause error) *ErrPDFStorage {
	return &ErrPDFStorage{
		Location: location,
		Cause:    cause,
	}
}
