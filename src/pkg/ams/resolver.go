package ams

import (
	"context"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	apperrors "fisky/src/pkg/errors"
)

// Environment represents the AMS environment (demo or production)
type Environment string

const (
	// EnvironmentDemo is the demo/testing environment
	EnvironmentDemo Environment = "demo"
	// EnvironmentProd is the production environment
	EnvironmentProd Environment = "prod"
)

// Scheme represents the participant identifier scheme
type Scheme string

const (
	// SchemeISO6523ActorIDUpis is the standard scheme for Croatia eRačun
	SchemeISO6523ActorIDUpis Scheme = "iso6523-actorid-upis"
)

// ISO6523Code represents the ICD (Issuer Code) for ISO6523 identifiers
type ISO6523Code string

const (
	// Code9934 is the ISO6523 code for Croatian OIB
	Code9934 ISO6523Code = "9934"
)

var errNoNAPTR = errors.New("no NAPTR records found")

// Config holds configuration for the AMS resolver
type Config struct {
	// Environment is the target AMS environment (demo or prod)
	Environment Environment

	// CacheTTL is how long to cache positive DNS results
	CacheTTL time.Duration

	// NegativeCacheTTL is how long to cache negative DNS results
	NegativeCacheTTL time.Duration

	// DNSQueryTimeout is the timeout for DNS queries
	DNSQueryTimeout time.Duration
}

// DefaultConfig returns the default configuration for the AMS resolver
func DefaultConfig() *Config {
	return &Config{
		Environment:        EnvironmentProd,
		CacheTTL:           15 * time.Minute,
		NegativeCacheTTL:   1 * time.Minute,
		DNSQueryTimeout:    5 * time.Second,
	}
}

// DemoConfig returns the configuration for demo/testing environment
func DemoConfig() *Config {
	return &Config{
		Environment:        EnvironmentDemo,
		CacheTTL:           5 * time.Minute,
		NegativeCacheTTL:   30 * time.Second,
		DNSQueryTimeout:    5 * time.Second,
	}
}

// cacheEntry represents a cached DNS result with expiry
type cacheEntry struct {
	metadataURL string
	expiresAt   time.Time
}

// Resolver performs AMS lookups to discover recipient metadata endpoints
type Resolver struct {
	mu            sync.RWMutex
	config        *Config
	positiveCache map[string]*cacheEntry
	negativeCache map[string]time.Time
}

// NewResolver creates a new AMS resolver with the given configuration
func NewResolver(config *Config) *Resolver {
	if config == nil {
		config = DefaultConfig()
	}
	return &Resolver{
		config:        config,
		positiveCache: make(map[string]*cacheEntry),
		negativeCache: make(map[string]time.Time),
	}
}

// NewResolverForEnv creates a new AMS resolver for the specified environment
func NewResolverForEnv(env Environment) *Resolver {
	config := DefaultConfig()
	config.Environment = env
	return NewResolver(config)
}

// BuildParticipantIdentifier constructs a participant identifier string
// from an OIB using the ISO6523 scheme.
//
// Format: iso6523-actorid-upis::9934:<OIB>
func BuildParticipantIdentifier(oib string, code ISO6523Code) string {
	return fmt.Sprintf("%s::%s:%s", SchemeISO6523ActorIDUpis, code, oib)
}

// BuildDNSQueryName constructs the DNS NAPTR query name for an AMS lookup
// following the official algorithm:
// 1. SHA-256 hash the participant identifier
// 2. Base32 encode the hash
// 3. Strip '=' padding characters
// 4. Prepend to the AMS domain
//
// The resulting format is:
// <hash-without-padding>.iso6523-actorid-upis.{demo|prod}.ams.porezna-uprava.hr
func BuildDNSQueryName(participantID string, env Environment) string {
	// Step 1: SHA-256 hash the participant identifier
	hash := sha256.Sum256([]byte(participantID))

	// Step 2: Base32 encode the hash
	encoded := base32.StdEncoding.EncodeToString(hash[:])

	// Step 3: Strip '=' padding characters
	for len(encoded) > 0 && encoded[len(encoded)-1] == '=' {
		encoded = encoded[:len(encoded)-1]
	}

	// Step 4: Construct the full DNS query name
	amsDomain := getAMSDomain(env)
	return fmt.Sprintf("%s.%s.%s", encoded, SchemeISO6523ActorIDUpis, amsDomain)
}

// getAMSDomain returns the AMS domain for the given environment
func getAMSDomain(env Environment) string {
	switch env {
	case EnvironmentDemo:
		return "demo.ams.porezna-uprava.hr"
	case EnvironmentProd:
		return "prod.ams.porezna-uprava.hr"
	default:
		return "prod.ams.porezna-uprava.hr"
	}
}

// Lookup performs an AMS lookup for a recipient by OIB.
// It returns the MPS (Metadata Publishing Service) URL if found.
//
// The lookup process:
// 1. Build the participant identifier from OIB
// 2. Build the DNS query name
// 3. Check cache
// 4. Perform DNS NAPTR query
// 5. Extract and return the MPS URL
func (r *Resolver) Lookup(oib string) (string, error) {
	return r.LookupWithCode(oib, Code9934)
}

