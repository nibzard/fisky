package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	"fisky/src/pkg/logging"
)

// JobHandler is a function that processes a job
type JobHandler func(ctx context.Context, job *models.Job) error

// Queue manages job queuing, processing, and retries
type Queue struct {
	cfg      *config.QueueConfig
	storage  Storage
	logger   *logging.JobLogger
	handlers map[models.JobType]JobHandler

	// Channels
	jobChan    chan *models.Job
	shutdownCh chan struct{}

	// Workers
	workers    []*worker
	workerWG   sync.WaitGroup

	// State
	started    bool
	mu         sync.RWMutex
}

// Storage defines the interface for job persistence
type Storage interface {
	// Enqueue adds a job to the queue
	Enqueue(ctx context.Context, job *models.Job) error

	// Dequeue retrieves the next available job for processing
	// It should respect priority and return jobs that are ready for retry
	Dequeue(ctx context.Context) (*models.Job, error)

	// UpdateStatus updates the status of a job
	UpdateStatus(ctx context.Context, jobID string, status models.JobStatus) error

	// Update updates an entire job record
	Update(ctx context.Context, job *models.Job) error

	// Get retrieves a job by ID
	Get(ctx context.Context, jobID string) (*models.Job, error)

	// GetByTenant retrieves jobs for a specific tenant
	GetByTenant(ctx context.Context, tenantID string, limit int) ([]*models.Job, error)

	// MoveToDeadLetter moves a failed job to dead letter queue
	MoveToDeadLetter(ctx context.Context, jobID string) error

	// CleanupDeadLetter removes expired dead letter jobs
	CleanupDeadLetter(ctx context.Context, olderThan time.Time) (int, error)
}

// New creates a new job queue
func New(cfg *config.QueueConfig, storage Storage, logger *logging.JobLogger) *Queue {
	q := &Queue{
		cfg:       cfg,
		storage:   storage,
		logger:    logger,
		handlers:  make(map[models.JobType]JobHandler),
		jobChan:   make(chan *models.Job, cfg.NumWorkers*2),
		shutdownCh: make(chan struct{}),
	}

	// Initialize workers
	q.workers = make([]*worker, cfg.NumWorkers)
	for i := 0; i < cfg.NumWorkers; i++ {
		q.workers[i] = newWorker(i, q)
	}

	return q
}

// RegisterHandler registers a handler for a specific job type
func (q *Queue) RegisterHandler(jobType models.JobType, handler JobHandler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.handlers[jobType] = handler
}

// Enqueue adds a new job to the queue
func (q *Queue) Enqueue(ctx context.Context, job *models.Job) error {
	// Apply default retry configuration if not set
	if job.MaxRetries == 0 {
		job.MaxRetries = q.cfg.DefaultMaxRetries
	}
	if job.RetryDelay == 0 {
		job.RetryDelay = q.cfg.DefaultRetryDelay
	}
	if job.BackoffMultiplier == 0 {
		job.BackoffMultiplier = q.cfg.DefaultBackoffMultiplier
	}

	job.CreatedAt = time.Now()
	job.Status = models.JobStatusPending

	// Check for idempotency key duplicate
	if job.IdempotencyKey != "" {
		existing, err := q.checkIdempotency(ctx, job.IdempotencyKey)
		if err == nil && existing != nil {
			return &errors.ErrDuplicateJob{
				IdempotencyKey: job.IdempotencyKey,
				ExistingJobID:  existing.ID,
			}
		}
	}

	if err := q.storage.Enqueue(ctx, job); err != nil {
		return fmt.Errorf("failed to enqueue job: %w", err)
	}

	q.logger.LogJobQueued(ctx, job.ID, string(job.Type), job.TenantID, job.TrackingID)

	// Try to send to job channel for immediate processing
	select {
	case q.jobChan <- job:
	default:
		// Channel full, job will be picked up by poller
	}

	return nil
}

// Start begins processing jobs
func (q *Queue) Start(ctx context.Context) error {
	q.mu.Lock()
	if q.started {
		q.mu.Unlock()
		return fmt.Errorf("queue already started")
	}
	q.started = true
	q.mu.Unlock()

	// Start workers
	for _, w := range q.workers {
		q.workerWG.Add(1)
		go w.run(ctx)
	}

	// Start poller for storage-based jobs
	go q.poller(ctx)

	return nil
}

