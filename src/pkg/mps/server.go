package mps

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ServerConfig holds configuration for the MPS server
type ServerConfig struct {
	// BaseURL is the base URL where this MPS server is accessible
	BaseURL string

	// Environment is the target environment (demo or prod)
	Environment string

	// AMSRegistrationEndpoint is the AMS registration API endpoint
	AMSRegistrationEndpoint string

	// AMSRequestTimeout is the timeout for AMS registration calls
	AMSRequestTimeout time.Duration

	// ReadTimeout is the maximum duration for reading the entire request
	ReadTimeout time.Duration

	// WriteTimeout is the maximum duration before timing out writes of the response
	WriteTimeout time.Duration

	// IdleTimeout is the maximum amount of time to wait for the next request
	IdleTimeout time.Duration

	// SigningKey is the private key used for signing metadata (optional)
	SigningKey *rsa.PrivateKey

	// SigningCertificate is the certificate used for signing metadata (optional)
	SigningCertificate *x509.Certificate
}

// DefaultServerConfig returns the default configuration for the MPS server
func DefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		Environment:       "prod",
		AMSRequestTimeout: 10 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// DemoServerConfig returns the configuration for demo/testing environment
func DemoServerConfig() *ServerConfig {
	return &ServerConfig{
		Environment:       "demo",
		AMSRequestTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
}

// ParticipantMetadata holds the metadata for a participant
type ParticipantMetadata struct {
	// ParticipantIdentifier is the ISO6523 participant identifier
	// Format: iso6523-actorid-upis::9934:<OIB>
	ParticipantIdentifier string `json:"participant_identifier"`

	// ParticipantOIB is the OIB of the participant
	ParticipantOIB string `json:"participant_oib"`

	// AccessPointOIB is the OIB of the access point (may be same as participant)
	AccessPointOIB string `json:"access_point_oib"`

	// EndpointURL is the AS4 endpoint URL for this participant
	EndpointURL string `json:"endpoint_url"`

	// RequiresCertificate indicates whether the endpoint requires certificate authentication
	RequiresCertificate bool `json:"requires_certificate"`

	// SupportedProfiles lists the supported eRačun profiles
	SupportedProfiles []string `json:"supported_profiles"`

	// TransportProfile is the transport profile identifier (e.g., "urn:ces:eu:trns:transport:as4")
	TransportProfile string `json:"transport_profile"`

	// IsPublished indicates whether the metadata has been published to AMS
	IsPublished bool `json:"is_published"`

	// PublishedAt is the timestamp when the metadata was published to AMS
	PublishedAt *time.Time `json:"published_at,omitempty"`

	// UpdatedAt is the timestamp when the metadata was last updated
	UpdatedAt time.Time `json:"updated_at"`

	// CreatedAt is the timestamp when the metadata was created
	CreatedAt time.Time `json:"created_at"`
}

// SMPServiceMetadata is the root element for SMP metadata response
type SMPServiceMetadata struct {
	XMLName         xml.Name               `xml:"SignedServiceMetadata"`
	XMLNS           string                 `xml:"xmlns,attr"`
	XMLNSXsi        string                 `xml:"xmlns xsi,attr"`
	XMLNSSh         string                 `xml:"xmlns ds,attr"`
	ServiceMetadata ServiceMetadataContent `xml:"ServiceMetadata"`
}

// ServiceMetadataContent contains the actual service metadata
type ServiceMetadataContent struct {
	XMLName             xml.Name            `xml:"ServiceMetadata"`
	ServiceInformation  ServiceInfo         `xml:"ServiceInformation"`
	ServiceMetadataList ServiceMetadataList `xml:"ServiceMetadataList"`
}

// ServiceInfo contains information about the service
type ServiceInfo struct {
	XMLName               xml.Name `xml:"ServiceInformation"`
	ParticipantIdentifier string   `xml:"ParticipantIdentifier"`
	SiteID                string   `xml:"SiteID,omitempty"`
	ServiceGroup          string   `xml:"ServiceGroup"`
}

// ServiceMetadataList contains the list of service metadata
type ServiceMetadataList struct {
	XMLName            xml.Name     `xml:"ServiceMetadataList"`
	ServiceMetadataRef []ServiceRef `xml:"ServiceMetadataReference"`
}

// ServiceRef is a reference to a service metadata
type ServiceRef struct {
	XMLName     xml.Name `xml:"ServiceMetadataReference"`
	Href        string   `xml:"href,attr"`
	IsVersionOf string   `xml:"isVersionOf,omitempty"`
	Version     string   `xml:"version,omitempty"`
}

// SMPServiceMetadataDetail is the detailed service metadata response
type SMPServiceMetadataDetail struct {
	XMLName         xml.Name      `xml:"SignedServiceMetadata"`
	ServiceMetadata ServiceDetail `xml:"ServiceMetadata"`
}

// ServiceDetail contains detailed service information
type ServiceDetail struct {
	XMLName            xml.Name    `xml:"ServiceMetadata"`
	ServiceInformation ServiceInfo `xml:"ServiceInformation"`
	ProcessList        ProcessList `xml:"ProcessList"`
}

// ProcessList contains a list of business processes
type ProcessList struct {
	XMLName xml.Name  `xml:"ProcessList"`
	Process []Process `xml:"Process"`
}

// Process represents a business process
type Process struct {
	ProcessIdentifier string     `xml:"processIdentifier,attr"`
	ServiceEndpoint   []Endpoint `xml:"ServiceEndpoint"`
}

// Endpoint represents a service endpoint
type Endpoint struct {
	XMLName                       xml.Name          `xml:"ServiceEndpoint"`
	TransportProfile              string            `xml:"transportProfile,attr"`
	EndpointReference             string            `xml:"EndpointReference"`
	RequireBusinessInfoSignatures bool              `xml:"requireBusinessInfoSignatures,attr"`
	Extension                     EndpointExtension `xml:"Extension"`
}

// EndpointExtension contains Croatian-specific extensions for OIB information
type EndpointExtension struct {
	XMLName        xml.Name `xml:"Extension"`
	ParticipantOIB string   `xml:"ParticipantOIB"`
	AccessPointOIB string   `xml:"AccessPointOIB"`
}

// Server is an MPS (Metadata Publishing Service) server
// for serving participant metadata and handling AMS registration
type Server struct {
	mu               sync.RWMutex
	config           *ServerConfig
	httpServer       *http.Server
	participants     map[string]*ParticipantMetadata
	registrationCh   chan RegistrationRequest
	registrationOnce sync.Once
	amsHTTPClient    *http.Client
	logger           *log.Logger
}

// RegistrationRequest represents a request to register/update metadata with AMS
type RegistrationRequest struct {
	ParticipantOIB string
	Metadata       *ParticipantMetadata
	ResultCh       chan RegistrationResult
	Context        context.Context
}

// RegistrationResult represents the result of an AMS registration
type RegistrationResult struct {
	Success   bool
	Error     error
	Published bool
}

type amsPublishRequest struct {
	ParticipantIdentifier string   `json:"participant_identifier"`
	ParticipantOIB        string   `json:"participant_oib"`
	AccessPointOIB        string   `json:"access_point_oib"`
	MetadataURL           string   `json:"metadata_url"`
	EndpointURL           string   `json:"endpoint_url"`
	TransportProfile      string   `json:"transport_profile"`
	RequiresCertificate   bool     `json:"requires_certificate"`
	SupportedProfiles     []string `json:"supported_profiles,omitempty"`
	Environment           string   `json:"environment"`
}

type amsPublishResponse struct {
	Published *bool  `json:"published"`
	Message   string `json:"message,omitempty"`
}

// NewServer creates a new MPS server with the given configuration
func NewServer(config *ServerConfig) *Server {
	if config == nil {
		config = DefaultServerConfig()
	}
	if config.AMSRequestTimeout == 0 {
		config.AMSRequestTimeout = 10 * time.Second
	}
	amsHTTPClient := &http.Client{
		Timeout: config.AMSRequestTimeout,
	}
	return &Server{
		config:         config,
		participants:   make(map[string]*ParticipantMetadata),
		registrationCh: make(chan RegistrationRequest, 100),
		amsHTTPClient:  amsHTTPClient,
		logger:         log.Default(),
	}
}

func (s *Server) startRegistrationWorker() {
	s.registrationOnce.Do(func() {
		go s.registrationWorker()
	})
}

// Start starts the MPS server
func (s *Server) Start(addr string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/metadata/", s.handleMetadata)
	mux.HandleFunc("/participant/", s.handleParticipant)
	mux.HandleFunc("/admin/participants", s.handleAdminParticipants)

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}

	// Start AMS registration worker in background
	s.startRegistrationWorker()

	s.logger.Printf("MPS server starting on %s", addr)
	return s.httpServer.ListenAndServe()
}

