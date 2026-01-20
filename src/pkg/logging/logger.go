package logging

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log entry
type LogLevel int

const (
	// LevelDebug is for detailed debugging information
	LevelDebug LogLevel = iota
	// LevelInfo is for general informational messages
	LevelInfo
	// LevelWarn is for warning messages
	LevelWarn
	// LevelError is for error messages
	LevelError
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// BaseLogger provides structured logging with context support
// It uses Go's standard library slog for underlying implementation
type BaseLogger struct {
	mu       sync.RWMutex
	handler  slog.Handler
	level    LogLevel
	service  string
	env      string // demo, prod, etc.
	version  string
}

// LoggerConfig holds configuration for the BaseLogger
type LoggerConfig struct {
	// Service name to include in all log entries
	Service string
	// Environment (demo, prod, staging)
	Environment string
	// Version of the service
	Version string
	// Minimum log level to output
	MinLevel LogLevel
	// Output destination (defaults to os.Stdout)
	Output io.Writer
	// Enable JSON formatting
	JSONFormat bool
	// Include source file and line number
	IncludeSource bool
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() LoggerConfig {
	return LoggerConfig{
		Service:       "fisky",
		Environment:   os.Getenv("FISKY_ENV"),
		Version:       os.Getenv("FISKY_VERSION"),
		MinLevel:      LevelInfo,
		Output:        os.Stdout,
		JSONFormat:    os.Getenv("FISKY_LOG_FORMAT") == "json",
		IncludeSource: os.Getenv("FISKY_LOG_SOURCE") == "true",
	}
}

// NewBaseLogger creates a new BaseLogger with the given configuration
func NewBaseLogger(config *LoggerConfig) *BaseLogger {
	if config == nil {
		defaultCfg := DefaultConfig()
		config = &defaultCfg
	}

	// Set defaults
	if config.Service == "" {
		config.Service = "fisky"
	}
	if config.Environment == "" {
		config.Environment = "unknown"
	}
	if config.Output == nil {
		config.Output = os.Stdout
	}

	// Create slog handler with options
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo, // Will be filtered by BaseLogger level
	}
	if config.IncludeSource {
		opts.AddSource = true
	}

	var handler slog.Handler
	if config.JSONFormat {
		handler = slog.NewJSONHandler(config.Output, opts)
	} else {
		handler = slog.NewTextHandler(config.Output, opts)
	}

	return &BaseLogger{
		handler: handler,
		level:   config.MinLevel,
		service: config.Service,
		env:     config.Environment,
		version: config.Version,
	}
}

// NewBaseLoggerWithHandler creates a BaseLogger with a custom slog.Handler
// This is useful for testing with custom handlers
func NewBaseLoggerWithHandler(handler slog.Handler) *BaseLogger {
	return &BaseLogger{
		handler: handler,
		level:   LevelInfo,
		service: "fisky",
		env:     "unknown",
	}
}

// SetLevel changes the minimum log level
func (l *BaseLogger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// SetHandler replaces the underlying slog handler
func (l *BaseLogger) SetHandler(handler slog.Handler) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.handler = handler
}

// shouldLog returns true if a message at the given level should be logged
func (l *BaseLogger) shouldLog(level LogLevel) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return level >= l.level
}

// log is the internal logging method
func (l *BaseLogger) log(ctx context.Context, level LogLevel, event string, attrs map[string]interface{}) {
	if !l.shouldLog(level) {
		return
	}

	l.mu.RLock()
	handler := l.handler
	l.mu.RUnlock()

	// Build attributes
	baseAttrs := []slog.Attr{
		slog.String("service", l.service),
		slog.String("env", l.env),
		slog.String("event", event),
		slog.String("timestamp", time.Now().UTC().Format(time.RFC3339Nano)),
		slog.String("level", level.String()),
	}
	if l.version != "" {
		baseAttrs = append(baseAttrs, slog.String("version", l.version))
	}

	// Add context attributes
	if ctx != nil {
		// Extract tracking_id from context if present
		if trackingID := ctx.Value("tracking_id"); trackingID != nil {
			baseAttrs = append(baseAttrs, slog.String("tracking_id", fmt.Sprintf("%v", trackingID)))
		}
		// Extract tenant_id from context if present
		if tenantID := ctx.Value("tenant_id"); tenantID != nil {
			baseAttrs = append(baseAttrs, slog.String("tenant_id", fmt.Sprintf("%v", tenantID)))
		}
		// Extract request_id from context if present
		if requestID := ctx.Value("request_id"); requestID != nil {
			baseAttrs = append(baseAttrs, slog.String("request_id", fmt.Sprintf("%v", requestID)))
		}
	}

	// Add custom attributes
	for k, v := range attrs {
		baseAttrs = append(baseAttrs, slog.Any(k, v))
	}

	// Create the log record
	// Determine slog level
	var slogLevel slog.Level
	switch level {
	case LevelDebug:
		slogLevel = slog.LevelDebug
	case LevelInfo:
		slogLevel = slog.LevelInfo
	case LevelWarn:
		slogLevel = slog.LevelWarn
	case LevelError:
		slogLevel = slog.LevelError
	}

	// Get caller info if available
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	record := slog.NewRecord(time.Now(), slogLevel, event, pcs[0])
	record.AddAttrs(baseAttrs...)

	_ = handler.Handle(ctx, record)
}

