package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

// FiscalizationService handles fiscalization dataset extraction and validation
// for Croatian eRačun compliance per Zakon o fiskalizaciji (NN 89/25).
//
// Fiscalization applies to both issuer (at time of issuing) and recipient
// (within 5 working days of receipt) for each eRačun.
type FiscalizationService struct {
	// Dependencies injected at construction
	certService        *CertificateService
	auditLogger        AuditLogger
	invoiceRepo        repo.InvoiceRepository
	fiscalizationRepo  repo.FiscalizationRepository
	client             FiscalizationClient
}

// NewFiscalizationService creates a new fiscalization service
func NewFiscalizationService(
	certService *CertificateService,
	auditLogger AuditLogger,
	invoiceRepo repo.InvoiceRepository,
	fiscalizationRepo repo.FiscalizationRepository,
	client FiscalizationClient,
) *FiscalizationService {
	return &FiscalizationService{
		certService:       certService,
		auditLogger:       auditLogger,
		invoiceRepo:       invoiceRepo,
		fiscalizationRepo: fiscalizationRepo,
		client:            client,
	}
}

// ExtractIssuerDataset extracts the fiscalization dataset for issuer-side fiscalization.
//
// Per Croatian fiscalization law, the dataset must include:
// - Invoice identification (number, type, dates)
// - Issuer and recipient identification (OIB, names)
// - Payment information (bank account, virtual account)
// - Taxable amounts by VAT category/rate (12 categories)
// - Total amounts (net, tax, gross)
// - KPD codes for each line item (mandatory for eRačun)
//
// Returns an error if the invoice is not ready for fiscalization.
func (s *FiscalizationService) ExtractIssuerDataset(invoice *models.Invoice, operatorOIB string) (*models.FiscalizationDataset, error) {
	// Validate invoice is ready for issuer fiscalization
	if err := s.validateForIssuerFiscalization(invoice); err != nil {
		return nil, err
	}

	// Extract and validate each component of the dataset
	dueDate, err := s.extractDueDate(invoice)
	if err != nil {
		return nil, err
	}

	issuerOIB, err := s.extractIssuerOIB(invoice)
	if err != nil {
		return nil, err
	}

	recipientOIB, err := s.extractRecipientOIB(invoice)
	if err != nil {
		return nil, err
	}

	kpds, err := s.extractLineKPDs(invoice)
	if err != nil {
		return nil, err
	}

	taxBreakdown, err := s.extractTaxBreakdown(invoice)
	if err != nil {
		return nil, err
	}

	// Build the fiscalization dataset
	dataset := &models.FiscalizationDataset{
		// Header
		InvoiceNumber: invoice.InvoiceNumber,
		InvoiceType:   invoice.Type,
		IssueDate:     invoice.IssueDate,
		DueDate:       *dueDate,

		// Parties
		IssuerOIB:     issuerOIB,
		IssuerName:    invoice.Supplier.Name,
		RecipientOIB:  recipientOIB,
		RecipientName: invoice.Customer.Name,

		// Currency
		Currency:      invoice.Currency,
		ExchangeRate:  1.0, // Default, will be calculated if currency != EUR

		// Tax breakdown
		TaxBreakdown:  taxBreakdown,

		// Totals
		TotalNetAmount:   invoice.Totals.NetAmount,
		TotalTaxAmount:   invoice.Totals.TaxTotal,
		TotalGrossAmount: invoice.Totals.GrossAmount,

		// Payment
		PaymentMeans:   invoice.PaymentTerms.Means,
		BankAccount:    s.extractBankAccount(invoice),
		VirtualAccount: invoice.PaymentTerms.VirtualAccount,

		// KPD codes
		LineKPDs: kpds,

		// Special flags
		IsReverseCharge: s.hasReverseCharge(invoice),
		IsIntraEU:       s.isIntraEU(invoice),
		IsSelfBilling:   invoice.Type == models.InvoiceTypeSelfBilling,

		// Operator
		OperatorOIB: operatorOIB,

		// Timestamp
		CreatedAt: time.Now(),
	}

	return dataset, nil
}

