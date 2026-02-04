package ams

import (
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	apperrors "fisky/src/pkg/errors"
	"github.com/miekg/dns"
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
		Environment:      EnvironmentProd,
		CacheTTL:         15 * time.Minute,
		NegativeCacheTTL: 1 * time.Minute,
		DNSQueryTimeout:  5 * time.Second,
	}
}

// DemoConfig returns the configuration for demo/testing environment
func DemoConfig() *Config {
	return &Config{
		Environment:      EnvironmentDemo,
		CacheTTL:         5 * time.Minute,
		NegativeCacheTTL: 30 * time.Second,
		DNSQueryTimeout:  5 * time.Second,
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
	// Create a DNS client with timeout
	client := &dns.Client{
		Timeout: r.config.DNSQueryTimeout,
	}

	// Create NAPTR query
	msg := new(dns.Msg)
	msg.SetQuestion(queryName, dns.TypeNAPTR)
	msg.RecursionDesired = true

	// Use system DNS servers
	response, _, err := client.Exchange(msg, getSystemDNSAddr())
	if err != nil {
		return "", fmt.Errorf("DNS query failed for %s: %w", queryName, err)
	}

	// Check for DNS errors (NXDOMAIN, SERVFAIL, etc.)
	if response.Rcode != dns.RcodeSuccess {
		if response.Rcode == dns.RcodeNameError {
			return "", errNoNAPTR
		}
		return "", fmt.Errorf("DNS error for %s: %s", queryName, dns.RcodeToString[response.Rcode])
	}

	// Extract NAPTR records
	var naptrRecords []*dns.NAPTR
	for _, rr := range response.Answer {
		if naptr, ok := rr.(*dns.NAPTR); ok {
			naptrRecords = append(naptrRecords, naptr)
		}
	}

	if len(naptrRecords) == 0 {
		return "", errNoNAPTR
	}

	// Extract MPS URL from NAPTR records following the spec
	metadataURL, err := extractMPSURL(naptrRecords)
	if err != nil {
		return "", apperrors.NewAMSInvalidResponseError(err.Error())
	}

	return metadataURL, nil
}

// getSystemDNSAddr returns the system's DNS server address
func getSystemDNSAddr() string {
	// Try to read from /etc/resolv.conf
	conf, err := dns.ClientConfigFromFile("/etc/resolv.conf")
	if err == nil && len(conf.Servers) > 0 {
		return net.JoinHostPort(conf.Servers[0], conf.Port)
	}
	// Fallback to common DNS server
	return "127.0.0.1:53"
}

// extractMPSURL extracts the MPS URL from DNS NAPTR records
// following the Croatian AMS specification:
//  1. Sort records by order (ascending), then preference (ascending)
//  2. Select the first valid record
//  3. Extract URL from the replacement field (if non-empty) or
//     from the regexp field (if replacement is empty and regexp follows
//     the pattern for URL extraction)
func extractMPSURL(records []*dns.NAPTR) (string, error) {
	if len(records) == 0 {
		return "", fmt.Errorf("no NAPTR records provided")
	}

	// Sort NAPTR records by order, then by preference (both ascending)
	// Per RFC 3403, lower order values have higher priority
	sort.Slice(records, func(i, j int) bool {
		if records[i].Order != records[j].Order {
			return records[i].Order < records[j].Order
		}
		return records[i].Preference < records[j].Preference
	})

	// Find the first valid MPS endpoint
	// The Croatian AMS spec expects a URL in the replacement field
	// for NAPTR records with service "U" (URI) or similar
	for _, record := range records {
		// Check if this is a URI/URL record (service field typically starts with "U")
		// The exact service string depends on the Croatian AMS spec
		// Common patterns: "U", "META", "http+ws", etc.
		if record.Replacement != "" {
			// Replacement field contains the target domain/URL
			// For AMS, this should be the full HTTPS URL to the MPS endpoint
			candidate := strings.TrimSuffix(record.Replacement, ".")
			if isValidMPSURL(candidate) {
				return candidate, nil
			}
		}

		// If replacement is empty but we have a regexp, try to extract URL
		// This is less common but may be used in some implementations
		if record.Regexp != "" && record.Replacement == "" {
			// Parse the regexp field (format: "delimiter pattern replacement delimiter flags")
			// This is defined in RFC 3403 section 4.2
			// Format: delim 126  repl 126  flags  (where 126 is "~")
			// Example: "!.*!https://example.com/metadata!"
			if url, ok := parseNAPTRRegexp(record.Regexp); ok {
				return url, nil
			}
		}
	}

	return "", fmt.Errorf("no valid MPS URL found in %d NAPTR record(s)", len(records))
}

// isValidMPSURL performs basic validation of a candidate MPS URL
func isValidMPSURL(url string) bool {
	url = strings.ToLower(url)
	// Must be HTTPS for production security
	if !strings.HasPrefix(url, "https://") {
		return false
	}
	// Must have a path component AFTER the scheme and hostname
	// Find the end of the hostname (after "https://" and before the next "/")
	// and check there's a path component after that
	afterScheme := strings.TrimPrefix(url, "https://")
	slashIdx := strings.Index(afterScheme, "/")
	if slashIdx == -1 {
		// No slash found, meaning no path component
		return false
	}
	// A path component exists (even if just "/" which is the root path)
	// The key requirement is that there IS a slash after the hostname
	return true
}

// parseNAPTRRegexp attempts to extract a URL from a NAPTR regexp field
// Returns the URL and true if successful, empty string and false otherwise
func parseNAPTRRegexp(regexp string) (string, bool) {
	// NAPTR regexp format: delimiter pattern replacement delimiter flags
	// RFC 3403: delim = 1*255 / (%x0-1F / %x7F-FF) ; any non-special char
	// Common delimiters: "!", "~", "/"
	// Note: When delimiter is "/", it can also appear in the URL, so we need
	// to find the first and last occurrence of the delimiter, not split on all.
	if len(regexp) < 2 {
		return "", false
	}

	delim := regexp[0]
	delimStr := string(delim)

	// Find the first delimiter (at position 0) and the last delimiter
	// The format is: <delim>pattern<delim>replacement<delim>[flags]
	// So we need to find the 2nd and 3rd delimiter to extract replacement
	firstDelimIdx := 0 // Always at position 0
	secondDelimIdx := strings.Index(regexp[firstDelimIdx+1:], delimStr)
	if secondDelimIdx == -1 {
		return "", false
	}
	secondDelimIdx += firstDelimIdx + 1

	// Find the third delimiter (after the replacement)
	// The replacement ends at the last delimiter if there are no flags,
	// or at the second-to-last if there are flags
	thirdDelimIdx := strings.LastIndex(regexp, delimStr)
	if thirdDelimIdx == secondDelimIdx {
		return "", false
	}

	// Extract the replacement (between 2nd and 3rd delimiter)
	replacement := regexp[secondDelimIdx+1 : thirdDelimIdx]

	// Check if the replacement is a valid URL
	if isValidMPSURL(replacement) {
		return replacement, true
	}

	return "", false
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