// StartWithContext starts the MPS server with context support for graceful shutdown
func (s *Server) StartWithContext(ctx context.Context, addr string) error {
	s.mu.Lock()
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoot)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/metadata/", s.handleMetadata)
	mux.HandleFunc("/participant/", s.handleParticipant)
	mux.HandleFunc("/admin/participants", s.handleAdminParticipants)

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  s.config.ReadTimeout,
		WriteTimeout: s.config.WriteTimeout,
		IdleTimeout:  s.config.IdleTimeout,
	}
	s.mu.Unlock()

	// Start AMS registration worker in background
	s.startRegistrationWorker()

	// Start server in a goroutine
	errCh := make(chan error, 1)
	go func() {
		s.logger.Printf("MPS server starting on %s", addr)
		errCh <- s.httpServer.ListenAndServe()
	}()

	// Wait for context cancellation or server error
	select {
	case <-ctx.Done():
		s.logger.Println("MPS server shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server shutdown failed: %w", err)
		}
		return nil
	case err := <-errCh:
		return err
	}
}

// Shutdown gracefully shuts down the MPS server
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.httpServer == nil {
		return nil
	}

	close(s.registrationCh)
	return s.httpServer.Shutdown(ctx)
}

// registrationWorker handles AMS registration requests
func (s *Server) registrationWorker() {
	for req := range s.registrationCh {
		result := s.performAMSRegistration(req)
		req.ResultCh <- result
	}
}