// validateForIssuerFiscalization checks if an invoice is ready for issuer fiscalization
func (s *FiscalizationService) validateForIssuerFiscalization(invoice *models.Invoice) error {
	// Must be outbound
	if !invoice.IsOutbound() {
		return &errors.ErrFiscalizationInvoiceNotReady{
			InvoiceID: invoice.ID,
			Reason:    "issuer fiscalization only applies to outbound invoices",
		}
	}

	// Must not be a draft
	if invoice.IsDraft() {
		return &errors.ErrFiscalizationInvoiceNotReady{
			InvoiceID: invoice.ID,
			Reason:    "draft invoices cannot be fiscalized",
		}
	}

	// Must not already be fiscalized
	if invoice.IsFiscalized() {
		return &errors.ErrFiscalizationInvoiceNotReady{
			InvoiceID: invoice.ID,
			Reason:    "invoice is already fiscalized",
		}
	}

	// Issue date is required for fiscalization timing rules
	if invoice.IssueDate.IsZero() {
		return &errors.ErrFiscalizationInvoiceNotReady{
			InvoiceID:    invoice.ID,
			MissingField: "issue_date",
		}
	}

	// Self-billing issuer fiscalization must occur within 5 working days of issue
	if invoice.Type == models.InvoiceTypeSelfBilling {
		deadline := s.CalculateIssuerFiscalizationDeadline(invoice.IssueDate, invoice.Type)
		now := time.Now()
		if now.After(deadline) {
			daysOverdue := int(now.Sub(deadline).Hours() / 24)
			return &errors.ErrFiscalizationIssuerDeadlineMissed{
				InvoiceID:   invoice.ID,
				Deadline:    deadline,
				MissedAt:    now,
				DaysOverdue: daysOverdue,
			}
		}
	}

	// Due date is mandatory for fiscalization
	if !invoice.HasDueDate() {
		return &errors.ErrFiscalizationMissingDueDate{InvoiceID: invoice.ID}
	}

	// All lines must have KPD codes
	if !invoice.HasKPDComplete() {
		missingLines := s.findLinesMissingKPD(invoice)
		return &errors.ErrFiscalizationIncompleteKPD{
			InvoiceID:    invoice.ID,
			MissingLines: missingLines,
		}
	}

	// Domestic invoices must have customer OIB
	if invoice.CustomerIsDomestic() && !invoice.CustomerHasOIB() {
		return &errors.ErrFiscalizationMissingCustomerOIB{InvoiceID: invoice.ID}
	}

	return nil
}

// extractDueDate validates and returns the due date
func (s *FiscalizationService) extractDueDate(invoice *models.Invoice) (*time.Time, error) {
	if invoice.DueDate == nil {
		return nil, &errors.ErrFiscalizationMissingDueDate{InvoiceID: invoice.ID}
	}
	return invoice.DueDate, nil
}

// extractIssuerOIB validates and returns the issuer OIB
func (s *FiscalizationService) extractIssuerOIB(invoice *models.Invoice) (string, error) {
	if invoice.Supplier.OIB == "" {
		return "", &errors.ErrFiscalizationDatasetExtraction{
			InvoiceID: invoice.ID,
			Field:     "supplier_oib",
			Reason:    "issuer (supplier) OIB is required for fiscalization",
		}
	}
	return invoice.Supplier.OIB, nil
}

// extractRecipientOIB validates and returns the recipient OIB
func (s *FiscalizationService) extractRecipientOIB(invoice *models.Invoice) (string, error) {
	// Domestic invoices require OIB
	if invoice.CustomerIsDomestic() {
		if invoice.Customer.OIB == "" {
			return "", &errors.ErrFiscalizationMissingCustomerOIB{InvoiceID: invoice.ID}
		}
		return invoice.Customer.OIB, nil
	}

	// Foreign invoices: use VAT number or OIB if available
	if invoice.Customer.OIB != "" {
		return invoice.Customer.OIB, nil
	}
	if invoice.Customer.VATNumber != "" {
		return invoice.Customer.VATNumber, nil
	}

	// For foreign invoices without OIB/VAT, use a placeholder
	// (this may need adjustment based on Porezna specifications)
	return "", &errors.ErrFiscalizationDatasetExtraction{
		InvoiceID: invoice.ID,
		Field:     "customer_oib",
		Reason:    "foreign invoice missing both OIB and VAT number",
	}
}

