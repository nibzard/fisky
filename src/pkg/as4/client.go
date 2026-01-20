package as4

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// Client handles AS4 message submission to the Domibus gateway.
// It implements the Croatia eRačun-AS4 profile based on CEF eDelivery AS4 v1.15.
type Client struct {
	httpClient      *http.Client
	domibusURL      string
	gatewayID       string // Our access point identifier
	gatewayOIB      string // Our OIB for signing context
	enableTLS       bool
	requestTimeout  time.Duration
	idempotencyStore IdempotencyStore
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

	timeout := cfg.RequestTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				TLSClientConfig: nil, // TODO: Configure TLS based on cfg.EnableTLS
			},
		},
		domibusURL:      strings.TrimSuffix(cfg.DomibusURL, "/"),
		gatewayID:       cfg.GatewayID,
		gatewayOIB:      cfg.GatewayOIB,
		enableTLS:       cfg.EnableTLS,
		requestTimeout:  timeout,
		idempotencyStore: cfg.IdempotencyStore,
	}, nil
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
}

// Send sends an eRačun via AS4 to the recipient's access point
func (c *Client) Send(ctx context.Context, req *SendRequest) (*SendResponse, error) {
	// Check idempotency
	if c.idempotencyStore != nil {
		processed, err := c.idempotencyStore.Check(ctx, req.TrackingIdentifier)
		if err != nil {
			return nil, fmt.Errorf("idempotency check failed: %w", err)
		}
		if processed {
			return &SendResponse{
				Success:           false,
				TrackingIdentifier: req.TrackingIdentifier,
				Status:            models.DeliveryStatusSent, // Already sent
				Timestamp:         time.Now(),
				Error:             "message already processed",
			}, nil
		}
	}

	// Validate request
	if err := c.validateSendRequest(req); err != nil {
		return nil, fmt.Errorf("invalid send request: %w", err)
	}

	// Generate message ID if not provided
	messageID := req.PayloadID
	if messageID == "" {
		messageID = generateMessageID(req.TrackingIdentifier)
	}

	// Build AS4 MIME message
	as4Message, err := c.buildAS4Message(req, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to build AS4 message: %w", err)
	}

	// Send to Domibus
	domibusEndpoint := c.domibusURL + "/domibus-backend/messaging/inbound"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", domibusEndpoint, as4Message)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "multipart/related; type=\"application/soap+xml\"")

	// Execute request
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return &SendResponse{
			Success:           false,
			TrackingIdentifier: req.TrackingIdentifier,
			Status:            models.DeliveryStatusFailed,
			Timestamp:         time.Now(),
			Error:             fmt.Sprintf("HTTP request failed: %v", err),
		}, nil
	}
	defer httpResp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return &SendResponse{
			Success:           false,
			TrackingIdentifier: req.TrackingIdentifier,
			Status:            models.DeliveryStatusFailed,
			Timestamp:         time.Now(),
			Error:             fmt.Sprintf("failed to read response: %v", err),
		}, nil
	}

	// Process response
	success := httpResp.StatusCode >= 200 && httpResp.StatusCode < 300
	status := models.DeliveryStatusSent
	if success {
		status = models.DeliveryStatusSent
	} else {
		status = models.DeliveryStatusFailed
	}

	response := &SendResponse{
		Success:           success,
		MessageID:         messageID,
		TrackingIdentifier: req.TrackingIdentifier,
		Status:            status,
		Timestamp:         time.Now(),
		Receipt:           respBody,
	}

	if !success {
		response.Error = fmt.Sprintf("HTTP %d: %s", httpResp.StatusCode, string(respBody))
	}

	// Mark as processed
	if c.idempotencyStore != nil && success {
		if err := c.idempotencyStore.Mark(ctx, req.TrackingIdentifier); err != nil {
			// Log error but don't fail the send
			// TODO: Add proper logging
		}
	}

	return response, nil
}

// validateSendRequest validates the send request
func (c *Client) validateSendRequest(req *SendRequest) error {
	if req.TrackingIdentifier == "" {
		return apperrors.ErrAS4MissingTrackingID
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
	return nil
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
	headers := make(map[string]string)
	headers["Content-Type"] = "application/soap+xml; charset=utf-8"
	headers["Content-ID"] = fmt.Sprintf("<%s@soap-part>", messageID)

	if err := writer.WriteField("soap", string(soapEnvelope)); err != nil {
		return nil, fmt.Errorf("failed to write SOAP part: %w", err)
	}

	// Write payload part
	payloadHeaders := map[string]string{
		"Content-Type":       "application/xml",
		"Content-ID":         fmt.Sprintf("<%s@payload>", req.PayloadID),
		"Content-Transfer-Encoding": "binary",
	}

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
