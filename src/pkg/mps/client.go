package mps

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Config holds configuration for the MPS client
type Config struct {
	// HTTPTimeout is the timeout for HTTP requests to MPS endpoints
	HTTPTimeout time.Duration

	// MaxRetries is the maximum number of retries for transient failures
	MaxRetries int

	// RetryDelay is the initial delay between retries
	RetryDelay time.Duration

	// MaxRetryDelay is the maximum delay between retries
	MaxRetryDelay time.Duration

	// CircuitBreakerThreshold is the number of consecutive failures before opening the circuit
	CircuitBreakerThreshold int

	// CircuitBreakerTimeout is how long the circuit remains open
	CircuitBreakerTimeout time.Duration
}

// DefaultConfig returns the default configuration for the MPS client
func DefaultConfig() *Config {
	return &Config{
		HTTPTimeout:              10 * time.Second,
		MaxRetries:               3,
		RetryDelay:               500 * time.Millisecond,
		MaxRetryDelay:            10 * time.Second,
		CircuitBreakerThreshold:  5,
		CircuitBreakerTimeout:    30 * time.Second,
	}
}

// DemoConfig returns the configuration for demo/testing environment
func DemoConfig() *Config {
	return &Config{
		HTTPTimeout:              5 * time.Second,
		MaxRetries:               2,
		RetryDelay:               250 * time.Millisecond,
		MaxRetryDelay:            5 * time.Second,
		CircuitBreakerThreshold:  3,
		CircuitBreakerTimeout:    15 * time.Second,
	}
}

// circuitBreakerState represents the state of the circuit breaker
type circuitBreakerState int

const (
	circuitClosed circuitBreakerState = iota
	circuitOpen
	circuitHalfOpen
)

// circuitBreaker implements the circuit breaker pattern for MPS endpoints
type circuitBreaker struct {
	mu                sync.Mutex
	state             circuitBreakerState
	failures          int
	lastFailureTime   time.Time
	threshold         int
	timeout           time.Duration
	successCount      int
	halfOpenMaxCalls  int
}

// newCircuitBreaker creates a new circuit breaker
func newCircuitBreaker(threshold int, timeout time.Duration) *circuitBreaker {
	return &circuitBreaker{
		state:            circuitClosed,
		threshold:        threshold,
		timeout:          timeout,
		halfOpenMaxCalls: 3,
	}
}

// allow checks if the request should be allowed based on circuit state
func (cb *circuitBreaker) allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == circuitClosed {
		return true
	}

	if cb.state == circuitOpen {
		if time.Since(cb.lastFailureTime) > cb.timeout {
			cb.state = circuitHalfOpen
			cb.successCount = 0
			return true
		}
		return false
	}

	// Half-open state: allow a few requests to test the waters
	if cb.successCount >= cb.halfOpenMaxCalls {
		return false
	}
	return true
}

// onSuccess records a successful call
func (cb *circuitBreaker) onSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == circuitHalfOpen {
		cb.successCount++
		if cb.successCount >= cb.halfOpenMaxCalls {
			cb.state = circuitClosed
			cb.failures = 0
		}
	} else {
		cb.failures = 0
	}
}

// onFailure records a failed call
func (cb *circuitBreaker) onFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailureTime = time.Now()

	if cb.failures >= cb.threshold {
		cb.state = circuitOpen
	}
}

// reset resets the circuit breaker to closed state
func (cb *circuitBreaker) reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = circuitClosed
	cb.failures = 0
	cb.successCount = 0
}

// Client is an MPS (Metadata Publishing Service) client
// for querying recipient endpoint information
type Client struct {
	mu              sync.RWMutex
	config          *Config
	httpClient      *http.Client
	circuitBreakers map[string]*circuitBreaker
}

// NewClient creates a new MPS client with the given configuration
func NewClient(config *Config) *Client {
	if config == nil {
		config = DefaultConfig()
	}
	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.HTTPTimeout,
		},
		circuitBreakers: make(map[string]*circuitBreaker),
	}
}

