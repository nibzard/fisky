package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
)

func TestFallbackService_InitiateFallback(t *testing.T) {
	service := NewFallbackServiceLite()

	ctx := context.Background()

	tests := []struct {
		name        string
		invoice     *models.Invoice
		req         *FallbackRequest
		wantSuccess bool
		wantStatus  models.DeliveryStatus
		wantErr     bool
	}{
		{
			name: "valid fallback request",
			invoice: &models.Invoice{
				ID:            "INV-001",
				TenantID:      "tenant-1",
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1001",
				IssueDate:     time.Now(),
				Currency:      "EUR",
				StatusDelivery: models.DeliveryStatusReadyToSend,
				StatusReporting: models.ReportingStatusNone,
				Supplier: models.Party{
					OIB:  "12345678901",
					Name: "Test Supplier d.o.o.",
					Address: models.Address{
						Street:     "Ilica 1",
						City:       "Zagreb",
						PostalCode: "10000",
						Country:    "HR",
					},
				},
				Customer: models.Party{
					OIB:  "98765432101",
					Name: "Test Customer d.o.o.",
					Address: models.Address{
						Street:     "Vukovarska 1",
						City:       "Zagreb",
						PostalCode: "10000",
						Country:    "HR",
					},
				},
				DueDate: timePtr(time.Now().AddDate(0, 0, 15)),
				Lines: []models.InvoiceLine{
					{
						ID:          1,
						Description: "Test service",
						Quantity:    1,
						UnitPrice:   1000,
						KPDCode:     "123456",
						NetAmount:   1000,
						VATCategory: models.VATCategoryStandard,
						VATRate:     25,
					},
				},
				Totals: models.InvoiceTotals{
					LineTotal:   1000,
					NetAmount:   1000,
					TaxTotal:    250,
					GrossAmount: 1250,
				},
			},
			req: &FallbackRequest{
				Reason:         "AMS_NOT_FOUND",
				Method:         FallbackMethodPaper,
				ActorID:        "user-1",
				AutoQueueReport: false,
			},
			wantSuccess: true,
			wantStatus:  models.DeliveryStatusFallbackPending,
			wantErr:     false,
		},
		{
			name: "missing customer OIB",
			invoice: &models.Invoice{
				ID:            "INV-002",
				TenantID:      "tenant-1",
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1002",
				Customer: models.Party{
					Name: "Test Customer",
					Address: models.Address{
						Country: "HR",
					},
				},
				StatusDelivery: models.DeliveryStatusReadyToSend,
			},
			req: &FallbackRequest{
				Reason:         "AMS_NOT_FOUND",
				Method:         FallbackMethodPaper,
				ActorID:        "user-1",
				AutoQueueReport: false,
			},
			wantSuccess: false,
			wantErr:     true,
		},
		{
			name: "international customer - fallback not applicable",
			invoice: &models.Invoice{
				ID:            "INV-003",
				TenantID:      "tenant-1",
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1003",
				Customer: models.Party{
					OIB:  "98765432101",
					Name: "International Customer",
					Address: models.Address{
						Country: "DE",
					},
				},
				StatusDelivery: models.DeliveryStatusReadyToSend,
			},
			req: &FallbackRequest{
				Reason:         "AMS_NOT_FOUND",
				Method:         FallbackMethodPaper,
				ActorID:        "user-1",
				AutoQueueReport: false,
			},
			wantSuccess: false,
			wantErr:     true,
		},
		{
			name: "inbound invoice - not applicable",
			invoice: &models.Invoice{
				ID:            "INV-004",
				TenantID:      "tenant-1",
				Direction:     models.InvoiceDirectionInbound,
				InvoiceNumber: "1004",
				Customer: models.Party{
					OIB:  "98765432101",
					Name: "Test Customer",
					Address: models.Address{
						Country: "HR",
					},
				},
				StatusDelivery: models.DeliveryStatusReadyToSend,
			},
			req: &FallbackRequest{
				Reason:         "AMS_NOT_FOUND",
				Method:         FallbackMethodPaper,
				ActorID:        "user-1",
				AutoQueueReport: false,
			},
			wantSuccess: false,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set invoice reference in request
			tt.req.Invoice = tt.invoice

			result, err := service.InitiateFallback(ctx, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("InitiateFallback() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if result.Success != tt.wantSuccess {
				t.Errorf("InitiateFallback() Success = %v, want %v", result.Success, tt.wantSuccess)
			}

			if !tt.wantErr && result.Status != tt.wantStatus {
				t.Errorf("InitiateFallback() Status = %v, want %v", result.Status, tt.wantStatus)
			}

			// Verify invoice fields were updated
			if tt.wantSuccess {
				if tt.invoice.FallbackReason != tt.req.Reason {
					t.Errorf("InitiateFallback() FallbackReason = %v, want %v", tt.invoice.FallbackReason, tt.req.Reason)
				}
				if tt.invoice.FallbackMethod != string(tt.req.Method) {
					t.Errorf("InitiateFallback() FallbackMethod = %v, want %v", tt.invoice.FallbackMethod, tt.req.Method)
				}
			}
		})
	}
}

