package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

// NumberingService handles invoice number generation and uniqueness enforcement.
// It supports configurable numbering schemes per tenant with prefix, padding,
// and per-year reset options.
type NumberingService struct {
	numberingRepo repo.NumberingRepository
	sequenceCache *sequenceCache
}

// sequenceCache caches current sequence numbers to reduce database load
type sequenceCache struct {
	mu      sync.RWMutex
	entries map[string]*cacheEntry
	ttl     time.Duration
}

type cacheEntry struct {
	sequence int64
	expiry   time.Time
	year     int
}

// NewNumberingService creates a new numbering service
func NewNumberingService(r repo.NumberingRepository) *NumberingService {
	return &NumberingService{
		numberingRepo: r,
		sequenceCache: newSequenceCache(5 * time.Minute),
	}
}

// GenerateNextNumber generates the next invoice number for a tenant
// based on their numbering scheme configuration
func (s *NumberingService) GenerateNextNumber(ctx context.Context, tenant *models.Tenant) (string, error) {
	if tenant == nil {
		return "", errors.NewInvoiceValidationError("tenant", "tenant is required", "numbering")
	}

	config := tenant.InvoiceNumberingConfig

	// Determine the year for numbering
	var year int
	if config.PerYearReset {
		year = time.Now().Year()
	} else {
		year = 0 // Year 0 means no reset (global sequence)
	}

	// Get the next sequence number
	sequence, err := s.getNextSequence(ctx, tenant.ID, year)
	if err != nil {
		return "", fmt.Errorf("failed to get next sequence: %w", err)
	}

	// Apply minimum sequence start if this is a fresh sequence
	if sequence < int64(config.SequenceStart) {
		sequence = int64(config.SequenceStart)
		// Initialize the sequence in storage if needed
		if err := s.numberingRepo.SetSequence(ctx, tenant.ID, year, sequence); err != nil {
			return "", fmt.Errorf("failed to initialize sequence: %w", err)
		}
	}

	// Build the invoice number
	invoiceNumber := s.buildNumber(config, year, sequence)

	// Verify the number doesn't already exist (defensive check)
	exists, err := s.numberingRepo.InvoiceNumberExists(ctx, tenant.ID, invoiceNumber, "")
	if err != nil {
		return "", fmt.Errorf("failed to check number existence: %w", err)
	}
	if exists {
		// Number collision - this should not happen with proper sequencing
		return "", errors.ErrDuplicateInvoiceNumber
	}

	return invoiceNumber, nil
}

// ValidateInvoiceNumber checks if an invoice number is valid according to
// the tenant's numbering scheme and is available for use
func (s *NumberingService) ValidateInvoiceNumber(ctx context.Context, tenant *models.Tenant, number string, excludeID string) error {
	if tenant == nil {
		return errors.NewInvoiceValidationError("tenant", "tenant is required", "numbering")
	}

	if number == "" {
		return errors.ErrInvalidInvoiceNumber
	}

	config := tenant.InvoiceNumberingConfig

	// Check prefix
	if config.Prefix != "" {
		if len(number) <= len(config.Prefix) || number[:len(config.Prefix)] != config.Prefix {
			return &NumberingValidationError{
				Number:  number,
				Reason:  fmt.Sprintf("invoice number must start with prefix '%s'", config.Prefix),
				Field:   "prefix",
				Pattern: s.getPatternDescription(config),
			}
		}
	}

	// Check format (numeric portion)
	numericPortion := number
	if config.Prefix != "" {
		numericPortion = number[len(config.Prefix):]
	}
	if config.PerYearReset {
		if len(numericPortion) < 5 { // Year (4) + separator (1) minimum
			return &NumberingValidationError{
				Number:  number,
				Reason:  "invoice number must include year and sequence",
				Field:   "format",
				Pattern: s.getPatternDescription(config),
			}
		}
	}

	// Check uniqueness
	exists, err := s.numberingRepo.InvoiceNumberExists(ctx, tenant.ID, number, excludeID)
	if err != nil {
		return fmt.Errorf("failed to check number uniqueness: %w", err)
	}
	if exists {
		return errors.ErrDuplicateInvoiceNumber
	}

	return nil
}

// GetNumberingPattern returns a human-readable description of the numbering pattern
func (s *NumberingService) GetNumberingPattern(config models.InvoiceNumberingConfig) string {
	return s.getPatternDescription(config)
}

// GetCurrentSequence returns the current sequence for a tenant
func (s *NumberingService) GetCurrentSequence(ctx context.Context, tenantID string, year int) (int64, error) {
	if year < 0 {
		year = 0
	}
	return s.numberingRepo.GetSequence(ctx, tenantID, year)
}

// SetSequence manually sets the sequence for a tenant (admin operation)
func (s *NumberingService) SetSequence(ctx context.Context, tenantID string, year int, sequence int64) error {
	if sequence < 1 {
		return errors.NewInvoiceValidationError("sequence", "sequence must be positive", "numbering")
	}

	// Invalidate cache
	cacheKey := s.cacheKey(tenantID, year)
	s.sequenceCache.invalidate(cacheKey)

	return s.numberingRepo.SetSequence(ctx, tenantID, year, sequence)
}

// GetLastNumber returns the last issued invoice number for a tenant
func (s *NumberingService) GetLastNumber(ctx context.Context, tenantID string) (string, error) {
	return s.numberingRepo.GetLastInvoiceNumber(ctx, tenantID)
}

