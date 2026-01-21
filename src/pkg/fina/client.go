// Package fina provides a client for interacting with FINA's B2G eRačun web services.
// This implements the technical specification available at:
// https://www.fina.hr/javne-usluge/e-racun-u-javnoj-nabavi/tehnicka-specifikacija/technical-specifications-invoicing-the-government-using-the-pki-method
package fina

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"fisky/src/internal/config"
	b2gmodels "fisky/src/internal/models/b2g"
	"fisky/src/pkg/errors"
	b2gerrors "fisky/src/pkg/errors/b2g"
)

// Client is a SOAP client for FINA B2G web services
type Client struct {
	httpClient    *http.Client
	config        *config.B2GConfig
	supplierID    string
	additionalID  string
	erpID         string
}

// NewClient creates a new FINA B2G client
func NewClient(cfg *config.B2GConfig) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid B2G config: %w", err)
	}

	tlsConfig, err := cfg.TLSConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create TLS config: %w", err)
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				TLSClientConfig: tlsConfig,
			},
		},
		config:       cfg,
		supplierID:   cfg.SupplierID,
		additionalID: cfg.AdditionalSupplierID,
		erpID:        cfg.ERPID,
	}, nil
}

// Echo sends an echo message to test connectivity with FINA
func (c *Client) Echo(ctx context.Context, echo string) (*b2gmodels.B2GEchoResponse, error) {
	if echo == "" {
		echo = "Ping"
	}

	req := &b2gmodels.B2GEchoRequest{
		B2GMessage: b2gmodels.B2GMessage{
			MessageID:    generateMessageID(),
			SupplierID:   c.supplierID,
			AdditionalID: c.additionalID,
			MessageType:  b2gmodels.B2GMessageEcho,
		},
		Echo: echo,
	}

	soapEnv, err := c.buildEchoSOAP(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build SOAP envelope: %w", err)
	}

	resp, err := c.sendSOAP(ctx, c.config.EchoEndpoint(), soapEnv)
	if err != nil {
		return nil, err
	}

	return c.parseEchoResponse(resp)
}

// SendInvoice sends a B2G invoice to FINA
func (c *Client) SendInvoice(ctx context.Context, req *b2gmodels.B2GSendInvoiceRequest) (*b2gmodels.B2GSendInvoiceResponse, error) {
	// Validate request
	if err := c.validateSendInvoiceRequest(req); err != nil {
		return nil, err
	}

	// Set default values
	if req.MessageID == "" {
		req.MessageID = generateMessageID()
	}
	req.SupplierID = c.supplierID
	req.AdditionalID = c.additionalID
	req.MessageType = b2gmodels.B2GMessageSendInvoice
	req.SpecificationIdentifier = c.config.SpecificationIdentifier()

	// Validate XML standard
	if !strings.EqualFold(req.XMLStandard, "UBL") && !strings.EqualFold(req.XMLStandard, "CII") {
		return nil, &b2gerrors.ErrB2GInvalidXMLStandard{XMLStandard: req.XMLStandard}
	}

	soapEnv, err := c.buildSendInvoiceSOAP(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build SOAP envelope: %w", err)
	}

	resp, err := c.sendSOAP(ctx, c.config.SendEndpoint(), soapEnv)
	if err != nil {
		return nil, err
	}

	return c.parseSendInvoiceResponse(resp)
}

// GetInvoiceStatus retrieves the status of a B2G invoice from FINA
func (c *Client) GetInvoiceStatus(ctx context.Context, supplierInvoiceID string, invoiceYear int, documentCurrencyCode *string) (*b2gmodels.B2GGetStatusResponse, error) {
	if supplierInvoiceID == "" {
		return nil, &b2gerrors.ErrB2GInvalidMessage{Field: "SupplierInvoiceID"}
	}
	if invoiceYear <= 0 {
		return nil, &b2gerrors.ErrB2GInvalidMessage{Field: "InvoiceYear", Message: "must be a positive year"}
	}

	req := &b2gmodels.B2GGetStatusRequest{
		B2GMessage: b2gmodels.B2GMessage{
			MessageID:    generateMessageID(),
			SupplierID:   c.supplierID,
			AdditionalID: c.additionalID,
			MessageType:  b2gmodels.B2GMessageGetStatus,
		},
		SupplierInvoiceID: supplierInvoiceID,
		InvoiceYear:       invoiceYear,
		DocumentCurrencyCode: documentCurrencyCode,
	}

	soapEnv, err := c.buildGetStatusSOAP(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build SOAP envelope: %w", err)
	}

	resp, err := c.sendSOAP(ctx, c.config.StatusEndpoint(), soapEnv)
	if err != nil {
		return nil, err
	}

	return c.parseGetStatusResponse(resp)
}

