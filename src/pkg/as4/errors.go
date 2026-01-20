package as4

import "fmt"

// ErrAS4MissingTrackingID is returned when tracking identifier is not provided
type ErrAS4MissingTrackingID struct{}

func (e *ErrAS4MissingTrackingID) Error() string {
	return "tracking identifier is required for AS4 messaging"
}

// ErrAS4InvalidEndpoint is returned when the AS4 endpoint is invalid
type ErrAS4InvalidEndpoint struct {
	Endpoint string
}

func (e *ErrAS4InvalidEndpoint) Error() string {
	return fmt.Sprintf("invalid AS4 endpoint: %s", e.Endpoint)
}

// ErrAS4SendFailure is returned when AS4 message send fails
type ErrAS4SendFailure struct {
	Reason string
}

func (e *ErrAS4SendFailure) Error() string {
	return fmt.Sprintf("AS4 send failed: %s", e.Reason)
}

// ErrAS4ReceiptError is returned when receipt processing fails
type ErrAS4ReceiptError struct {
	MessageID string
	Reason    string
}

func (e *ErrAS4ReceiptError) Error() string {
	return fmt.Sprintf("receipt error for message %s: %s", e.MessageID, e.Reason)
}

// ErrAS4InvalidPayload is returned when the payload is invalid
type ErrAS4InvalidPayload struct {
	Reason string
}

func (e *ErrAS4InvalidPayload) Error() string {
	return fmt.Sprintf("invalid payload: %s", e.Reason)
}

// ErrAS4Timeout is returned when AS4 request times out
type ErrAS4Timeout struct {
	Timeout string
}

func (e *ErrAS4Timeout) Error() string {
	return fmt.Sprintf("AS4 request timeout: %s", e.Timeout)
}

// ErrAS4Authentication is returned when authentication fails
type ErrAS4Authentication struct {
	Reason string
}

func (e *ErrAS4Authentication) Error() string {
	return fmt.Sprintf("AS4 authentication failed: %s", e.Reason)
}

// ErrAS4Configuration is returned when the client is misconfigured
type ErrAS4Configuration struct {
	Parameter string
}

func (e *ErrAS4Configuration) Error() string {
	return fmt.Sprintf("AS4 configuration error: %s parameter is missing or invalid", e.Parameter)
}
