package errors

import "fmt"

// ErrJobNotFound is returned when a job cannot be found
type ErrJobNotFound struct {
	JobID string
}

func (e *ErrJobNotFound) Error() string {
	return fmt.Sprintf("job not found: %s", e.JobID)
}

// ErrDuplicateJob is returned when a job with the same idempotency key already exists
type ErrDuplicateJob struct {
	IdempotencyKey string
	ExistingJobID  string
}

func (e *ErrDuplicateJob) Error() string {
	return fmt.Sprintf("duplicate job with idempotency key %s (existing job: %s)", e.IdempotencyKey, e.ExistingJobID)
}

// ErrJobNotRetryable is returned when attempting to retry a job that cannot be retried
type ErrJobNotRetryable struct {
	JobID   string
	Reason  string
}

func (e *ErrJobNotRetryable) Error() string {
	return fmt.Sprintf("job %s is not retryable: %s", e.JobID, e.Reason)
}

// ErrHandlerNotFound is returned when no handler is registered for a job type
type ErrHandlerNotFound struct {
	JobType string
}

func (e *ErrHandlerNotFound) Error() string {
	return fmt.Sprintf("no handler registered for job type: %s", e.JobType)
}

// ErrQueueShutdown is returned when the queue is shutting down
type ErrQueueShutdown struct{}

func (e *ErrQueueShutdown) Error() string {
	return "queue is shutting down"
}
