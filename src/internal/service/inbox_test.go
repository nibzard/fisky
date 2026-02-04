package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

type mockInboxInvoiceRepo struct {
	invoices []*models.Invoice
}

func (m *mockInboxInvoiceRepo) Create(ctx context.Context, invoice *models.Invoice) error {
	m.invoices = append(m.invoices, invoice)
	return nil
}

func (m *mockInboxInvoiceRepo) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	return nil, nil
}

func (m *mockInboxInvoiceRepo) GetByInvoiceNumber(ctx context.Context, tenantID, invoiceNumber string) (*models.Invoice, error) {
	return nil, nil
}

func (m *mockInboxInvoiceRepo) Update(ctx context.Context, invoice *models.Invoice) error {
	return nil
}

func (m *mockInboxInvoiceRepo) Delete(ctx context.Context, tenantID, invoiceID string) error {
	return nil
}

func (m *mockInboxInvoiceRepo) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	return m.invoices, nil
}

func (m *mockInboxInvoiceRepo) Count(ctx context.Context, tenantID string, filter repo.InvoiceFilter) (int64, error) {
	return int64(len(m.invoices)), nil
}

func (m *mockInboxInvoiceRepo) ExistsByNumber(ctx context.Context, tenantID, invoiceNumber string, excludeID string) (bool, error) {
	return false, nil
}