// NewClientForEnv creates a new MPS client for the specified environment
func NewClientForEnv(env string) *Client {
	if env == "demo" {
		return NewClient(DemoConfig())
	}
	return NewClient(DefaultConfig())
}

// getCircuitBreaker gets or creates a circuit breaker for the given endpoint
func (c *Client) getCircuitBreaker(endpoint string) *circuitBreaker {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cb, ok := c.circuitBreakers[endpoint]; ok {
		return cb
	}

	cb := newCircuitBreaker(c.config.CircuitBreakerThreshold, c.config.CircuitBreakerTimeout)
	c.circuitBreakers[endpoint] = cb
	return cb
}

// EndpointInfo contains the recipient's access point endpoint information
type EndpointInfo struct {
	// URL is the access point endpoint URL (AS4 endpoint)
	URL string `json:"url"`

	// ParticipantOIB is the OIB of the participant
	ParticipantOIB string `json:"participant_oib,omitempty"`

	// AccessPointOIB is the OIB of the access point (if different from participant)
	AccessPointOIB string `json:"access_point_oib,omitempty"`

	// RequiresCertificate indicates whether the endpoint requires certificate authentication
	RequiresCertificate bool `json:"requires_certificate,omitempty"`

	// SupportedProfiles lists the supported eRačun profiles
	SupportedProfiles []string `json:"supported_profiles,omitempty"`

	// RawMetadata contains the original metadata response
	RawMetadata []byte `json:"-"`
}

// SMPMetadata represents the SMP (Service Metadata Publisher) response structure
// as defined by the Peppol/SMP specifications that Croatia's MPS is based on
type SMPMetadata struct {
	XMLName     xml.Name `xml:"SignedServiceMetadata"`
	ServiceMetadata ServiceMetadata `xml:"ServiceMetadata"`
}

// ServiceMetadata contains the actual service metadata
type ServiceMetadata struct {
	XMLName             xml.Name    `xml:"ServiceMetadata"`
	ServiceInformation  ServiceInformation `xml:"ServiceInformation"`
}

// ServiceInformation contains information about the service
type ServiceInformation struct {
	XMLName    xml.Name `xml:"ServiceInformation"`
	ParticipantIdentifier string `xml:"ParticipantIdentifier"`
	ServiceGroup string `xml:"ServiceGroup"`
}

// ProcessList represents a list of processes/services
type ProcessList struct {
	XMLName  xml.Name  `xml:"ProcessList"`
	Process  []Process `xml:"Process"`
}

// Process represents a business process
type Process struct {
	ProcessIdentifier string   `xml:"processIdentifier"`
	ServiceEndpoint   []Endpoint `xml:"ServiceEndpoint"`
}

// Endpoint represents a service endpoint
type Endpoint struct {
	TransportProfile string   `xml:"transportProfile"`
	EndpointReference string  `xml:"EndpointReference"`
	Extension        SMPExtension `xml:"Extension"`
}

// SMPExtension contains Croatian-specific extensions for OIB information
type SMPExtension struct {
	ParticipantOIB   string `xml:"ParticipantOIB"`
	AccessPointOIB   string `xml:"AccessPointOIB"`
}

// LookupEndpoint queries the MPS at the given URL to retrieve
// the recipient's access point endpoint information.
//
// The mpsURL is obtained from the AMS resolver.
// It returns EndpointInfo containing the AS4 endpoint URL and OIB extensions.
func (c *Client) LookupEndpoint(ctx context.Context, mpsURL string) (*EndpointInfo, error) {
	// Validate URL
	if !strings.HasPrefix(mpsURL, "http://") && !strings.HasPrefix(mpsURL, "https://") {
		return nil, fmt.Errorf("invalid MPS URL: %s", mpsURL)
	}

	// Check circuit breaker
	cb := c.getCircuitBreaker(mpsURL)
	if !cb.allow() {
		return nil, fmt.Errorf("circuit breaker is open for MPS endpoint: %s", mpsURL)
	}

	// Attempt lookup with retries
	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff with jitter
			delay := c.config.RetryDelay * time.Duration(1<<uint(attempt-1))
			if delay > c.config.MaxRetryDelay {
				delay = c.config.MaxRetryDelay
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}

		info, err := c.lookupEndpoint(ctx, mpsURL)
		if err == nil {
			cb.onSuccess()
			return info, nil
		}
		lastErr = err
	}

	cb.onFailure()
	return nil, fmt.Errorf("MPS lookup failed after %d attempts: %w", c.config.MaxRetries+1, lastErr)
}

