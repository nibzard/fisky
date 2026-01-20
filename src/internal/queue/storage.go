package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fisky/src/internal/models"
)

// MemoryStorage implements an in-memory job queue storage
// This is suitable for development and single-instance deployments
// For production, use PostgreSQL or Redis backed storage
type MemoryStorage struct {
	mu    sync.RWMutex
	jobs  map[string]*models.Job
	queue []*models.Job // Priority queue for dequeuing

	// Indexes
	byTenant map[string][]string
	byIdempotency map[string]string

	deadLetter map[string]*models.Job
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		jobs:    make(map[string]*models.Job),
		queue:   make([]*models.Job, 0, 100),
		byTenant: make(map[string][]string),
		byIdempotency: make(map[string]string),
		deadLetter: make(map[string]*models.Job),
	}
}

// Enqueue adds a job to the queue
func (m *MemoryStorage) Enqueue(ctx context.Context, job *models.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check idempotency
	if job.IdempotencyKey != "" {
		if existingID, exists := m.byIdempotency[job.IdempotencyKey]; exists {
			existingJob := m.jobs[existingID]
			// If existing job is terminal (succeeded, dead-lettered), allow new job
			if existingJob.Status != models.JobStatusSucceeded &&
			   existingJob.Status != models.JobStatusDeadLetter {
				return fmt.Errorf("duplicate job with idempotency key: %s", job.IdempotencyKey)
			}
		}
	}

	// Store job
	m.jobs[job.ID] = job

	// Index by tenant
	m.byTenant[job.TenantID] = append(m.byTenant[job.TenantID], job.ID)

	// Index by idempotency key
	if job.IdempotencyKey != "" {
		m.byIdempotency[job.IdempotencyKey] = job.ID
	}

	// Add to priority queue
	m.pushToQueue(job)

	return nil
}

// Dequeue retrieves the next available job
func (m *MemoryStorage) Dequeue(ctx context.Context) (*models.Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Rebuild queue to pick up jobs ready for retry
	m.rebuildQueue()

	if len(m.queue) == 0 {
		return nil, nil
	}

	// Pop from front
	job := m.queue[0]
	m.queue = m.queue[1:]

	return job, nil
}

// UpdateStatus updates the status of a job
func (m *MemoryStorage) UpdateStatus(ctx context.Context, jobID string, status models.JobStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, exists := m.jobs[jobID]
	if !exists {
		return fmt.Errorf("job not found: %s", jobID)
	}

	job.Status = status

	return nil
}

// Update updates an entire job record
func (m *MemoryStorage) Update(ctx context.Context, job *models.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.jobs[job.ID]; !exists {
		return fmt.Errorf("job not found: %s", job.ID)
	}

	m.jobs[job.ID] = job

	return nil
}

// Get retrieves a job by ID
func (m *MemoryStorage) Get(ctx context.Context, jobID string) (*models.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	job, exists := m.jobs[jobID]
	if !exists {
		// Check dead letter queue
		if dlJob, ok := m.deadLetter[jobID]; ok {
			return dlJob, nil
		}
		return nil, fmt.Errorf("job not found: %s", jobID)
	}

	return job, nil
}

// GetByTenant retrieves jobs for a specific tenant
func (m *MemoryStorage) GetByTenant(ctx context.Context, tenantID string, limit int) ([]*models.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ids, exists := m.byTenant[tenantID]
	if !exists {
		return []*models.Job{}, nil
	}

	result := make([]*models.Job, 0, limit)
	for i := 0; i < len(ids) && i < limit; i++ {
		if job, ok := m.jobs[ids[i]]; ok {
			result = append(result, job)
		}
	}

	return result, nil
}

// MoveToDeadLetter moves a failed job to dead letter queue
func (m *MemoryStorage) MoveToDeadLetter(ctx context.Context, jobID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, exists := m.jobs[jobID]
	if !exists {
		return fmt.Errorf("job not found: %s", jobID)
	}

	// Remove from main storage
	delete(m.jobs, jobID)

	// Add to dead letter
	m.deadLetter[jobID] = job

	// Remove from idempotency index (allow retries with same key)
	if job.IdempotencyKey != "" {
		delete(m.byIdempotency, job.IdempotencyKey)
	}

	return nil
}

// CleanupDeadLetter removes expired dead letter jobs
func (m *MemoryStorage) CleanupDeadLetter(ctx context.Context, olderThan time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	count := 0
	for id, job := range m.deadLetter {
		if job.DeadLetteredAt != nil && job.DeadLetteredAt.Before(olderThan) {
			delete(m.deadLetter, id)

			// Clean up tenant index
			ids := m.byTenant[job.TenantID]
			for i, jid := range ids {
				if jid == id {
					m.byTenant[job.TenantID] = append(ids[:i], ids[i+1:]...)
					break
				}
			}

			count++
		}
	}

	return count, nil
}

// pushToQueue adds a job to the priority queue (higher priority first)
func (m *MemoryStorage) pushToQueue(job *models.Job) {
	// Insert in priority order (higher priority = lower index)
	inserted := false
	for i, j := range m.queue {
		if job.Priority > j.Priority {
			m.queue = append(m.queue[:i], append([]*models.Job{job}, m.queue[i:]...)...)
			inserted = true
			break
		}
	}

	if !inserted {
		m.queue = append(m.queue, job)
	}
}

// rebuildQueue rebuilds the priority queue with jobs ready for processing
func (m *MemoryStorage) rebuildQueue() {
	now := time.Now()
	newQueue := make([]*models.Job, 0)

	for _, job := range m.jobs {
		if job.Status == models.JobStatusPending {
			// Check if ready for retry or new job
			if job.NextRetryAt == nil || job.NextRetryAt.Before(now) || job.NextRetryAt.Equal(now) {
				newQueue = append(newQueue, job)
			}
		}
	}

	// Sort by priority (higher first)
	// Simple insertion sort
	m.queue = newQueue
	for i := 1; i < len(m.queue); i++ {
		for j := i; j > 0 && m.queue[j].Priority > m.queue[j-1].Priority; j-- {
			m.queue[j], m.queue[j-1] = m.queue[j-1], m.queue[j]
		}
	}
}
