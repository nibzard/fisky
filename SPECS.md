Jira-ready backlog (Markdown)

Croatia e‑Račun + Fiskalizacija 2.0 invoicing app (Mobile + Web) + Intermediary Certification

How to use this in Jira
	•	Create the Epics first (section “Epics”), then create Stories/Tasks under each epic.
	•	Copy each issue block into Jira’s “Create issue” description.
	•	I’m using IDs like INV-### as placeholders. Replace with your Jira project key.

⸻

Scope & Release plan

Release 1 — Product foundations (no integrations)
	•	Multi-tenant, roles, invoice draft, catalog & KPD, PDF view, exports, audit log.

Release 2 — Structured invoice generation + validation
	•	EN16931-compliant eRačun XML (UBL), strict validation, readiness checks.

Release 3 — Delivery network (AMS/MPS + AS4 exchange)
	•	Recipient discovery (AMS DNS), MPS client, AS4 send/receive, Inbox/Outbox.

Release 4 — Fiscalization + eIzvještavanje
	•	Issuer fiscalization, recipient fiscalization (SLA), fallback reporting, monthly reports.

Release 5 — Certification readiness + conformance tests
	•	ISO27001/GDPR/EU-only controls, test portal runs, evidence packaging, operational runbooks.

Release 6 — AI assist (safe, non-autonomous)
	•	KPD suggestion, validation explanations, drafting assistant (human-confirmed).

Release 7 — Bank connectivity (Phase 2)
	•	Statement ingestion, reconciliation, payment reporting drafts.

⸻

Definitions

Definition of Ready (DoR)
	•	Story has: business value, scope boundaries, dependencies identified, acceptance criteria in Given/When/Then, test notes, and UI/API ownership.

Definition of Done (DoD)
	•	Code merged + reviewed
	•	Automated tests added (unit + integration where applicable)
	•	Observability added (logs/metrics/traces)
	•	Security review completed for anything dealing with certificates/signing/PII
	•	Documentation updated (runbook + developer notes)
	•	Feature flags / config added for demo vs prod environments

⸻

Epics
	1.	EPIC-100 Platform foundations (Tenancy, auth, RBAC, audit)
	2.	EPIC-200 Mobile-first invoicing UX + canonical model
	3.	EPIC-300 eRačun XML generation + validation (EN16931)
	4.	EPIC-400 Participant discovery + metadata (AMS resolver + MPS)
	5.	EPIC-500 AS4 Access Point gateway (send/receive + receipts)
	6.	EPIC-600 Inbound inbox + accept/reject + responses
	7.	EPIC-700 Fiscalization connector (issuer + recipient)
	8.	EPIC-800 eIzvještavanje + monthly reporting scheduler
	9.	EPIC-900 Archiving, retention, accountant exports
	10.	EPIC-1000 Security, privacy, EU-only data, certification readiness
	11.	EPIC-1100 AI assist (Phase 1 optional)
	12.	EPIC-1200 Bank connectivity (Phase 2)

⸻

EPIC-100 — Platform foundations (Tenancy, auth, RBAC, audit)

INV-101 — Multi-tenant data model & isolation

Type: Story
Priority: P0
Components: Backend, DB
User story: As a platform admin, I need strict tenant isolation so each company’s data is separated and secure.
Acceptance criteria
	•	Given two tenants A and B, when a user from A requests invoices, then no invoice from B is ever returned (even with guessed IDs).
	•	Tenant context is enforced at API, DB queries, and storage paths (defense in depth).
	•	All resources are scoped by tenant_id and validated server-side.
Test cases
	•	Attempt IDOR: fetch invoice by ID from another tenant → 403.
	•	Attempt export endpoint with another tenant’s ID → 403.

INV-102 — Authentication & session management (web + mobile)

Type: Story
Priority: P0
Components: Web, Mobile, Backend
Acceptance criteria
	•	Supports email/password + MFA (TOTP or SMS), and secure token refresh.
	•	Session invalidation on password change and admin revoke.
	•	Rate limiting and lockouts for brute force.
