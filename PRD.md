Croatia e‑Račun + Fiskalizacija 2.0

Information Intermediary Certification Guide + Product & Engineering Specification (Markdown)

Version: 1.0
Date: 2026-01-20
Audience: Product, Engineering, Security/Compliance, Operations
Goal: Build a Dropbox‑simple, mobile‑first invoicing app (web + mobile) for small businesses and solo entrepreneurs in Croatia, capable of creating, sending, receiving, fiscalizing, reporting, and archiving e‑Invoices (e‑Račun) and integrating with the Croatian Fiscalization 2.0 ecosystem; and to become a certified information intermediary (“informacijski posrednik”) / access point provider where applicable.

Note: This is implementation guidance based on Croatian laws and official technical documentation. Confirm final interpretations and edge cases with legal/accounting counsel and the official conformance portal process.

⸻

Table of contents
	•	1. What Croatia is implementing￼
	•	2. Roles and network concepts￼
	•	3. Compliance obligations your product must support￼
	•	4. Becoming an information intermediary (Fiscalization 2.0)￼
	•	5. B2G e‑Račun (public procurement) intermediary track￼
	•	6. Product scope and UX requirements￼
	•	7. System architecture blueprint￼
	•	8. Detailed functional specification￼
	•	9. Protocol & integration specification￼
	•	10. Data model and state machines￼
	•	11. Security, privacy, audit, retention￼
	•	12. Conformance testing plan￼
	•	13. AI features that won’t break compliance￼
	•	14. Phase 2: bank connectivity￼
	•	Appendix A: Glossary￼
	•	Appendix B: Delivery & tax pipeline checklists￼
	•	Appendix C: Accountant pack export format￼

⸻

1. What Croatia is implementing

1.1 e‑Račun (structured e‑Invoice) in Croatia

Croatian e‑Invoicing rules align with EU requirements around structured e‑invoices (not “PDFs emailed around”), and in public procurement Croatia is tied to EU e‑invoice standardization via EN 16931.

For Fiscalization 2.0 (domestic transactions), Croatia’s fiscalization law requires that every e‑invoice must meet the EU standard (EN 16931), and it is exchanged through the access‑point network, with identity proven via certificates and mandatory OIB in signing context.

1.2 Fiskalizacija 2.0 (domestic e‑Račun + fiscalization + reporting)

Croatia’s new fiscalization regime introduces:
	•	mandatory structured e‑invoicing for domestic transactions (phased)
	•	exchange via pristupne točke (access points)
	•	fiscalization obligations on issuer and recipient for each invoice
	•	monthly reporting obligations for rejections and payments
	•	public publication of invoice receiving identifiers via AMS (directory/discovery)

Phasing (from Porezna guidance):
	•	From 1 Jan 2026: mandatory issuing + receiving for VAT taxpayers; mandatory receiving for non‑VAT taxpayers.
	•	From 1 Jan 2027: those who only received in 2026 begin issuing too.

Porezna explicitly states: eRačun is not a PDF and is not sent by email.

⸻

2. Roles and network concepts

2.1 Legal roles (Fiscalization law)
	•	Informacijski posrednik (information intermediary): entity (with OIB) providing issuing/receiving eRačun and supporting docs to others and fiscalization; can also provide e‑reporting and/or metadata services (MPS).
	•	Pristupna točka (Access Point, PT): taxpayer or intermediary meeting technical conditions for eRačun exchange and/or fiscalization and/or eIzvještavanje and/or MPS.

2.2 Network model: “four‑corner” + AS4

Croatia uses a decentralised four‑corner model where each participant connects through an access point/intermediary and access points exchange messages.

Croatia’s exchange profile is an AS4 profile (eRačun‑AS4) based on CEF eDelivery AS4 Profile v1.15 with Croatian constraints.

Message attributes include originalSender, finalRecipient, and a trackingIdentifier for end‑to‑end tracking.

2.3 Discovery and routing: AMS + MPS

To send an eRačun you must discover where to send it:
	•	AMS: directory accessed via DNS queries
	•	MPS: REST metadata service used to locate the recipient’s access point endpoint and to publish participant registrations into AMS

Official AMS spec provides a strict query algorithm and identifier format:
	•	OIB uses ISO6523 code 9934 in the identifier
	•	Example: iso6523-actorid-upis::9934:<OIB>
	•	DNS query name is derived via SHA‑256 → Base32 → strip ‘=’, then append .<scheme>.{demo|prod}.ams.porezna-uprava.hr

