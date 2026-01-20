package fiscalization

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/compliance"
	apperrors "fisky/src/pkg/errors"
)

// Config holds configuration for the fiscalization client.
type Config struct {
	EndpointURL   string
	HTTPTimeout   time.Duration
	MaxRetries    int
	RetryDelay    time.Duration
	MaxRetryDelay time.Duration
	ResidencyPolicy *compliance.ResidencyPolicy
}

// DefaultConfig returns default configuration for production-like settings.
func DefaultConfig(endpoint string) *Config {
	return &Config{
		EndpointURL:   endpoint,
		HTTPTimeout:   15 * time.Second,
		MaxRetries:    2,
		RetryDelay:    500 * time.Millisecond,
		MaxRetryDelay: 5 * time.Second,
	}
}

// DemoConfig returns configuration tuned for demo/testing environments.
func DemoConfig(endpoint string) *Config {
	return &Config{
		EndpointURL:   endpoint,
		HTTPTimeout:   5 * time.Second,
		MaxRetries:    1,
		RetryDelay:    250 * time.Millisecond,
		MaxRetryDelay: 2 * time.Second,
	}
}

// Client submits fiscalization requests to Porezna's web service.
type Client struct {
	httpClient   *http.Client
	endpointURL  string
	maxRetries   int
	retryDelay   time.Duration
	retryMaxDelay time.Duration
	residencyPolicy *compliance.ResidencyPolicy
}

// NewClient creates a new fiscalization client with the provided configuration.
func NewClient(cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}
	if cfg.EndpointURL == "" {
		return nil, fmt.Errorf("endpoint URL is required")
	}
	if cfg.ResidencyPolicy != nil {
		if err := cfg.ResidencyPolicy.CheckEndpoint(cfg.EndpointURL); err != nil {
			return nil, err
		}
	}

	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	maxRetries := cfg.MaxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}

	retryDelay := cfg.RetryDelay
	if retryDelay <= 0 {
		retryDelay = 500 * time.Millisecond
	}

	retryMaxDelay := cfg.MaxRetryDelay
	if retryMaxDelay <= 0 {
		retryMaxDelay = 5 * time.Second
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		endpointURL:  strings.TrimSuffix(cfg.EndpointURL, "/"),
		maxRetries:   maxRetries,
		retryDelay:   retryDelay,
		retryMaxDelay: retryMaxDelay,
		residencyPolicy: cfg.ResidencyPolicy,
	}, nil
}

// SubmitIssuer submits an issuer fiscalization request and returns the parsed response.
func (c *Client) SubmitIssuer(ctx context.Context, req *models.FiscalizationRequest) (*models.FiscalizationResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("fiscalization request is required")
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal fiscalization request: %w", err)
	}

	attempt := 0
	delay := c.retryDelay
	for {
		attempt++
		response, err := c.submitOnce(ctx, req, payload)
		if err == nil {
			return response, nil
		}

		if attempt > c.maxRetries || !isRetryable(err) {
			return nil, err
		}

		if err := sleepWithContext(ctx, delay); err != nil {
			return nil, err
		}
		delay = nextDelay(delay, c.retryMaxDelay)
	}
}

func (c *Client) submitOnce(
	ctx context.Context,
	request *models.FiscalizationRequest,
	payload []byte,
) (*models.FiscalizationResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpointURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to build fiscalization request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, err
		}
		if isTimeout(err) {
			return nil, &apperrors.ErrFiscalizationTimeout{
				RequestID: request.RequestID,
				Timeout:   c.httpClient.Timeout,
			}
		}
		return nil, &apperrors.ErrFiscalizationRequestFailed{
			RequestID:   request.RequestID,
			Reason:      err.Error(),
			IsTransient: true,
		}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &apperrors.ErrFiscalizationRequestFailed{
			RequestID:   request.RequestID,
			Reason:      err.Error(),
			IsTransient: true,
		}
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		reason := strings.TrimSpace(string(body))
		if reason == "" {
			reason = resp.Status
		}
		return nil, &apperrors.ErrFiscalizationRequestFailed{
			RequestID:   request.RequestID,
			StatusCode:  resp.StatusCode,
			Reason:      reason,
			IsTransient: isTransientStatus(resp.StatusCode),
		}
	}

	var response models.FiscalizationResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, &apperrors.ErrFiscalizationInvalidResponse{
			RequestID: request.RequestID,
			Reason:    err.Error(),
		}
	}

	if response.RequestID == "" {
		response.RequestID = request.RequestID
	}
	if response.RawResponse == "" {
		response.RawResponse = string(body)
	}
	now := time.Now()
	if response.ReceivedAt.IsZero() {
		response.ReceivedAt = now
	}
	if response.ProcessedAt.IsZero() {
		response.ProcessedAt = response.ReceivedAt
	}

	return &response, nil
}

func isRetryable(err error) bool {
	var reqFailed *apperrors.ErrFiscalizationRequestFailed
	if errors.As(err, &reqFailed) {
		return reqFailed.IsTransient
	}

	var timeoutErr *apperrors.ErrFiscalizationTimeout
	return errors.As(err, &timeoutErr)
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func isTransientStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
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

func nextDelay(current, max time.Duration) time.Duration {
	if current <= 0 {
		return max
	}
	next := current * 2
	if next > max {
		return max
	}
	return next
}