Test cases
	•	Invalid credentials rate limit.
	•	Token replay / expired refresh token handling.

INV-103 — Role-based access control (Owner/Admin/User/Accountant)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Roles enforced server-side for all endpoints.
	•	Accountant role is read-only by default (view + export; no mutation).
	•	Owners can invite/revoke accountants.
Test cases
	•	Accountant attempts to edit invoice → 403.
	•	User without permission attempts export → 403.

INV-104 — Audit log (immutable append-only)

Type: Story
Priority: P0
Components: Backend, Data
Acceptance criteria
	•	Every material action logs: actor, tenant, timestamp, action, target, before/after metadata.
	•	Audit entries are append-only; no delete from app.
	•	Exportable to CSV for accountants.
Test cases
	•	Send invoice → audit event exists.
	•	Reject invoice → audit event includes reason.

INV-105 — Admin settings framework (feature flags + env switching)

Type: Story
Priority: P1
Components: Backend
Acceptance criteria
	•	Config supports environments: demo vs prod for integrations.
	•	Feature flags for: AS4 on/off, fiscalization on/off, AI on/off, bank integration on/off.
Test cases
	•	Switch tenant env to demo; discovery uses demo endpoints.

⸻

EPIC-200 — Mobile-first invoicing UX + canonical model

INV-201 — Canonical invoice data model (outbound + inbound)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Invoice supports: parties, OIBs, addresses, dates, due date, currency, totals, lines, taxes, discounts, attachments.
	•	Lines include mandatory kpd_code (6-digit) field (enforced at send readiness).
Test cases
	•	Create invoice without KPD, save draft allowed, send blocked.

INV-202 — Product/service catalog with KPD mapping

Type: Story
Priority: P0
Components: Web, Mobile, Backend
Acceptance criteria
	•	User can create catalog items with default VAT + KPD code.
	•	When adding a line, user can select catalog item and KPD auto-fills.
	•	Line editor still allows override (with validation).
Test cases
	•	Create catalog item with invalid KPD length → validation error.

INV-203 — Invoice numbering scheme configuration

Type: Story
Priority: P1
Components: Web, Backend
Acceptance criteria
	•	Admin can configure numbering scheme (prefix, sequence, per-year reset).
	•	System prevents duplicates within tenant.
Test cases
	•	Concurrent invoice creation does not duplicate numbers.

INV-204 — Mobile-first “Create invoice in <60 seconds” flow

Type: Story
Priority: P0
Components: Mobile
Acceptance criteria
	•	A guided flow: customer → items → totals → due date → send readiness.
	•	Optimized for one-handed use.
Test cases
	•	Usability test: create invoice in under 60 seconds with existing customer + item.

INV-205 — Customer directory (with OIB)

Type: Story
Priority: P0
Components: Web, Mobile, Backend
Acceptance criteria
	•	Store customer name, address, OIB, payment terms, default email (for fallback).
	•	Validate OIB format (basic checksum if implemented).
Test cases
	•	Missing OIB allowed for draft, but blocks domestic eRačun send.

INV-206 — PDF rendering (human-readable view)

Type: Story
Priority: P1
Components: Backend
Acceptance criteria
	•	Generate PDF view from canonical invoice.
	•	PDF is not source-of-truth; always linked to XML/canonical.
Test cases
	•	PDF regeneration yields identical totals; visually matches canonical data.

⸻

EPIC-300 — eRačun XML generation + validation (EN16931)

INV-301 — UBL invoice XML generator (versioned profiles)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Generate UBL Invoice XML from canonical model.
	•	Output is versioned by a “profile config” (Croatia profile version tracked).
	•	Each line includes KPD mapping in the correct field(s) required by the profile.
Test cases
	•	Golden-file tests: canonical invoice → expected XML structure.

INV-302 — XML schema validation pipeline

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Validate generated XML against schemas (UBL + any Croatia constraints you integrate).
	•	Validation errors are returned as structured codes + human messages.
