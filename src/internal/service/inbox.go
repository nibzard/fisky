package service

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

const defaultDueSoonDays = 7

// InboxFilter controls listing and searching inbound invoices for the inbox UI.
type InboxFilter struct {
	Status      models.InboxStatus
	Search      string
	DueSoonDays int
	Limit       int
	Offset      int
}

// InboxService provides inbox list filtering and search for inbound invoices.
type InboxService struct {
	invoiceRepo repo.InvoiceRepository
}

// NewInboxService creates a new inbox service.
func NewInboxService(invoiceRepo repo.InvoiceRepository) *InboxService {
	return &InboxService{
		invoiceRepo: invoiceRepo,
	}
}

// List returns inbound invoices filtered for the inbox UI.
func (s *InboxService) List(ctx context.Context, filter InboxFilter) ([]*models.InboxItem, error) {
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return nil, errors.ErrUnauthorized
	}

	inbound := models.InvoiceDirectionInbound
	invoices, err := s.invoiceRepo.List(ctx, tc.TenantID, repo.InvoiceFilter{
		Direction: &inbound,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	dueSoonDays := filter.DueSoonDays
	if dueSoonDays <= 0 {
		dueSoonDays = defaultDueSoonDays
	}

	items := make([]*models.InboxItem, 0, len(invoices))
	for _, invoice := range invoices {
		if invoice == nil || invoice.TenantID != tc.TenantID {
			continue
		}
		if invoice.Direction != models.InvoiceDirectionInbound {
			continue
		}

		status := classifyInboxStatus(invoice, now, dueSoonDays)
		if filter.Status != "" && filter.Status != status {
			continue
		}
		if !matchesInboxSearch(invoice, filter.Search) {
			continue
		}

		items = append(items, &models.InboxItem{
			ID:             invoice.ID,
			TenantID:       invoice.TenantID,
			InvoiceNumber:  invoice.InvoiceNumber,
			SupplierName:   invoice.Supplier.Name,
			SupplierOIB:    invoice.Supplier.OIB,
			IssueDate:      invoice.IssueDate,
			DueDate:        invoice.DueDate,
			Amount:         invoiceAmount(invoice),
			Currency:       invoice.Currency,
			Status:         status,
			DeliveryStatus: invoice.StatusDelivery,
		})
	}

	return applyInboxPagination(items, filter.Limit, filter.Offset), nil
}

func classifyInboxStatus(invoice *models.Invoice, now time.Time, dueSoonDays int) models.InboxStatus {
	switch invoice.StatusDelivery {
	case models.DeliveryStatusAccepted:
		return models.InboxStatusAccepted
	case models.DeliveryStatusRejected:
		return models.InboxStatusRejected
	}

	if invoice.DueDate != nil {
		if isOverdue(*invoice.DueDate, now) {
			return models.InboxStatusOverdue
		}
		if isDueSoon(*invoice.DueDate, now, dueSoonDays) {
			return models.InboxStatusDueSoon
		}
	}

	return models.InboxStatusNew
}

func isOverdue(dueDate, now time.Time) bool {
	return startOfDay(dueDate).Before(startOfDay(now))
}

func isDueSoon(dueDate, now time.Time, dueSoonDays int) bool {
	if dueSoonDays <= 0 {
		dueSoonDays = defaultDueSoonDays
	}

	start := startOfDay(now)
	limit := start.AddDate(0, 0, dueSoonDays)
	due := startOfDay(dueDate)

	if due.Before(start) {
		return false
	}
	return !due.After(limit)
}

func startOfDay(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func matchesInboxSearch(invoice *models.Invoice, search string) bool {
	query := strings.TrimSpace(search)
	if query == "" {
		return true
	}

	needle := strings.ToLower(query)
	if strings.Contains(strings.ToLower(invoice.Supplier.Name), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(invoice.Supplier.OIB), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(invoice.InvoiceNumber), needle) {
		return true
	}

	if amount, ok := parseSearchAmount(query); ok {
		return math.Abs(invoiceAmount(invoice)-amount) < 0.01
	}

	return false
}

func parseSearchAmount(value string) (float64, bool) {
	normalized := strings.ReplaceAll(value, ",", ".")
	amount, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, false
	}
	return amount, true
}

func invoiceAmount(invoice *models.Invoice) float64 {
	if invoice.Totals.DueAmount > 0 {
		return invoice.Totals.DueAmount
	}
	return invoice.Totals.GrossAmount
}

func applyInboxPagination(items []*models.InboxItem, limit, offset int) []*models.InboxItem {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []*models.InboxItem{}
	}

	items = items[offset:]
	if limit <= 0 || limit >= len(items) {
		return items
	}
	return items[:limit]
}