// extractLineKPDs extracts KPD codes from all invoice lines
func (s *FiscalizationService) extractLineKPDs(invoice *models.Invoice) ([]models.FiscalizationLineKPD, error) {
	kpds := make([]models.FiscalizationLineKPD, 0, len(invoice.Lines))

	for _, line := range invoice.Lines {
		if line.KPDCode == "" {
			return nil, &errors.ErrFiscalizationIncompleteKPD{
				InvoiceID:    invoice.ID,
				MissingLines: []int{line.ID},
			}
		}

		kpds = append(kpds, models.FiscalizationLineKPD{
			LineNumber: line.ID,
			KPDCode:    line.KPDCode,
			NetAmount:  line.NetAmount,
			Description: line.Description,
		})
	}

	return kpds, nil
}

// extractTaxBreakdown extracts and validates VAT breakdown for fiscalization
func (s *FiscalizationService) extractTaxBreakdown(invoice *models.Invoice) ([]models.FiscalizationTaxBreakdown, error) {
	breakdown := make([]models.FiscalizationTaxBreakdown, 0, len(invoice.TaxBreakdown))

	totalTaxFromBreakdown := 0.0

	for _, tb := range invoice.TaxBreakdown {
		taxAmount := tb.TaxableAmount * tb.Rate / 100
		totalTaxFromBreakdown += taxAmount

		breakdown = append(breakdown, models.FiscalizationTaxBreakdown{
			Category:      tb.Category,
			Rate:          tb.Rate,
			TaxableAmount: tb.TaxableAmount,
			TaxAmount:     taxAmount,
		})
	}

	// Validate that the calculated tax total matches the invoice tax total
	// Use a small epsilon for floating point comparison
	epsilon := 0.01
	diff := totalTaxFromBreakdown - invoice.Totals.TaxTotal
	if diff < -epsilon || diff > epsilon {
		return nil, &errors.ErrFiscalizationInvalidTaxBreakdown{
			InvoiceID:     invoice.ID,
			ExpectedTotal: invoice.Totals.TaxTotal,
			ActualTotal:   totalTaxFromBreakdown,
			Explanation:   fmt.Sprintf("tax breakdown total (%.2f) does not match invoice tax total (%.2f), diff: %.2f", totalTaxFromBreakdown, invoice.Totals.TaxTotal, diff),
		}
	}

	return breakdown, nil
}

// extractBankAccount extracts the bank account identifier for fiscalization
func (s *FiscalizationService) extractBankAccount(invoice *models.Invoice) string {
	// Prefer IBAN
	if invoice.PaymentTerms.BankAccount.IBAN != "" {
		return invoice.PaymentTerms.BankAccount.IBAN
	}
	// Fallback to local account number
	if invoice.PaymentTerms.BankAccount.AccountNumber != "" {
		return invoice.PaymentTerms.BankAccount.AccountNumber
	}
	return ""
}

// hasReverseCharge checks if any line uses reverse charge VAT
func (s *FiscalizationService) hasReverseCharge(invoice *models.Invoice) bool {
	for _, tb := range invoice.TaxBreakdown {
		if tb.Category == models.VATCategoryReverseCharge {
			return true
		}
	}
	for _, line := range invoice.Lines {
		if line.VATCategory == models.VATCategoryReverseCharge {
			return true
		}
	}
	return false
}

// isIntraEU checks if this is an intra-EU supply
func (s *FiscalizationService) isIntraEU(invoice *models.Invoice) bool {
	// Intra-EU requires:
	// 1. Supplier is in Croatia (HR)
	// 2. Customer is in EU but not Croatia
	// 3. VAT category is IntraEU

	supplierInHR := invoice.Supplier.Address.Country == "" ||
		invoice.Supplier.Address.Country == "HR"

	customerOutsideHR := invoice.Customer.Address.Country != "" &&
		invoice.Customer.Address.Country != "HR"

	hasIntraEUCategory := false
	for _, tb := range invoice.TaxBreakdown {
		if tb.Category == models.VATCategoryIntraEU {
			hasIntraEUCategory = true
			break
		}
	}

	return supplierInHR && customerOutsideHR && hasIntraEUCategory
}

// findLinesMissingKPD returns the line numbers that are missing KPD codes
func (s *FiscalizationService) findLinesMissingKPD(invoice *models.Invoice) []int {
	missing := make([]int, 0)
	for _, line := range invoice.Lines {
		if line.KPDCode == "" {
			missing = append(missing, line.ID)
		}
	}
	return missing
}

