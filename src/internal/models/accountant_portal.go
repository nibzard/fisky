package models

import "time"

// AccountantTenantSummary describes a tenant visible in the accountant portal.
type AccountantTenantSummary struct {
	TenantID   string        `json:"tenant_id"`
	TenantName string        `json:"tenant_name"`
	TenantOIB  string        `json:"tenant_oib"`
	Status     TenantStatus  `json:"status"`
	Environment Environment `json:"environment"`

	Role             Role             `json:"role"`
	MembershipStatus TenantUserStatus `json:"membership_status"`
	CanExport        bool             `json:"can_export"`

	InvitedAt  *time.Time `json:"invited_at,omitempty"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
}
