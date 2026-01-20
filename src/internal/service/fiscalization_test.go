package service

import (
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFiscalizationService_ExtractIssuerDataset_ValidInvoice(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour)
	supplierOIB := "12345678901"
	customerOIB := "98765432109"

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  supplierOIB,
			Name: "Supplier d.o.o.",
			Address: models.Address{
				Country: "HR",
				City:    "Zagreb",
			},
		},
		Customer: models.Party{
			OIB:  customerOIB,
			Name: "Customer d.o.o.",
			Address: models.Address{
				Country: "HR",
				City:    "Split",
			},
		},
		Payment: models.Payment{
			Means: "bank_transfer",
			BankAccount: models.BankAccount{
				IBAN: "HR1723600001101234567",
			},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Consulting services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   100.0,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   1000.0,
			},
			{
				ID:          2,
				Description: "Software license",
				Quantity:    1,
				Unit:        "EA",
				UnitPrice:   500.0,
				KPDCode:     "582900",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   500.0,
			},
		},
		Totals: models.InvoiceTotals{
			LineTotal:     1500.0,
			NetAmount:     1500.0,
			TaxTotal:      375.0,
			GrossAmount:   1875.0,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1500.0,
				TaxAmount:     375.0,
			},
		},
		StatusDelivery:           models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
	}

	operatorOIB := "11111111111"

	dataset, err := svc.ExtractIssuerDataset(invoice, operatorOIB)

	require.NoError(t, err)
	assert.NotNil(t, dataset)

	// Verify header
	assert.Equal(t, "2024-001", dataset.InvoiceNumber)
	assert.Equal(t, models.InvoiceTypeStandard, dataset.InvoiceType)
	assert.Equal(t, dueDate, dataset.DueDate)

	// Verify parties
	assert.Equal(t, supplierOIB, dataset.IssuerOIB)
	assert.Equal(t, "Supplier d.o.o.", dataset.IssuerName)
	assert.Equal(t, customerOIB, dataset.RecipientOIB)
	assert.Equal(t, "Customer d.o.o.", dataset.RecipientName)

	// Verify totals
	assert.Equal(t, 1500.0, dataset.TotalNetAmount)
	assert.Equal(t, 375.0, dataset.TotalTaxAmount)
	assert.Equal(t, 1875.0, dataset.TotalGrossAmount)

	// Verify payment
	assert.Equal(t, "bank_transfer", dataset.PaymentMeans)
	assert.Equal(t, "HR1723600001101234567", dataset.BankAccount)

	// Verify KPDs
	assert.Len(t, dataset.LineKPDs, 2)
	assert.Equal(t, "620000", dataset.LineKPDs[0].KPDCode)
	assert.Equal(t, 1000.0, dataset.LineKPDs[0].NetAmount)
	assert.Equal(t, "582900", dataset.LineKPDs[1].KPDCode)
	assert.Equal(t, 500.0, dataset.LineKPDs[1].NetAmount)

	// Verify tax breakdown
	assert.Len(t, dataset.TaxBreakdown, 1)
	assert.Equal(t, models.VATCategoryStandard, dataset.TaxBreakdown[0].Category)
	assert.Equal(t, 25.0, dataset.TaxBreakdown[0].Rate)
	assert.Equal(t, 1500.0, dataset.TaxBreakdown[0].TaxableAmount)
	assert.Equal(t, 375.0, dataset.TaxBreakdown[0].TaxAmount)

	// Verify operator
	assert.Equal(t, operatorOIB, dataset.OperatorOIB)
}

