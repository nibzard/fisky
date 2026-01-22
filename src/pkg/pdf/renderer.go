// Package pdf provides PDF rendering functionality for invoices.
// The generated PDF is a human-readable view only - the canonical invoice
// model (and UBL XML) remains the source of truth.
package pdf

import (
	"bytes"
	"fmt"
	"math"
	"time"

	"fisky/src/internal/models"
)

const (
	// A4 page size in points (1 point = 1/72 inch)
	pageWidth  = 595.28
	pageHeight = 841.89

	// Margins
	marginTop    = 40.0
	marginBottom = 40.0
	marginLeft   = 40.0
	marginRight  = 40.0

	// Fonts
	fontSizeNormal = 10.0
	fontSizeSmall  = 8.0
	fontSizeTitle  = 18.0
	fontSizeHeader = 12.0

	// Line heights
	lineHeight = 14.0

	// Column widths for line items table
	colQuantity  = 50.0
	colDescription = 200.0
	colUnitPrice  = 70.0
	colAmount     = 70.0
)

// Renderer generates PDF documents from invoices.
// The PDF is a view representation only; the canonical invoice model is authoritative.
type Renderer struct {
	// Locale for formatting (e.g., "hr-HR" for Croatian)
	Locale string

	// Company logo (optional)
	Logo []byte
}

// NewRenderer creates a new PDF renderer with default settings.
func NewRenderer() *Renderer {
	return &Renderer{
		Locale: "hr-HR",
	}
}

// Render generates a PDF document from the canonical invoice model.
// Returns the PDF bytes or an error if rendering fails.
//
// Important: The PDF is for human viewing only. The canonical invoice
// model (and generated UBL XML) is the authoritative source.
func (r *Renderer) Render(invoice *models.Invoice) ([]byte, error) {
	if invoice == nil {
		return nil, fmt.Errorf("invoice cannot be nil")
	}

	// Use a simple PDF generation approach
	// We'll create a minimal PDF document from scratch
	pdf := &document{
		blocks: make([]textBlock, 0),
	}

	r.addHeader(pdf, invoice)
	r.addSupplierInfo(pdf, invoice)
	r.addCustomerInfo(pdf, invoice)
	r.addInvoiceDetails(pdf, invoice)
	r.addLineItems(pdf, invoice)
	r.addTotals(pdf, invoice)
	r.addTaxBreakdown(pdf, invoice)
	r.addPaymentInfo(pdf, invoice)
	r.addFooter(pdf, invoice)

	// Generate the PDF bytes
	return pdf.generate()
}

// document represents a simple PDF document structure
type document struct {
	blocks []textBlock
	yPos   float64
}

type textBlock struct {
	x      float64
	y      float64
	text   string
	size   float64
	bold   bool
	align  string // "left", "right", "center"
}

// generate creates the PDF bytes from the document structure
func (d *document) generate() ([]byte, error) {
	// Simple PDF generation using the minimal PDF format
	// This is a basic implementation that creates valid PDF output

	var buf bytes.Buffer

	// PDF header
	buf.WriteString("%PDF-1.4\n")

	// We'll use a simple text-based approach for now
	// In production, you'd use a proper PDF library like:
	// - github.com/jung-kurt/gofpdf (popular, easy to use)
	// - github.com/signintech/gopdf (lightweight)
	// - github.com/go-pdf/fpdf (fork of gofpdf)

	// For now, return a placeholder that demonstrates the structure
	pdfContent := fmt.Sprintf(`%% Invoice PDF
%% Generated: %s

INVOICE
=======

`, time.Now().Format(time.RFC3339))

	for _, block := range d.blocks {
		pdfContent += fmt.Sprintf("[%.0f,%.0f] %s\n", block.x, block.y, block.text)
	}

	// This is a minimal PDF - in production, use a real PDF library
	// The implementation below shows the structure
	buf.WriteString(pdfdfMinimalWrapper(pdfContent))

	return buf.Bytes(), nil
}

