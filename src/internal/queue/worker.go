package queue

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/models"
)

// worker represents a single worker goroutine that processes jobs
type worker struct {
	id   int
	queue *Queue
}

// newWorker creates a new worker
func newWorker(id int, q *Queue) *worker {
	return &worker{
		id:    id,
		queue: q,
	}
}

// run starts the worker's main processing loop
func (w *worker) run(ctx context.Context) {
	defer w.queue.workerWG.Done()

	w.queue.logger.LogWorkerStarted(ctx, w.id)

	for {
		select {
		case <-ctx.Done():
			w.queue.logger.LogWorkerStopped(ctx, w.id)
			return

		case <-w.queue.shutdownCh:
			w.queue.logger.LogWorkerStopped(ctx, w.id)
			return

		case job, ok := <-w.queue.jobChan:
			if !ok {
				// Channel closed
				w.queue.logger.LogWorkerStopped(ctx, w.id)
				return
			}

			// Skip jobs that aren't pending (might have been picked up by another worker)
			if job.Status != models.JobStatusPending {
				continue
			}

			// Check if job is ready for retry (has next retry time in the past)
			if job.NextRetryAt != nil && job.NextRetryAt.After(time.Now()) {
				// Not ready yet, put back
				time.AfterFunc(time.Until(*job.NextRetryAt), func() {
					select {
					case w.queue.jobChan <- job:
					case <-w.queue.shutdownCh:
					}
				})
				continue
			}

			// Process the job
			if err := w.queue.processJob(ctx, job); err != nil {
				// Log error but continue processing other jobs
				// The error is already handled within processJob (status updated, retries scheduled, etc.)
				fmt.Printf("Worker %d: error processing job %s: %v\n", w.id, job.ID, err)
			}
		}
	}
}