// LookupWithCode performs an AMS lookup for a recipient by OIB
// using a specific ISO6523 code.
func (r *Resolver) LookupWithCode(oib string, code ISO6523Code) (string, error) {
	if strings.TrimSpace(oib) == "" {
		return "", apperrors.NewAMSInvalidIdentifierError(oib, "OIB is required")
	}

	// Build participant identifier
	participantID := BuildParticipantIdentifier(oib, code)

	// Build DNS query name
	queryName := BuildDNSQueryName(participantID, r.config.Environment)

	// Check positive cache
	if url, found := r.checkPositiveCache(queryName); found {
		return url, nil
	}

	// Check negative cache
	if r.checkNegativeCache(queryName) {
		return "", apperrors.NewAMSNotFoundError(oib)
	}

	// Perform DNS NAPTR query
	url, err := r.performDNSQuery(queryName)
	if err != nil {
		// Cache negative result
		r.setNegativeCache(queryName)
		if errors.Is(err, errNoNAPTR) {
			return "", apperrors.NewAMSNotFoundError(oib)
		}
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return "", apperrors.NewAMSNotFoundError(oib)
		}
		var invalidResp *apperrors.ErrAMSInvalidResponse
		if errors.As(err, &invalidResp) {
			return "", invalidResp
		}
		return "", apperrors.NewAMSDNSQueryError(queryName, err.Error())
	}

	// Cache positive result
	r.setPositiveCache(queryName, url)

	return url, nil
}

// CanSendAsERacun checks if a recipient can receive eRačun by performing
// an AMS lookup. Returns true if the recipient is discoverable.
func (r *Resolver) CanSendAsERacun(oib string) bool {
	_, err := r.Lookup(oib)
	return err == nil
}

// performDNSQuery executes the actual DNS NAPTR query
func (r *Resolver) performDNSQuery(queryName string) (string, error) {
	// Create a resolver with timeout
	resolver := &net.Resolver{
		PreferGo: true,
		Timeout:  r.config.DNSQueryTimeout,
	}

	// Perform NAPTR query
	_, records, err := resolver.LookupNetTXT(context.Background(), queryName)
	if err != nil {
		return "", fmt.Errorf("DNS query failed for %s: %w", queryName, err)
	}

	if len(records) == 0 {
		return "", errNoNAPTR
	}

	// Extract MPS URL from the first NAPTR record
	// The record format is defined by the AMS specification
	metadataURL, err := extractMPSURL(records)
	if err != nil {
		return "", apperrors.NewAMSInvalidResponseError(err.Error())
	}

	return metadataURL, nil
}

// extractMPSURL extracts the MPS URL from DNS NAPTR records
func extractMPSURL(records []string) (string, error) {
	if len(records) == 0 {
		return "", fmt.Errorf("no records provided")
	}

	// The AMS specification defines how the MPS URL is encoded
	// in the NAPTR record. For now, we return the first record.
	// TODO: Implement proper NAPTR record parsing per spec
	//
	// Expected format per Croatian AMS spec:
	// The NAPTR record's "replacement" field contains the MPS URL

	// For now, assume the first record contains the URL
	// This will need to be updated when we have concrete examples
	// from the official AMS service
	return records[0], nil
}

// checkPositiveCache checks if a result exists in the positive cache
func (r *Resolver) checkPositiveCache(queryName string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, ok := r.positiveCache[queryName]
	if !ok {
		return "", false
	}

	// Check if entry has expired
	if time.Now().After(entry.expiresAt) {
		// Entry expired, but we can't delete while holding read lock
		return "", false
	}

	return entry.metadataURL, true
}

// setPositiveCache stores a result in the positive cache
func (r *Resolver) setPositiveCache(queryName, url string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.positiveCache[queryName] = &cacheEntry{
		metadataURL: url,
		expiresAt:   time.Now().Add(r.config.CacheTTL),
	}

	// Clean up expired negative cache entry
	delete(r.negativeCache, queryName)
}

// checkNegativeCache checks if a negative result exists in the cache
func (r *Resolver) checkNegativeCache(queryName string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	expiresAt, ok := r.negativeCache[queryName]
	if !ok {
		return false
	}

	// Check if entry has expired
	if time.Now().After(expiresAt) {
		return false
	}

	return true
}

// setNegativeCache stores a negative result in the cache
func (r *Resolver) setNegativeCache(queryName string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.negativeCache[queryName] = time.Now().Add(r.config.NegativeCacheTTL)

	// Clean up positive cache entry
	delete(r.positiveCache, queryName)
}

// ClearCache clears all cached entries
func (r *Resolver) ClearCache() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.positiveCache = make(map[string]*cacheEntry)
	r.negativeCache = make(map[string]time.Time)
}

// GetConfig returns the resolver's configuration
func (r *Resolver) GetConfig() *Config {
	return r.config
}

// SetConfig updates the resolver's configuration
func (r *Resolver) SetConfig(config *Config) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.config = config
}