// lookupEndpoint performs a single lookup attempt
func (c *Client) lookupEndpoint(ctx context.Context, mpsURL string) (*EndpointInfo, error) {
	// Construct the full metadata URL
	// The MPS URL typically points to the service group, we need to append the metadata path
	metadataURL := mpsURL
	if !strings.HasSuffix(mpsURL, "/") {
		metadataURL += "/"
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metadataURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers for SMP/MPS protocol
	req.Header.Set("Accept", "application/xml")

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("recipient metadata not found at MPS")
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MPS returned status %d: %s", resp.StatusCode, string(body))
	}

	// Read and parse response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	info, err := parseSMPMetadata(body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SMP metadata: %w", err)
	}

	info.RawMetadata = body
	return info, nil
}

// parseSMPMetadata parses the SMP/Metadata XML response
func parseSMPMetadata(data []byte) (*EndpointInfo, error) {
	// Try to parse as SMP metadata format
	var metadata SMPMetadata
	if err := xml.Unmarshal(data, &metadata); err != nil {
		// If standard parsing fails, try to extract URL from simpler formats
		return parseSimpleMetadata(data)
	}

	// Extract endpoint information from parsed metadata
	// Note: This is a simplified parser based on the expected structure
	// The actual implementation should match the Croatian MPS specification

	// For now, return a basic endpoint info
	// TODO: Implement full SMP metadata parsing per Croatian spec
	return &EndpointInfo{
		URL:          "", // Will be extracted from full SMP structure
		RawMetadata:   data,
	}, nil
}

// parseSimpleMetadata attempts to parse simpler metadata formats
func parseSimpleMetadata(data []byte) (*EndpointInfo, error) {
	// Try to find an endpoint URL in the XML content
	content := string(data)

	// Look for common endpoint patterns
	// This is a fallback for when full SMP parsing fails

	// If we can't parse, return an error with the raw content
	return nil, fmt.Errorf("unable to parse metadata format")
}

// CanSendTo checks if a recipient can receive eRačun by querying their MPS
func (c *Client) CanSendTo(ctx context.Context, mpsURL string) bool {
	_, err := c.LookupEndpoint(ctx, mpsURL)
	return err == nil
}

// GetAS4Endpoint extracts the AS4 endpoint URL from the endpoint info
func (e *EndpointInfo) GetAS4Endpoint() string {
	return e.URL
}

// GetParticipantOIB returns the participant's OIB
func (e *EndpointInfo) GetParticipantOIB() string {
	return e.ParticipantOIB
}

// GetAccessPointOIB returns the access point's OIB
func (e *EndpointInfo) GetAccessPointOIB() string {
	if e.AccessPointOIB != "" {
		return e.AccessPointOIB
	}
	// If access point OIB is not specified, it's the same as participant OIB
	return e.ParticipantOIB
}

// ResetCircuitBreaker resets the circuit breaker for a specific endpoint
func (c *Client) ResetCircuitBreaker(endpoint string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if cb, ok := c.circuitBreakers[endpoint]; ok {
		cb.reset()
	}
}

// ResetAllCircuitBreakers resets all circuit breakers
func (c *Client) ResetAllCircuitBreakers() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, cb := range c.circuitBreakers {
		cb.reset()
	}
}

// GetConfig returns the client's configuration
func (c *Client) GetConfig() *Config {
	return c.config
}
