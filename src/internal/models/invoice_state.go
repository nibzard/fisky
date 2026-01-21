package models

import "fmt"

var deliveryTransitions = map[DeliveryStatus]map[DeliveryStatus]struct{}{
	// Outbound transitions
	DeliveryStatusDraft: {
		DeliveryStatusReadyToSend: {},
	},
	DeliveryStatusReadyToSend: {
		DeliveryStatusDraft:           {},
		DeliveryStatusSending:         {},
		DeliveryStatusFallbackPending: {}, // Can go directly to fallback if AMS lookup fails
	},
	DeliveryStatusSending: {
		DeliveryStatusSent:   {},
		DeliveryStatusFailed: {},
	},
	DeliveryStatusSent: {
		DeliveryStatusDelivered: {},
		DeliveryStatusFailed:    {},
	},
	DeliveryStatusDelivered: {},
	DeliveryStatusFailed:    {},

	// Fallback flow transitions (when recipient not in AMS)
	DeliveryStatusFallbackPending: {
		DeliveryStatusFallbackIssued:   {},
		DeliveryStatusFallbackReported: {}, // Can skip directly to reported
	},
	DeliveryStatusFallbackIssued: {
		DeliveryStatusFallbackReported: {},
		DeliveryStatusReadyToSend:      {}, // Recipient registered in AMS, can now send as eRačun
	},
	DeliveryStatusFallbackReported: {
		DeliveryStatusReadyToSend: {}, // Recipient registered in AMS, can now send as eRačun
	},

	// Inbound transitions
	DeliveryStatusReceived: {
		DeliveryStatusProcessing: {},
		DeliveryStatusAccepted:   {},
		DeliveryStatusRejected:   {},
	},
	DeliveryStatusProcessing: {
		DeliveryStatusAccepted: {},
		DeliveryStatusRejected: {},
	},
	DeliveryStatusAccepted: {},
	DeliveryStatusRejected:   {},
}

var fiscalizationTransitions = map[FiscalizationStatus]map[FiscalizationStatus]struct{}{
	FiscalizationStatusPending: {
		FiscalizationStatusSubmitted: {},
	},
	FiscalizationStatusSubmitted: {
		FiscalizationStatusAccepted: {},
		FiscalizationStatusRejected: {},
		FiscalizationStatusRetrying: {},
	},
	FiscalizationStatusRetrying: {
		FiscalizationStatusSubmitted: {},
		FiscalizationStatusRejected:  {},
	},
	FiscalizationStatusAccepted: {},
	FiscalizationStatusRejected: {},
}

var reportingTransitions = map[ReportingStatus]map[ReportingStatus]struct{}{
	ReportingStatusNone: {
		ReportingStatusQueuedRejection:    {},
		ReportingStatusQueuedPayment:      {},
		ReportingStatusQueuedFallbackERacun: {}, // "could not issue eRačun" reports
	},
	ReportingStatusQueuedRejection: {
		ReportingStatusReportedRejection: {},
	},
	ReportingStatusQueuedPayment: {
		ReportingStatusReportedPayment: {},
	},
	ReportingStatusQueuedFallbackERacun: {
		ReportingStatusReportedFallbackERacun: {},
	},
	ReportingStatusReportedRejection:      {},
	ReportingStatusReportedPayment:        {},
	ReportingStatusReportedFallbackERacun: {},
}

// CanTransitionDelivery reports whether a delivery status transition is allowed.
func CanTransitionDelivery(from, to DeliveryStatus) bool {
	if from == to {
		return true
	}

	next, ok := deliveryTransitions[from]
	if !ok {
		return false
	}

	_, ok = next[to]
	return ok
}

// CanTransitionFiscalization reports whether a fiscalization status transition is allowed.
func CanTransitionFiscalization(from, to FiscalizationStatus) bool {
	if from == to {
		return true
	}

	next, ok := fiscalizationTransitions[from]
	if !ok {
		return false
	}

	_, ok = next[to]
	return ok
}

// CanTransitionReporting reports whether a reporting status transition is allowed.
func CanTransitionReporting(from, to ReportingStatus) bool {
	if from == to {
		return true
	}

	next, ok := reportingTransitions[from]
	if !ok {
		return false
	}

	_, ok = next[to]
	return ok
}

// TransitionDeliveryStatus updates the delivery status if the transition is allowed.
func (i *Invoice) TransitionDeliveryStatus(next DeliveryStatus) error {
	if !CanTransitionDelivery(i.StatusDelivery, next) {
		return fmt.Errorf("invalid delivery status transition: %s -> %s", i.StatusDelivery, next)
	}

	i.StatusDelivery = next
	return nil
}

// TransitionFiscalizationIssuer updates the issuer fiscalization status if allowed.
func (i *Invoice) TransitionFiscalizationIssuer(next FiscalizationStatus) error {
	if !CanTransitionFiscalization(i.StatusFiscalizationIssuer, next) {
		return fmt.Errorf("invalid issuer fiscalization transition: %s -> %s", i.StatusFiscalizationIssuer, next)
	}

	i.StatusFiscalizationIssuer = next
	return nil
}

// TransitionFiscalizationRecipient updates the recipient fiscalization status if allowed.
func (i *Invoice) TransitionFiscalizationRecipient(next FiscalizationStatus) error {
	if !CanTransitionFiscalization(i.StatusFiscalizationRecipient, next) {
		return fmt.Errorf("invalid recipient fiscalization transition: %s -> %s", i.StatusFiscalizationRecipient, next)
	}

	i.StatusFiscalizationRecipient = next
	return nil
}

// TransitionReportingStatus updates the reporting status if allowed.
func (i *Invoice) TransitionReportingStatus(next ReportingStatus) error {
	if !CanTransitionReporting(i.StatusReporting, next) {
		return fmt.Errorf("invalid reporting status transition: %s -> %s", i.StatusReporting, next)
	}

	i.StatusReporting = next
	return nil
}
