package observability

import (
	"context"
	"fmt"
	"time"
)

// TraceID is a unique identifier for a trace
type TraceID string

// SpanID is a unique identifier for a span within a trace
type SpanID string

// RequestContext holds context information for tracing
type RequestContext struct {
	TraceID       TraceID
	ParentSpanID  SpanID
	SpanID        SpanID
	TrackingID    string // eRačun trackingIdentifier for end-to-end tracking
	TenantID      string
	RequestID     string // Internal request ID
	UserID        string
}

// String returns a string representation of the trace context
func (r *RequestContext) String() string {
	return fmt.Sprintf("trace=%s span=%s tracking=%s tenant=%s",
		r.TraceID, r.SpanID, r.TrackingID, r.TenantID)
}

// Context key type for storing request context in Go context
type contextKey string

const (
	// traceContextKey is the key for storing RequestContext in context
	traceContextKey contextKey = "trace_context"
)

// NewRequestContext creates a new request context with generated IDs
func NewRequestContext() *RequestContext {
	return &RequestContext{
		TraceID:  TraceID(generateID()),
		SpanID:   SpanID(generateID()),
		RequestID: generateID(),
	}
}

// WithRequestContext stores the request context in a Go context
func WithRequestContext(ctx context.Context, rc *RequestContext) context.Context {
	return context.WithValue(ctx, traceContextKey, rc)
}

// RequestContextFrom extracts the request context from a Go context
func RequestContextFrom(ctx context.Context) *RequestContext {
	if rc, ok := ctx.Value(traceContextKey).(*RequestContext); ok {
		return rc
	}
	return nil
}

// GetOrCreateRequestContext gets existing request context or creates a new one
func GetOrCreateRequestContext(ctx context.Context) *RequestContext {
	if rc := RequestContextFrom(ctx); rc != nil {
		return rc
	}
	return NewRequestContext()
}

// WithTenant adds tenant ID to the request context in context
func WithTenant(ctx context.Context, tenantID string) context.Context {
	rc := GetOrCreateRequestContext(ctx)
	rc.TenantID = tenantID
	return WithRequestContext(ctx, rc)
}

// WithTracking adds tracking ID to the request context in context
func WithTracking(ctx context.Context, trackingID string) context.Context {
	rc := GetOrCreateRequestContext(ctx)
	rc.TrackingID = trackingID
	return WithRequestContext(ctx, rc)
}

// WithUser adds user ID to the request context in context
func WithUser(ctx context.Context, userID string) context.Context {
	rc := GetOrCreateRequestContext(ctx)
	rc.UserID = userID
	return WithRequestContext(ctx, rc)
}

// GetTenant extracts tenant ID from context
func GetTenant(ctx context.Context) string {
	if rc := RequestContextFrom(ctx); rc != nil {
		return rc.TenantID
	}
	return ""
}

// GetTracking extracts tracking ID from context
func GetTracking(ctx context.Context) string {
	if rc := RequestContextFrom(ctx); rc != nil {
		return rc.TrackingID
	}
	return ""
}

// Span represents a unit of work in a distributed trace
type Span struct {
	name       string
	rc         *RequestContext
	startTime  time.Time
	parent     *Span
	attributes map[string]interface{}
	events     []SpanEvent
}

// SpanEvent represents an event within a span
type SpanEvent struct {
	Timestamp time.Time
	Name      string
	Attributes map[string]interface{}
}

// NewSpan creates a new span
func NewSpan(ctx context.Context, name string) (*Span, context.Context) {
	rc := GetOrCreateRequestContext(ctx)

	// Create child span context
	parentSpanID := rc.SpanID
	childSpanID := SpanID(generateID())

	childRC := &RequestContext{
		TraceID:      rc.TraceID,
		ParentSpanID: parentSpanID,
		SpanID:       childSpanID,
		TrackingID:   rc.TrackingID,
		TenantID:     rc.TenantID,
		RequestID:    rc.RequestID,
		UserID:       rc.UserID,
	}

	span := &Span{
		name:       name,
		rc:         childRC,
		startTime:  time.Now(),
		attributes: make(map[string]interface{}),
		events:     make([]SpanEvent, 0),
	}

	return span, WithRequestContext(ctx, childRC)
}

// Name returns the span name
func (s *Span) Name() string {
	return s.name
}

// SpanID returns this span's ID
func (s *Span) SpanID() SpanID {
	return s.rc.SpanID
}

// TraceID returns the trace ID
func (s *Span) TraceID() TraceID {
	return s.rc.TraceID
}

// ParentSpanID returns the parent span ID
func (s *Span) ParentSpanID() SpanID {
	return s.rc.ParentSpanID
}

// SetAttribute sets an attribute on the span
func (s *Span) SetAttribute(key string, value interface{}) {
	s.attributes[key] = value
}

// SetAttributes sets multiple attributes on the span
func (s *Span) SetAttributes(attrs map[string]interface{}) {
	for k, v := range attrs {
		s.attributes[k] = v
	}
}

// AddEvent adds an event to the span
func (s *Span) AddEvent(name string, attrs map[string]interface{}) {
	event := SpanEvent{
		Timestamp:  time.Now(),
		Name:       name,
		Attributes: attrs,
	}
	s.events = append(s.events, event)
}

