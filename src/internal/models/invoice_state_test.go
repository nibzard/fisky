package models

import "testing"

func TestDeliveryStatusTransitions(t *testing.T) {
	cases := []struct {
		name    string
		from    DeliveryStatus
		to      DeliveryStatus
		allowed bool
	}{
		{"draft to ready", DeliveryStatusDraft, DeliveryStatusReadyToSend, true},
		{"ready to sending", DeliveryStatusReadyToSend, DeliveryStatusSending, true},
		{"ready to draft", DeliveryStatusReadyToSend, DeliveryStatusDraft, true},
		{"sending to sent", DeliveryStatusSending, DeliveryStatusSent, true},
		{"sending to failed", DeliveryStatusSending, DeliveryStatusFailed, true},
		{"sent to delivered", DeliveryStatusSent, DeliveryStatusDelivered, true},
		{"sent to failed", DeliveryStatusSent, DeliveryStatusFailed, true},
		{"delivered to failed", DeliveryStatusDelivered, DeliveryStatusFailed, false},
		{"draft to sent", DeliveryStatusDraft, DeliveryStatusSent, false},
		{"failed to sending", DeliveryStatusFailed, DeliveryStatusSending, false},
		{"draft idempotent", DeliveryStatusDraft, DeliveryStatusDraft, true},
	}

	for _, tc := range cases {
		if got := CanTransitionDelivery(tc.from, tc.to); got != tc.allowed {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.allowed, got)
		}
	}
}

func TestFiscalizationStatusTransitions(t *testing.T) {
	cases := []struct {
		name    string
		from    FiscalizationStatus
		to      FiscalizationStatus
		allowed bool
	}{
		{"pending to submitted", FiscalizationStatusPending, FiscalizationStatusSubmitted, true},
		{"submitted to accepted", FiscalizationStatusSubmitted, FiscalizationStatusAccepted, true},
		{"submitted to rejected", FiscalizationStatusSubmitted, FiscalizationStatusRejected, true},
		{"submitted to retrying", FiscalizationStatusSubmitted, FiscalizationStatusRetrying, true},
		{"retrying to submitted", FiscalizationStatusRetrying, FiscalizationStatusSubmitted, true},
		{"retrying to rejected", FiscalizationStatusRetrying, FiscalizationStatusRejected, true},
		{"pending to accepted", FiscalizationStatusPending, FiscalizationStatusAccepted, false},
		{"accepted to retrying", FiscalizationStatusAccepted, FiscalizationStatusRetrying, false},
		{"rejected to submitted", FiscalizationStatusRejected, FiscalizationStatusSubmitted, false},
		{"pending idempotent", FiscalizationStatusPending, FiscalizationStatusPending, true},
	}

	for _, tc := range cases {
		if got := CanTransitionFiscalization(tc.from, tc.to); got != tc.allowed {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.allowed, got)
		}
	}
}

func TestReportingStatusTransitions(t *testing.T) {
	cases := []struct {
		name    string
		from    ReportingStatus
		to      ReportingStatus
		allowed bool
	}{
		{"none to queued rejection", ReportingStatusNone, ReportingStatusQueuedRejection, true},
		{"none to queued payment", ReportingStatusNone, ReportingStatusQueuedPayment, true},
		{"queued rejection to reported rejection", ReportingStatusQueuedRejection, ReportingStatusReportedRejection, true},
		{"queued payment to reported payment", ReportingStatusQueuedPayment, ReportingStatusReportedPayment, true},
		{"queued rejection to queued payment", ReportingStatusQueuedRejection, ReportingStatusQueuedPayment, false},
		{"reported payment to queued payment", ReportingStatusReportedPayment, ReportingStatusQueuedPayment, false},
		{"none idempotent", ReportingStatusNone, ReportingStatusNone, true},
	}

	for _, tc := range cases {
		if got := CanTransitionReporting(tc.from, tc.to); got != tc.allowed {
			t.Errorf("%s: expected %v, got %v", tc.name, tc.allowed, got)
		}
	}
}

func TestTransitionDeliveryStatusInvalid(t *testing.T) {
	invoice := &Invoice{StatusDelivery: DeliveryStatusDelivered}
	if err := invoice.TransitionDeliveryStatus(DeliveryStatusSending); err == nil {
		t.Error("expected error for invalid delivery transition")
	}
}
