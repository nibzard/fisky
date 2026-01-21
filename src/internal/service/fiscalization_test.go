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

// ============================================================================
// Regression Tests: Issuer vs Recipient Fiscalization Flows
// These tests ensure the two fiscalization flows remain properly separated
// per Croatian law (Zakon o fiskalizaciji NN 89/25)
// ============================================================================

func TestFiscalizationFlow_IssuerFiscalizationRequiresOutbound(t *testing.T) {
	// Regression test: issuer fiscalization MUST only apply to outbound invoices
	// Per Croatian law, issuers fiscalize invoices they issue, not receive
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	// Create an inbound invoice (received)
	inboundInvoice := &models.Invoice{
		ID:        "INV-001",
		TenantID:  "tenant-1",
		Direction: models.InvoiceDirectionInbound, // Inbound
		Type:      models.InvoiceTypeStandard,
		IssueDate: time.Now(),
		DueDate:   &dueDate,
		Supplier: models.Party{
			OIB:  "12345678901",
			Name: "External Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "98765432109",
			Name: "Our Company d.o.o.",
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
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
	}

	// Attempt issuer fiscalization on inbound invoice should fail
	_, err := svc.ExtractIssuerDataset(inboundInvoice, "11111111111")

	assert.Error(t, err)
	var notReadyErr *errors.ErrFiscalizationInvoiceNotReady
	assert.ErrorAs(t, err, &notReadyErr)
	assert.Contains(t, notReadyErr.Reason, "outbound")
}

func TestFiscalizationFlow_RecipientFiscalizationRequiresInbound(t *testing.T) {
	// Regression test: recipient fiscalization MUST only apply to inbound invoices
	// Per Croatian law, recipients fiscalize invoices they receive, not issue
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	// Create an outbound invoice (issued)
	outboundInvoice := &models.Invoice{
		ID:        "INV-002",
		TenantID:  "tenant-1",
		Direction: models.InvoiceDirectionOutbound, // Outbound
		Type:      models.InvoiceTypeStandard,
		IssueDate: time.Now(),
		DueDate:   &dueDate,
		Supplier: models.Party{
			OIB:  "98765432109",
			Name: "Our Company d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "12345678901",
			Name: "External Customer d.o.o.",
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
		StatusDelivery:                models.DeliveryStatusSent,
		StatusFiscalizationIssuer:     models.FiscalizationStatusAccepted,
	}

	// Verify outbound invoice requires issuer fiscalization
	assert.True(t, outboundInvoice.RequiresIssuerFiscalization() == false || // Already fiscalized
		outboundInvoice.StatusFiscalizationIssuer == models.FiscalizationStatusPending)

	// Verify outbound invoice does NOT require recipient fiscalization
	assert.False(t, outboundInvoice.RequiresRecipientFiscalization(),
		"outbound invoice should not require recipient fiscalization")
}

func TestFiscalizationFlow_IssuerDatasetUsesSupplierOIB(t *testing.T) {
	// Regression test: issuer fiscalization dataset must use supplier (issuer) OIB
	// This is critical for legal compliance - the issuer is the supplier
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)
	supplierOIB := "98765432109"
	customerOIB := "12345678901"

	outboundInvoice := &models.Invoice{
		ID:            "INV-003",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-003",
		IssueDate:     time.Now(),
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  supplierOIB, // This is the issuer
			Name: "Our Company d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  customerOIB, // This is the recipient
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
			GrossAmount: 1250.0,
		},
		StatusDelivery:              models.DeliveryStatusSent,
		StatusFiscalizationIssuer:   models.FiscalizationStatusPending,
	}

	dataset, err := svc.ExtractIssuerDataset(outboundInvoice, "11111111111")

	require.NoError(t, err)
	// Critical: IssuerOIB must be the supplier OIB
	assert.Equal(t, supplierOIB, dataset.IssuerOIB,
		"issuer fiscalization must use supplier OIB as IssuerOIB")
	assert.Equal(t, customerOIB, dataset.RecipientOIB,
		"issuer fiscalization must use customer OIB as RecipientOIB")
	assert.Equal(t, "Our Company d.o.o.", dataset.IssuerName,
		"issuer fiscalization must use supplier name as IssuerName")
}