2.4 High‑level sending flow (issuer side)

From the official descriptions (simplified):
	1.	Issuer produces eRačun → gives it to its PT/intermediary
	2.	Issuer PT queries AMS via DNS
	3.	AMS returns MPS URL
	4.	Issuer PT queries recipient MPS via REST for recipient PT endpoint
	5.	Issuer PT sends eRačun via AS4 over HTTPS to recipient PT

⸻

3. Compliance obligations your product must support

This section is “must‑have” functionality (not optional) to keep users compliant.

3.1 Authenticity, integrity, readability, retention

eRačun is treated as a credible document; your system must preserve authenticity, integrity and readability over retention.

Retention rule referenced in the law guidance: store issued/received eRačuni 6 years after the end of the year of issuance (under conditions described in the fiscalization context).

3.2 Mandatory KPD code per invoice line

Each invoice line for goods/services must have a 6‑digit KPD code.
Product implication: line items cannot be “free text only” once the user is in the mandatory regime.

3.3 Fiscalization obligations (issuer + recipient)
	•	Issuer fiscalizes each issued eRačun at issue time (self‑billing has special timing).
	•	Recipient fiscalizes each received eRačun within 5 working days of receipt.
	•	Fiscalization data set is prescribed (multiple categories including due dates, tax bases, KPD, account info, etc.).

3.4 Publishing “receiving address” and changes (AMS)

Participants must publish identifier info into the directory (AMS) before they can receive; changes must be updated.
When a recipient uses an intermediary, publication is confirmed through FiskAplikacija and then becomes public.

3.5 Fallback when recipient isn’t in AMS

If the recipient’s identifier is not available (cannot send eRačun), the issuer can issue a paper invoice and must submit data via eIzvještavanje.

3.6 Monthly reporting
	•	Rejections: by 20th of next month, with reason; affects VAT deduction stance.
	•	Payments: issuer reports paid invoices by 20th of next month (amount, method, date).

3.7 Liability and fines awareness

Intermediary is responsible for correctness of the software solution they provide; taxpayers remain responsible for correct issuing/receiving/fiscalization/reporting.

⸻

4. Becoming an information intermediary (Fiscalization 2.0)

This is the step‑by‑step certification track for being listed as an information intermediary and operating as an access point provider.

4.1 Decide your scope (what you provide)

Porezna expects a statement of whether you provide:
	•	eRačun exchange
	•	eFiskalizacija + eIzvještavanje messaging
	•	MPS service/registration

Action: Pick a scope for Phase 1. Recommended: full scope (Exchange + Fiscalization + Reporting + MPS) to provide “one app does it all,” but it increases build and compliance burden.

4.2 Organizational prerequisites (gating items)

You need to prepare documentation for conformance onboarding:
	•	GDPR Article 32 security measures documentation
	•	valid ISO/IEC 27001 certificate
	•	statement committing to manage information systems from within the EU (no processing outside EU)
	•	scope statement

Porezna provides templates for these statements.

4.3 Build the technical capabilities needed for conformance

At minimum (practically, for success), build:
	1.	AS4 Access Point (eRačun exchange)
	•	Implement Croatia eRačun‑AS4 profile (CEF AS4 v1.15 + Croatian constraints).
	•	Support originalSender, finalRecipient, trackingIdentifier.
	2.	AMS Resolver (DNS discovery)
	•	Implement official AMS algorithm (SHA‑256 → Base32; OIB identifier code 9934; demo/prod domains).
	3.	MPS Service (REST metadata + publishing)
	•	Provide metadata endpoints (recipient discovery) and publish participants to AMS.
	•	Include OIB‑related extension elements (ParticipantOIB/AccessPointOIB) for registration flow.
	4.	Fiscalization + eIzvještavanje Connector
	•	Implement the fiscalization web service client and signing requirements as per the fiscalization technical spec.
	•	Implement reporting for: unable‑to‑issue cases, rejections, payments.
	5.	Archiving + audit trails
	•	Preserve originals and prove integrity over retention.

4.4 Use the official conformance testing portal
	•	Testing is performed via Portal za testiranje sukladnosti, accessed via ePorezna or NIAS + eOvlaštenja.
	•	Portal supports iterative tests and final tests; passing final tests allows AMS publication and moving to confirmation.
	•	Assign a portal administrator role to manage documentation and testers.