// Duration returns the duration of the span
func (s *Span) Duration() time.Duration {
	return time.Since(s.startTime)
}

// End completes the span and returns its duration
func (s *Span) End() time.Duration {
	return s.Duration()
}

// ToMap converts the span to a map for logging/serialization
func (s *Span) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"name":          s.name,
		"trace_id":      string(s.rc.TraceID),
		"span_id":       string(s.rc.SpanID),
		"parent_span_id": string(s.rc.ParentSpanID),
		"tracking_id":   s.rc.TrackingID,
		"tenant_id":     s.rc.TenantID,
		"request_id":    s.rc.RequestID,
		"user_id":       s.rc.UserID,
		"start_time":    s.startTime.UTC().Format(time.RFC3339Nano),
		"duration_ms":   s.Duration().Milliseconds(),
		"attributes":    s.attributes,
		"events":        s.events,
	}
}

// SpanRecorder records spans for export/analysis
type SpanRecorder struct {
	spans []*Span
	maxSize int
}

// NewSpanRecorder creates a new span recorder
func NewSpanRecorder(maxSize int) *SpanRecorder {
	return &SpanRecorder{
		spans:   make([]*Span, 0, maxSize),
		maxSize: maxSize,
	}
}

// Record records a completed span
func (r *SpanRecorder) Record(span *Span) {
	if len(r.spans) >= r.maxSize {
		// Remove oldest span
		r.spans = r.spans[1:]
	}
	r.spans = append(r.spans, span)
}

// GetSpans returns all recorded spans
func (r *SpanRecorder) GetSpans() []*Span {
	return r.spans
}

// GetSpansByTraceID returns all spans for a given trace
func (r *SpanRecorder) GetSpansByTraceID(traceID TraceID) []*Span {
	result := make([]*Span, 0)
	for _, span := range r.spans {
		if span.TraceID() == traceID {
			result = append(result, span)
		}
	}
	return result
}

// GetSpansByTrackingID returns all spans for a given tracking ID
func (r *SpanRecorder) GetSpansByTrackingID(trackingID string) []*Span {
	result := make([]*Span, 0)
	for _, span := range r.spans {
		if span.rc.TrackingID == trackingID {
			result = append(result, span)
		}
	}
	return result
}

// Clear clears all recorded spans
func (r *SpanRecorder) Clear() {
	r.spans = make([]*Span, 0, r.maxSize)
}

// Tracer manages span creation and recording
type Tracer struct {
	recorder *SpanRecorder
}

// NewTracer creates a new tracer
func NewTracer(maxSpans int) *Tracer {
	return &Tracer{
		recorder: NewSpanRecorder(maxSpans),
	}
}

// StartSpan creates and starts a new span
func (t *Tracer) StartSpan(ctx context.Context, name string) (*Span, context.Context) {
	return NewSpan(ctx, name)
}

// RecordSpan records a completed span
func (t *Tracer) RecordSpan(span *Span) {
	t.recorder.Record(span)
}

// GetRecorder returns the span recorder
func (t *Tracer) GetRecorder() *SpanRecorder {
	return t.recorder
}

// TraceOperation executes a function within a span and records it
func (t *Tracer) TraceOperation(ctx context.Context, name string, fn func(context.Context) error) error {
	span, ctx := t.StartSpan(ctx, name)
	defer func() {
		span.End()
		t.RecordSpan(span)
	}()
	return fn(ctx)
}

// TraceOperationWithResult executes a function within a span, records it, and returns the result
func TraceOperationWithResult[T any](ctx context.Context, tracer *Tracer, name string, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	span, ctx := tracer.StartSpan(ctx, name)
	defer func() {
		span.End()
		tracer.RecordSpan(span)
	}()
	result, err := fn(ctx)
	if err != nil {
		span.SetAttribute("error", err.Error())
		span.SetAttribute("success", false)
	} else {
		span.SetAttribute("success", true)
	}
	return result, err
}

// generateID generates a unique ID for tracing
func generateID() string {
	// Simple ID generation - in production use a proper UUID library
	now := time.Now()
	return fmt.Sprintf("%d%09d", now.Unix(), now.Nanosecond())
}

// Common span names for the Fisky application
const (
	SpanNameInvoiceCreate       = "invoice.create"
	SpanNameInvoiceSend         = "invoice.send"
	SpanNameInvoiceReceive      = "invoice.receive"
	SpanNameInvoiceValidate     = "invoice.validate"
	SpanNameDeliveryCheck       = "delivery.check"
	SpanNameAMSResolve          = "ams.resolve"
	SpanNameMPSQuery            = "mps.query"
	SpanNameAS4Send             = "as4.send"
	SpanNameAS4Receive          = "as4.receive"
	SpanNameFiscalizeIssuer     = "fiscalize.issuer"
	SpanNameFiscalizeRecipient  = "fiscalize.recipient"
	SpanNameReportGenerate      = "report.generate"
	SpanNameReportSubmit        = "report.submit"
	SpanNameUBLGenerate         = "ubl.generate"
	SpanNameUBLValidate         = "ubl.validate"
)