func TestFiscalizationService_ExtractIssuerDataset_MissingDueDate(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	invoice := &models.Invoice{
		ID:                      "INV-001",
		TenantID:                "tenant-1",
		Direction:               models.InvoiceDirectionOutbound,
		Type:                    models.InvoiceTypeStandard,
		InvoiceNumber:           "2024-001",
		IssueDate:               time.Now(),
		DueDate:                 nil, // Missing
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:        1,
				KPDCode:   "620000",
				VATRate:   25.0,
				NetAmount: 1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   250.0,
			GrossAmount: 1250.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	assert.Error(t, err)
	var missingDueErr *errors.ErrFiscalizationMissingDueDate
	assert.ErrorAs(t, err, &missingDueErr)
	assert.Equal(t, "INV-001", missingDueErr.InvoiceID)
}

func TestFiscalizationService_ExtractIssuerDataset_IncompleteKPD(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:                      "INV-001",
		TenantID:                "tenant-1",
		Direction:               models.InvoiceDirectionOutbound,
		Type:                    models.InvoiceTypeStandard,
		InvoiceNumber:           "2024-001",
		IssueDate:               time.Now(),
		DueDate:                 &dueDate,
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:        1,
				KPDCode:   "620000", // Has KPD
				VATRate:   25.0,
				NetAmount: 1000.0,
			},
			{
				ID:        2,
				// Missing KPD
				VATRate:   25.0,
				NetAmount: 500.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1500.0,
			TaxTotal:   375.0,
			GrossAmount: 1875.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	assert.Error(t, err)
	var incompleteKPDErr *errors.ErrFiscalizationIncompleteKPD
	assert.ErrorAs(t, err, &incompleteKPDErr)
	assert.Equal(t, "INV-001", incompleteKPDErr.InvoiceID)
	assert.Contains(t, incompleteKPDErr.MissingLines, 2)
}

func TestFiscalizationService_ExtractIssuerDataset_MissingCustomerOIB(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:                      "INV-001",
		TenantID:                "tenant-1",
		Direction:               models.InvoiceDirectionOutbound,
		Type:                    models.InvoiceTypeStandard,
		InvoiceNumber:           "2024-001",
		IssueDate:               time.Now(),
		DueDate:                 &dueDate,
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			// Missing OIB
			Name:    "Customer d.o.o.",
			Address: models.Address{Country: "HR"}, // Domestic
		},
		Lines: []models.InvoiceLine{
			{
				ID:        1,
				KPDCode:   "620000",
				VATRate:   25.0,
				NetAmount: 1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   250.0,
			GrossAmount: 1250.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	assert.Error(t, err)
	var missingOIBErr *errors.ErrFiscalizationMissingCustomerOIB
	assert.ErrorAs(t, err, &missingOIBErr)
	assert.Equal(t, "INV-001", missingOIBErr.InvoiceID)
}

func TestFiscalizationService_ExtractIssuerDataset_InboundInvoice(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:        "INV-001",
		TenantID:  "tenant-1",
		Direction: models.InvoiceDirectionInbound, // Inbound
		IssueDate: time.Now(),
		DueDate:   &dueDate,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:        1,
				KPDCode:   "620000",
				VATRate:   25.0,
				NetAmount: 1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   250.0,
			GrossAmount: 1250.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	assert.Error(t, err)
	var notReadyErr *errors.ErrFiscalizationInvoiceNotReady
	assert.ErrorAs(t, err, &notReadyErr)
	assert.Contains(t, notReadyErr.Reason, "outbound")
}

func TestFiscalizationService_ExtractIssuerDataset_AlreadyFiscalized(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:                      "INV-001",
		TenantID:                "tenant-1",
		Direction:               models.InvoiceDirectionOutbound,
		Type:                    models.InvoiceTypeStandard,
		InvoiceNumber:           "2024-001",
		IssueDate:               time.Now(),
		DueDate:                 &dueDate,
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusAccepted, // Already fiscalized
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:        1,
				KPDCode:   "620000",
				VATRate:   25.0,
				NetAmount: 1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   250.0,
			GrossAmount: 1250.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	assert.Error(t, err)
	var notReadyErr *errors.ErrFiscalizationInvoiceNotReady
	assert.ErrorAs(t, err, &notReadyErr)
	assert.Contains(t, notReadyErr.Reason, "already fiscalized")
}

func TestFiscalizationService_ExtractIssuerDataset_InvalidTaxBreakdown(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-001",
		IssueDate:     time.Now(),
		DueDate:       &dueDate,
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:        1,
				KPDCode:   "620000",
				VATRate:   25.0,
				NetAmount: 1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   999.0, // Wrong! Should be 250
			GrossAmount: 1999.0,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1000.0,
				TaxAmount:     250.0, // Correct calculation
			},
		},
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	assert.Error(t, err)
	var invalidTaxErr *errors.ErrFiscalizationInvalidTaxBreakdown
	assert.ErrorAs(t, err, &invalidTaxErr)
	assert.Equal(t, "INV-001", invalidTaxErr.InvoiceID)
}

