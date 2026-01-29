package as4

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/compliance"
)

// Client handles AS4 message submission to the Domibus gateway.
// It implements the Croatia eRačun-AS4 profile based on CEF eDelivery AS4 v1.15.
type Client struct {
	httpClient       *http.Client
	domibusURL       string
	gatewayID        string // Our access point identifier
	gatewayOIB       string // Our OIB for signing context
	enableTLS        bool
	requestTimeout   time.Duration
	idempotencyStore IdempotencyStore
	maxRetries       int
	retryBaseDelay   time.Duration
	retryMaxDelay    time.Duration
	residencyPolicy  *compliance.ResidencyPolicy
	logger           *slog.Logger
}

// Config holds the AS4 client configuration
type Config struct {
	// DomibusURL is the base URL of the Domibus gateway (e.g., https://domibus.example.com)
	DomibusURL string

	// GatewayID is our access point identifier (e.g., "urn:fisky:as4:gateway")
	GatewayID string

	// GatewayOIB is our OIB used in the signing context
	GatewayOIB string

	// EnableTLS enables TLS verification (should be true in production)
	EnableTLS bool

	// RequestTimeout is the timeout for AS4 requests
	RequestTimeout time.Duration

	// IdempotencyStore prevents duplicate sends
	IdempotencyStore IdempotencyStore

	// MaxRetries is the number of retry attempts after the initial send
	MaxRetries int

	// RetryBaseDelay is the base delay for exponential backoff retries
	RetryBaseDelay time.Duration

	// RetryMaxDelay caps the exponential backoff delay
	RetryMaxDelay time.Duration

	// ResidencyPolicy enforces EU-only endpoint checks when configured
	ResidencyPolicy *compliance.ResidencyPolicy

	// Logger is the structured logger for observability
	Logger *slog.Logger
}

// IdempotencyStore prevents duplicate AS4 message submissions
type IdempotencyStore interface {
	// Check returns true if the tracking ID has already been processed
	Check(ctx context.Context, trackingID string) (bool, error)
	// Mark marks the tracking ID as processed
	Mark(ctx context.Context, trackingID string) error
}

// NewClient creates a new AS4 client
func NewClient(cfg *Config) (*Client, error) {
	if cfg.DomibusURL == "" {
		return nil, fmt.Errorf("DomibusURL is required")
	}
	if cfg.GatewayID == "" {
		return nil, fmt.Errorf("GatewayID is required")
	}
	if cfg.GatewayOIB == "" {
		return nil, fmt.Errorf("GatewayOIB is required")
	}
	if cfg.ResidencyPolicy != nil {
		if err := cfg.ResidencyPolicy.CheckEndpoint(cfg.DomibusURL); err != nil {
			return nil, err
		}
	}

	timeout := cfg.RequestTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	maxRetries := cfg.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}

	retryBaseDelay := cfg.RetryBaseDelay
	if retryBaseDelay == 0 {
		retryBaseDelay = time.Second
	}

	retryMaxDelay := cfg.RetryMaxDelay
	if retryMaxDelay == 0 {
		retryMaxDelay = 30 * time.Second
	}

	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: buildTLSConfig(cfg.EnableTLS),
			},
		},
		domibusURL:       strings.TrimSuffix(cfg.DomibusURL, "/"),
		gatewayID:        cfg.GatewayID,
		gatewayOIB:       cfg.GatewayOIB,
		enableTLS:        cfg.EnableTLS,
		requestTimeout:   timeout,
		idempotencyStore: cfg.IdempotencyStore,
		maxRetries:       maxRetries,
		retryBaseDelay:   retryBaseDelay,
		retryMaxDelay:    retryMaxDelay,
		residencyPolicy:  cfg.ResidencyPolicy,
		logger:           logger,
	}, nil
}

// buildTLSConfig creates a TLS configuration based on the enableTLS flag.
// When enableTLS is true (production), it returns a config with full certificate verification.
// When enableTLS is false (demo/self-signed), it returns a config that skips certificate verification.
func buildTLSConfig(enableTLS bool) *tls.Config {
	if enableTLS {
		// Production mode: strict TLS verification
		return &tls.Config{
			MinVersion: tls.VersionTLS12,
			// Use system default certificate pool
			// ServerName validation will be handled automatically
		}
	}
	// Demo/self-signed mode: skip certificate verification
	// WARNING: This should only be used in demo/test environments
	return &tls.Config{
		InsecureSkipVerify: true,
	}
}