4.5 Pass final tests → obtain confirmation → get listed

After:
	•	required documentation submitted, and
	•	final conformance tests passed (final report / “završno izvješće”),

Porezna issues a confirmation of conformity and publishes you on the public list of information intermediaries (name, OIB, scope).

4.6 Ongoing obligations
	•	When ISO 27001 certificate expires, submit renewed certificate within 60 days or be removed from the list.

4.7 Special case: “access point for yourself only”

If you operate a PT only for your own company (not providing services to others), you can test without intermediary documentation and you won’t be listed as an intermediary.

⸻

5. B2G e‑Račun (public procurement) intermediary track

B2G in Croatia is governed by the e‑Invoicing in public procurement law, where:
	•	FINA is the central information intermediary for B2G, and other intermediaries connect to the central platform.

FINA’s “become an intermediary” process (practical steps):
	•	implement integration per FINA’s technical specification
	•	test
	•	register and upload documentation (signed with qualified certificate / advanced signature) through their system (OSPD)

Recommendation: Treat B2G as a parallel track. Fiscalization 2.0 B2B is your product’s main engine; add B2G when your AS4/EN16931 foundation is stable.

⸻

6. Product scope and UX requirements

6.1 Core product promise (Dropbox‑like simplicity)
	•	Inbox / Outbox mental model for invoices (“files”)
	•	Mobile‑first creation and review
	•	Web app for power‑users and accountants
	•	Accountant can connect and download/export everything needed
	•	“Compliance autopilot”: users shouldn’t learn AS4/AMS/MPS/fiscalization mechanics

6.2 Supported user roles
	•	Owner/Admin: manage company settings, users, certificates, integrations
	•	Member/User: create/send invoices, handle inbox actions
	•	Accountant: read‑only + export + compliance reporting visibility
	•	(Optional) External approver: approve/reject inbound invoices

6.3 Key user journeys

A) Onboarding (business)
	1.	Enter company profile (name, address, OIB, VAT status)
	2.	Configure invoice numbering scheme
	3.	Bank account / virtual account settings
	4.	KPD setup: create product/service catalog with KPD mapping (must be per line)
	5.	eRačun connectivity setup (choose your access point service)
	6.	Invite accountant (role + scope)

B) Create & send invoice
	1.	Create invoice (mobile)
	2.	Add buyer (must capture OIB and address; optional participant ID type)
	3.	Add line items (with KPD, VAT, qty, price)
	4.	Show “Send readiness” checklist (validator + business rules)
	5.	Send:
	•	If recipient discoverable in AMS → send as eRačun
	•	If not discoverable → provide compliant fallback workflow + eIzvještavanje scheduling

C) Receive invoices (Inbox)
	•	Show inbound invoice as a “file card” with:
	•	status (new / accepted / rejected)
	•	due date, amount, counterparty
	•	“View XML” / “Download PDF”
	•	Actions:
	•	Accept
	•	Reject (requires reason and triggers message + monthly report)

D) Accountant workflow
	•	Multi‑tenant view (accountant can access several clients)
	•	“Accountant pack” export (monthly/quarterly) including:
	•	inbound/outbound XML + attachments
	•	fiscalization statuses and IDs
	•	rejection reasons list (VAT implications)
	•	payment report list
	•	audit log entries

⸻

7. System architecture blueprint

7.1 High‑level components
	1.	Mobile apps (iOS/Android)
	2.	Web app (responsive)
	3.	Core API (tenant, user, invoice, customer, catalog, exports)
	4.	Document Service (canonical invoice ↔ UBL/CII generation)
	5.	Validator Service (schema + business rules; versioned)
	6.	AS4 Gateway (Access Point) (send/receive eRačun‑AS4)
	7.	AMS Resolver (DNS discovery algorithm)
	8.	MPS Service (metadata + publishing participants)
	9.	Fiscalization & eIzvještavanje Connector (WS client + signing)
	10.	Archive Store (immutable object storage + integrity)
	11.	Event bus / job queue (retries, monthly schedulers)
	12.	Observability (logs, metrics, tracing; track trackingIdentifier)

7.2 Core pipelines (must be decoupled)

Pipeline 1 — Delivery (exchange)
	•	Generate eRačun XML → discover recipient → send AS4 → receive receipts/errors → persist full message and business document