func TestFallbackService_MarkFallbackIssued(t *testing.T) {
	service := NewFallbackServiceLite()
	ctx := context.Background()

	invoice := &models.Invoice{
		ID:            "INV-001",
		TenantID:      "tenant-1",
		Direction:     models.InvoiceDirectionOutbound,
		InvoiceNumber: "1001",
		StatusDelivery: models.DeliveryStatusFallbackPending,
		FallbackMethod: "paper",
		Customer: models.Party{
			OIB: "98765432101",
		},
	}

	err := service.MarkFallbackIssued(ctx, invoice, "user-1")
	if err != nil {
		t.Fatalf("MarkFallbackIssued() error = %v", err)
	}

	if invoice.StatusDelivery != models.DeliveryStatusFallbackIssued {
		t.Errorf("MarkFallbackIssued() Status = %v, want %v", invoice.StatusDelivery, models.DeliveryStatusFallbackIssued)
	}

	if invoice.FallbackIssuedAt == nil {
		t.Error("MarkFallbackIssued() FallbackIssuedAt was not set")
	}
}

func TestFallbackService_GetFallbackStatus(t *testing.T) {
	service := NewFallbackServiceLite()

	now := time.Now()

	tests := []struct {
		name            string
		invoice         *models.Invoice
		wantCanIssue    bool
		wantCanQueue    bool
	}{
		{
			name: "draft invoice - can issue fallback",
			invoice: &models.Invoice{
				ID:            "INV-001",
				StatusDelivery: models.DeliveryStatusDraft,
			},
			wantCanIssue: true,
			wantCanQueue: false,
		},
		{
			name: "ready to send - can issue fallback",
			invoice: &models.Invoice{
				ID:            "INV-002",
				StatusDelivery: models.DeliveryStatusReadyToSend,
			},
			wantCanIssue: true,
			wantCanQueue: false,
		},
		{
			name: "fallback pending - can queue report",
			invoice: &models.Invoice{
				ID:            "INV-003",
				StatusDelivery: models.DeliveryStatusFallbackPending,
			},
			wantCanIssue: false,
			wantCanQueue: true,
		},
		{
			name: "fallback issued - can queue report",
			invoice: &models.Invoice{
				ID:               "INV-004",
				StatusDelivery:   models.DeliveryStatusFallbackIssued,
				FallbackReason:   "AMS_NOT_FOUND",
				FallbackMethod:   "paper",
				FallbackIssuedAt: &now,
			},
			wantCanIssue: false,
			wantCanQueue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := service.GetFallbackStatus(tt.invoice)

			if status.CanIssueFallback != tt.wantCanIssue {
				t.Errorf("GetFallbackStatus() CanIssueFallback = %v, want %v", status.CanIssueFallback, tt.wantCanIssue)
			}

			if status.CanQueueReport != tt.wantCanQueue {
				t.Errorf("GetFallbackStatus() CanQueueReport = %v, want %v", status.CanQueueReport, tt.wantCanQueue)
			}
		})
	}
}

func TestFallbackService_ValidateForFallback(t *testing.T) {
	service := NewFallbackServiceLite()

	tests := []struct {
		name    string
		invoice *models.Invoice
		wantErr bool
	}{
		{
			name: "valid invoice",
			invoice: &models.Invoice{
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1001",
				Customer: models.Party{
					OIB: "98765432101",
					Address: models.Address{
						Country: "HR",
					},
				},
				Lines: []models.InvoiceLine{
					{KPDCode: "123456"},
				},
				DueDate: timePtr(time.Now().AddDate(0, 0, 15)),
			},
			wantErr: false,
		},
		{
			name: "inbound invoice",
			invoice: &models.Invoice{
				Direction: models.InvoiceDirectionInbound,
				Customer: models.Party{
					OIB: "98765432101",
					Address: models.Address{
						Country: "HR",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "missing invoice number",
			invoice: &models.Invoice{
				Direction: models.InvoiceDirectionOutbound,
				Customer: models.Party{
					OIB: "98765432101",
					Address: models.Address{
						Country: "HR",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "missing customer OIB",
			invoice: &models.Invoice{
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1001",
				Customer: models.Party{
					Address: models.Address{
						Country: "HR",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "international customer",
			invoice: &models.Invoice{
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1001",
				Customer: models.Party{
					OIB: "98765432101",
					Address: models.Address{
						Country: "DE",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "missing KPD codes",
			invoice: &models.Invoice{
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1001",
				Customer: models.Party{
					OIB: "98765432101",
					Address: models.Address{
						Country: "HR",
					},
				},
				Lines: []models.InvoiceLine{
					{KPDCode: ""}, // Missing KPD
				},
				DueDate: timePtr(time.Now().AddDate(0, 0, 15)),
			},
			wantErr: true,
		},
		{
			name: "missing due date",
			invoice: &models.Invoice{
				Direction:     models.InvoiceDirectionOutbound,
				InvoiceNumber: "1001",
				Customer: models.Party{
					OIB: "98765432101",
					Address: models.Address{
						Country: "HR",
					},
				},
				Lines: []models.InvoiceLine{
					{KPDCode: "123456"},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateForFallback(tt.invoice)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateForFallback() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Helper function
func timePtr(t time.Time) *time.Time {
	return &t
}