// Shutdown gracefully shuts down the queue
func (q *Queue) Shutdown(ctx context.Context) error {
	q.mu.Lock()
	if !q.started {
		q.mu.Unlock()
		return nil
	}
	q.started = false
	q.mu.Unlock()

	// Signal shutdown
	close(q.shutdownCh)

	// Wait for workers with timeout
	done := make(chan struct{})
	go func() {
		q.workerWG.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// processJob handles the actual job execution
func (q *Queue) processJob(ctx context.Context, job *models.Job) error {
	// Get handler
	q.mu.RLock()
	handler, exists := q.handlers[job.Type]
	q.mu.RUnlock()

	if !exists {
		return &errors.ErrHandlerNotFound{JobType: string(job.Type)}
	}

	// Update job status
	now := time.Now()
	job.StartedAt = &now
	job.Status = models.JobStatusProcessing
	job.CurrentAttempt++

	if err := q.storage.Update(ctx, job); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	q.logger.LogJobStarted(ctx, job.ID, job.CurrentAttempt)

	// Execute handler
	var handlerErr error
	func() {
		// Recover from panics
		defer func() {
			if r := recover(); r != nil {
				handlerErr = fmt.Errorf("panic in job handler: %v", r)
			}
		}()
		handlerErr = handler(ctx, job)
	}()

	// Handle result
	completedAt := time.Now()
	job.CompletedAt = &completedAt

	if handlerErr != nil {
		return q.handleFailure(ctx, job, handlerErr)
	}

	// Success
	job.Status = models.JobStatusSucceeded
	if err := q.storage.Update(ctx, job); err != nil {
		return fmt.Errorf("failed to update succeeded job: %w", err)
	}

	duration := completedAt.Sub(*job.StartedAt)
	q.logger.LogJobCompleted(ctx, job.ID, duration, job.CurrentAttempt)

	return nil
}

// handleFailure processes a failed job
func (q *Queue) handleFailure(ctx context.Context, job *models.Job, err error) error {
	job.LastError = err.Error()

	if job.CanRetry() {
		// Schedule retry
		nextRetryAt := job.CalculateNextRetry()
		job.NextRetryAt = &nextRetryAt
		job.Status = models.JobStatusPending

		if updateErr := q.storage.Update(ctx, job); updateErr != nil {
			return fmt.Errorf("failed to schedule retry: %w", updateErr)
		}

		// Schedule retry in job channel
		time.AfterFunc(time.Until(nextRetryAt), func() {
			select {
			case q.jobChan <- job:
			case <-q.shutdownCh:
			}
		})

		q.logger.LogJobRetrying(ctx, job.ID, job.CurrentAttempt, nextRetryAt)
		q.logger.LogJobFailed(ctx, job.ID, job.CurrentAttempt, err, true)

		return nil
	}

	if job.ShouldMoveToDeadLetter() && q.cfg.DeadLetterEnabled {
		// Move to dead letter
		job.Status = models.JobStatusDeadLetter
		deadLetteredAt := time.Now()
		job.DeadLetteredAt = &deadLetteredAt

		if dlErr := q.storage.MoveToDeadLetter(ctx, job.ID); dlErr != nil {
			return fmt.Errorf("failed to move to dead letter: %w", dlErr)
		}

		q.logger.LogJobDeadLettered(ctx, job.ID, job.CurrentAttempt, job.LastError)
		q.logger.LogJobFailed(ctx, job.ID, job.CurrentAttempt, err, false)

		return nil
	}

	// Just mark as failed (no dead letter or retries exhausted without DLQ)
	job.Status = models.JobStatusFailed
	if updateErr := q.storage.Update(ctx, job); updateErr != nil {
		return fmt.Errorf("failed to update failed job: %w", updateErr)
	}

	q.logger.LogJobFailed(ctx, job.ID, job.CurrentAttempt, err, false)

	return nil
}

// poller periodically checks storage for jobs ready to process
func (q *Queue) poller(ctx context.Context) {
	ticker := time.NewTicker(q.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-q.shutdownCh:
			return
		case <-ticker.C:
			q.pollForJobs(ctx)
		}
	}
}

// pollForJobs retrieves jobs ready for processing from storage
func (q *Queue) pollForJobs(ctx context.Context) {
	job, err := q.storage.Dequeue(ctx)
	if err != nil {
		return
	}

	if job != nil {
		select {
		case q.jobChan <- job:
		case <-q.shutdownCh:
		case <-ctx.Done():
		}
	}
}

// checkIdempotency checks if a job with the same idempotency key exists
func (q *Queue) checkIdempotency(ctx context.Context, key string) (*models.Job, error) {
	// This would be implemented by storage in a real system
	// For now, return nil (not found) to allow the job to proceed
	return nil, nil
}

// Retry manually retries a failed or dead-lettered job
func (q *Queue) Retry(ctx context.Context, jobID string) error {
	job, err := q.storage.Get(ctx, jobID)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}

	if job.Status != models.JobStatusFailed && job.Status != models.JobStatusDeadLetter {
		return &errors.ErrJobNotRetryable{
			JobID:  jobID,
			Reason: fmt.Sprintf("job status is %s, not failed or dead-lettered", job.Status),
		}
	}

	// Reset for retry
	job.Status = models.JobStatusPending
	job.CurrentAttempt = 0
	job.LastError = ""
	job.NextRetryAt = nil
	job.DeadLetteredAt = nil
	job.StartedAt = nil
	job.CompletedAt = nil

	if err := q.storage.Update(ctx, job); err != nil {
		return fmt.Errorf("failed to reset job for retry: %w", err)
	}

	select {
	case q.jobChan <- job:
	case <-q.shutdownCh:
		return &errors.ErrQueueShutdown{}
	}

	return nil
}

// GetJob retrieves a job by ID
func (q *Queue) GetJob(ctx context.Context, jobID string) (*models.Job, error) {
	return q.storage.Get(ctx, jobID)
}

// GetTenantJobs retrieves jobs for a specific tenant
func (q *Queue) GetTenantJobs(ctx context.Context, tenantID string, limit int) ([]*models.Job, error) {
	return q.storage.GetByTenant(ctx, tenantID, limit)
}

// CleanupDeadLetters removes expired dead letter jobs
func (q *Queue) CleanupDeadLetters(ctx context.Context) (int, error) {
	cutoff := time.Now().Add(-q.cfg.DeadLetterRetention)
	return q.storage.CleanupDeadLetter(ctx, cutoff)
}