Test cases
	•	Remove required element → validator returns deterministic error list.

INV-303 — Business rule validation (send readiness checklist)

Type: Story
Priority: P0
Components: Backend, Mobile, Web
Acceptance criteria
	•	“Ready to send” requires: customer OIB (domestic), due date, KPD on each line, totals consistent, VAT breakdown valid.
	•	UI shows actionable fix suggestions.
Test cases
	•	Missing due date → send blocked, UI highlights field.

INV-304 — Canonical ↔ XML round-trip parsing (inbound)

Type: Story
Priority: P1
Components: Backend
Acceptance criteria
	•	Parse inbound UBL invoice into canonical view model (preserving original XML).
	•	Differences are tracked (original vs rendered view).
Test cases
	•	Inbound invoice parses and displays totals correctly.

⸻

EPIC-400 — Participant discovery + metadata (AMS resolver + MPS)

INV-401 — AMS resolver library (DNS NAPTR query algorithm)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Given recipient identifier (OIB), constructs the AMS DNS query name per official algorithm.
	•	Supports demo and prod environments.
	•	Implements caching with TTL and negative caching.
Test cases
	•	Unit test: known sample input → expected query name format.
	•	Integration test: query demo AMS returns MPS URL for a test participant.

INV-402 — MPS client (recipient endpoint lookup)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Given MPS URL, fetch recipient metadata and extract recipient access point endpoint.
	•	Handles timeouts, retries, circuit breaking.
Test cases
	•	MPS unavailable → graceful “cannot send as eRačun” with retry advice.

INV-403 — “Can I send as eRačun?” API & UI

Type: Story
Priority: P0
Components: Backend, Mobile, Web
Acceptance criteria
	•	API returns: deliverable=true/false, reason codes, and next steps.
	•	UI shows: “Send as eRačun” vs “Fallback needed”.
Test cases
	•	Recipient missing in AMS → UI offers fallback path.

INV-404 — MPS server (metadata publishing) — only if you operate as intermediary

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Provide REST endpoints serving your participants’ metadata.
	•	Support metadata updates and publishing to AMS (as per registration model).
Test cases
	•	Publish participant → discoverable via AMS.

⸻

EPIC-500 — AS4 Access Point gateway (send/receive + receipts)

INV-501 — Select AS4 gateway implementation approach

Type: Task
Priority: P0
Components: Architecture
Description: Choose and document approach (e.g., Domibus-based vs custom).
Acceptance criteria
	•	Decision record includes: compliance, operational burden, scaling, cost, supportability.
	•	Security review for chosen gateway.

INV-502 — AS4 outbound send (with trackingIdentifier)

Type: Story
Priority: P0
Components: Backend, AS4 Gateway
Acceptance criteria
	•	Send eRačun payload to recipient access point endpoint via AS4 profile.
	•	Generate/store trackingIdentifier and correlate across systems.
	•	Store receipts and statuses.
Test cases
	•	Successful send → delivery receipt stored and status = DELIVERED.

INV-503 — AS4 inbound receive → persist → create inbox item

Type: Story
Priority: P0
Components: Backend, AS4 Gateway
Acceptance criteria
	•	Inbound message validated and persisted (raw + extracted XML).
	•	Creates an inbound invoice record and notifies UI.
Test cases
	•	Inbound message arrives → invoice visible in inbox in <60 seconds.

INV-504 — AS4 failure handling & retry policy

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Retries with exponential backoff for transient failures.
	•	Idempotency by trackingIdentifier (no duplicate sends).
	•	User-visible status with recommended actions.
Test cases
	•	Recipient endpoint timeout → retries occur; status shows “Retrying”.

⸻

EPIC-600 — Inbound inbox + accept/reject + responses

INV-601 — Inbox UI (mobile + web) with filters

Type: Story
Priority: P1
Components: Mobile, Web
Acceptance criteria
	•	Filter: New, Due soon, Accepted, Rejected, Overdue.
	•	Search by supplier name/OIB, amount, invoice number.