func TestFiscalizationService_ExtractIssuerDataset_ReverseCharge(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   100.0,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryReverseCharge, // Reverse charge
				VATRate:     0.0,
				NetAmount:   1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   0.0,
			GrossAmount: 1000.0,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryReverseCharge,
				Rate:          0.0,
				TaxableAmount: 1000.0,
				TaxAmount:     0.0,
			},
		},
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
	}

	dataset, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	require.NoError(t, err)
	assert.True(t, dataset.IsReverseCharge)
	assert.False(t, dataset.IsIntraEU)
	assert.False(t, dataset.IsSelfBilling)
}

func TestFiscalizationService_ExtractIssuerDataset_IntraEU(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"}, // Croatia
		},
		Customer: models.Party{
			Name: "Customer GmbH",
			Address: models.Address{Country: "DE"}, // Germany (EU)
			VATNumber: "DE123456789",
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Goods",
				Quantity:    1,
				Unit:        "EA",
				UnitPrice:   1000.0,
				KPDCode:     "582900",
				VATCategory: models.VATCategoryIntraEU,
				VATRate:     0.0,
				NetAmount:   1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   0.0,
			GrossAmount: 1000.0,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryIntraEU,
				Rate:          0.0,
				TaxableAmount: 1000.0,
				TaxAmount:     0.0,
			},
		},
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
	}

	dataset, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	require.NoError(t, err)
	assert.False(t, dataset.IsReverseCharge)
	assert.True(t, dataset.IsIntraEU)
	assert.False(t, dataset.IsSelfBilling)
	assert.Equal(t, "DE123456789", dataset.RecipientOIB)
}

func TestFiscalizationService_ExtractIssuerDataset_SelfBilling(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour)

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeSelfBilling, // Self-billing
		InvoiceNumber: "2024-001",
		IssueDate:     now,
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Customer d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Lines: []models.InvoiceLine{
			{
				ID:          1,
				Description: "Services",
				Quantity:    10,
				Unit:        "HUR",
				UnitPrice:   100.0,
				KPDCode:     "620000",
				VATCategory: models.VATCategoryStandard,
				VATRate:     25.0,
				NetAmount:   1000.0,
			},
		},
		Totals: models.InvoiceTotals{
			NetAmount:  1000.0,
			TaxTotal:   250.0,
			GrossAmount: 1250.0,
		},
		TaxBreakdown: []models.TaxBreakdown{
			{
				Category:      models.VATCategoryStandard,
				Rate:          25.0,
				TaxableAmount: 1000.0,
				TaxAmount:     250.0,
			},
		},
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
	}

	dataset, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	require.NoError(t, err)
	assert.False(t, dataset.IsReverseCharge)
	assert.False(t, dataset.IsIntraEU)
	assert.True(t, dataset.IsSelfBilling)
	assert.Equal(t, models.InvoiceTypeSelfBilling, dataset.InvoiceType)
}

func TestFiscalizationService_GenerateRequestID(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	id1 := svc.GenerateRequestID()
	id2 := svc.GenerateRequestID()

	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	assert.NotEqual(t, id1, id2)
	assert.Len(t, id1, 32) // 16 bytes = 32 hex chars
}

func TestFiscalizationService_CalculateRecipientFiscalizationDeadline(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	// Monday 2024-01-15 10:00
	receivedAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	deadline := svc.CalculateRecipientFiscalizationDeadline(receivedAt)

	// Should be 5 working days later (Mon 15 -> Mon 22)
	// Mon 15, Tue 16, Wed 17, Thu 18, Fri 19 = 5 days
	// So deadline should be Fri 19 end of day (or Mon 22 if we count from next day)
	expected := time.Date(2024, 1, 19, 10, 0, 0, 0, time.UTC)

	// Our implementation adds days starting from the next day
	// So from Mon 15:
	// Tue 16 (1), Wed 17 (2), Thu 18 (3), Fri 19 (4), Mon 22 (5)
	// because Sat 20 and Sun 21 are skipped
	expectedWithSkip := time.Date(2024, 1, 22, 10, 0, 0, 0, time.UTC)

	assert.Equal(t, expectedWithSkip, deadline)
}

func TestFiscalizationService_ValidateFiscalizationResponse_Accepted(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	response := &models.FiscalizationResponse{
		ResponseID:     "RESP-001",
		RequestID:      "REQ-001",
		IsAccepted:     true,
		FiscalizationID: "FISK-001",
		JIR:            "JIR-123456",
		SerialNumber:   "SN-789",
		ReceivedAt:     time.Now(),
		ProcessedAt:    time.Now(),
	}

	err := svc.ValidateFiscalizationResponse(response, "REQ-001")

	assert.NoError(t, err)
}