// SendRequest contains all information needed to send an AS4 message
type SendRequest struct {
	// TrackingIdentifier is the end-to-end tracking ID
	TrackingIdentifier string

	// OriginalSender is the C1 identifier (ISO6523 format with OIB)
	// Format: iso6523-actorid-upis::9934:<OIB>
	OriginalSender string

	// FinalRecipient is the C4 identifier (ISO6523 format with OIB)
	// Format: iso6523-actorid-upis::9934:<OIB>
	FinalRecipient string

	// RecipientAS4Endpoint is the URL of the recipient's AS4 access point
	RecipientAS4Endpoint string

	// Payload is the UBL invoice XML bytes
	Payload []byte

	// PayloadID is a unique identifier for this payload
	PayloadID string

	// ConversationID links related messages
	ConversationID string
}

// SendResponse contains the result of an AS4 send operation
type SendResponse struct {
	// Success indicates if the message was accepted by Domibus
	Success bool

	// MessageID is the Domibus-assigned message ID
	MessageID string

	// TrackingIdentifier is the end-to-end tracking ID
	TrackingIdentifier string

	// Status is the delivery status
	Status models.DeliveryStatus

	// Timestamp is when the message was accepted
	Timestamp time.Time

	// Receipt contains the AS4 receipt/response
	Receipt []byte

	// Error contains any error message
	Error string

	// ErrorCode is a structured error code for UI handling
	ErrorCode ErrorCode

	// Retryable indicates if this failure can be retried
	Retryable bool

	// RetryAfter is a suggested duration after which to retry
	RetryAfter time.Duration

	// Attempts is the number of send attempts made
	Attempts int

	// LastAttemptAt is when the last attempt was made
	LastAttemptAt time.Time
}

// ErrorCode is a structured error code for AS4 failures
type ErrorCode string

const (
	// ErrorCodeTransient indicates a temporary failure that should be retried
	ErrorCodeTransient ErrorCode = "TRANSIENT_ERROR"
	// ErrorCodeTimeout indicates the request timed out
	ErrorCodeTimeout ErrorCode = "TIMEOUT"
	// ErrorCodeNetwork indicates a network-level failure
	ErrorCodeNetwork ErrorCode = "NETWORK_ERROR"
	// ErrorCodeServer indicates the server returned an error (5xx)
	ErrorCodeServer ErrorCode = "SERVER_ERROR"
	// ErrorCodeRateLimited indicates too many requests
	ErrorCodeRateLimited ErrorCode = "RATE_LIMITED"
	// ErrorCodeClient indicates a client-side error (4xx)
	ErrorCodeClient ErrorCode = "CLIENT_ERROR"
	// ErrorCodeInvalidPayload indicates the payload was rejected
	ErrorCodeInvalidPayload ErrorCode = "INVALID_PAYLOAD"
	// ErrorCodeAuthentication indicates authentication failed
	ErrorCodeAuthentication ErrorCode = "AUTHENTICATION_FAILED"
	// ErrorCodeUnknown indicates an unknown error type
	ErrorCodeUnknown ErrorCode = "UNKNOWN_ERROR"
)