// validateSendInvoiceRequest validates the send invoice request
func (c *Client) validateSendInvoiceRequest(req *b2gmodels.B2GSendInvoiceRequest) error {
	if req == nil {
		return &b2gerrors.ErrB2GInvalidMessage{Message: "request is nil"}
	}
	if req.SupplierInvoiceID == "" {
		return &b2gerrors.ErrB2GInvalidMessage{Field: "SupplierInvoiceID"}
	}
	if req.BuyerID == "" {
		return &b2gerrors.ErrB2GInvalidMessage{Field: "BuyerID"}
	}
	if req.XMLStandard == "" {
		return &b2gerrors.ErrB2GInvalidMessage{Field: "XMLStandard"}
	}
	if req.InvoiceEnvelope == "" && req.CreditNoteEnvelope == "" {
		return &b2gerrors.ErrB2GInvalidMessage{Field: "InvoiceEnvelope", Message: "either InvoiceEnvelope or CreditNoteEnvelope is required"}
	}

	// Validate OIB format for supplier ID
	if err := validateOIBIdentifier(req.SupplierID); err != nil {
		return &b2gerrors.ErrB2GInvalidSupplierID{SupplierID: req.SupplierID, Reason: err.Error()}
	}

	// Validate OIB format for buyer ID
	if err := validateOIBIdentifier(req.BuyerID); err != nil {
		return &b2gerrors.ErrB2GInvalidBuyerID{BuyerID: req.BuyerID, Reason: err.Error()}
	}

	return nil
}

// sendSOAP sends a SOAP request and returns the response
func (c *Client) sendSOAP(ctx context.Context, endpoint string, soapEnv []byte) ([]byte, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(soapEnv))
	if err != nil {
		return nil, &b2gerrors.ErrB2GConnectionFailed{Reason: "failed to create HTTP request", Err: err}
	}

	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")
	httpReq.Header.Set("SOAPAction", endpoint)

	startTime := time.Now()
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, &b2gerrors.ErrB2GConnectionFailed{Reason: "HTTP request failed", Err: err}
	}
	defer httpResp.Body.Close()

	// Log timing
	duration := time.Since(startTime)
	_ = duration // TODO: Add metrics/logging

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, &b2gerrors.ErrB2GConnectionFailed{Reason: "failed to read response", Err: err}
	}

	if httpResp.StatusCode != http.StatusOK {
		return nil, &b2gerrors.ErrB2GConnectionFailed{
			Reason: fmt.Sprintf("unexpected status code: %d", httpResp.StatusCode),
			Err:    fmt.Errorf("response: %s", string(respBody)),
		}
	}

	return respBody, nil
}

// parseEchoResponse parses the echo response from FINA
func (c *Client) parseEchoResponse(soapBody []byte) (*b2gmodels.B2GEchoResponse, error) {
	var env soapEnvelope
	if err := xml.Unmarshal(soapBody, &env); err != nil {
		return nil, fmt.Errorf("failed to unmarshal SOAP response: %w", err)
	}

	if env.Body.Fault != nil {
		return nil, fmt.Errorf("SOAP fault: %s - %s", env.Body.Fault.FaultCode, env.Body.Fault.FaultString)
	}

	ack := env.Body.EchoAck
	if ack == nil {
		return nil, fmt.Errorf("response does not contain EchoAck")
	}

	return ack, nil
}

// parseSendInvoiceResponse parses the send invoice response from FINA
func (c *Client) parseSendInvoiceResponse(soapBody []byte) (*b2gmodels.B2GSendInvoiceResponse, error) {
	var env soapEnvelope
	if err := xml.Unmarshal(soapBody, &env); err != nil {
		return nil, fmt.Errorf("failed to unmarshal SOAP response: %w", err)
	}

	if env.Body.Fault != nil {
		return nil, fmt.Errorf("SOAP fault: %s - %s", env.Body.Fault.FaultCode, env.Body.Fault.FaultString)
	}

	ack := env.Body.SendInvoiceAck
	if ack == nil {
		return nil, fmt.Errorf("response does not contain SendInvoiceAck")
	}

	// Handle error statuses
	if ack.AckStatus != b2gmodels.B2GAckStatusAccepted {
		switch ack.AckStatusCode {
		case b2gmodels.B2GAckStatusCodeInvalidSignature:
			return nil, &b2gerrors.ErrB2GInvalidSignature{Reason: ack.AckStatusText}
		case b2gmodels.B2GAckStatusCodeSystemError:
			return nil, &b2gerrors.ErrB2GSystemError{MessageID: ack.MessageAckID, Details: ack.AckStatusText}
		default:
			return nil, &b2gerrors.ErrB2GMessageRejected{
				MessageID:   ack.MessageAckID,
				StatusCode:  int(ack.AckStatusCode),
				StatusText:  ack.AckStatusText,
				Description: ack.AckStatusText,
			}
		}
	}

	return ack, nil
}