// performAMSRegistration performs the actual AMS registration
func (s *Server) performAMSRegistration(req RegistrationRequest) RegistrationResult {
	if req.Metadata == nil {
		return RegistrationResult{
			Success: false,
			Error:   fmt.Errorf("metadata is required for AMS registration"),
		}
	}

	s.mu.Lock()
	if strings.TrimSpace(req.Metadata.ParticipantOIB) == "" {
		s.mu.Unlock()
		return RegistrationResult{
			Success: false,
			Error:   fmt.Errorf("participant OIB is required for AMS registration"),
		}
	}
	if strings.TrimSpace(req.Metadata.AccessPointOIB) == "" {
		req.Metadata.AccessPointOIB = req.Metadata.ParticipantOIB
	}
	if strings.TrimSpace(req.Metadata.EndpointURL) == "" {
		s.mu.Unlock()
		return RegistrationResult{
			Success: false,
			Error:   fmt.Errorf("endpoint URL is required for AMS registration"),
		}
	}
	if strings.TrimSpace(req.Metadata.TransportProfile) == "" {
		req.Metadata.TransportProfile = "urn:ces:eu:trns:transport:as4"
	}
	if strings.TrimSpace(req.Metadata.ParticipantIdentifier) == "" {
		req.Metadata.ParticipantIdentifier = BuildParticipantIdentifier(req.Metadata.ParticipantOIB, "9934")
	}

	metadataCopy := *req.Metadata
	baseURL := s.config.BaseURL
	amsEndpoint := s.config.AMSRegistrationEndpoint
	env := s.config.Environment
	amsTimeout := s.config.AMSRequestTimeout
	s.mu.Unlock()

	if strings.TrimSpace(baseURL) == "" {
		return RegistrationResult{
			Success: false,
			Error:   fmt.Errorf("base URL is required for AMS registration"),
		}
	}
	if strings.TrimSpace(amsEndpoint) == "" {
		return RegistrationResult{
			Success: false,
			Error:   fmt.Errorf("AMS registration endpoint is not configured"),
		}
	}

	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if amsTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, amsTimeout)
		defer cancel()
	}

	payload := amsPublishRequest{
		ParticipantIdentifier: metadataCopy.ParticipantIdentifier,
		ParticipantOIB:        metadataCopy.ParticipantOIB,
		AccessPointOIB:        metadataCopy.AccessPointOIB,
		MetadataURL:           buildMetadataURL(baseURL, metadataCopy.ParticipantIdentifier),
		EndpointURL:           metadataCopy.EndpointURL,
		TransportProfile:      metadataCopy.TransportProfile,
		RequiresCertificate:   metadataCopy.RequiresCertificate,
		SupportedProfiles:     metadataCopy.SupportedProfiles,
		Environment:           env,
	}

	published, message, err := s.publishToAMS(ctx, amsEndpoint, payload)
	if err != nil {
		s.logger.Printf("AMS registration failed for OIB %s: %v", metadataCopy.ParticipantOIB, err)
		return RegistrationResult{
			Success:   false,
			Error:     err,
			Published: false,
		}
	}

	now := time.Now()
	s.mu.Lock()
	req.Metadata.IsPublished = published
	if published {
		req.Metadata.PublishedAt = &now
	} else {
		req.Metadata.PublishedAt = nil
	}
	req.Metadata.UpdatedAt = now
	s.mu.Unlock()

	if published {
		s.logger.Printf("AMS registration published for OIB: %s", metadataCopy.ParticipantOIB)
	} else {
		if message == "" {
			message = "publication pending"
		}
		s.logger.Printf("AMS registration accepted for OIB %s: %s", metadataCopy.ParticipantOIB, message)
	}

	return RegistrationResult{
		Success:   true,
		Published: published,
	}
}