Pipeline 2 — Tax (fiscalization + reporting)
	•	Extract fiscalization dataset → send fiscalization → store response
	•	For recipient: fiscalize within 5 working days of receipt
	•	Schedule monthly eIzvještavanje for rejections/payments (20th)

Why decouple? Exchange and fiscalization have different timing rules and retry semantics. Fiscalization must succeed even if delivery retries, and vice‑versa.

7.3 Reference sequence diagrams (mermaid)

A) Outbound eRačun delivery

sequenceDiagram
  participant U as User/App
  participant API as Core API
  participant DOC as Document Service
  participant VAL as Validator
  participant AMS as AMS (DNS)
  participant MPS as Recipient MPS (REST)
  participant AS4 as AS4 Gateway
  participant RAS4 as Recipient AS4

  U->>API: Create invoice (draft)
  API->>DOC: Generate eRačun XML (EN16931)
  DOC-->>API: XML
  API->>VAL: Validate (schema + business rules)
  VAL-->>API: OK / errors
  API->>AMS: Resolve recipient (DNS NAPTR per spec)
  AMS-->>API: MPS URL
  API->>MPS: Lookup recipient access point endpoint
  MPS-->>API: Recipient AS4 endpoint
  API->>AS4: Send AS4 message (trackingIdentifier)
  AS4->>RAS4: AS4 over HTTPS
  RAS4-->>AS4: Receipt / error
  AS4-->>API: Delivery status + receipts
  API-->>U: Sent status

B) Fiscalization workflow (issuer + recipient)

sequenceDiagram
  participant API as Core API
  participant TAX as Tax Pipeline
  participant PU as Porezna WS
  participant AS4 as AS4 Gateway

  API->>TAX: Extract fiscalization dataset from eRačun
  TAX->>PU: Submit fiscalization (signed)
  PU-->>TAX: Response (OK/ERR)
  TAX-->>API: Fiscalization status stored

  AS4->>API: Inbound eRačun received
  API->>TAX: Recipient fiscalization (within 5 working days)
  TAX->>PU: Submit recipient fiscalization (signed)
  PU-->>TAX: Response


⸻

8. Detailed functional specification

8.1 Epic breakdown (engineering backlog)

Epic E1 — Tenancy, users, roles, accountant access
Deliverables
	•	Multi‑tenant model (one tenant = one OIB/company)
	•	RBAC: Owner/Admin/User/Accountant
	•	Invite flow + SSO optional
	•	Audit log for all actions

Acceptance criteria
	•	Accountant can access multiple client tenants
	•	Accountant cannot modify invoices (read‑only by default)
	•	Every invoice export is logged (who/when/what)

⸻

Epic E2 — Canonical invoice model + UI (mobile first)
Canonical fields (minimum)
	•	Supplier: name, address, OIB, VAT status
	•	Customer: name, address, OIB (mandatory for domestic)
	•	Invoice header: number, issue date, due date, currency, payment reference
	•	Lines: description, qty, unit, unit price, VAT, discounts, KPD code (6 digits)
	•	Totals: net, VAT, gross (deterministic calculation + rounding)
	•	Attachments: optional (e.g., delivery note)
	•	Status fields (see state machine in §10)

Acceptance criteria
	•	User can create and send an invoice in < 60 seconds on mobile
	•	App blocks eRačun send if any line lacks KPD
	•	App shows due date prominently (used in fiscalization dataset)

⸻

Epic E3 — eRačun generation (EN16931 structured output)
Deliverables
	•	Generate UBL (and/or CII if required by profile) for EN16931 compliance
	•	Maintain a versioned “profile config” layer for Croatia constraints
	•	Render human PDF for readability (PDF is a view; XML is truth)

Acceptance criteria
	•	XML validates with your validator and official validation ruleset(s)
	•	Export includes both invoice.xml and invoice.pdf

⸻

Epic E4 — Recipient discovery (AMS) + routing
Deliverables
	•	AMS Resolver implementing spec algorithm:
	•	actor ID format using ISO6523 code 9934 for OIB
	•	DNS NAPTR query derivation (sha256/base32)
	•	caching + TTL handling
	•	MPS REST client for recipient endpoint lookup

Acceptance criteria
	•	Given OIB, resolver produces correct DNS name per spec and returns MPS URL if registered
	•	On failure, app offers compliant fallback workflow (see E8)

⸻

