package logging

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"log/slog"
)

// TestBaseLoggerCreation tests creating a new BaseLogger
func TestBaseLoggerCreation(t *testing.T) {
	config := DefaultConfig()
	config.Service = "test-service"
	config.Environment = "test"

	logger := NewBaseLogger(&config)

	if logger == nil {
		t.Fatal("Expected logger to be created")
	}

	if logger.GetService() != "test-service" {
		t.Errorf("Expected service name 'test-service', got '%s'", logger.GetService())
	}

	if logger.GetEnv() != "test" {
		t.Errorf("Expected env 'test', got '%s'", logger.GetEnv())
	}
}

// TestBaseLoggerWithNilConfig tests creating a logger with nil config
func TestBaseLoggerCreation_NilConfig(t *testing.T) {
	logger := NewBaseLogger(nil)

	if logger == nil {
		t.Fatal("Expected logger to be created with nil config")
	}

	// Should use defaults
	if logger.GetService() != "fisky" {
		t.Errorf("Expected default service name 'fisky', got '%s'", logger.GetService())
	}
}

// TestLogLevels tests different log levels
func TestLogLevels(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, &slog.HandlerOptions{})
	logger := NewBaseLoggerWithHandler(handler)
	logger.SetLevel(LevelDebug) // Enable all levels

	ctx := context.Background()

	tests := []struct {
		name    string
		level   LogLevel
		logFunc func(context.Context, string, map[string]interface{})
		event   string
	}{
		{"Debug", LevelDebug, logger.Debug, "test_debug"},
		{"Info", LevelInfo, logger.Info, "test_info"},
		{"Warn", LevelWarn, logger.Warn, "test_warn"},
		{"Error", LevelError, logger.Error, "test_error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.logFunc(ctx, tt.event, map[string]interface{}{"key": "value"})

			output := buf.String()
			if !strings.Contains(output, tt.event) {
				t.Errorf("Expected output to contain event '%s', got: %s", tt.event, output)
			}
			if !strings.Contains(output, "key=value") || !strings.Contains(output, "value") {
				t.Errorf("Expected output to contain key=value, got: %s", output)
			}
		})
	}
}

// TestLogLevelFiltering tests that logs below the minimum level are filtered
func TestLogLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, &slog.HandlerOptions{})
	logger := NewBaseLoggerWithHandler(handler)
	logger.SetLevel(LevelWarn) // Only warn and error

	ctx := context.Background()

	// Debug should be filtered
	buf.Reset()
	logger.Debug(ctx, "debug_msg", nil)
	if buf.String() != "" {
		t.Error("Expected debug message to be filtered")
	}

	// Info should be filtered
	buf.Reset()
	logger.Info(ctx, "info_msg", nil)
	if buf.String() != "" {
		t.Error("Expected info message to be filtered")
	}

	// Warn should NOT be filtered
	buf.Reset()
	logger.Warn(ctx, "warn_msg", nil)
	if buf.String() == "" {
		t.Error("Expected warn message NOT to be filtered")
	}

	// Error should NOT be filtered
	buf.Reset()
	logger.Error(ctx, "error_msg", nil)
	if buf.String() == "" {
		t.Error("Expected error message NOT to be filtered")
	}
}

// TestContextExtraction tests that context values are extracted
func TestContextExtraction(t *testing.T) {
	var buf bytes.Buffer
	handler := slog.NewTextHandler(&buf, &slog.HandlerOptions{})
	logger := NewBaseLoggerWithHandler(handler)
	logger.SetLevel(LevelInfo)

	// Create context with values
	ctx := context.Background()
	ctx = context.WithValue(ctx, "tracking_id", "track-123")
	ctx = context.WithValue(ctx, "tenant_id", "tenant-456")
	ctx = context.WithValue(ctx, "request_id", "req-789")

	logger.Info(ctx, "test_event", map[string]interface{}{"extra": "data"})

	output := buf.String()
	if !strings.Contains(output, "track-123") {
		t.Error("Expected output to contain tracking_id")
	}
	if !strings.Contains(output, "tenant-456") {
		t.Error("Expected output to contain tenant_id")
	}
	if !strings.Contains(output, "req-789") {
		t.Error("Expected output to contain request_id")
	}
}

