# ADR 0001: AS4 gateway approach

Status: accepted
Date: 2026-01-20

## Context
- We must implement the Croatia eRacun-AS4 profile (CEF eDelivery AS4 v1.15 + local constraints).
- Required capabilities include trackingIdentifier, originalSender/finalRecipient, receipts, retries, and evidence retention.
- We need a cert-ready implementation with predictable operations and security controls.

## Options considered
1. Domibus-based gateway (open-source CEF reference implementation).
2. Custom AS4 implementation in Go.
3. Managed commercial AS4 gateway.

## Decision
Use Domibus as the AS4 gateway, deployed as a separate service with its own database, and integrate it with the core backend via queue/webhooks and shared storage for payloads and receipts.

## Rationale
- Compliance: Domibus tracks the CEF eDelivery reference implementation and aligns with v1.15.
- Supportability: it is widely used across EU eDelivery networks and has established documentation.
- Time-to-cert: lowers protocol risk and accelerates conformance testing.
- Cost: open-source licensing with predictable infrastructure costs.

## Consequences
- Operational overhead: Java service + database; needs monitoring and patching.
- Integration work: build adapters for inbound/outbound message flow, idempotency, and audit storage.
- Configuration: profile-specific settings/plugins may be required for Croatia constraints.