Epic E5 — AS4 access point (send/receive) implementation
Deliverables
	•	AS4 gateway that implements Croatia eRačun‑AS4 (CEF profile + constraints)
	•	Support message properties:
	•	originalSender, finalRecipient, trackingIdentifier
	•	Persist:
	•	raw AS4 message
	•	extracted business payload (XML)
	•	receipts + errors
	•	Retry policy:
	•	exponential backoff
	•	idempotency by tracking ID

Acceptance criteria
	•	Send success produces a persistent delivery receipt record
	•	Send failure is observable, retryable, and visible to user with human explanation

⸻

Epic E6 — Inbound inbox, acceptance & rejection
Deliverables
	•	Inbound invoice parsing & display
	•	Reject action requires reason (structured enum + free text)
	•	Generate and send UBL ApplicationResponse / rejection message per Croatian guidelines
	•	Store rejections for monthly reporting by 20th

Acceptance criteria
	•	Rejection triggers outgoing response message + reporting queue entry
	•	Accountant export shows rejected invoices + reason

⸻

Epic E7 — Fiscalization integration (issuer + recipient)
Deliverables
	•	Extract fiscalization dataset from invoice (for issuer and recipient)
	•	Implement fiscalization web service client with required signing rules (XAdES etc.)
	•	Persist fiscalization responses and show status in UI

Acceptance criteria
	•	Issuer fiscalization occurs at sending time (or configured “issue time”)
	•	Recipient fiscalization scheduler ensures completion within 5 working days
	•	Any failed fiscalization has retry + escalation and a dashboard indicator

⸻

Epic E8 — eIzvještavanje (fallback + monthly reports)
Deliverables
	•	“Unable to issue eRačun” report submission when recipient not in AMS
	•	Monthly rejection report generator (deadline 20th)
	•	Monthly payment report generator (deadline 20th)
	•	Calendar‑safe scheduler (time zones, holidays consideration if required by rule interpretation)

Acceptance criteria
	•	System produces a draft monthly report for owner/accountant review
	•	Reports are sent and recorded with immutable evidence

⸻

Epic E9 — Archiving, retention, audit, exports
Deliverables
	•	Immutable storage of:
	•	invoice XML, receipts, fiscalization messages/responses, attachments
	•	Retention: keep for legally required period
	•	“Accountant pack” export format (§Appendix C)

Acceptance criteria
	•	Export reproducible (same content if generated again)
	•	Tamper evidence (hashing + signed manifests)

⸻

Epic E10 — Certification & operations readiness (parallel)
Deliverables
	•	ISO 27001 programme/certificate and operational ISMS
	•	GDPR Article 32 documentation
	•	EU-only data processing statement + technical enforcement
	•	Conformance portal setup and test execution

Acceptance criteria
	•	All required documents ready to upload
	•	Final tests passed and final report obtained

⸻

9. Protocol & integration specification

This section is intentionally explicit about “what to implement” while avoiding inventing constants not present in cited official docs. Your engineers should treat official specs as the single source of truth for exact endpoints/URNs.

9.1 Identifiers
	•	Participant identifiers use ISO6523 schemes; OIB uses code 9934 (as per AMS spec).
	•	Standard identifier string pattern in AMS context:
iso6523-actorid-upis::9934:<OIB>

9.2 AMS resolver implementation details

Inputs
	•	recipient OIB
	•	environment: demo or prod

Algorithm (must match spec)
	•	Build identifier per scheme (e.g., OIB = 9934)
	•	Compute SHA‑256 of identifier string, Base32 encode, remove =
	•	Query DNS NAPTR at:
.<scheme>.{demo|prod}.ams.porezna-uprava.hr with the computed prefix per spec

Outputs
	•	MPS URL

Engineering notes
	•	Cache positive results with TTL; cache negative results briefly to avoid DNS storms
	•	Expose “Can send eRačun?” as a fast API that wraps this resolution

9.3 MPS service requirements

Your MPS must:
	•	return service metadata that points to the access point endpoint
	•	support participant publishing/updating to AMS
	•	include the OIB fields in metadata extension (ParticipantOIB/AccessPointOIB) for registration flows

9.4 AS4 gateway requirements

Profile
	•	Implement Croatia eRačun‑AS4 with CEF eDelivery AS4 Profile v1.15 baseline and Croatian constraints.

Required semantics
	•	four-corner routing attributes: originalSender, finalRecipient
	•	trackingIdentifier for end-to-end tracking and audit