Test cases
	•	Filter “Due soon” shows invoices due within configured window.

INV-602 — Accept inbound invoice

Type: Story
Priority: P1
Components: Mobile, Web, Backend
Acceptance criteria
	•	Accept action requires permission; records timestamp and actor.
	•	Accept does not delete or alter original XML.
Test cases
	•	Accountant cannot accept (unless explicitly allowed by settings).

INV-603 — Reject inbound invoice (reason required)

Type: Story
Priority: P0
Components: Mobile, Web, Backend
Acceptance criteria
	•	Reject requires structured reason code + optional free text.
	•	Triggers outbound response message (ApplicationResponse) and queues monthly rejection report entry.
Test cases
	•	Reject without reason → blocked.

INV-604 — Store rejection evidence and link to original invoice

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Rejection event links to: original invoice, response message, time, actor, reason.
Test cases
	•	Export includes rejection payload and reason.

⸻

EPIC-700 — Fiscalization connector (issuer + recipient)

INV-701 — Certificate management for fiscalization signing

Type: Story
Priority: P0
Components: Backend, Security
Acceptance criteria
	•	Certificates stored in secure vault/HSM (no plaintext keys in DB).
	•	Certificate metadata includes expiration monitoring and alerting.
	•	Support rotation without downtime.
Test cases
	•	Expired certificate → fiscalization blocked with clear error + admin alert.

INV-702 — Fiscalization dataset extraction (issuer)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Extract required fiscalization dataset from invoice at send/issue time.
	•	Deterministic mapping from canonical invoice values to fiscalization request fields.
Test cases
	•	Invoice with VAT breakdown maps to expected dataset totals.

INV-703 — Submit issuer fiscalization request + persist response

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Submit request to fiscalization WS, signed correctly.
	•	Persist request/response and link to invoice.
	•	Update invoice fiscalization status.
Test cases
	•	WS returns error → status = REJECTED + retry logic as configured.

INV-704 — Recipient fiscalization scheduler (5 working day SLA)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Every inbound invoice creates a timer/job.
	•	System attempts fiscalization promptly and retries to meet SLA.
	•	Escalation if SLA risk (alerts + dashboard).
Test cases
	•	Inbound invoice received → fiscalization submitted automatically within configured window.

INV-705 — Fiscalization dashboard (owner + accountant)

Type: Story
Priority: P1
Components: Web, Backend
Acceptance criteria
	•	Shows counts by status: pending/submitted/accepted/rejected.
	•	Shows SLA risk items.
Test cases
	•	Filter “Rejected” shows detailed error payload.

⸻

EPIC-800 — eIzvještavanje + monthly reporting scheduler

INV-801 — Fallback flow when recipient not in AMS

Type: Story
Priority: P0
Components: Mobile, Web, Backend
Acceptance criteria
	•	If AMS discovery fails, user can:
	•	issue a fallback invoice (e.g., PDF/email) AND
	•	system queues required eIzvještavanje submission.
	•	UI explains “why eRačun not possible” and what will happen next.
Test cases
	•	Recipient missing → fallback option shown; eIzvještavanje job created.

INV-802 — Monthly rejection report generator (deadline 20th)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Aggregates rejections from prior month.
	•	Generates a draft report, approval workflow, and submits by schedule.
	•	Stores immutable evidence of submission.
Test cases
	•	Reject invoice in January → appears in February report draft.

INV-803 — Monthly payment report generator (deadline 20th)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Records “paid” events (manual now; automated in Phase 2).
	•	Generates monthly payments report and submits by schedule.
Test cases
	•	Mark invoice paid → included in next monthly payment report.

INV-804 — Report submission evidence & auditability

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Store request/response payloads and timestamps.
	•	Export includes the report payloads.
Test cases
	•	Export month pack includes report payload files + hashes.

⸻

EPIC-900 — Archiving, retention, accountant exports

INV-901 — Immutable artifact storage (XML, receipts, fiscalization)

