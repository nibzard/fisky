package logging

import (
	"context"
	"fmt"
	"time"
)

// JobLogger handles structured logging for job queue operations.
// It uses the BaseLogger for consistent structured logging across the application.
type JobLogger struct {
	base *BaseLogger
}

// NewJobLogger creates a new JobLogger with the given BaseLogger
func NewJobLogger(base *BaseLogger) *JobLogger {
	return &JobLogger{base: base}
}

// LogJobQueued logs when a job is queued for execution
func (l *JobLogger) LogJobQueued(ctx context.Context, jobID string, jobType string, tenantID string, trackingID string) {
	attrs := map[string]interface{}{
		"job_id":      jobID,
		"job_type":    jobType,
		"tenant_id":   tenantID,
		"tracking_id": trackingID,
	}
	l.base.Info(ctx, "job_queued", attrs)
}

// LogJobStarted logs when a job starts processing
func (l *JobLogger) LogJobStarted(ctx context.Context, jobID string, attempt int) {
	attrs := map[string]interface{}{
		"job_id":  jobID,
		"attempt": attempt,
	}
	l.base.Info(ctx, "job_started", attrs)
}

// LogJobCompleted logs when a job completes successfully
func (l *JobLogger) LogJobCompleted(ctx context.Context, jobID string, duration time.Duration, attempt int) {
	attrs := map[string]interface{}{
		"job_id":         jobID,
		"duration_ms":    duration.Milliseconds(),
		"attempt":        attempt,
		"success":        true,
	}
	l.base.Info(ctx, "job_completed", attrs)
}

// LogJobFailed logs when a job fails
func (l *JobLogger) LogJobFailed(ctx context.Context, jobID string, attempt int, err error, willRetry bool) {
	attrs := map[string]interface{}{
		"job_id":     jobID,
		"attempt":    attempt,
		"error":      err.Error(),
		"error_type": fmt.Sprintf("%T", err),
		"will_retry": willRetry,
	}
	l.base.Error(ctx, "job_failed", attrs)
}

// LogJobDeadLettered logs when a job is moved to dead letter queue after max retries
func (l *JobLogger) LogJobDeadLettered(ctx context.Context, jobID string, attempts int, lastError string) {
	attrs := map[string]interface{}{
		"job_id":      jobID,
		"attempts":    attempts,
		"last_error":  lastError,
		"dead_letter": true,
	}
	l.base.Error(ctx, "job_dead_lettered", attrs)
}

// LogJobRetrying logs when a job is scheduled for retry
func (l *JobLogger) LogJobRetrying(ctx context.Context, jobID string, attempt int, nextRetryAt time.Time) {
	attrs := map[string]interface{}{
		"job_id":           jobID,
		"attempt":          attempt,
		"next_retry_at":    nextRetryAt.UTC().Format(time.RFC3339),
		"retry_after_sec":  time.Until(nextRetryAt).Seconds(),
	}
	l.base.Warn(ctx, "job_retrying", attrs)
}

// LogWorkerStarted logs when a worker starts processing jobs
func (l *JobLogger) LogWorkerStarted(ctx context.Context, workerID int) {
	attrs := map[string]interface{}{
		"worker_id": workerID,
	}
	l.base.Info(ctx, "worker_started", attrs)
}

// LogWorkerStopped logs when a worker stops processing jobs
func (l *JobLogger) LogWorkerStopped(ctx context.Context, workerID int) {
	attrs := map[string]interface{}{
		"worker_id": workerID,
	}
	l.base.Info(ctx, "worker_stopped", attrs)
}

// LogWorkerIdle logs when a worker has no jobs to process
func (l *JobLogger) LogWorkerIdle(ctx context.Context, workerID int, idleDuration time.Duration) {
	attrs := map[string]interface{}{
		"worker_id":      workerID,
		"idle_duration":  idleDuration.Seconds(),
	}
	l.base.Debug(ctx, "worker_idle", attrs)
}

// LogJobCancelled logs when a job is cancelled before execution
func (l *JobLogger) LogJobCancelled(ctx context.Context, jobID string, reason string) {
	attrs := map[string]interface{}{
		"job_id":  jobID,
		"reason":  reason,
	}
	l.base.Info(ctx, "job_cancelled", attrs)
}

// LogJobLeased logs when a worker leases a job for processing
func (l *JobLogger) LogJobLeased(ctx context.Context, jobID string, workerID int, leaseExpiry time.Time) {
	attrs := map[string]interface{}{
		"job_id":        jobID,
		"worker_id":     workerID,
		"lease_expiry":  leaseExpiry.UTC().Format(time.RFC3339),
	}
	l.base.Debug(ctx, "job_leased", attrs)
}

// LogJobLeaseExtended logs when a worker extends a job lease
func (l *JobLogger) LogJobLeaseExtended(ctx context.Context, jobID string, workerID int, newLeaseExpiry time.Time) {
	attrs := map[string]interface{}{
		"job_id":        jobID,
		"worker_id":     workerID,
		"lease_expiry":  newLeaseExpiry.UTC().Format(time.RFC3339),
	}
	l.base.Debug(ctx, "job_lease_extended", attrs)
}