Operational requirements
	•	idempotency by trackingIdentifier
	•	reliable delivery receipts persisted and visible in UI and exports

9.5 Fiscalization web service requirements

Fiscalization technical spec emphasizes:
	•	TLS constraints and cryptographic signing rules
	•	request signing using an application certificate and XAdES-BES, with OIB encoded in certificate subject DN, and certificate issued by a trusted issuer (per trust list logic).

Engineering deliverables
	•	Certificate store (prefer HSM/KMS backed)
	•	Signing service (centralised, audited)
	•	Queue/retry with strict “exactly once” semantics (or dedupe keys)

9.6 eIzvještavanje requirements

Implement the ability to send:
	•	report when eRačun could not be issued due to missing recipient identifier in AMS
	•	monthly rejection report (deadline 20th)
	•	monthly payments report (deadline 20th)

⸻

10. Data model and state machines

10.1 Core entities (minimum)

Tenant (Company)
	•	tenant_id
	•	oib
	•	vat_status
	•	address
	•	bank_accounts[]
	•	invoice_numbering_config
	•	kpd_catalog[]
	•	access_point_config (your AP vs external AP)
	•	certificates[] (metadata only; secrets in vault/HSM)

User
	•	user_id, email, name
	•	roles[] per tenant
	•	last_login_at

Invoice (canonical)
	•	invoice_id
	•	tenant_id
	•	direction = OUTBOUND|INBOUND
	•	status_delivery (see below)
	•	status_fiscalization_issuer
	•	status_fiscalization_recipient (for inbound)
	•	status_reporting (monthly reports)
	•	Parties (supplier/customer) with OIB
	•	Lines[] with KPD
	•	Totals
	•	tracking_identifier
	•	Links to artifacts (xml, pdf, attachments)
	•	Audit fields

Message (technical)
	•	message_id
	•	invoice_id
	•	type = AS4_OUT|AS4_IN|FISCALIZATION_REQ|FISCALIZATION_RES|EIZVJESTAVANJE_REQ|...
	•	payload_location
	•	hash
	•	created_at
	•	external_ids (receipt IDs, fiscalization response ids, etc.)

10.2 Invoice delivery state machine (suggested)

DRAFT
  -> READY_TO_SEND (passes validation)
  -> SENDING (AS4 queued)
  -> SENT (AS4 handed to gateway)
  -> DELIVERED (receipt OK)
  -> FAILED (permanent failure)

INBOUND:
RECEIVED
  -> REVIEWED
  -> ACCEPTED
  -> REJECTED (with reason)

10.3 Fiscalization state machine (suggested)

PENDING -> SUBMITTED -> ACCEPTED
                 \-> REJECTED (with error code)
                 \-> RETRYING (transient)

Constraints
	•	Recipient fiscalization must complete within 5 working days of receipt
	•	Issuer fiscalization should align with issue/sending time rules

10.4 Reporting state machine (suggested)

NONE
 -> QUEUED_REJECTION_REPORT (if rejected)
 -> REPORTED_REJECTION (after monthly submission)

 -> QUEUED_PAYMENT_REPORT (if marked paid)
 -> REPORTED_PAYMENT (after monthly submission)


⸻

11. Security, privacy, audit, retention

11.1 Certification-grade security requirements

To be an information intermediary you must supply:
	•	ISO/IEC 27001 certificate
	•	GDPR Article 32 security measures documentation
	•	EU-only data processing commitment

Engineering controls that map to these requirements
	•	EU-region hosting only (compute + storage + backups + logs)
	•	Data classification & encryption:
	•	in transit: TLS everywhere
	•	at rest: envelope encryption, per-tenant keys if possible
	•	Central signing service (certificate secrets never exposed to app nodes)
	•	Access logging + anomaly detection
	•	Strict RBAC; accountant role least privilege
	•	Incident response runbooks and audit trails

11.2 Audit logging (must-have)

Log at minimum:
	•	invoice created/edited/sent
	•	inbound received/accepted/rejected + reason
	•	fiscalization submitted + response
	•	monthly reports generated/submitted
	•	exports generated/downloaded
	•	configuration changes (certs, bank accounts, numbering schemes)

11.3 Data retention and immutability
	•	Preserve original XML + technical message evidence and keep it readable and verifiable over retention period.
	•	Implement tamper evidence:
	•	hash every artifact
	•	generate signed manifest for each “accountant pack”

⸻

12. Conformance testing plan