func (s *Server) publishToAMS(ctx context.Context, endpoint string, payload amsPublishRequest) (bool, string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return false, "", fmt.Errorf("failed to build AMS registration payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return false, "", fmt.Errorf("failed to build AMS registration request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.amsHTTPClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return false, "", fmt.Errorf("AMS registration timeout: %w", err)
		}
		return false, "", fmt.Errorf("AMS registration request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return false, "", fmt.Errorf("failed to read AMS registration response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		bodyText := strings.TrimSpace(string(respBody))
		if bodyText == "" {
			bodyText = resp.Status
		}
		return false, "", fmt.Errorf("AMS registration failed: %s", bodyText)
	}

	var publishResp amsPublishResponse
	published := true
	message := ""
	if len(respBody) > 0 {
		if err := json.Unmarshal(respBody, &publishResp); err == nil {
			if publishResp.Published != nil {
				published = *publishResp.Published
			} else if resp.StatusCode == http.StatusAccepted {
				published = false
			}
			message = publishResp.Message
		} else if resp.StatusCode == http.StatusAccepted {
			published = false
		}
	} else if resp.StatusCode == http.StatusAccepted {
		published = false
	}

	return published, message, nil
}

// handleRoot handles the root endpoint
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "MPS (Metadata Publishing Service) Server\n")
	fmt.Fprintf(w, "Environment: %s\n", s.config.Environment)
	fmt.Fprintf(w, "Endpoints:\n")
	fmt.Fprintf(w, "  GET /metadata/<participant-id> - Get participant metadata\n")
	fmt.Fprintf(w, "  GET /participant/<oib> - Get participant by OIB\n")
	fmt.Fprintf(w, "  POST /admin/participants - Register/update participant\n")
}

// handleHealth handles the health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","environment":"%s"}`, s.config.Environment)
}

// handleMetadata handles the metadata endpoint for SMP protocol queries
func (s *Server) handleMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract participant ID from path
	// Path format: /metadata/<participant-id>
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if len(pathParts) < 2 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	participantID := pathParts[1]

	s.mu.RLock()
	metadata, found := s.findMetadataByParticipantID(participantID)
	s.mu.RUnlock()

	if !found {
		http.Error(w, "Participant not found", http.StatusNotFound)
		return
	}

	// Generate SMP metadata response
	smpMetadata := s.buildSMPMetadata(metadata)

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(smpMetadata)
}

// handleParticipant handles looking up participants by OIB
func (s *Server) handleParticipant(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract OIB from path
	// Path format: /participant/<oib>
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if len(pathParts) < 2 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	oib := pathParts[1]

	s.mu.RLock()
	metadata, found := s.participants[oib]
	s.mu.RUnlock()

	if !found {
		http.Error(w, "Participant not found", http.StatusNotFound)
		return
	}

	// Return as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// Simple JSON encoding
	fmt.Fprintf(w, `{"participant_identifier":"%s","participant_oib":"%s","access_point_oib":"%s","endpoint_url":"%s","is_published":%t}`,
		metadata.ParticipantIdentifier,
		metadata.ParticipantOIB,
		metadata.AccessPointOIB,
		metadata.EndpointURL,
		metadata.IsPublished)
}