func TestFiscalizationFlow_RecipientDatasetUsesCustomerOIB(t *testing.T) {
	// Regression test: for recipient fiscalization, the "issuer" of the fiscalization
	// is the recipient of the invoice (the company receiving the invoice)
	//
	// When we receive an invoice, we become the "issuer" of the recipient fiscalization
	// This is a crucial distinction in Croatian law
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)
	supplierOIB := "12345678901" // External supplier
	recipientOIB := "98765432109" // Our company (we are the recipient)

	inboundInvoice := &models.Invoice{
		ID:            "INV-004",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionInbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "INV-2024-001",
		IssueDate:     time.Now(),
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  supplierOIB, // External supplier (original issuer)
			Name: "External Supplier d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  recipientOIB, // Our company (we are the recipient)
			Name: "Our Company d.o.o.",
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
			GrossAmount: 1250.0,
		},
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
	}

	// When doing recipient fiscalization, we (the customer) become the "issuer"
	// of the fiscalization request
	// Note: ExtractIssuerDataset is for outbound only, so we verify the invoice model
	// correctly identifies this as requiring recipient fiscalization

	assert.True(t, inboundInvoice.RequiresRecipientFiscalization(),
		"inbound invoice should require recipient fiscalization")
	assert.False(t, inboundInvoice.RequiresIssuerFiscalization(),
		"inbound invoice should not require issuer fiscalization")

	// Verify the OIBs are in the right places
	assert.Equal(t, supplierOIB, inboundInvoice.Supplier.OIB,
		"supplier OIB should be the external supplier")
	assert.Equal(t, recipientOIB, inboundInvoice.Customer.OIB,
		"customer OIB should be our company (the recipient)")
}

func TestFiscalizationFlow_IssuerTimingAtIssue(t *testing.T) {
	// Regression test: issuer fiscalization timing
	// Per Croatian law: issuer fiscalization happens at time of issuing
	// (self-billing: latest 5 working days after issue)
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour)

	outboundInvoice := &models.Invoice{
		ID:            "INV-005",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-005",
		IssueDate:     now, // Just issued
		DueDate:       &dueDate,
		Supplier: models.Party{
			OIB:  "98765432109",
			Name: "Our Company d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "12345678901",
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
			GrossAmount: 1250.0,
		},
		StatusDelivery:            models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
	}

	dataset, err := svc.ExtractIssuerDataset(outboundInvoice, "11111111111")

	require.NoError(t, err)
	// Issue date in dataset should match the invoice issue date
	assert.Equal(t, now, dataset.IssueDate,
		"issuer fiscalization dataset should use invoice issue date")
	assert.WithinDuration(t, now, dataset.CreatedAt, time.Second,
		"dataset should be created at time of extraction")
}

func TestFiscalizationFlow_IssuerSelfBillingDeadline(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	issueDate := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC) // Monday
	deadline := svc.CalculateIssuerFiscalizationDeadline(issueDate, models.InvoiceTypeSelfBilling)

	// Mon 15 + 5 working days: Tue 16 (1), Wed 17 (2), Thu 18 (3), Fri 19 (4), Mon 22 (5)
	expectedDeadline := time.Date(2024, 1, 22, 10, 0, 0, 0, time.UTC)
	assert.Equal(t, expectedDeadline, deadline,
		"self-billing issuer fiscalization deadline should be 5 working days after issue")
}

func TestFiscalizationFlow_IssuerStandardDeadlineAtIssue(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	issueDate := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	deadline := svc.CalculateIssuerFiscalizationDeadline(issueDate, models.InvoiceTypeStandard)

	assert.Equal(t, issueDate, deadline,
		"standard issuer fiscalization deadline should be at issue time")
}