Type: Story
Priority: P0
Components: Backend, Storage
Acceptance criteria
	•	Store originals for: invoice XML, AS4 receipts, fiscalization req/res, reports.
	•	Hash each artifact; store hash in DB.
	•	Prevent in-place overwrites (write-once pathing).
Test cases
	•	Attempt overwrite → rejected by storage policy.

INV-902 — Accountant Pack export (ZIP + manifest)

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Export structure matches Appendix C from the spec:
	•	outbound/inbound invoices (xml/pdf), attachments, receipts, fiscalization evidence, reports, audit log, manifest.
	•	Manifest includes file hashes and counts.
Test cases
	•	Export for a month is deterministic; re-run yields same manifest hashes.

INV-903 — Accountant portal: multi-tenant view & exports

Type: Story
Priority: P1
Components: Web, Backend
Acceptance criteria
	•	Accountant sees list of authorized tenants.
	•	Can export for any tenant/month permitted.
	•	All downloads logged in audit.
Test cases
	•	Accountant can’t see uninvited tenant.

⸻

EPIC-1000 — Security, privacy, EU-only data, certification readiness

INV-1001 — Data residency enforcement (EU-only)

Type: Story
Priority: P0
Components: Infrastructure, Security
Acceptance criteria
	•	All production data stored and processed in EU region(s) only, including backups and logs.
	•	Block or alert if any service tries to send invoice content outside EU.
Test cases
	•	Integration test: attempt to route data to non-EU endpoint → blocked/alerted.

INV-1002 — ISO27001 control mapping + evidence collection

Type: Task
Priority: P0
Components: Security, Ops
Acceptance criteria
	•	Control matrix mapping product/ops controls to ISO27001 clauses.
	•	Evidence repository set up (policies, access logs, change management).
Test cases
	•	Quarterly access review process documented and executed.

INV-1003 — GDPR Article 32 measures documentation pack

Type: Task
Priority: P0
Components: Security, Legal
Acceptance criteria
	•	Document: encryption, access control, resilience, recovery, testing/assessment.
	•	Incident response plan and breach notification procedure drafted.

INV-1004 — Conformance portal access setup and runbook

Type: Task
Priority: P0
Components: Ops
Acceptance criteria
	•	Identify portal administrator(s) and tester(s).
	•	Runbook: how to execute optional tests, capture results, move to final tests.
	•	Credential handling and approvals documented.

INV-1005 — Conformance testing: optional tests (demo environment)

Type: Story
Priority: P0
Components: Backend, AS4, MPS, Tax
Acceptance criteria
	•	All required optional tests pass in demo configuration.
	•	Issues triaged and fixed; regression suite established.

INV-1006 — Conformance testing: final tests + “release gate”

Type: Story
Priority: P0
Components: All
Acceptance criteria
	•	Final tests pass; artifacts and evidence stored.
	•	Go-live checklist completed (monitoring, alerting, incident response).

INV-1007 — Certificate expiry monitoring (platform-wide)

Type: Story
Priority: P1
Components: Backend, Ops
Acceptance criteria
	•	Alerts at 60/30/14/7 days before expiry for all relevant certificates.
	•	Admin UI shows expiry dates and rotation procedure.

⸻

EPIC-1100 — AI assist (Phase 1 optional, compliance-safe)

INV-1101 — AI invoice line drafting (human-confirmed)

Type: Story
Priority: P2
Components: Mobile, Web, Backend
Acceptance criteria
	•	User enters a sentence; AI proposes structured lines (qty/unit/price/desc).
	•	User must confirm before saving.
	•	No automatic sending or fiscalization actions.
Test cases
	•	AI suggestion can be edited; saving records user confirmation.

INV-1102 — AI KPD suggestion (human-confirmed)

Type: Story
Priority: P2
Components: Mobile, Web, Backend
Acceptance criteria
	•	AI proposes KPD code(s) for a line item with confidence scores.
	•	User must pick; selected mapping can be saved to catalog.
Test cases
	•	Invalid KPD suggestion is rejected by validation.

INV-1103 — “Explain validation errors” assistant