// Send sends an eRačun via AS4 to the recipient's access point
func (c *Client) Send(ctx context.Context, req *SendRequest) (*SendResponse, error) {
	// Validate request
	if err := c.validateSendRequest(req); err != nil {
		return nil, fmt.Errorf("invalid send request: %w", err)
	}

	// Check idempotency
	if c.idempotencyStore != nil {
		processed, err := c.idempotencyStore.Check(ctx, req.TrackingIdentifier)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if processed {
			return &SendResponse{
				Success:            true,
				TrackingIdentifier: req.TrackingIdentifier,
				Status:             models.DeliveryStatusSent,
				Timestamp:          time.Now(),
			}, nil
		}
	}

	// Generate message ID if not provided
	messageID := req.PayloadID
	if messageID == "" {
		messageID = generateMessageID(req.TrackingIdentifier)
	}

	var lastResp *SendResponse
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		resp, retryable, err := c.sendOnce(ctx, req, messageID, attempt+1)
		if err != nil {
			return resp, err
		}
		lastResp = resp

		if resp.Success {
			if c.idempotencyStore != nil {
				if err := c.idempotencyStore.Mark(ctx, req.TrackingIdentifier); err != nil {
					// Log idempotency mark error but don't fail the send
					c.logger.LogAttrs(ctx, slog.LevelWarn,
						"failed to mark idempotency after successful AS4 send",
						slog.String("tracking_identifier", req.TrackingIdentifier),
						slog.String("message_id", resp.MessageID),
						slog.String("error", err.Error()),
					)
				}
			}
			return resp, nil
		}

		if !retryable || attempt == c.maxRetries {
			// Final attempt failed - update response with retry info
			resp.Retryable = false
			return resp, nil
		}

		// Calculate retry delay and set retry info
		delay := c.retryDelay(attempt + 1)
		resp.Retryable = true
		resp.RetryAfter = delay

		if err := sleepWithContext(ctx, delay); err != nil {
			return resp, err
		}
	}

	if lastResp == nil {
		lastResp = &SendResponse{
			Success:            false,
			TrackingIdentifier: req.TrackingIdentifier,
			Status:             models.DeliveryStatusFailed,
			Timestamp:          time.Now(),
			Error:              "AS4 send failed",
		}
	}

	return lastResp, nil
}

// validateSendRequest validates the send request
func (c *Client) validateSendRequest(req *SendRequest) error {
	if req == nil {
		return fmt.Errorf("send request is required")
	}
	if req.TrackingIdentifier == "" {
		return &ErrAS4MissingTrackingID{}
	}
	if req.OriginalSender == "" {
		return fmt.Errorf("original sender is required")
	}
	if req.FinalRecipient == "" {
		return fmt.Errorf("final recipient is required")
	}
	if req.RecipientAS4Endpoint == "" {
		return fmt.Errorf("recipient AS4 endpoint is required")
	}
	if len(req.Payload) == 0 {
		return fmt.Errorf("payload is required")
	}
	if c.residencyPolicy != nil {
		if err := c.residencyPolicy.CheckEndpoint(req.RecipientAS4Endpoint); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) sendOnce(ctx context.Context, req *SendRequest, messageID string, attempt int) (*SendResponse, bool, error) {
	// Build AS4 MIME message
	as4Message, err := c.buildAS4Message(req, messageID)
	if err != nil {
		return nil, false, fmt.Errorf("failed to build AS4 message: %w", err)
	}

	// Send to Domibus
	domibusEndpoint := c.domibusURL + "/domibus-backend/messaging/inbound"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", domibusEndpoint, as4Message)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "multipart/related; type=\"application/soap+xml\"")

	// Execute request
	startTime := time.Now()
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		resp := &SendResponse{
			Success:            false,
			MessageID:          messageID,
			TrackingIdentifier: req.TrackingIdentifier,
			Status:             models.DeliveryStatusFailed,
			Timestamp:          startTime,
			Attempts:           attempt,
			LastAttemptAt:      startTime,
			Error:              fmt.Sprintf("HTTP request failed: %v", err),
		}
		if ctx.Err() != nil {
			resp.ErrorCode = ErrorCodeTimeout
			return resp, false, ctx.Err()
		}
		// Classify the transport error
		if isTimeoutError(err) {
			resp.ErrorCode = ErrorCodeTimeout
		} else if isRetryableTransportError(err) {
			resp.ErrorCode = ErrorCodeNetwork
		} else {
			resp.ErrorCode = ErrorCodeTransient
		}
		return resp, isRetryableTransportError(err), nil
	}
	defer httpResp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		resp := &SendResponse{
			Success:            false,
			MessageID:          messageID,
			TrackingIdentifier: req.TrackingIdentifier,
			Status:             models.DeliveryStatusFailed,
			Timestamp:          startTime,
			Attempts:           attempt,
			LastAttemptAt:      startTime,
			Error:              fmt.Sprintf("failed to read response: %v", err),
			ErrorCode:          ErrorCodeNetwork,
		}
		return resp, isRetryableTransportError(err), nil
	}

	// Process response
	success := httpResp.StatusCode >= 200 && httpResp.StatusCode < 300
	status := models.DeliveryStatusSent
	if !success {
		status = models.DeliveryStatusFailed
	}

	response := &SendResponse{
		Success:            success,
		MessageID:          messageID,
		TrackingIdentifier: req.TrackingIdentifier,
		Status:             status,
		Timestamp:          startTime,
		Attempts:           attempt,
		LastAttemptAt:      startTime,
		Receipt:            respBody,
	}

	if !success {
		response.Error = fmt.Sprintf("HTTP %d: %s", httpResp.StatusCode, string(respBody))
		response.ErrorCode = c.classifyHTTPError(httpResp.StatusCode)
	}

	retryable := !success && isRetryableStatus(httpResp.StatusCode)
	return response, retryable, nil
}