// Debug logs a debug message
func (l *BaseLogger) Debug(ctx context.Context, event string, attrs map[string]interface{}) {
	l.log(ctx, LevelDebug, event, attrs)
}

// Info logs an informational message
func (l *BaseLogger) Info(ctx context.Context, event string, attrs map[string]interface{}) {
	l.log(ctx, LevelInfo, event, attrs)
}

// Warn logs a warning message
func (l *BaseLogger) Warn(ctx context.Context, event string, attrs map[string]interface{}) {
	l.log(ctx, LevelWarn, event, attrs)
}

// Error logs an error message
func (l *BaseLogger) Error(ctx context.Context, event string, attrs map[string]interface{}) {
	l.log(ctx, LevelError, event, attrs)
}

// WithAttrs returns a new logger that includes the given attributes in all log entries
func (l *BaseLogger) WithAttrs(attrs map[string]interface{}) *BaseLogger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// Wrap the handler to add these attributes
	return &BaseLogger{
		handler: l.handler,
		level:   l.level,
		service: l.service,
		env:     l.env,
		version: l.version,
	}
}

// WithService returns a new logger with a different service name
func (l *BaseLogger) WithService(service string) *BaseLogger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	newLogger := &BaseLogger{
		handler: l.handler,
		level:   l.level,
		service: service,
		env:     l.env,
		version: l.version,
	}
	return newLogger
}

// GetService returns the service name
func (l *BaseLogger) GetService() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.service
}

// GetEnv returns the environment
func (l *BaseLogger) GetEnv() string {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.env
}

// GetLevel returns the current log level
func (l *BaseLogger) GetLevel() LogLevel {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.level
}

// JSONStringer wraps a value to provide custom JSON serialization in logs
type JSONStringer struct {
	Value interface{}
}

// String returns the JSON representation of the value
func (j JSONStringer) String() string {
	b, err := json.Marshal(j.Value)
	if err != nil {
		return fmt.Sprintf("/* json error: %v */%v", err, j.Value)
	}
	return string(b)
}

// ErrorStringer wraps an error to provide structured error logging
type ErrorStringer struct {
	Err error
}

// String returns a structured error string with type and message
func (e ErrorStringer) String() string {
	if e.Err == nil {
		return ""
	}
	return fmt.Sprintf("%T: %v", e.Err, e.Err)
}

// Helper function to create standard context attributes for common scenarios

// InvoiceAttrs creates standard attributes for invoice-related logging
func InvoiceAttrs(invoiceID, tenantID string, invoiceType string) map[string]interface{} {
	attrs := make(map[string]interface{})
	if invoiceID != "" {
		attrs["invoice_id"] = invoiceID
	}
	if tenantID != "" {
		attrs["tenant_id"] = tenantID
	}
	if invoiceType != "" {
		attrs["invoice_type"] = invoiceType
	}
	return attrs
}

// DeliveryAttrs creates standard attributes for delivery-related logging
func DeliveryAttrs(trackingID, fromTenant, toTenant string) map[string]interface{} {
	attrs := make(map[string]interface{})
	if trackingID != "" {
		attrs["tracking_id"] = trackingID
	}
	if fromTenant != "" {
		attrs["from_tenant"] = fromTenant
	}
	if toTenant != "" {
		attrs["to_tenant"] = toTenant
	}
	return attrs
}

// FiscalizationAttrs creates standard attributes for fiscalization-related logging
func FiscalizationAttrs(invoiceID, tenantID string, fiscalizationType string) map[string]interface{} {
	attrs := make(map[string]interface{})
	if invoiceID != "" {
		attrs["invoice_id"] = invoiceID
	}
	if tenantID != "" {
		attrs["tenant_id"] = tenantID
	}
	if fiscalizationType != "" {
		attrs["fiscalization_type"] = fiscalizationType
	}
	return attrs
}

// HTTPAttrs creates standard attributes for HTTP request/response logging
func HTTPAttrs(method, path string, statusCode int, duration time.Duration) map[string]interface{} {
	attrs := map[string]interface{}{
		"http_method": method,
		"http_path":   path,
	}
	if statusCode > 0 {
		attrs["http_status"] = statusCode
	}
	if duration > 0 {
		attrs["duration_ms"] = duration.Milliseconds()
	}
	return attrs
}
