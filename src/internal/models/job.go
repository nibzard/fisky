package models

import (
	"time"
)

// JobStatus represents the current state of a job
type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusSucceeded  JobStatus = "succeeded"
	JobStatusFailed     JobStatus = "failed"
	JobStatusDeadLetter JobStatus = "dead_letter"
	JobStatusCancelled  JobStatus = "cancelled"
)

// JobType represents the type of job/job category
type JobType string

const (
	JobTypeAS4Send                    JobType = "as4_send"
	JobTypeAS4Receive                 JobType = "as4_receive"
	JobTypeFiscalizationSend          JobType = "fiscalization_send"
	JobTypeFiscalizationRecipient     JobType = "fiscalization_recipient"
	JobTypeReportRejection            JobType = "report_rejection"
	JobTypeReportPayment              JobType = "report_payment"
	JobTypeReportFallbackERacun       JobType = "report_fallback_eracun" // "could not issue eRačun"
	JobTypeAMSDiscovery               JobType = "ams_discovery"
)

// Job represents a unit of work to be processed
type Job struct {
	ID           string                 `json:"id" db:"id"`
	Type         JobType                `json:"type" db:"type"`
	Status       JobStatus              `json:"status" db:"status"`
	Payload      map[string]interface{} `json:"payload" db:"payload"`
	IdempotencyKey string               `json:"idempotency_key,omitempty" db:"idempotency_key"`

	// Retry configuration
	MaxRetries      int           `json:"max_retries" db:"max_retries"`
	CurrentAttempt  int           `json:"current_attempt" db:"current_attempt"`
	RetryDelay      time.Duration `json:"retry_delay" db:"retry_delay"`
	BackoffMultiplier float64     `json:"backoff_multiplier" db:"backoff_multiplier"`

	// Result tracking
LastError       string     `json:"last_error,omitempty" db:"last_error"`
	Result         map[string]interface{} `json:"result,omitempty" db:"result"`

	// Metadata
	TenantID    string    `json:"tenant_id" db:"tenant_id"`
	TrackingID  string    `json:"tracking_id,omitempty" db:"tracking_id"`
	Priority    int       `json:"priority" db:"priority"` // Higher = more important

	// Timestamps
	CreatedAt     time.Time     `json:"created_at" db:"created_at"`
	StartedAt     *time.Time    `json:"started_at,omitempty" db:"started_at"`
	CompletedAt   *time.Time    `json:"completed_at,omitempty" db:"completed_at"`
	NextRetryAt   *time.Time    `json:"next_retry_at,omitempty" db:"next_retry_at"`
	DeadLetteredAt *time.Time   `json:"dead_lettered_at,omitempty" db:"dead_lettered_at"`
}

// CanRetry returns true if the job can be retried
func (j *Job) CanRetry() bool {
	return j.Status == JobStatusFailed && j.CurrentAttempt < j.MaxRetries
}

// ShouldMoveToDeadLetter returns true if the job should be moved to dead letter queue
func (j *Job) ShouldMoveToDeadLetter() bool {
	return j.Status == JobStatusFailed && j.CurrentAttempt >= j.MaxRetries
}

// CalculateNextRetry calculates the next retry time using exponential backoff
func (j *Job) CalculateNextRetry() time.Time {
	baseDelay := j.RetryDelay
	if baseDelay == 0 {
		baseDelay = time.Second // Default 1 second
	}

	// Exponential backoff: delay * (backoffMultiplier ^ attempt)
	delay := baseDelay
	for i := 1; i < j.CurrentAttempt; i++ {
		delay = time.Duration(float64(delay) * j.BackoffMultiplier)
	}

	// Cap at 1 hour max delay
	maxDelay := time.Hour
	if delay > maxDelay {
		delay = maxDelay
	}

	return time.Now().Add(delay)
}

// IsReadyForRetry returns true if the job is ready to be retried
func (j *Job) IsReadyForRetry() bool {
	if j.NextRetryAt == nil {
		return false
	}
	return time.Now().After(*j.NextRetryAt) || time.Now().Equal(*j.NextRetryAt)
}