func (c *Client) retryDelay(attempt int) time.Duration {
	delay := c.retryBaseDelay
	for i := 1; i < attempt; i++ {
		delay = time.Duration(float64(delay) * 2)
		if c.retryMaxDelay > 0 && delay > c.retryMaxDelay {
			return c.retryMaxDelay
		}
	}
	if c.retryMaxDelay > 0 && delay > c.retryMaxDelay {
		return c.retryMaxDelay
	}
	return delay
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableStatus(statusCode int) bool {
	if statusCode == http.StatusRequestTimeout || statusCode == http.StatusTooManyRequests {
		return true
	}
	return statusCode >= 500 && statusCode <= 599
}

func isRetryableTransportError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout() || netErr.Temporary()
	}

	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "timeout") || strings.Contains(errStr, "connection reset") || strings.Contains(errStr, "temporary")
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded")
}

// classifyHTTPError classifies an HTTP status code into an ErrorCode
func (c *Client) classifyHTTPError(statusCode int) ErrorCode {
	switch {
	case statusCode == http.StatusRequestTimeout:
		return ErrorCodeTimeout
	case statusCode == http.StatusTooManyRequests:
		return ErrorCodeRateLimited
	case statusCode >= 400 && statusCode < 500:
		// Client errors - check for specific codes
		switch statusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return ErrorCodeAuthentication
		case http.StatusBadRequest, http.StatusUnprocessableEntity:
			return ErrorCodeInvalidPayload
		default:
			return ErrorCodeClient
		}
	case statusCode >= 500 && statusCode < 600:
		return ErrorCodeServer
	default:
		return ErrorCodeUnknown
	}
}

// ErrorInfo provides user-friendly error information for UI display
type ErrorInfo struct {
	// Title is a short, user-friendly error title
	Title string

	// Description is a detailed explanation of what went wrong
	Description string

	// NextAction is a suggested action for the user
	NextAction string

	// CanRetry indicates if the user can manually retry
	CanRetry bool

	// ContactSupport indicates if support should be contacted
	ContactSupport bool
}