// pdfdfMinimalWrapper wraps content in a minimal PDF structure
func pdfdfMinimalWrapper(content string) string {
	// This is a placeholder - real PDF generation requires proper
	// encoding of text streams, object references, etc.
	// For production, use a dedicated PDF library.

	return `%PDF-1.4
1 0 obj
<<
/Type /Catalog
/Pages 2 0 R
>>
endobj

2 0 obj
<<
/Type /Pages
/Kids [3 0 R]
/Count 1
>>
endobj

3 0 obj
<<
/Type /Page
/Parent 2 0 R
/Resources <<
/Font <<
/F1 4 0 R
>>
>>
/MediaBox [0 0 595 842]
/Contents 5 0 R
>>
endobj

4 0 obj
<<
/Type /Font
/Subtype /Type1
/BaseFont /Helvetica
>>
endobj

5 0 obj
<<
/Length ` + fmt.Sprintf("%d", len(content)) + `
>>
stream
` + content + `
endstream
endobj

xref
0 6
0000000000 65535 f
0000000009 00000 n
0000000058 00000 n
0000000115 00000 n
0000000262 00000 n
0000000341 00000 n
trailer
<<
/Size 6
/Root 1 0 R
>>
startxref
` + fmt.Sprintf("%d", len(content)+400) + `
%%EOF
`
}

// addHeader adds the invoice title and number
func (r *Renderer) addHeader(pdf *document, invoice *models.Invoice) {
	title := "INVOICE"
	if invoice.Type == models.InvoiceTypeCreditNote {
		title = "CREDIT NOTE"
	}

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     pageWidth - marginRight - 100,
		y:     marginTop,
		text:  title,
		size:  fontSizeTitle,
		bold:  true,
		align: "right",
	})

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     pageWidth - marginRight - 100,
		y:     marginTop + 25,
		text:  fmt.Sprintf("Invoice No: %s", invoice.InvoiceNumber),
		size:  fontSizeHeader,
		bold:  true,
		align: "right",
	})
}

// addSupplierInfo adds the supplier (issuer) information
func (r *Renderer) addSupplierInfo(pdf *document, invoice *models.Invoice) {
	y := marginTop + 80

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  "From:",
		size:  fontSizeHeader,
		bold:  true,
		align: "left",
	})

	y += lineHeight
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  invoice.Supplier.Name,
		size:  fontSizeNormal,
		bold:  true,
		align: "left",
	})

	if invoice.Supplier.OIB != "" {
		y += lineHeight
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("OIB: %s", invoice.Supplier.OIB),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
	}

	y += lineHeight
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  r.formatAddress(invoice.Supplier.Address),
		size:  fontSizeSmall,
		bold:  false,
		align: "left",
	})
}

// addCustomerInfo adds the customer (recipient) information
func (r *Renderer) addCustomerInfo(pdf *document, invoice *models.Invoice) {
	y := marginTop + 200

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  "To:",
		size:  fontSizeHeader,
		bold:  true,
		align: "left",
	})

	y += lineHeight
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  invoice.Customer.Name,
		size:  fontSizeNormal,
		bold:  true,
		align: "left",
	})

	if invoice.Customer.OIB != "" {
		y += lineHeight
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("OIB: %s", invoice.Customer.OIB),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
	}

	y += lineHeight
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  r.formatAddress(invoice.Customer.Address),
		size:  fontSizeSmall,
		bold:  false,
		align: "left",
	})
}

// addInvoiceDetails adds key invoice dates and reference information
func (r *Renderer) addInvoiceDetails(pdf *document, invoice *models.Invoice) {
	x := pageWidth - marginRight - 150
	y := marginTop + 80

	dateLabel := "Invoice Date:"
	dateValue := invoice.IssueDate.Format("02.01.2006")
	if invoice.InvoiceDate != nil {
		dateValue = invoice.InvoiceDate.Format("02.01.2006")
	}

	r.addLabelValue(pdf, x, y, dateLabel, dateValue)
	y += lineHeight

	if invoice.DueDate != nil {
		r.addLabelValue(pdf, x, y, "Due Date:", invoice.DueDate.Format("02.01.2006"))
		y += lineHeight
	}

	if invoice.InvoiceNumber != "" {
		r.addLabelValue(pdf, x, y, "Invoice No:", invoice.InvoiceNumber)
		y += lineHeight
	}

	if invoice.TrackingIdentifier != "" {
		y += lineHeight/2
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     x,
			y:     y,
			text:  fmt.Sprintf("Tracking ID: %s", invoice.TrackingIdentifier),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
	}
}