func TestInboxService_ListRequiresTenantContext(t *testing.T) {
	service := NewInboxService(&mockInboxInvoiceRepo{})

	_, err := service.List(context.Background(), InboxFilter{})
	if err == nil {
		t.Fatal("expected error when tenant context is missing")
	}
	if err != errors.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestInboxService_ListFilters(t *testing.T) {
	now := time.Now().UTC()
	inbound := models.InvoiceDirectionInbound

	invoices := []*models.Invoice{
		{
			ID:            "inv-new",
			TenantID:      "tenant-1",
			Direction:     inbound,
			InvoiceNumber: "INV-1001",
			StatusDelivery: models.DeliveryStatusReceived,
			Supplier:      models.Party{Name: "Alpha", OIB: "11111111111"},
			Totals:        models.InvoiceTotals{GrossAmount: 100},
			IssueDate:     now.AddDate(0, 0, -1),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, 10)),
			Currency:      "EUR",
		},
		{
			ID:            "inv-soon",
			TenantID:      "tenant-1",
			Direction:     inbound,
			InvoiceNumber: "INV-1002",
			StatusDelivery: models.DeliveryStatusReceived,
			Supplier:      models.Party{Name: "Beta", OIB: "22222222222"},
			Totals:        models.InvoiceTotals{GrossAmount: 200},
			IssueDate:     now.AddDate(0, 0, -2),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, 3)),
			Currency:      "EUR",
		},
		{
			ID:            "inv-overdue",
			TenantID:      "tenant-1",
			Direction:     inbound,
			InvoiceNumber: "INV-1003",
			StatusDelivery: models.DeliveryStatusReceived,
			Supplier:      models.Party{Name: "Gamma", OIB: "33333333333"},
			Totals:        models.InvoiceTotals{GrossAmount: 300},
			IssueDate:     now.AddDate(0, 0, -10),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, -2)),
			Currency:      "EUR",
		},
		{
			ID:            "inv-accepted",
			TenantID:      "tenant-1",
			Direction:     inbound,
			InvoiceNumber: "INV-1004",
			StatusDelivery: models.DeliveryStatusAccepted,
			Supplier:      models.Party{Name: "Delta", OIB: "44444444444"},
			Totals:        models.InvoiceTotals{GrossAmount: 400},
			IssueDate:     now.AddDate(0, 0, -5),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, -1)),
			Currency:      "EUR",
		},
		{
			ID:            "inv-rejected",
			TenantID:      "tenant-1",
			Direction:     inbound,
			InvoiceNumber: "INV-1005",
			StatusDelivery: models.DeliveryStatusRejected,
			Supplier:      models.Party{Name: "Epsilon", OIB: "55555555555"},
			Totals:        models.InvoiceTotals{GrossAmount: 500},
			IssueDate:     now.AddDate(0, 0, -6),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, -1)),
			Currency:      "EUR",
		},
		{
			ID:            "inv-outbound",
			TenantID:      "tenant-1",
			Direction:     models.InvoiceDirectionOutbound,
			InvoiceNumber: "INV-9999",
			StatusDelivery: models.DeliveryStatusSent,
			Supplier:      models.Party{Name: "Outbound", OIB: "99999999999"},
			Totals:        models.InvoiceTotals{GrossAmount: 999},
			IssueDate:     now.AddDate(0, 0, -1),
			Currency:      "EUR",
		},
	}

	service := NewInboxService(&mockInboxInvoiceRepo{invoices: invoices})
	ctx := WithTenantContext(context.Background(), &TenantContext{
		TenantID: "tenant-1",
		UserID:   "user-1",
		Role:     models.RoleUser,
	})

	cases := []struct {
		name   string
		status models.InboxStatus
		want   []string
	}{
		{name: "new", status: models.InboxStatusNew, want: []string{"inv-new"}},
		{name: "due soon", status: models.InboxStatusDueSoon, want: []string{"inv-soon"}},
		{name: "overdue", status: models.InboxStatusOverdue, want: []string{"inv-overdue"}},
		{name: "accepted", status: models.InboxStatusAccepted, want: []string{"inv-accepted"}},
		{name: "rejected", status: models.InboxStatusRejected, want: []string{"inv-rejected"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := service.List(ctx, InboxFilter{Status: tc.status})
			if err != nil {
				t.Fatalf("List error: %v", err)
			}
			if got := extractInboxIDs(items); !equalStringSlices(got, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func TestInboxService_ListSearch(t *testing.T) {
	now := time.Now().UTC()

	invoices := []*models.Invoice{
		{
			ID:            "inv-search-name",
			TenantID:      "tenant-1",
			Direction:     models.InvoiceDirectionInbound,
			InvoiceNumber: "INV-2001",
			StatusDelivery: models.DeliveryStatusReceived,
			Supplier:      models.Party{Name: "Acme Supplies", OIB: "12345678901"},
			Totals:        models.InvoiceTotals{GrossAmount: 150.5},
			IssueDate:     now.AddDate(0, 0, -1),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, 5)),
			Currency:      "EUR",
		},
		{
			ID:            "inv-search-amount",
			TenantID:      "tenant-1",
			Direction:     models.InvoiceDirectionInbound,
			InvoiceNumber: "INV-2002",
			StatusDelivery: models.DeliveryStatusReceived,
			Supplier:      models.Party{Name: "Beta Group", OIB: "55500011122"},
			Totals:        models.InvoiceTotals{GrossAmount: 75},
			IssueDate:     now.AddDate(0, 0, -2),
			DueDate:       inboxTimePtr(now.AddDate(0, 0, 8)),
			Currency:      "EUR",
		},
	}

	service := NewInboxService(&mockInboxInvoiceRepo{invoices: invoices})
	ctx := WithTenantContext(context.Background(), &TenantContext{
		TenantID: "tenant-1",
		UserID:   "user-1",
		Role:     models.RoleUser,
	})

	cases := []struct {
		name   string
		search string
		want   []string
	}{
		{name: "supplier name", search: "acme", want: []string{"inv-search-name"}},
		{name: "supplier oib", search: "12345678901", want: []string{"inv-search-name"}},
		{name: "invoice number", search: "INV-2002", want: []string{"inv-search-amount"}},
		{name: "amount", search: "75", want: []string{"inv-search-amount"}},
		{name: "amount with comma", search: "150,50", want: []string{"inv-search-name"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, err := service.List(ctx, InboxFilter{Search: tc.search})
			if err != nil {
				t.Fatalf("List error: %v", err)
			}
			if got := extractInboxIDs(items); !equalStringSlices(got, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, got)
			}
		})
	}
}

func inboxTimePtr(t time.Time) *time.Time {
	return &t
}

func extractInboxIDs(items []*models.InboxItem) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

func equalStringSlices(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