// GetErrorInfo returns user-friendly error information for an error code
func GetErrorInfo(code ErrorCode) ErrorInfo {
	switch code {
	case ErrorCodeTransient:
		return ErrorInfo{
			Title:          "Temporary Connection Issue",
			Description:    "A temporary network issue occurred while sending the invoice.",
			NextAction:     "The system will automatically retry. If the problem persists, contact support.",
			CanRetry:       true,
			ContactSupport: false,
		}
	case ErrorCodeTimeout:
		return ErrorInfo{
			Title:          "Request Timeout",
			Description:    "The request timed out waiting for a response from the recipient's access point.",
			NextAction:     "The system will automatically retry. Check your network connection.",
			CanRetry:       true,
			ContactSupport: false,
		}
	case ErrorCodeNetwork:
		return ErrorInfo{
			Title:          "Network Error",
			Description:    "A network error occurred while communicating with the AS4 gateway.",
			NextAction:     "The system will automatically retry. Check your network connection.",
			CanRetry:       true,
			ContactSupport: false,
		}
	case ErrorCodeServer:
		return ErrorInfo{
			Title:          "Service Unavailable",
			Description:    "The recipient's access point or our gateway is temporarily unavailable.",
			NextAction:     "The system will automatically retry. If the problem persists, contact support.",
			CanRetry:       true,
			ContactSupport: false,
		}
	case ErrorCodeRateLimited:
		return ErrorInfo{
			Title:          "Too Many Requests",
			Description:    "The system is sending too many requests. Please wait before trying again.",
			NextAction:     "Wait a few minutes, then try again. The system will retry automatically.",
			CanRetry:       true,
			ContactSupport: false,
		}
	case ErrorCodeClient:
		return ErrorInfo{
			Title:          "Invalid Request",
			Description:    "The request was rejected by the recipient's access point.",
			NextAction:     "Review the invoice details and try again. Contact support if the problem persists.",
			CanRetry:       true,
			ContactSupport: true,
		}
	case ErrorCodeInvalidPayload:
		return ErrorInfo{
			Title:          "Invalid Invoice Format",
			Description:    "The invoice XML was rejected. It may not conform to the required format or contain invalid data.",
			NextAction:     "Review the invoice details, ensure all required fields are filled correctly, and try again.",
			CanRetry:       true,
			ContactSupport: true,
		}
	case ErrorCodeAuthentication:
		return ErrorInfo{
			Title:          "Authentication Failed",
			Description:    "Authentication with the AS4 gateway failed. This may be a certificate or configuration issue.",
			NextAction:     "Contact support to resolve the authentication issue.",
			CanRetry:       false,
			ContactSupport: true,
		}
	default:
		return ErrorInfo{
			Title:          "Unknown Error",
			Description:    "An unexpected error occurred while sending the invoice.",
			NextAction:     "Try again. If the problem persists, contact support with the error details.",
			CanRetry:       true,
			ContactSupport: true,
		}
	}
}

// ShouldCreateRetryJob returns true if a background retry job should be created
func (r *SendResponse) ShouldCreateRetryJob() bool {
	return !r.Success && r.Retryable && r.ErrorCode != ErrorCodeAuthentication && r.ErrorCode != ErrorCodeInvalidPayload
}

// JobPriority returns a suggested job priority based on the error type
func (r *SendResponse) JobPriority() int {
	switch r.ErrorCode {
	case ErrorCodeRateLimited:
		return 1 // Lowest priority - back off
	case ErrorCodeTimeout, ErrorCodeNetwork, ErrorCodeTransient:
		return 5 // Medium priority - transient issues
	case ErrorCodeServer:
		return 3 // Lower priority - server issues, back off
	default:
		return 5 // Default medium priority
	}
}

