package queue_test

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/internal/queue"
	"fisky/src/pkg/logging"
)

// Example demonstrates how to use the job queue
func Example() {
	ctx := context.Background()

	// Create configuration
	cfg := config.DefaultQueueConfig()
	cfg.NumWorkers = 3
	cfg.StorageType = "memory"

	// Create storage and queue
	storage := queue.NewMemoryStorage()
	logger := &logging.JobLogger{}
	q := queue.New(cfg, storage, logger)

	// Register handlers for different job types
	q.RegisterHandler(models.JobTypeAS4Send, func(ctx context.Context, job *models.Job) error {
		// Simulate AS4 send
		fmt.Printf("Sending AS4 message: %s\n", job.ID)
		time.Sleep(100 * time.Millisecond)
		return nil
	})

	q.RegisterHandler(models.JobTypeFiscalizationSend, func(ctx context.Context, job *models.Job) error {
		// Simulate fiscalization
		fmt.Printf("Fiscalizing: %s\n", job.ID)
		time.Sleep(50 * time.Millisecond)
		return nil
	})

	// Start the queue
	if err := q.Start(ctx); err != nil {
		panic(err)
	}

	// Enqueue some jobs
	job1 := &models.Job{
		ID:       "job-1",
		Type:     models.JobTypeAS4Send,
		TenantID: "tenant-123",
		Payload: map[string]interface{}{
			"invoice_id": "inv-456",
		},
		Priority: 5,
	}

	job2 := &models.Job{
		ID:       "job-2",
		Type:     models.JobTypeFiscalizationSend,
		TenantID: "tenant-123",
		Payload: map[string]interface{}{
			"invoice_id": "inv-456",
		},
		Priority: 10, // Higher priority, should process first
	}

	if err := q.Enqueue(ctx, job1); err != nil {
		panic(err)
	}

	if err := q.Enqueue(ctx, job2); err != nil {
		panic(err)
	}

	// Wait for jobs to complete
	time.Sleep(1 * time.Second)

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := q.Shutdown(shutdownCtx); err != nil {
		panic(err)
	}
}

// ExampleWithMiddleware demonstrates using middleware with job handlers
func ExampleWithMiddleware() {
	ctx := context.Background()
	cfg := config.DefaultQueueConfig()
	storage := queue.NewMemoryStorage()
	logger := &logging.JobLogger{}
	q := queue.New(cfg, storage, logger)

	// Define base handler
	baseHandler := func(ctx context.Context, job *models.Job) error {
		// Do some work
		time.Sleep(100 * time.Millisecond)
		return nil
	}

	// Wrap with middleware
	middlewares := []queue.Middleware{
		queue.WithTimeout(5 * time.Second),
		queue.WithRecovery(),
		queue.WithMetrics(),
		queue.WithTenantContext(),
		queue.WithRetryOnSpecificErrors(queue.CommonRetryableErrors()),
	}

	wrappedHandler := queue.Chain(middlewares, baseHandler)

	// Register the wrapped handler
	q.RegisterHandler(models.JobTypeAS4Send, wrappedHandler)

	// Start queue and enqueue jobs
	q.Start(ctx)
	defer q.Shutdown(ctx)

	job := &models.Job{
		ID:       "job-1",
		Type:     models.JobTypeAS4Send,
		TenantID: "tenant-123",
		Payload:  map[string]interface{}{},
	}

	q.Enqueue(ctx, job)

	time.Sleep(500 * time.Millisecond)

	// Check job result
	retrievedJob, _ := q.GetJob(ctx, job.ID)
	fmt.Printf("Job duration: %v ms\n", retrievedJob.Result["duration_ms"])
}

// ExampleRetry demonstrates job retry behavior
func ExampleRetry() {
	ctx := context.Background()
	cfg := config.DefaultQueueConfig()
	storage := queue.NewMemoryStorage()
	logger := &logging.JobLogger{}
	q := queue.New(cfg, storage, logger)

	attempts := 0

	q.RegisterHandler(models.JobTypeAS4Send, func(ctx context.Context, job *models.Job) error {
		attempts++
		fmt.Printf("Attempt %d for job %s\n", attempts, job.ID)

		if attempts < 3 {
			// Simulate transient error
			return fmt.Errorf("temporary failure")
		}

		// Success on third attempt
		return nil
	})

	q.Start(ctx)
	defer q.Shutdown(ctx)

	job := &models.Job{
		ID:               "retry-job",
		Type:             models.JobTypeAS4Send,
		TenantID:         "tenant-123",
		MaxRetries:       5,
		RetryDelay:       100 * time.Millisecond,
		BackoffMultiplier: 2.0,
	}

	q.Enqueue(ctx, job)

	// Wait for retries
	time.Sleep(2 * time.Second)

	// Check final status
	finalJob, _ := q.GetJob(ctx, job.ID)
	fmt.Printf("Final status: %s, Attempts: %d\n", finalJob.Status, finalJob.CurrentAttempt)
}

// ExampleIdempotency demonstrates idempotency key usage
func ExampleIdempotency() {
	ctx := context.Background()
	cfg := config.DefaultQueueConfig()
	storage := queue.NewMemoryStorage()
	logger := &logging.JobLogger{}
	q := queue.New(cfg, storage, logger)

	q.RegisterHandler(models.JobTypeAS4Send, func(ctx context.Context, job *models.Job) error {
		fmt.Printf("Processing job %s\n", job.ID)
		return nil
	})

	q.Start(ctx)
	defer q.Shutdown(ctx)

	// Enqueue first job with idempotency key
	job1 := &models.Job{
		ID:             "job-1",
		Type:           models.JobTypeAS4Send,
		TenantID:       "tenant-123",
		IdempotencyKey: "unique-invoice-123",
	}

	err := q.Enqueue(ctx, job1)
	fmt.Printf("First job: %v\n", err)

	// Try to enqueue duplicate with same idempotency key
	job2 := &models.Job{
		ID:             "job-2",
		Type:           models.JobTypeAS4Send,
		TenantID:       "tenant-123",
		IdempotencyKey: "unique-invoice-123", // Same key
	}

	err = q.Enqueue(ctx, job2)
	fmt.Printf("Duplicate job: %v\n", err) // Should return duplicate error
}
