package config

import "time"

// QueueConfig holds configuration for the job queue
type QueueConfig struct {
	// Worker configuration
	NumWorkers       int           `json:"num_workers" env:"QUEUE_NUM_WORKERS" default:"5"`
	PollInterval     time.Duration `json:"poll_interval" env:"QUEUE_POLL_INTERVAL" default:"5s"`
	GracefulShutdown time.Duration `json:"graceful_shutdown" env:"QUEUE_GRACEFUL_SHUTDOWN" default:"30s"`

	// Retry defaults
	DefaultMaxRetries      int           `json:"default_max_retries" env:"QUEUE_DEFAULT_MAX_RETRIES" default:"5"`
	DefaultRetryDelay      time.Duration `json:"default_retry_delay" env:"QUEUE_DEFAULT_RETRY_DELAY" default:"1s"`
	DefaultBackoffMultiplier float64     `json:"default_backoff_multiplier" env:"QUEUE_DEFAULT_BACKOFF_MULTIPLIER" default:"2.0"`

	// Dead letter queue
	DeadLetterEnabled bool `json:"dead_letter_enabled" env:"QUEUE_DEAD_LETTER_ENABLED" default:"true"`
	DeadLetterRetention time.Duration `json:"dead_letter_retention" env:"QUEUE_DEAD_LETTER_RETENTION" default:"720h"` // 30 days

	// Storage
	StorageType string `json:"storage_type" env:"QUEUE_STORAGE_TYPE" default:"memory"` // memory, postgres, redis

	// Postgres configuration (if using postgres storage)
	PostgresDSN string `json:"postgres_dsn,omitempty" env:"QUEUE_POSTGRES_DSN"`

	// Redis configuration (if using redis storage)
	RedisAddr     string `json:"redis_addr,omitempty" env:"QUEUE_REDIS_ADDR"`
	RedisPassword string `json:"redis_password,omitempty" env:"QUEUE_REDIS_PASSWORD"`
	RedisDB       int    `json:"redis_db,omitempty" env:"QUEUE_REDIS_DB" default:"0"`
}

// DefaultQueueConfig returns a configuration with sensible defaults
func DefaultQueueConfig() *QueueConfig {
	return &QueueConfig{
		NumWorkers:              5,
		PollInterval:            5 * time.Second,
		GracefulShutdown:        30 * time.Second,
		DefaultMaxRetries:       5,
		DefaultRetryDelay:       1 * time.Second,
		DefaultBackoffMultiplier: 2.0,
		DeadLetterEnabled:       true,
		DeadLetterRetention:     720 * time.Hour, // 30 days
		StorageType:             "memory",
	}
}