12.1 Internal testing stages
	1.	Unit tests: invoice math, KPD enforcement, state machines
	2.	Integration tests:
	•	AMS resolver
	•	MPS REST interactions
	•	AS4 send/receive in a test network
	•	fiscalization WS signing and submission
	3.	End-to-end tests:
	•	send invoice to a test recipient and get receipts
	•	receive invoice; reject; ensure reporting queued
	•	monthly report generation and submission flows

12.2 Official conformance portal stages
	•	Access portal via ePorezna / NIAS + eOvlaštenja
	•	Run optional tests iteratively; then final tests
	•	Upload required documentation (ISO27001, GDPR, EU-only, scope statements)
	•	Obtain final report, request confirmation, get listed

⸻

13. AI features that won’t break compliance

Because intermediaries must commit to EU-only systems in the certification documentation, AI design must respect EU-only processing and data minimization.

13.1 Allowed, high-value AI features (recommended)
	•	Invoice assistant (drafting): convert natural language into structured line items (user must confirm)
	•	KPD suggestion: propose KPD code from description; user confirms and mapping stored
	•	Validation explanations: translate validator errors into plain language, with “Fix it” buttons
	•	Inbox summarizer: “what needs your action this week” (no auto-actions)

13.2 Guardrails
	•	AI can recommend, not decide.
	•	Deterministic code enforces:
	•	KPD per line
	•	required fields
	•	fiscalization/reporting deadlines

⸻

14. Phase 2: bank connectivity

14.1 Why this matters

Monthly payment reporting is mandatory (by 20th).
Bank integrations can turn this into “one click approve”.

14.2 Architecture approach
	•	Integrate via a licensed PSD2/Open Banking aggregator (AISP)
	•	Pull:
	•	account statements
	•	payment confirmations
	•	Auto-match:
	•	amount + counterparty + reference/virtual account + date
	•	Generate draft payment reports for approval and submission

14.3 Product UX
	•	“Connect bank” (owner only)
	•	“Payments matched” inbox
	•	“Submit monthly payment report” draft view (accountant can review)

⸻

Appendix A: Glossary
	•	eRačun: structured electronic invoice (not PDF)
	•	OIB: Croatian personal/company identifier
	•	KPD: classification code for goods/services; 6 digits per line
	•	AS4: eDelivery messaging protocol used for invoice exchange profile
	•	AMS: directory/discovery accessed via DNS; yields MPS URL
	•	MPS: metadata publishing/service used for endpoint discovery and directory publication
	•	PT (Pristupna točka): access point that exchanges invoices / fiscalizes / reports
	•	Informacijski posrednik: intermediary offering PT services to others
	•	eIzvještavanje: reporting channel for special and monthly reports

⸻

Appendix B: Delivery & tax pipeline checklists

B.1 Outbound invoice checklist (before sending)
	•	Buyer OIB present (domestic)
	•	Every line has 6-digit KPD
	•	EN16931 validation OK
	•	AMS discovery succeeds (recipient is registered)
	•	AS4 send scheduled with trackingIdentifier
	•	Issuer fiscalization scheduled/submitted

B.2 Inbound invoice checklist (on receipt)
	•	Store original XML + AS4 evidence
	•	Display readable view
	•	Recipient fiscalization scheduled (≤ 5 working days)
	•	Accept/reject action available
	•	If rejected: reason required; response message sent; monthly rejection report queued

B.3 Monthly checklist (20th deadline)
	•	Rejection report submitted (if any)
	•	Payment report submitted (if any)

⸻

Appendix C: Accountant pack export format

Filename: accountant-pack_<tenant-oib>_<YYYY-MM>.zip

Structure:

/manifest.json (hashes, counts, export metadata)
/audit-log.csv
/outbound/
  /invoices/
    <invoice-id>/
      invoice.xml
      invoice.pdf
      attachments/*
      as4/
        message.eml-or-raw
        receipts/*
      fiscalization/
        request.xml
        response.xml
/inbound/
  /invoices/
    <invoice-id>/
      invoice.xml
      invoice.pdf
      attachments/*
      as4/*
      fiscalization/*
/reports/
  rejections_<YYYY-MM>.xml (or json, per connector)
  payments_<YYYY-MM>.xml (or json, per connector)

Required properties
	•	Deterministic export (reproducible)
	•	Every file hashed and referenced in manifest
	•	Export event recorded in audit log

⸻

