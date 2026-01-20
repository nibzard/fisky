package logging

import (
	"context"
	"time"
)

// DeliveryLogger provides structured logging for AS4 delivery operations
type DeliveryLogger struct {
	base *BaseLogger
}

// NewDeliveryLogger creates a new delivery logger
func NewDeliveryLogger(base *BaseLogger) *DeliveryLogger {
	return &DeliveryLogger{base: base}
}

// LogAMSQueryStart logs when an AMS DNS query starts
func (l *DeliveryLogger) LogAMSQueryStart(ctx context.Context, recipientOIB string, env string) {
	attrs := map[string]interface{}{
		"recipient_oib": recipientOIB,
		"ams_env":       env,
	}
	l.base.Debug(ctx, "ams_query_started", attrs)
}

// LogAMSQuerySuccess logs when an AMS DNS query succeeds
func (l *DeliveryLogger) LogAMSQuerySuccess(ctx context.Context, recipientOIB string, mpsURL string, duration time.Duration) {
	attrs := map[string]interface{}{
		"recipient_oib": recipientOIB,
		"mps_url":       mpsURL,
		"duration_ms":   duration.Milliseconds(),
	}
	l.base.Info(ctx, "ams_query_success", attrs)
}

// LogAMSQueryFailed logs when an AMS DNS query fails
func (l *DeliveryLogger) LogAMSQueryFailed(ctx context.Context, recipientOIB string, env string, err error) {
	attrs := map[string]interface{}{
		"recipient_oib": recipientOIB,
		"ams_env":       env,
		"error":         err.Error(),
	}
	l.base.Warn(ctx, "ams_query_failed", attrs)
}

// LogMPSQueryStart logs when an MPS query starts
func (l *DeliveryLogger) LogMPSQueryStart(ctx context.Context, mpsURL string) {
	attrs := map[string]interface{}{
		"mps_url": mpsURL,
	}
	l.base.Debug(ctx, "mps_query_started", attrs)
}

// LogMPSQuerySuccess logs when an MPS query succeeds
func (l *DeliveryLogger) LogMPSQuerySuccess(ctx context.Context, mpsURL string, ptURL string, duration time.Duration) {
	attrs := map[string]interface{}{
		"mps_url":     mpsURL,
		"recipient_pt": ptURL,
		"duration_ms": duration.Milliseconds(),
	}
	l.base.Info(ctx, "mps_query_success", attrs)
}

// LogMPSQueryFailed logs when an MPS query fails
func (l *DeliveryLogger) LogMPSQueryFailed(ctx context.Context, mpsURL string, err error) {
	attrs := map[string]interface{}{
		"mps_url": mpsURL,
		"error":   err.Error(),
	}
	l.base.Warn(ctx, "mps_query_failed", attrs)
}

// LogDeliverabilityCheckStart logs the start of a deliverability check
func (l *DeliveryLogger) LogDeliverabilityCheckStart(ctx context.Context, recipientOIB string) {
	attrs := map[string]interface{}{
		"recipient_oib": recipientOIB,
	}
	l.base.Debug(ctx, "deliverability_check_started", attrs)
}

// LogDeliverabilityCheckResult logs the result of a deliverability check
func (l *DeliveryLogger) LogDeliverabilityCheckResult(ctx context.Context, recipientOIB string, deliverable bool, reason string) {
	attrs := map[string]interface{}{
		"recipient_oib":  recipientOIB,
		"deliverable":    deliverable,
		"reason":         reason,
	}
	l.base.Info(ctx, "deliverability_check_result", attrs)
}

// LogAS4SendStart logs when an AS4 send starts
func (l *DeliveryLogger) LogAS4SendStart(ctx context.Context, trackingID, recipientPT, invoiceID string) {
	attrs := map[string]interface{}{
		"tracking_id":   trackingID,
		"recipient_pt":  recipientPT,
		"invoice_id":    invoiceID,
	}
	l.base.Info(ctx, "as4_send_started", attrs)
}

// LogAS4SendSuccess logs when an AS4 send succeeds
func (l *DeliveryLogger) LogAS4SendSuccess(ctx context.Context, trackingID, invoiceID string, duration time.Duration) {
	attrs := map[string]interface{}{
		"tracking_id":  trackingID,
		"invoice_id":   invoiceID,
		"duration_ms":  duration.Milliseconds(),
	}
	l.base.Info(ctx, "as4_send_success", attrs)
}

// LogAS4SendFailed logs when an AS4 send fails
func (l *DeliveryLogger) LogAS4SendFailed(ctx context.Context, trackingID, invoiceID, recipientPT string, err error, willRetry bool) {
	attrs := map[string]interface{}{
		"tracking_id":  trackingID,
		"invoice_id":   invoiceID,
		"recipient_pt": recipientPT,
		"error":        err.Error(),
		"will_retry":   willRetry,
	}
	l.base.Error(ctx, "as4_send_failed", attrs)
}

// LogAS4ReceiptReceived logs when an AS4 receipt is received
func (l *DeliveryLogger) LogAS4ReceiptReceived(ctx context.Context, trackingID string, receiptType string) {
	attrs := map[string]interface{}{
		"tracking_id":    trackingID,
		"receipt_type":   receiptType,
	}
	l.base.Info(ctx, "as4_receipt_received", attrs)
}

// LogAS4ReceiveStart logs when an inbound AS4 message is received
func (l *DeliveryLogger) LogAS4ReceiveStart(ctx context.Context, trackingID, senderPT string) {
	attrs := map[string]interface{}{
		"tracking_id":  trackingID,
		"sender_pt":    senderPT,
	}
	l.base.Info(ctx, "as4_receive_started", attrs)
}

// LogAS4ReceiveSuccess logs when an inbound AS4 message is processed successfully
func (l *DeliveryLogger) LogAS4ReceiveSuccess(ctx context.Context, trackingID, invoiceID, senderPT string, duration time.Duration) {
	attrs := map[string]interface{}{
		"tracking_id":  trackingID,
		"invoice_id":   invoiceID,
		"sender_pt":    senderPT,
		"duration_ms":  duration.Milliseconds(),
	}
	l.base.Info(ctx, "as4_receive_success", attrs)
}

// LogAS4ReceiveFailed logs when an inbound AS4 message processing fails
func (l *DeliveryLogger) LogAS4ReceiveFailed(ctx context.Context, trackingID, senderPT string, err error) {
	attrs := map[string]interface{}{
		"tracking_id":  trackingID,
		"sender_pt":    senderPT,
		"error":        err.Error(),
	}
	l.base.Error(ctx, "as4_receive_failed", attrs)
}

// LogFallbackInitiated logs when a fallback flow is initiated
func (l *DeliveryLogger) LogFallbackInitiated(ctx context.Context, invoiceID, recipientOIB string, reason string) {
	attrs := map[string]interface{}{
		"invoice_id":     invoiceID,
		"recipient_oib":  recipientOIB,
		"reason":         reason,
	}
	l.base.Warn(ctx, "fallback_initiated", attrs)
}

// LogFallbackIssued logs when a fallback invoice is issued
func (l *DeliveryLogger) LogFallbackIssued(ctx context.Context, invoiceID string, method string) {
	attrs := map[string]interface{}{
		"invoice_id": invoiceID,
		"method":     method, // "pdf", "email", etc.
	}
	l.base.Info(ctx, "fallback_issued", attrs)
}