// handleAdminParticipants handles participant registration and management
func (s *Server) handleAdminParticipants(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listParticipants(w, r)
	case http.MethodPost:
		s.registerParticipant(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// listParticipants returns all registered participants
func (s *Server) listParticipants(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte(`{"participants":[`))
	first := true
	for _, metadata := range s.participants {
		if !first {
			w.Write([]byte(","))
		}
		first = false
		fmt.Fprintf(w, `{"participant_identifier":"%s","participant_oib":"%s","endpoint_url":"%s","is_published":%t}`,
			metadata.ParticipantIdentifier,
			metadata.ParticipantOIB,
			metadata.EndpointURL,
			metadata.IsPublished)
	}
	w.Write([]byte(`]}`))
}

// registerParticipant registers a new participant or updates an existing one
func (s *Server) registerParticipant(w http.ResponseWriter, r *http.Request) {
	var metadata ParticipantMetadata
	if err := jsonNewDecoder(r.Body).Decode(&metadata); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if metadata.ParticipantOIB == "" {
		http.Error(w, "Participant OIB is required", http.StatusBadRequest)
		return
	}
	if metadata.AccessPointOIB == "" {
		metadata.AccessPointOIB = metadata.ParticipantOIB
	}
	if metadata.EndpointURL == "" {
		http.Error(w, "Endpoint URL is required", http.StatusBadRequest)
		return
	}
	if metadata.TransportProfile == "" {
		metadata.TransportProfile = "urn:ces:eu:trns:transport:as4"
	}

	// Build participant identifier
	metadata.ParticipantIdentifier = BuildParticipantIdentifier(metadata.ParticipantOIB, "9934")

	// Set timestamps
	now := time.Now()
	if metadata.CreatedAt.IsZero() {
		metadata.CreatedAt = now
	}
	metadata.UpdatedAt = now

	// Store metadata
	s.mu.Lock()
	s.participants[metadata.ParticipantOIB] = &metadata
	s.mu.Unlock()

	// Queue AMS registration
	s.startRegistrationWorker()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	resultCh := make(chan RegistrationResult, 1)
	s.registrationCh <- RegistrationRequest{
		ParticipantOIB: metadata.ParticipantOIB,
		Metadata:       &metadata,
		ResultCh:       resultCh,
		Context:        ctx,
	}

	// Wait for registration result (with timeout)
	select {
	case result := <-resultCh:
		if result.Success {
			message := "Participant registered and published to AMS"
			if !result.Published {
				message = "Participant registered; AMS publication pending"
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"success":true,"message":"%s","participant_oib":"%s","published":%t}`,
				message, metadata.ParticipantOIB, result.Published)
		} else {
			http.Error(w, fmt.Sprintf("Registration failed: %v", result.Error), http.StatusInternalServerError)
		}
	case <-ctx.Done():
		http.Error(w, "Registration timeout", http.StatusGatewayTimeout)
	}
}

// findMetadataByParticipantID finds metadata by participant identifier
func (s *Server) findMetadataByParticipantID(participantID string) (*ParticipantMetadata, bool) {
	for _, metadata := range s.participants {
		if metadata.ParticipantIdentifier == participantID {
			return metadata, true
		}
	}
	return nil, false
}

// buildSMPMetadata builds an SMP metadata response from participant metadata
func (s *Server) buildSMPMetadata(metadata *ParticipantMetadata) SMPServiceMetadata {
	return SMPServiceMetadata{
		XMLNS:    "http://docs.oasis-open.org/bdxr/ns/SMP/2016/05",
		XMLNSXsi: "http://www.w3.org/2001/XMLSchema-instance",
		XMLNSSh:  "http://www.w3.org/2000/09/xmldsig#",
		ServiceMetadata: ServiceMetadataContent{
			ServiceInformation: ServiceInfo{
				ParticipantIdentifier: metadata.ParticipantIdentifier,
				ServiceGroup:          metadata.EndpointURL,
			},
			ServiceMetadataList: ServiceMetadataList{
				ServiceMetadataRef: []ServiceRef{
					{
						Href: fmt.Sprintf("%s/metadata/%s?servicedocument=true", s.config.BaseURL, metadata.ParticipantIdentifier),
					},
				},
			},
		},
	}
}

// buildSMPMetadataDetail builds a detailed SMP metadata response
func (s *Server) buildSMPMetadataDetail(metadata *ParticipantMetadata) SMPServiceMetadataDetail {
	return SMPServiceMetadataDetail{
		ServiceMetadata: ServiceDetail{
			ServiceInformation: ServiceInfo{
				ParticipantIdentifier: metadata.ParticipantIdentifier,
				ServiceGroup:          metadata.EndpointURL,
			},
			ProcessList: ProcessList{
				Process: []Process{
					{
						ProcessIdentifier: "urn:cen.eu:en16931:2017",
						ServiceEndpoint: []Endpoint{
							{
								TransportProfile:              metadata.TransportProfile,
								EndpointReference:             metadata.EndpointURL,
								RequireBusinessInfoSignatures: metadata.RequiresCertificate,
								Extension: EndpointExtension{
									ParticipantOIB: metadata.ParticipantOIB,
									AccessPointOIB: metadata.AccessPointOIB,
								},
							},
						},
					},
				},
			},
		},
	}
}

// RegisterParticipant registers a participant without going through HTTP
func (s *Server) RegisterParticipant(metadata *ParticipantMetadata) error {
	// Validate required fields
	if metadata.ParticipantOIB == "" {
		return fmt.Errorf("participant OIB is required")
	}
	if metadata.AccessPointOIB == "" {
		metadata.AccessPointOIB = metadata.ParticipantOIB
	}
	if metadata.EndpointURL == "" {
		return fmt.Errorf("endpoint URL is required")
	}
	if metadata.TransportProfile == "" {
		metadata.TransportProfile = "urn:ces:eu:trns:transport:as4"
	}

	// Build participant identifier
	metadata.ParticipantIdentifier = BuildParticipantIdentifier(metadata.ParticipantOIB, "9934")

	// Set timestamps
	now := time.Now()
	if metadata.CreatedAt.IsZero() {
		metadata.CreatedAt = now
	}
	metadata.UpdatedAt = now

	// Store metadata
	s.mu.Lock()
	s.participants[metadata.ParticipantOIB] = metadata
	s.mu.Unlock()

	return nil
}

// PublishToAMS publishes a participant's metadata to AMS
func (s *Server) PublishToAMS(oib string, timeout time.Duration) error {
	s.mu.RLock()
	metadata, found := s.participants[oib]
	s.mu.RUnlock()

	if !found {
		return fmt.Errorf("participant not found: %s", oib)
	}

	// Queue AMS registration
	if timeout <= 0 {
		timeout = s.config.AMSRequestTimeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	s.startRegistrationWorker()
	resultCh := make(chan RegistrationResult, 1)
	s.registrationCh <- RegistrationRequest{
		ParticipantOIB: oib,
		Metadata:       metadata,
		ResultCh:       resultCh,
		Context:        ctx,
	}

	// Wait for registration result
	select {
	case result := <-resultCh:
		if !result.Success {
			return result.Error
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("AMS registration timeout")
	}
}

// GetParticipant retrieves participant metadata by OIB
func (s *Server) GetParticipant(oib string) (*ParticipantMetadata, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	metadata, found := s.participants[oib]
	return metadata, found
}

// RemoveParticipant removes a participant from the registry
func (s *Server) RemoveParticipant(oib string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.participants[oib]; found {
		delete(s.participants, oib)
		return true
	}
	return false
}

// GetParticipantCount returns the number of registered participants
func (s *Server) GetParticipantCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.participants)
}

// SetLogger sets the logger for the server
func (s *Server) SetLogger(logger *log.Logger) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.logger = logger
}

// GetConfig returns the server's configuration
func (s *Server) GetConfig() *ServerConfig {
	return s.config
}

// SetBaseURL sets the base URL for the MPS server
func (s *Server) SetBaseURL(baseURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config.BaseURL = baseURL
}

// jsonNewDecoder creates a new JSON decoder for the given io.Reader
func jsonNewDecoder(r io.Reader) *json.Decoder {
	return json.NewDecoder(r)
}

// BuildParticipantIdentifier constructs a participant identifier string
// from an OIB using the ISO6523 scheme (shared with client).
//
// Format: iso6523-actorid-upis::9934:<OIB>
func BuildParticipantIdentifier(oib string, code string) string {
	return fmt.Sprintf("iso6523-actorid-upis::%s:%s", code, oib)
}

func buildMetadataURL(baseURL, participantID string) string {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return fmt.Sprintf("%s/metadata/%s", baseURL, participantID)
}

// GenerateMetadataURL generates the full metadata URL for a participant
func (s *Server) GenerateMetadataURL(participantID string) string {
	return buildMetadataURL(s.config.BaseURL, participantID)
}

// GetLocalIP returns the local IP address that can be used for the server's base URL
func GetLocalIP() (string, error) {
	conn, err := net.Dial("udp", "DNS:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// EncodeCertificatePEM encodes a certificate to PEM format
func EncodeCertificatePEM(cert *x509.Certificate) string {
	if cert == nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(cert.Raw)
}

// IsTLSCertRequired checks if the server requires TLS certificate based on environment
func (s *Server) IsTLSCertRequired() bool {
	return s.config.Environment == "prod"
}