// GenerateRequestID generates a unique fiscalization request ID
func (s *FiscalizationService) GenerateRequestID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// BuildIssuerFiscalizationRequest creates a fiscalization request for submission
func (s *FiscalizationService) BuildIssuerFiscalizationRequest(
	ctx context.Context,
	invoice *models.Invoice,
	operatorOIB string,
	environment string,
) (*models.FiscalizationRequest, error) {
	// Extract dataset
	dataset, err := s.ExtractIssuerDataset(invoice, operatorOIB)
	if err != nil {
		return nil, err
	}

	// Get active fiscalization certificate for tenant
	if s.certService == nil {
		return nil, &errors.ErrFiscalizationCertificateNotAvailable{
			TenantID: invoice.TenantID,
			Reason:   "certificate service not configured",
		}
	}
	cert, err := s.certService.GetFiscalizationCertificate(ctx, invoice.TenantID)
	if err != nil {
		return nil, &errors.ErrFiscalizationCertificateNotAvailable{
			TenantID: invoice.TenantID,
			Reason:   err.Error(),
		}
	}

	request := &models.FiscalizationRequest{
		RequestID:     s.GenerateRequestID(),
		Timestamp:     time.Now(),
		Dataset:       dataset,
		CertificateID: cert.ID,
		Environment:   environment,
	}

	return request, nil
}

// ValidateFiscalizationResponse validates a response from Porezna's fiscalization WS
func (s *FiscalizationService) ValidateFiscalizationResponse(
	response *models.FiscalizationResponse,
	expectedRequestID string,
) error {
	if response.RequestID != expectedRequestID {
		return &errors.ErrFiscalizationInvalidResponse{
			RequestID: expectedRequestID,
			Reason:    fmt.Sprintf("response request_id mismatch: expected %s, got %s", expectedRequestID, response.RequestID),
		}
	}

	if !response.IsAccepted && response.RejectReason == "" {
		return &errors.ErrFiscalizationInvalidResponse{
			RequestID: expectedRequestID,
			Reason:    "response rejected but no reason provided",
		}
	}

	return nil
}

// CalculateRecipientFiscalizationDeadline calculates the deadline for recipient fiscalization
// (5 working days after receipt, excluding weekends and holidays)
func (s *FiscalizationService) CalculateRecipientFiscalizationDeadline(receivedAt time.Time) time.Time {
	return s.addWorkingDays(receivedAt, 5)
}

// CalculateIssuerFiscalizationDeadline calculates the issuer fiscalization deadline.
// Self-billing invoices are allowed within 5 working days of issue; others are due at issue time.
func (s *FiscalizationService) CalculateIssuerFiscalizationDeadline(issueDate time.Time, invoiceType models.InvoiceType) time.Time {
	if invoiceType != models.InvoiceTypeSelfBilling {
		return issueDate
	}
	return s.addWorkingDays(issueDate, 5)
}

func (s *FiscalizationService) addWorkingDays(start time.Time, workingDays int) time.Time {
	deadline := start

	workingDaysAdded := 0
	for workingDaysAdded < workingDays {
		deadline = deadline.AddDate(0, 0, 1)
		if s.isWorkingDay(deadline) {
			workingDaysAdded++
		}
	}

	return deadline
}

// isWorkingDay returns true if the date is a working day (not weekend or holiday)
// TODO: Integrate with Croatian holidays calendar
func (s *FiscalizationService) isWorkingDay(date time.Time) bool {
	// Skip Saturday (6) and Sunday (0)
	weekday := date.Weekday()
	if weekday == time.Saturday || weekday == time.Sunday {
		return false
	}

	// TODO: Add Croatian holidays check
	// Common fixed holidays:
	// - Jan 1: New Year's Day
	// - Jan 6: Epiphany
	// - Easter Monday (variable)
	// - May 1: Labour Day
	// - May 30 (June 8 in 2025): Statehood Day (date varies)
	// - Jun 22: Anti-Fascist Struggle Day
	// - Aug 5: Victory and Homeland Thanksgiving Day
	// - Aug 15: Assumption of Mary
	// - Oct 8: Independence Day
	// - Nov 1: All Saints' Day
	// - Dec 25: Christmas
	// - Dec 26: St. Stephen's Day

	return true
}