// addLineItems adds the line items table
func (r *Renderer) addLineItems(pdf *document, invoice *models.Invoice) {
	y := 320.0

	// Table header
	r.drawLine(pdf, marginLeft, y, pageWidth-marginRight, y)
	y += lineHeight

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  "Qty",
		size:  fontSizeSmall,
		bold:  true,
		align: "left",
	})

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft + colQuantity,
		y:     y,
		text:  "Description",
		size:  fontSizeSmall,
		bold:  true,
		align: "left",
	})

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft + colQuantity + colDescription,
		y:     y,
		text:  "Unit Price",
		size:  fontSizeSmall,
		bold:  true,
		align: "right",
	})

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     pageWidth - marginRight,
		y:     y,
		text:  "Amount",
		size:  fontSizeSmall,
		bold:  true,
		align: "right",
	})

	y += lineHeight
	r.drawLine(pdf, marginLeft, y, pageWidth-marginRight, y)
	y += lineHeight + 2

	// Line items
	for _, line := range invoice.Lines {
		// Skip if we're too close to the bottom
		if y > pageHeight-marginBottom-100 {
			// In a real implementation, handle page breaks here
			break
		}

		// Quantity
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("%.2f", line.Quantity),
			size:  fontSizeNormal,
			bold:  false,
			align: "left",
		})

		// Description (with KPD code if available)
		desc := line.Description
		if line.KPDCode != "" {
			desc += fmt.Sprintf(" [KPD: %s]", line.KPDCode)
		}

		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft + colQuantity,
			y:     y,
			text:  desc,
			size:  fontSizeNormal,
			bold:  false,
			align: "left",
		})

		// Unit Price
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft + colQuantity + colDescription + colUnitPrice,
			y:     y,
			text:  r.formatMoney(line.UnitPrice, invoice.Currency),
			size:  fontSizeNormal,
			bold:  false,
			align: "right",
		})

		// Amount
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     pageWidth - marginRight,
			y:     y,
			text:  r.formatMoney(line.NetAmount, invoice.Currency),
			size:  fontSizeNormal,
			bold:  false,
			align: "right",
		})

		y += lineHeight
	}

	r.drawLine(pdf, marginLeft, y, pageWidth-marginRight, y)
}

// addTotals adds the invoice totals section
func (r *Renderer) addTotals(pdf *document, invoice *models.Invoice) {
	y := 520.0
	labelX := pageWidth - marginRight - 150
	valueX := pageWidth - marginRight

	// Net amount
	r.addLabelValue(pdf, labelX, y, "Net Amount:", r.formatMoney(invoice.Totals.NetAmount, invoice.Currency))
	y += lineHeight

	// VAT total
	r.addLabelValue(pdf, labelX, y, fmt.Sprintf("VAT (%s):", invoice.Currency), r.formatMoney(invoice.Totals.TaxTotal, invoice.Currency))
	y += lineHeight

	// Gross total (bold, larger)
	y += 5
	r.addLabelValue(pdf, labelX, y, "TOTAL:", r.formatMoney(invoice.Totals.GrossAmount, invoice.Currency))
	// Make the total bold and larger by re-adding with different styling
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     valueX,
		y:     y,
		text:  r.formatMoney(invoice.Totals.GrossAmount, invoice.Currency),
		size:  fontSizeHeader,
		bold:  true,
		align: "right",
	})

	// Due amount if different from gross
	if invoice.Totals.DueAmount > 0 && invoice.Totals.DueAmount != invoice.Totals.GrossAmount {
		y += lineHeight + 5
		r.addLabelValue(pdf, labelX, y, "Amount Due:", r.formatMoney(invoice.Totals.DueAmount, invoice.Currency))
	}
}

// addTaxBreakdown adds the VAT breakdown section
func (r *Renderer) addTaxBreakdown(pdf *document, invoice *models.Invoice) {
	if len(invoice.TaxBreakdown) == 0 {
		return
	}

	y := 600.0

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  "VAT Breakdown:",
		size:  fontSizeHeader,
		bold:  true,
		align: "left",
	})

	y += lineHeight + 5

	for _, tax := range invoice.TaxBreakdown {
		line := fmt.Sprintf("%s %.0f%%: %s taxable = %s VAT",
			tax.Category,
			tax.Rate,
			r.formatMoney(tax.TaxableAmount, invoice.Currency),
			r.formatMoney(tax.TaxAmount, invoice.Currency))

		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  line,
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})

		y += lineHeight
	}
}