func TestFiscalizationService_ValidateFiscalizationResponse_Rejected(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	response := &models.FiscalizationResponse{
		ResponseID:     "RESP-001",
		RequestID:      "REQ-001",
		IsAccepted:     false,
		RejectReason:   "Invalid OIB format",
		ReceivedAt:     time.Now(),
		ProcessedAt:    time.Now(),
	}

	err := svc.ValidateFiscalizationResponse(response, "REQ-001")

	assert.NoError(t, err) // Valid response even if rejected
}

func TestFiscalizationService_ValidateFiscalizationResponse_RequestIDMismatch(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	response := &models.FiscalizationResponse{
		ResponseID:     "RESP-001",
		RequestID:      "REQ-999",
		IsAccepted:     true,
		ReceivedAt:     time.Now(),
		ProcessedAt:    time.Now(),
	}

	err := svc.ValidateFiscalizationResponse(response, "REQ-001")

	assert.Error(t, err)
	var invalidRespErr *errors.ErrFiscalizationInvalidResponse
	assert.ErrorAs(t, err, &invalidRespErr)
	assert.Contains(t, invalidRespErr.Reason, "request_id mismatch")
}

func TestFiscalizationService_ValidateFiscalizationResponse_RejectedWithoutReason(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	response := &models.FiscalizationResponse{
		ResponseID:     "RESP-001",
		RequestID:      "REQ-001",
		IsAccepted:     false,
		RejectReason:   "", // Missing reason
		ReceivedAt:     time.Now(),
		ProcessedAt:    time.Now(),
	}

	err := svc.ValidateFiscalizationResponse(response, "REQ-001")

	assert.Error(t, err)
	var invalidRespErr *errors.ErrFiscalizationInvalidResponse
	assert.ErrorAs(t, err, &invalidRespErr)
	assert.Contains(t, invalidRespErr.Reason, "no reason provided")
}

func TestFiscalizationService_ExtractBankAccount_IBAN(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	invoice := &models.Invoice{
		Payment: models.Payment{
			BankAccount: models.BankAccount{
				IBAN: "HR1723600001101234567",
				AccountNumber: "1234567890",
			},
		},
	}

	result := svc.extractBankAccount(invoice)

	assert.Equal(t, "HR1723600001101234567", result)
}

func TestFiscalizationService_ExtractBankAccount_LocalAccount(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	invoice := &models.Invoice{
		Payment: models.Payment{
			BankAccount: models.BankAccount{
				IBAN:          "",
				AccountNumber: "1234567890",
			},
		},
	}

	result := svc.extractBankAccount(invoice)

	assert.Equal(t, "1234567890", result)
}

func TestFiscalizationService_ExtractBankAccount_None(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	invoice := &models.Invoice{
		Payment: models.Payment{
			BankAccount: models.BankAccount{},
		},
	}

	result := svc.extractBankAccount(invoice)

	assert.Equal(t, "", result)
}

func TestFiscalizationService_HasReverseCharge_True(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	invoice := &models.Invoice{
		TaxBreakdown: []models.TaxBreakdown{
			{Category: models.VATCategoryStandard},
			{Category: models.VATCategoryReverseCharge},
		},
	}

	assert.True(t, svc.hasReverseCharge(invoice))
}

func TestFiscalizationService_HasReverseCharge_False(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	invoice := &models.Invoice{
		TaxBreakdown: []models.TaxBreakdown{
			{Category: models.VATCategoryStandard},
		},
	}

	assert.False(t, svc.hasReverseCharge(invoice))
}

func TestFiscalizationService_IsWorkingDay_Weekday(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	// Monday
	monday := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	assert.True(t, svc.isWorkingDay(monday))

	// Wednesday
	wednesday := time.Date(2024, 1, 17, 10, 0, 0, 0, time.UTC)
	assert.True(t, svc.isWorkingDay(wednesday))

	// Friday
	friday := time.Date(2024, 1, 19, 10, 0, 0, 0, time.UTC)
	assert.True(t, svc.isWorkingDay(friday))
}

func TestFiscalizationService_IsWorkingDay_Weekend(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	// Saturday
	saturday := time.Date(2024, 1, 20, 10, 0, 0, 0, time.UTC)
	assert.False(t, svc.isWorkingDay(saturday))

	// Sunday
	sunday := time.Date(2024, 1, 21, 10, 0, 0, 0, time.UTC)
	assert.False(t, svc.isWorkingDay(sunday))
}