// ParseNumber extracts the year and sequence from an invoice number
func (s *NumberingService) ParseNumber(number string, config models.InvoiceNumberingConfig) (year int, sequence int64, err error) {
	numericPortion := number
	if config.Prefix != "" {
		if len(number) <= len(config.Prefix) || number[:len(config.Prefix)] != config.Prefix {
			return 0, 0, &NumberingValidationError{
				Number:  number,
				Reason:  "prefix mismatch",
				Field:   "prefix",
				Pattern: s.getPatternDescription(config),
			}
		}
		numericPortion = number[len(config.Prefix):]
	}

	if config.PerYearReset {
		// Format: YYYY-SEQUENCE or YYYYSEQUENCE
		if len(numericPortion) < 5 {
			return 0, 0, &NumberingValidationError{
				Number:  number,
				Reason:  "number too short for year-based format",
				Field:   "format",
				Pattern: s.getPatternDescription(config),
			}
		}
		// Extract year (first 4 digits)
		_, err := fmt.Sscanf(numericPortion[:4], "%d", &year)
		if err != nil {
			return 0, 0, &NumberingValidationError{
				Number:  number,
				Reason:  "invalid year format",
				Field:   "year",
				Pattern: s.getPatternDescription(config),
			}
		}
		// Extract sequence (remaining digits)
		sequencePortion := numericPortion[4:]
		if len(sequencePortion) > 0 && sequencePortion[0] == '-' {
			sequencePortion = sequencePortion[1:]
		}
		_, err = fmt.Sscanf(sequencePortion, "%d", &sequence)
		if err != nil {
			return 0, 0, &NumberingValidationError{
				Number:  number,
				Reason:  "invalid sequence format",
				Field:   "sequence",
				Pattern: s.getPatternDescription(config),
			}
		}
	} else {
		// Simple sequence number
		_, err = fmt.Sscanf(numericPortion, "%d", &sequence)
		if err != nil {
			return 0, 0, &NumberingValidationError{
				Number:  number,
				Reason:  "invalid sequence format",
				Field:   "sequence",
				Pattern: s.getPatternDescription(config),
			}
		}
		year = 0
	}

	return year, sequence, nil
}

// getNextSequence gets the next sequence number, using cache when possible
func (s *NumberingService) getNextSequence(ctx context.Context, tenantID string, year int) (int64, error) {
	cacheKey := s.cacheKey(tenantID, year)

	// Check cache first
	if cached := s.sequenceCache.get(cacheKey, year); cached != nil {
		// Increment cached sequence
		next := cached.sequence + 1
		s.sequenceCache.set(cacheKey, year, next)
		return next, nil
	}

	// Cache miss - get from storage and cache it
	sequence, err := s.numberingRepo.NextSequence(ctx, tenantID, year)
	if err != nil {
		return 0, err
	}

	s.sequenceCache.set(cacheKey, year, sequence)
	return sequence, nil
}

// buildNumber constructs an invoice number from configuration, year, and sequence
func (s *NumberingService) buildNumber(config models.InvoiceNumberingConfig, year int, sequence int64) string {
	var numericPart string

	if config.PerYearReset && year > 0 {
		// Format: YYYY-SEQUENCE (with padding)
		sequenceStr := fmt.Sprintf("%0*d", config.Padding, sequence)
		numericPart = fmt.Sprintf("%d-%s", year, sequenceStr)
	} else {
		// Format: SEQUENCE (with padding)
		numericPart = fmt.Sprintf("%0*d", config.Padding, sequence)
	}

	if config.Prefix != "" {
		return config.Prefix + numericPart
	}
	return numericPart
}

// getPatternDescription returns a human-readable pattern description
func (s *NumberingService) getPatternDescription(config models.InvoiceNumberingConfig) string {
	pattern := ""
	if config.Prefix != "" {
		pattern = config.Prefix
	}

	if config.PerYearReset {
		pattern += "YYYY-"
		if config.Padding > 0 {
			pattern += fmt.Sprintf("%0*d", config.Padding, 1)
		} else {
			pattern += "1"
		}
	} else {
		if config.Padding > 0 {
			pattern += fmt.Sprintf("%0*d", config.Padding, 1)
		} else {
			pattern += "1"
		}
	}

	return pattern
}

// cacheKey generates a cache key for tenant/year combination
func (s *NumberingService) cacheKey(tenantID string, year int) string {
	return fmt.Sprintf("%s:%d", tenantID, year)
}

// newSequenceCache creates a new sequence cache
func newSequenceCache(ttl time.Duration) *sequenceCache {
	return &sequenceCache{
		entries: make(map[string]*cacheEntry),
		ttl:     ttl,
	}
}

// get retrieves a cached sequence if still valid
func (c *sequenceCache) get(key string, year int) *cacheEntry {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[key]
	if !ok || time.Now().After(entry.expiry) || entry.year != year {
		return nil
	}
	return entry
}

// set stores a sequence in the cache
func (c *sequenceCache) set(key string, year int, sequence int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = &cacheEntry{
		sequence: sequence,
		expiry:   time.Now().Add(c.ttl),
		year:     year,
	}
}

// invalidate removes a cache entry
func (c *sequenceCache) invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.entries, key)
}

// clear removes all cache entries
func (c *sequenceCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = make(map[string]*cacheEntry)
}

// NumberingValidationError represents a validation error for invoice numbering
type NumberingValidationError struct {
	Number  string
	Reason  string
	Field   string
	Pattern string
}

func (e *NumberingValidationError) Error() string {
	if e.Pattern != "" {
		return fmt.Sprintf("invoice number '%s' validation failed on %s: %s (expected pattern: %s)", e.Number, e.Field, e.Reason, e.Pattern)
	}
	return fmt.Sprintf("invoice number '%s' validation failed on %s: %s", e.Number, e.Field, e.Reason)
}

// IsNumberingValidationError checks if an error is a NumberingValidationError
func IsNumberingValidationError(err error) bool {
	_, ok := err.(*NumberingValidationError)
	return ok
}