// TestHelperFunctions tests the helper attribute functions
func TestHelperFunctions(t *testing.T) {
	t.Run("InvoiceAttrs", func(t *testing.T) {
		attrs := InvoiceAttrs("inv-123", "tenant-456", "outbound")

		if attrs["invoice_id"] != "inv-123" {
			t.Errorf("Expected invoice_id 'inv-123', got '%v'", attrs["invoice_id"])
		}
		if attrs["tenant_id"] != "tenant-456" {
			t.Errorf("Expected tenant_id 'tenant-456', got '%v'", attrs["tenant_id"])
		}
		if attrs["invoice_type"] != "outbound" {
			t.Errorf("Expected invoice_type 'outbound', got '%v'", attrs["invoice_type"])
		}
	})

	t.Run("DeliveryAttrs", func(t *testing.T) {
		attrs := DeliveryAttrs("track-123", "tenant-a", "tenant-b")

		if attrs["tracking_id"] != "track-123" {
			t.Errorf("Expected tracking_id 'track-123', got '%v'", attrs["tracking_id"])
		}
		if attrs["from_tenant"] != "tenant-a" {
			t.Errorf("Expected from_tenant 'tenant-a', got '%v'", attrs["from_tenant"])
		}
		if attrs["to_tenant"] != "tenant-b" {
			t.Errorf("Expected to_tenant 'tenant-b', got '%v'", attrs["to_tenant"])
		}
	})

	t.Run("FiscalizationAttrs", func(t *testing.T) {
		attrs := FiscalizationAttrs("inv-123", "tenant-456", "issuer")

		if attrs["invoice_id"] != "inv-123" {
			t.Errorf("Expected invoice_id 'inv-123', got '%v'", attrs["invoice_id"])
		}
		if attrs["fiscalization_type"] != "issuer" {
			t.Errorf("Expected fiscalization_type 'issuer', got '%v'", attrs["fiscalization_type"])
		}
	})

	t.Run("HTTPAttrs", func(t *testing.T) {
		attrs := HTTPAttrs("POST", "/api/v1/invoices", 201, 150*time.Millisecond)

		if attrs["http_method"] != "POST" {
			t.Errorf("Expected http_method 'POST', got '%v'", attrs["http_method"])
		}
		if attrs["http_path"] != "/api/v1/invoices" {
			t.Errorf("Expected http_path '/api/v1/invoices', got '%v'", attrs["http_path"])
		}
		if attrs["http_status"] != 201 {
			t.Errorf("Expected http_status 201, got '%v'", attrs["http_status"])
		}
		if attrs["duration_ms"] != int64(150) {
			t.Errorf("Expected duration_ms 150, got '%v'", attrs["duration_ms"])
		}
	})
}

// TestLoggerWithService tests creating a logger with a different service name
func TestLoggerWithService(t *testing.T) {
	config := DefaultConfig()
	logger := NewBaseLogger(&config)

	newLogger := logger.WithService("new-service")
	if newLogger.GetService() != "new-service" {
		t.Errorf("Expected service name 'new-service', got '%s'", newLogger.GetService())
	}

	// Original should be unchanged
	if logger.GetService() != "fisky" {
		t.Errorf("Expected original service name 'fisky', got '%s'", logger.GetService())
	}
}

// TestLogLevelString tests the LogLevel String method
func TestLogLevelString(t *testing.T) {
	tests := []struct {
		level    LogLevel
		expected string
	}{
		{LevelDebug, "DEBUG"},
		{LevelInfo, "INFO"},
		{LevelWarn, "WARN"},
		{LevelError, "ERROR"},
		{LogLevel(99), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.level.String(); got != tt.expected {
				t.Errorf("LogLevel(%d).String() = %s, want %s", tt.level, got, tt.expected)
			}
		})
	}
}

// TestSetLevel tests changing the log level
func TestSetLevel(t *testing.T) {
	logger := NewBaseLogger(nil)

	if logger.GetLevel() != LevelInfo {
		t.Errorf("Expected default level LevelInfo, got %v", logger.GetLevel())
	}

	logger.SetLevel(LevelError)
	if logger.GetLevel() != LevelError {
		t.Errorf("Expected level LevelError, got %v", logger.GetLevel())
	}
}

// TestJSONStringer tests JSONStringer
func TestJSONStringer(t *testing.T) {
	j := JSONStringer{Value: map[string]string{"key": "value"}}
	result := j.String()

	if !strings.Contains(result, "key") || !strings.Contains(result, "value") {
		t.Errorf("Expected JSON output, got: %s", result)
	}
}

// TestErrorStringer tests ErrorStringer
func TestErrorStringer(t *testing.T) {
	err := &testError{msg: "test error"}
	e := ErrorStringer{Err: err}
	result := e.String()

	if !strings.Contains(result, "test error") {
		t.Errorf("Expected error message in output, got: %s", result)
	}
	if !strings.Contains(result, "testError") {
		t.Errorf("Expected error type in output, got: %s", result)
	}
}

// testError is a simple error type for testing
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}