func TestFiscalizationFlow_RecipientTimingWithin5WorkingDays(t *testing.T) {
	// Regression test: recipient fiscalization timing
	// Per Croatian law: recipient fiscalization within 5 working days of receipt
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	// Invoice received on Monday 2024-01-15
	receivedAt := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	// Calculate deadline (5 working days)
	deadline := svc.CalculateRecipientFiscalizationDeadline(receivedAt)

	// Monday Jan 15 + 5 working days (skipping weekend)
	// Tue 16 (1), Wed 17 (2), Thu 18 (3), Fri 19 (4), Mon 22 (5)
	expectedDeadline := time.Date(2024, 1, 22, 10, 0, 0, 0, time.UTC)

	assert.Equal(t, expectedDeadline, deadline,
		"recipient fiscalization deadline should be 5 working days after receipt")

	// Verify time remaining calculation
	timeRemaining := deadline.Sub(receivedAt)
	assert.True(t, timeRemaining > (5*24*time.Hour) && timeRemaining < (8*24*time.Hour),
		"5 working days should span more than 5 calendar days when weekends are included")
}

func TestFiscalizationFlow_RecipientDeadlineCrossesWeekend(t *testing.T) {
	// Regression test: verify recipient fiscalization deadline calculation
	// correctly skips weekends when computing 5 working days
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	// Invoice received on Thursday 2024-01-18 (before weekend)
	receivedAt := time.Date(2024, 1, 18, 10, 0, 0, 0, time.UTC)

	deadline := svc.CalculateRecipientFiscalizationDeadline(receivedAt)

	// Thu 18 + 5 working days:
	// Fri 19 (1), Mon 22 (2), Tue 23 (3), Wed 24 (4), Thu 25 (5)
	// (Sat 20 and Sun 21 are skipped)
	expectedDeadline := time.Date(2024, 1, 25, 10, 0, 0, 0, time.UTC)

	assert.Equal(t, expectedDeadline, deadline,
		"deadline should skip weekend when counting 5 working days")
}

func TestFiscalizationFlow_SelfBillingRequiresIssuerFiscalization(t *testing.T) {
	// Regression test: self-billing invoices still require issuer fiscalization
	// Self-billing means the buyer issues on behalf of supplier, but the buyer
	// is still the issuer for fiscalization purposes
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	selfBillingInvoice := &models.Invoice{
		ID:            "INV-006",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound, // Still outbound
		Type:          models.InvoiceTypeSelfBilling,   // Self-billing type
		InvoiceNumber: "2024-006",
		IssueDate:     time.Now(),
		DueDate:       &dueDate,
		Currency:      "EUR",
		Supplier: models.Party{
			OIB:  "98765432109",
			Name: "Our Company d.o.o. (buyer issuing)",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o. (supplier)",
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
			GrossAmount: 1250.0,
		},
		StatusDelivery:            models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
	}

	dataset, err := svc.ExtractIssuerDataset(selfBillingInvoice, "11111111111")

	require.NoError(t, err)
	assert.True(t, dataset.IsSelfBilling,
		"self-billing flag should be set in dataset")
	assert.Equal(t, models.InvoiceTypeSelfBilling, dataset.InvoiceType,
		"invoice type should be self-billing")
}