// buildAS4Message builds the AS4 MIME message for submission to Domibus
// This creates a multipart/related message with the SOAP envelope and payload
func (c *Client) buildAS4Message(req *SendRequest, messageID string) (io.Reader, error) {
	// Create a buffer for the multipart message
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Set content type for multipart/related
	// Note: We'll need to manually construct the proper MIME headers
	// For now, this is a simplified version

	// In a full implementation, we would:
	// 1. Create the SOAP envelope with AS4 messaging headers
	// 2. Include originalSender, finalRecipient, trackingIdentifier
	// 3. Attach the UBL payload as a MIME part
	// 4. Add any required security/signature elements

	// For now, create a basic SOAP wrapper
	soapEnvelope := c.buildSOAPEnvelope(req, messageID)

	// Write SOAP part
	soapHeaders := textproto.MIMEHeader{}
	soapHeaders.Set("Content-Type", "application/soap+xml; charset=utf-8")
	soapHeaders.Set("Content-ID", fmt.Sprintf("<%s@soap-part>", messageID))

	soapPart, err := writer.CreatePart(soapHeaders)
	if err != nil {
		return nil, fmt.Errorf("failed to create SOAP part: %w", err)
	}

	if _, err := soapPart.Write(soapEnvelope); err != nil {
		return nil, fmt.Errorf("failed to write SOAP part: %w", err)
	}

	// Write payload part
	payloadHeaders := textproto.MIMEHeader{}
	payloadHeaders.Set("Content-Type", "application/xml")
	payloadHeaders.Set("Content-ID", fmt.Sprintf("<%s@payload>", req.PayloadID))
	payloadHeaders.Set("Content-Transfer-Encoding", "binary")

	part, err := writer.CreatePart(payloadHeaders)
	if err != nil {
		return nil, fmt.Errorf("failed to create payload part: %w", err)
	}

	if _, err := part.Write(req.Payload); err != nil {
		return nil, fmt.Errorf("failed to write payload: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	// The actual implementation would need proper MIME construction
	// This is a placeholder that returns the buffer content
	return &buf, nil
}

// buildSOAPEnvelope creates the SOAP envelope for AS4 messaging
func (c *Client) buildSOAPEnvelope(req *SendRequest, messageID string) []byte {
	// This is a simplified SOAP envelope structure
	// A full implementation would include:
	// - Proper AS4 messaging headers per the Croatia profile
	// - Security/signature elements
	// - EBMS 3.0 compliant structure

	soap := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Header>
    <eb:Messaging xmlns:eb="http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/">
      <eb:UserMessage>
        <eb:MessageInfo>
          <eb:Timestamp>%s</eb:Timestamp>
          <eb:MessageId>%s</eb:MessageId>
        </eb:MessageInfo>
        <eb:PartyInfo>
          <eb:From>
            <eb:PartyId type="iso6523-actorid-upis">%s</eb:PartyId>
            <eb:Role>http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/sender</eb:Role>
          </eb:From>
          <eb:To>
            <eb:PartyId type="iso6523-actorid-upis">%s</eb:PartyId>
            <eb:Role>http://docs.oasis-open.org/ebxml-msg/ebms/v3.0/ns/core/200704/recipient</eb:Role>
          </eb:To>
        </eb:PartyInfo>
        <eb:CollaborationInfo>
          <eb:AgreementRef>urn:fisky:eracun:agreement</eb:AgreementRef>
          <eb:Service>urn:fisky:eracun:service</eb:Service>
          <eb:Action>Croatia_eRačun</eb:Action>
        </eb:CollaborationInfo>
        <eb:MessageProperties>
          <eb:Property name="originalSender">%s</eb:Property>
          <eb:Property name="finalRecipient">%s</eb:Property>
          <eb:Property name="trackingIdentifier">%s</eb:Property>
        </eb:MessageProperties>
        <eb:PayloadInfo>
          <eb:PartInfo>
            <eb:PartProperties>
              <eb:Property name="MimeType">application/xml</eb:Property>
              <eb:Property name="CompressionType">application/gzip</eb:Property>
            </eb:PartProperties>
          </eb:PartInfo>
        </eb:PayloadInfo>
      </eb:UserMessage>
    </eb:Messaging>
  </soap:Header>
  <soap:Body>
    <!-- Payload reference would go here -->
  </soap:Body>
</soap:Envelope>`,
		time.Now().Format(time.RFC3339Nano),
		messageID,
		c.formatPartyID(c.gatewayOIB),
		c.formatPartyID(extractOIB(req.FinalRecipient)),
		req.OriginalSender,
		req.FinalRecipient,
		req.TrackingIdentifier,
	)

	return []byte(soap)
}

// formatPartyID formats an OIB as an ISO6523 participant identifier
func (c *Client) formatPartyID(oib string) string {
	return fmt.Sprintf("iso6523-actorid-upis::9934:%s", oib)
}

// extractOIB extracts the OIB from an ISO6523 participant identifier
func extractOIB(identifier string) string {
	// Format: iso6523-actorid-upis::9934:<OIB>
	parts := strings.Split(identifier, "::")
	if len(parts) >= 2 {
		oibParts := strings.Split(parts[1], ":")
		if len(oibParts) >= 2 {
			return oibParts[1]
		}
	}
	return identifier
}

// generateMessageID generates a unique message ID based on the tracking ID
func generateMessageID(trackingID string) string {
	hash := sha256.Sum256([]byte(trackingID + time.Now().String()))
	return "msg_" + hex.EncodeToString(hash[:])[:32]
}

// GenerateTrackingIdentifier generates a unique tracking identifier
// Format: <gateway-oib>-<timestamp>-<random>
func GenerateTrackingIdentifier(gatewayOIB string) string {
	timestamp := time.Now().UTC().Format("20060102150405")
	random := generateRandomString(8)
	return fmt.Sprintf("%s-%s-%s", gatewayOIB, timestamp, random)
}

// generateRandomString generates a random alphanumeric string
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		hash := sha256.Sum256([]byte(string(rune(i)) + time.Now().String()))
		b[i] = charset[int(hash[0])%len(charset)]
	}
	return string(b)
}
