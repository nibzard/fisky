package config

import (
	"crypto/tls"
	"fmt"
	"os"
	"time"
)

// B2GConfig holds the configuration for FINA B2G integration
type B2GConfig struct {
	// Environment is either "demo" or "prod"
	Environment string

	// BaseURL is the base URL of the FINA B2G web service
	BaseURL string

	// Timeout is the HTTP timeout for requests to FINA
	Timeout time.Duration

	// TLSSkipVerify skips TLS verification (only for demo/testing)
	TLSSkipVerify bool

	// CertificatePath is the path to the client certificate for SSL authentication
	CertificatePath string

	// CertificateKeyPath is the path to the client certificate private key
	CertificateKeyPath string

	// SupplierID is the issuer identifier (OIB) - format: 9934:12345678909
	SupplierID string

	// AdditionalSupplierID is an additional issuer identifier (GLN, JUS, ...)
	AdditionalSupplierID string

	// ERPID is the ERP provider identifier
	ERPID string
}

// DefaultB2GConfig returns the default B2G configuration based on environment
func DefaultB2GConfig() *B2GConfig {
	env := os.Getenv("B2G_ENVIRONMENT")
	if env == "" {
		env = "demo"
	}

	return &B2GConfig{
		Environment:          env,
		Timeout:              30 * time.Second,
		TLSSkipVerify:        env == "demo",
		CertificatePath:      os.Getenv("B2G_CERTIFICATE_PATH"),
		CertificateKeyPath:   os.Getenv("B2G_CERTIFICATE_KEY_PATH"),
		SupplierID:           os.Getenv("B2G_SUPPLIER_ID"),
		AdditionalSupplierID: os.Getenv("B2G_ADDITIONAL_SUPPLIER_ID"),
		ERPID:                os.Getenv("B2G_ERP_ID"),
	}
}

// Validate validates the B2G configuration
func (c *B2GConfig) Validate() error {
	if c.Environment != "demo" && c.Environment != "prod" {
		return fmt.Errorf("invalid B2G environment: %s (must be 'demo' or 'prod')", c.Environment)
	}

	if c.BaseURL == "" {
		// Set default URLs based on environment
		if c.Environment == "demo" {
			c.BaseURL = "https://demo.fina.hr/eracun/b2g"
		} else {
			c.BaseURL = "https://www.fina.hr/eracun/b2g"
		}
	}

	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}

	return nil
}

// TLSConfig returns the TLS configuration for the B2G client
func (c *B2GConfig) TLSConfig() (*tls.Config, error) {
	// Load client certificate if provided
	var cert tls.Certificate
	var err error

	if c.CertificatePath != "" && c.CertificateKeyPath != "" {
		cert, err = tls.LoadX509KeyPair(c.CertificatePath, c.CertificateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", err)
		}
	}

	return &tls.Config{
		Certificates:       []tls.Certificate{cert},
		InsecureSkipVerify: c.TLSSkipVerify,
		MinVersion:         tls.VersionTLS12,
	}, nil
}

// IsDemo returns true if this is a demo environment
func (c *B2GConfig) IsDemo() bool {
	return c.Environment == "demo"
}

// IsProd returns true if this is a production environment
func (c *B2GConfig) IsProd() bool {
	return c.Environment == "prod"
}

// SpecificationIdentifier returns the specification identifier for B2G invoices
func (c *B2GConfig) SpecificationIdentifier() string {
	// For B2G (eRačun u javnoj nabavi), the specification is fixed
	// to EN 16931 with Croatian CIUS 2025 extensions
	return "urn:cen.eu:en16931:2017#compliant#urn:mfin.gov.hr:cius-2025:1.0#conformant#urn:mfin.gov.hr:ext-2025:1.0"
}

// SendEndpoint returns the endpoint for sending B2G invoices
func (c *B2GConfig) SendEndpoint() string {
	return fmt.Sprintf("%s/SendB2GOutgoingInvoice", c.BaseURL)
}

// StatusEndpoint returns the endpoint for getting B2G invoice status
func (c *B2GConfig) StatusEndpoint() string {
	return fmt.Sprintf("%s/GetB2GOutgoingInvoiceStatus", c.BaseURL)
}

// EchoEndpoint returns the endpoint for echo/test messages
func (c *B2GConfig) EchoEndpoint() string {
	return fmt.Sprintf("%s/EchoMsg", c.BaseURL)
}