// parseGetStatusResponse parses the get status response from FINA
func (c *Client) parseGetStatusResponse(soapBody []byte) (*b2gmodels.B2GGetStatusResponse, error) {
	var env soapEnvelope
	if err := xml.Unmarshal(soapBody, &env); err != nil {
		return nil, fmt.Errorf("failed to unmarshal SOAP response: %w", err)
	}

	if env.Body.Fault != nil {
		return nil, fmt.Errorf("SOAP fault: %s - %s", env.Body.Fault.FaultCode, env.Body.Fault.FaultString)
	}

	resp := env.Body.GetStatusAck
	if resp == nil {
		return nil, fmt.Errorf("response does not contain GetStatusAck")
	}

	// Handle error statuses
	if resp.AckStatus != b2gmodels.B2GAckStatusAccepted {
		return nil, &b2gerrors.ErrB2GMessageRejected{
			MessageID:   resp.MessageAckID,
			StatusCode:  int(resp.AckStatusCode),
			StatusText:  resp.AckStatusText,
			Description: resp.AckStatusText,
		}
	}

	return resp, nil
}

// validateOIBIdentifier validates that an identifier is in the correct ISO6523 format
// Format: 9934:OIB where OIB is 11 digits
func validateOIBIdentifier(identifier string) error {
	if identifier == "" {
		return fmt.Errorf("identifier is empty")
	}

	// Check for ISO6523 format: 9934:OIB
	parts := strings.Split(identifier, ":")
	if len(parts) != 2 {
		return fmt.Errorf("must be in ISO6523 format (9934:OIB)")
	}

	if parts[0] != "9934" {
		return fmt.Errorf("invalid ISO6523 code: %s (must be 9934 for OIB)", parts[0])
	}

	oib := parts[1]
	if len(oib) != 11 {
		return fmt.Errorf("OIB must be 11 digits, got %d", len(oib))
	}

	// Check all digits
	for _, c := range oib {
		if c < '0' || c > '9' {
			return fmt.Errorf("OIB must contain only digits")
		}
	}

	return nil
}

// generateMessageID generates a unique message ID
func generateMessageID() string {
	return fmt.Sprintf("MSG-%d-%s", time.Now().UnixNano(), randomString(8))
}

// randomString generates a random alphanumeric string
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

// Base64Encode encodes a string to base64
func Base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

// SOAP envelope structures for XML marshaling

type soapEnvelope struct {
	XMLName xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Header  *soapHeader `xml:"Header,omitempty"`
	Body    soapBody `xml:"Body"`
}

type soapHeader struct {
	Security *wsSecurity `xml:"http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd Security"`
}

type wsSecurity struct {
	XMLName xml.Name `xml:"http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd Security"`
	// Signature would be added here for WS-Security compliance
}

type soapBody struct {
	XMLName        xml.Name                  `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
	Fault          *soapFault                `xml:"Fault,omitempty"`
	EchoRequest    *b2gmodels.B2GEchoRequest `xml:"EchoMsg,omitempty"`
	EchoAck        *b2gmodels.B2GEchoResponse `xml:"EchoAckMsg,omitempty"`
	SendInvoiceReq *b2gmodels.B2GSendInvoiceRequest `xml:"SendB2GOutgoingInvoiceMsg,omitempty"`
	SendInvoiceAck *b2gmodels.B2GSendInvoiceResponse `xml:"SendB2GOutgoingInvoiceAckMsg,omitempty"`
	GetStatusReq   *b2gmodels.B2GGetStatusRequest `xml:"GetB2GOutgoingInvoiceStatusMsg,omitempty"`
	GetStatusAck   *b2gmodels.B2GGetStatusResponse `xml:"GetB2GOutgoingInvoiceStatusAckMsg,omitempty"`
}

type soapFault struct {
	FaultCode   string `xml:"faultcode"`
	FaultString string `xml:"faultstring"`
	Detail      string `xml:"detail,omitempty"`
}

// buildEchoSOAP builds the SOAP envelope for an echo request
func (c *Client) buildEchoSOAP(req *b2gmodels.B2GEchoRequest) ([]byte, error) {
	env := soapEnvelope{
		Body: soapBody{
			EchoRequest: req,
		},
	}
	return xml.Marshal(env)
}

// buildSendInvoiceSOAP builds the SOAP envelope for a send invoice request
func (c *Client) buildSendInvoiceSOAP(req *b2gmodels.B2GSendInvoiceRequest) ([]byte, error) {
	env := soapEnvelope{
		Body: soapBody{
			SendInvoiceReq: req,
		},
	}
	return xml.Marshal(env)
}

// buildGetStatusSOAP builds the SOAP envelope for a get status request
func (c *Client) buildGetStatusSOAP(req *b2gmodels.B2GGetStatusRequest) ([]byte, error) {
	env := soapEnvelope{
		Body: soapBody{
			GetStatusReq: req,
		},
	}
	return xml.Marshal(env)
}