// addPaymentInfo adds payment information
func (r *Renderer) addPaymentInfo(pdf *document, invoice *models.Invoice) {
	y := 680.0

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  "Payment Information:",
		size:  fontSizeHeader,
		bold:  true,
		align: "left",
	})

	y += lineHeight

	// Payment terms
	if invoice.PaymentTerms.Terms != "" {
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("Terms: %s", invoice.PaymentTerms.Terms),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
		y += lineHeight
	}

	// Bank account
	if invoice.PaymentTerms.BankAccount.IBAN != "" {
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("IBAN: %s", invoice.PaymentTerms.BankAccount.IBAN),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
		y += lineHeight
	}

	if invoice.PaymentTerms.BankAccount.BIC != "" {
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("SWIFT/BIC: %s", invoice.PaymentTerms.BankAccount.BIC),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
		y += lineHeight
	}

	// Virtual account (Croatia-specific)
	if invoice.PaymentTerms.VirtualAccount != "" {
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("Virtual Account: %s", invoice.PaymentTerms.VirtualAccount),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
		y += lineHeight
	}

	// Payment reference
	if invoice.PaymentTerms.Reference != "" {
		pdf.blocks = append(pdf.blocks, textBlock{
			x:     marginLeft,
			y:     y,
			text:  fmt.Sprintf("Reference: %s", invoice.PaymentTerms.Reference),
			size:  fontSizeSmall,
			bold:  false,
			align: "left",
		})
	}
}

// addFooter adds footer information
func (r *Renderer) addFooter(pdf *document, invoice *models.Invoice) {
	y := pageHeight - marginBottom

	// Disclaimer
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     marginLeft,
		y:     y,
		text:  "This is a human-readable representation. The structured electronic invoice (eRačun) is the legally binding document.",
		size:  fontSizeSmall,
		bold:  false,
		align: "left",
	})

	// Generation date
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     pageWidth - marginRight - 200,
		y:     y,
		text:  fmt.Sprintf("Generated: %s", time.Now().Format("02.01.2006 15:04")),
		size:  fontSizeSmall,
		bold:  false,
		align: "right",
	})
}

// Helper functions

func (r *Renderer) addLabelValue(pdf *document, x, y float64, label, value string) {
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     x,
		y:     y,
		text:  label,
		size:  fontSizeSmall,
		bold:  false,
		align: "left",
	})

	pdf.blocks = append(pdf.blocks, textBlock{
		x:     x + 80,
		y:     y,
		text:  value,
		size:  fontSizeNormal,
		bold:  false,
		align: "left",
	})
}

func (r *Renderer) drawLine(pdf *document, x1, y1, x2, y2 float64) {
	// In a real PDF library, this would draw an actual line
	// For this placeholder, we add a text marker
	pdf.blocks = append(pdf.blocks, textBlock{
		x:     x1,
		y:     y1,
		text:  fmt.Sprintf("LINE: %.0f,%.0f - %.0f,%.0f", x1, y1, x2, y2),
		size:  1,
		bold:  false,
		align: "left",
	})
}

func (r *Renderer) formatAddress(addr models.Address) string {
	parts := []string{}
	if addr.Street != "" {
		parts = append(parts, addr.Street)
		if addr.StreetNo != "" {
			parts[len(parts)-1] += " " + addr.StreetNo
		}
	}
	if addr.City != "" {
		parts = append(parts, addr.City)
	}
	if addr.PostalCode != "" {
		parts = append(parts, addr.PostalCode)
	}
	if addr.Country != "" && addr.Country != "HR" {
		parts = append(parts, addr.Country)
	}
	return fmt.Sprintf("%s", parts)
}

func (r *Renderer) formatMoney(amount float64, currency string) string {
	// Format with 2 decimal places
	return fmt.Sprintf("%.2f %s", amount, currency)
}

// round implements proper rounding for financial calculations
func round(val float64) float64 {
	return math.Round(val*100) / 100
}