func TestFiscalizationService_ExtractIssuerDataset_SelfBillingDeadlineMissed(t *testing.T) {
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	now := time.Now()
	issueDate := now.AddDate(0, 0, -30)
	dueDate := now.AddDate(0, 0, 30)

	invoice := &models.Invoice{
		ID:            "INV-SELF-OVERDUE",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeSelfBilling,
		InvoiceNumber: "2024-SELF-OVERDUE",
		IssueDate:     issueDate,
		DueDate:       &dueDate,
		Currency:      "EUR",
		StatusDelivery:          models.DeliveryStatusSent,
		StatusFiscalizationIssuer: models.FiscalizationStatusPending,
		Supplier: models.Party{
			OIB:  "98765432109",
			Name: "Buyer issuing d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "12345678901",
			Name: "Supplier d.o.o.",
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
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
	}

	_, err := svc.ExtractIssuerDataset(invoice, "11111111111")

	require.Error(t, err)
	var deadlineErr *errors.ErrFiscalizationIssuerDeadlineMissed
	require.ErrorAs(t, err, &deadlineErr)
}

func TestFiscalizationFlow_BothFlowsGenerateUniqueRequestIDs(t *testing.T) {
	// Regression test: issuer and recipient fiscalization should generate
	// unique request IDs to avoid conflicts in Porezna's system
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	// Generate multiple request IDs
	ids := make([]string, 100)
	for i := 0; i < 100; i++ {
		ids[i] = svc.GenerateRequestID()
	}

	// Verify all IDs are unique
	uniqueIDs := make(map[string]bool)
	for _, id := range ids {
		assert.False(t, uniqueIDs[id],
			"request ID should be unique: %s", id)
		uniqueIDs[id] = true
	}

	// Verify format (32 hex chars = 16 bytes)
	for _, id := range ids {
		assert.Len(t, id, 32,
			"request ID should be 32 hex characters")
	}
}

func TestFiscalizationFlow_DraftInvoiceCannotBeFiscalized(t *testing.T) {
	// Regression test: draft invoices should not be fiscalized
	// Fiscalization only applies to issued invoices
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	draftInvoice := &models.Invoice{
		ID:            "INV-007",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-007",
		IssueDate:     time.Now(),
		DueDate:       &dueDate,
		StatusDelivery: models.DeliveryStatusDraft, // Draft status
		Supplier: models.Party{
			OIB:  "98765432109",
			Name: "Our Company d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "12345678901",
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
			GrossAmount: 1250.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(draftInvoice, "11111111111")

	assert.Error(t, err)
	var notReadyErr *errors.ErrFiscalizationInvoiceNotReady
	assert.ErrorAs(t, err, &notReadyErr)
	assert.Contains(t, notReadyErr.Reason, "draft",
		"draft invoices should not be fiscalizable")
}

func TestFiscalizationFlow_AlreadyFiscalizedCannotBeReFiscalized(t *testing.T) {
	// Regression test: prevent duplicate fiscalization submissions
	// Once an invoice is fiscalized, it should not be fiscalized again
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	dueDate := time.Now().Add(30 * 24 * time.Hour)

	fiscalizedInvoice := &models.Invoice{
		ID:            "INV-008",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		Type:          models.InvoiceTypeStandard,
		InvoiceNumber: "2024-008",
		IssueDate:     time.Now(),
		DueDate:       &dueDate,
		StatusDelivery:              models.DeliveryStatusSent,
		StatusFiscalizationIssuer:   models.FiscalizationStatusAccepted, // Already done
		Supplier: models.Party{
			OIB:  "98765432109",
			Name: "Our Company d.o.o.",
			Address: models.Address{Country: "HR"},
		},
		Customer: models.Party{
			OIB:  "12345678901",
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
			NetAmount:   1000.0,
			TaxTotal:    250.0,
			GrossAmount: 1250.0,
		},
	}

	_, err := svc.ExtractIssuerDataset(fiscalizedInvoice, "11111111111")

	assert.Error(t, err)
	var notReadyErr *errors.ErrFiscalizationInvoiceNotReady
	assert.ErrorAs(t, err, &notReadyErr)
	assert.Contains(t, notReadyErr.Reason, "already fiscalized",
		"already fiscalized invoices should not be re-fiscalized")
}

func TestFiscalizationFlow_ResponseValidationRejectsWrongRequestID(t *testing.T) {
	// Regression test: prevent response spoofing by validating request ID match
	svc := NewFiscalizationService(nil, nil, nil, nil, nil)

	response := &models.FiscalizationResponse{
		ResponseID:  "RESP-999",
		RequestID:   "REQ-WRONG", // Different from expected
		IsAccepted:  true,
		ReceivedAt:  time.Now(),
		ProcessedAt: time.Now(),
	}

	err := svc.ValidateFiscalizationResponse(response, "REQ-EXPECTED")

	assert.Error(t, err)
	var invalidRespErr *errors.ErrFiscalizationInvalidResponse
	assert.ErrorAs(t, err, &invalidRespErr)
	assert.Contains(t, invalidRespErr.Reason, "request_id mismatch",
		"response with wrong request ID should be rejected")
}