Type: Story
Priority: P1
Components: Web, Mobile, Backend
Acceptance criteria
	•	Converts validator errors into plain language + links user to exact fields.
	•	Works offline/without AI (fallback explanation templates).
Test cases
	•	Missing due date → assistant points to due date field.

INV-1104 — AI data minimization & EU-processing enforcement

Type: Story
Priority: P0
Components: Security, Backend
Acceptance criteria
	•	AI requests contain only necessary fields.
	•	AI inference runs in EU environment (or self-hosted).
	•	Full invoice XML is never sent to AI unless explicitly enabled and logged.

⸻

EPIC-1200 — Bank connectivity (Phase 2)

INV-1201 — Bank integration architecture & vendor selection

Type: Task
Priority: P2
Components: Product, Architecture
Acceptance criteria
	•	Decision record: aggregator vs direct bank APIs.
	•	Data flows mapped; privacy impact assessed.

INV-1202 — Statement ingestion + normalization

Type: Story
Priority: P2
Components: Backend
Acceptance criteria
	•	Ingest statements for selected accounts.
	•	Normalize transactions into internal model (date, amount, reference, counterparty).
Test cases
	•	Duplicate statement ingestion dedupes reliably.

INV-1203 — Payment matching engine

Type: Story
Priority: P2
Components: Backend
Acceptance criteria
	•	Match transactions to invoices by reference/virtual account, amount, date.
	•	Provide confidence score and manual override.
Test cases
	•	Partial payments handled (multiple transactions to one invoice).

INV-1204 — Generate monthly payment report drafts from bank matches

Type: Story
Priority: P1
Components: Backend, Web
Acceptance criteria
	•	Payment report draft pre-filled from reconciled invoices.
	•	Owner/accountant approves before submission.

⸻

Cross-cutting technical stories (recommended “must-haves”)

INV-050 — Job queue & retries framework

Type: Story
Priority: P0
Components: Backend
Acceptance criteria
	•	Central job queue supports: retries, backoff, dead-letter queue, idempotency keys.
	•	All integrations (AS4, fiscalization, reporting) use it.
Test cases
	•	Simulated outage → jobs retry and eventually succeed; no duplicates.

INV-051 — Observability baseline (logs/metrics/tracing)

Type: Story
Priority: P0
Components: Backend, Ops
Acceptance criteria
	•	Correlate logs across systems using trackingIdentifier and internal request IDs.
	•	Dashboards: send success rate, inbound rate, fiscalization success rate, SLA risk, report submission success.
Test cases
	•	Send flow emits trace spanning: validation → discovery → AS4 → receipt.

INV-052 — Backups, restore, and disaster recovery test

Type: Story
Priority: P0
Components: Ops
Acceptance criteria
	•	Automated backups; restore procedure tested quarterly.
	•	RPO/RTO targets defined and met in test.
Test cases
	•	Restore a tenant’s month of invoices and exports in staging environment.

⸻

Dependencies map (quick)
	•	AS4 (EPIC-500) depends on Discovery/MPS (EPIC-400) and XML generation (EPIC-300).
	•	Fiscalization (EPIC-700) depends on Canonical model (EPIC-200) + Certificates (EPIC-1000/INV-701).
	•	eIzvještavanje (EPIC-800) depends on Fiscalization connector foundations + job queue.
	•	Certification readiness (EPIC-1000) depends on everything integration-critical and operational runbooks.

⸻

Open “must-verify” items (turn into Jira tasks if you want)

These are not questions to you; they’re internal validation tasks to prevent compliance surprises:
	•	Confirm the exact Croatia profile requirements for EN16931 implementation details (CustomizationID/ProfileID and any mandatory national extensions).
	•	Confirm which invoice formats must be supported (UBL only vs UBL + CII) for your target segments.
	•	Confirm the exact fiscalization WS behavior for recipient fiscalization and whether additional message types/acknowledgements are required.
	•	Confirm whether you must support additional document types (credit notes, cancellations, attachments metadata rules).

⸻

