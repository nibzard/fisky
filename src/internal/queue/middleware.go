package queue

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/models"
)

// Middleware wraps a JobHandler with additional behavior
type Middleware func(JobHandler) JobHandler

// Chain creates a middleware chain from multiple middleware functions
func Chain(middlewares []Middleware, handler JobHandler) JobHandler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// WithTimeout adds a timeout to job execution
func WithTimeout(timeout time.Duration) Middleware {
	return func(next JobHandler) JobHandler {
		return func(ctx context.Context, job *models.Job) error {
			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			resultChan := make(chan error, 1)
			go func() {
				resultChan <- next(ctx, job)
			}()

			select {
			case err := <-resultChan:
				return err
			case <-ctx.Done():
				return fmt.Errorf("job %s timed out after %v", job.ID, timeout)
			}
		}
	}
}

// WithRecovery recovers from panics in job handlers
func WithRecovery() Middleware {
	return func(next JobHandler) JobHandler {
		return func(ctx context.Context, job *models.Job) (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("panic recovered in job %s: %v", job.ID, r)
				}
			}()
			return next(ctx, job)
		}
	}
}

// WithMetrics adds basic metrics collection
func WithMetrics() Middleware {
	return func(next JobHandler) JobHandler {
		return func(ctx context.Context, job *models.Job) error {
			start := time.Now()
			err := next(ctx, job)
			duration := time.Since(start)

			// In a real implementation, this would publish to a metrics system
			// For now, we could store in job.Result
			if job.Result == nil {
				job.Result = make(map[string]interface{})
			}
			job.Result["duration_ms"] = duration.Milliseconds()
			job.Result["executed_at"] = start.Format(time.RFC3339)

			return err
		}
	}
}

// WithTenantContext adds tenant-specific context to the job
func WithTenantContext() Middleware {
	return func(next JobHandler) JobHandler {
		return func(ctx context.Context, job *models.Job) error {
			// Add tenant ID to context for downstream use
			ctx = context.WithValue(ctx, "tenant_id", job.TenantID)
			if job.TrackingID != "" {
				ctx = context.WithValue(ctx, "tracking_id", job.TrackingID)
			}
			return next(ctx, job)
		}
	}
}

// WithRetryOnSpecificErrors adds retry logic for specific error types
func WithRetryOnSpecificErrors(isRetryable func(error) bool) Middleware {
	return func(next JobHandler) JobHandler {
		return func(ctx context.Context, job *models.Job) error {
			err := next(ctx, job)

			// If error is not retryable, mark the job to skip retries
			if err != nil && !isRetryable(err) {
				// Set max retries to current to prevent further retries
				job.MaxRetries = job.CurrentAttempt
			}

			return err
		}
	}
}

// CommonRetryableErrors returns a function that checks if an error is commonly retryable
func CommonRetryableErrors() func(error) bool {
	return func(err error) bool {
		if err == nil {
			return false
		}

		// Check for common retryable error patterns
		errStr := err.Error()

		// Network errors
		if contains(errStr, "connection refused") ||
		   contains(errStr, "timeout") ||
		   contains(errStr, "connection reset") ||
		   contains(errStr, "temporary") ||
		   contains(errStr, "rate limit") {
			return true
		}

		// Context errors
		if contains(errStr, "context deadline exceeded") {
			return true
		}

		return false
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (
		s[:len(substr)] == substr ||
		s[len(s)-len(substr):] == substr ||
		containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
