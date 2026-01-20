Below is a “no-handwaving” field guide to e‑Račun + Fiskalizacija 2.0 in Croatia and what you need to build (and certify) to act as an informacijski posrednik (information intermediary). It’s detailed enough to hand to engineering as a build spec. (Still: treat this as implementation guidance, not legal advice—always confirm edge cases with Porezna/FINA.)

⸻

0) What Croatia is implementing (and when)

A) e‑Račun in public procurement (B2G)

Croatia’s Act on e‑Invoicing in Public Procurement (NN 94/2018) defines an e‑invoice (eRačun) as a structured electronic invoice (not “a PDF in email”) and ties Croatia to EN 16931 + EU rules.  ￼
It also defines:
	•	FINA as the central information intermediary (central platform) to which other intermediaries must connect.  ￼
	•	Information intermediaries as providers that send/receive e‑invoices and related documents (and may manage the end‑to‑end process incl. archiving).  ￼

B) Fiscalization 2.0 (B2B domestic e‑Račun + fiscalization + reporting)

Croatia’s new Zakon o fiskalizaciji (NN 89/25) introduces mandatory structured e‑invoicing for domestic transactions plus fiscalization/reporting flows:
	•	Every eRačun must comply with the EU standard (“EU norma” → EN 16931).  ￼
	•	Exchange is via “pristupne točke” (access points).  ￼
	•	Identity of an access point is proven via digital certificates + mandatory OIB used to sign the message containing the eRačun.  ￼

Phased go-live (per Porezna guide):
	•	From 1 Jan 2026: mandatory issuing + receiving for VAT taxpayers; mandatory receiving for non‑VAT taxpayers.  ￼
	•	From 1 Jan 2027: those who only received in 2026 begin issuing too.  ￼

Porezna’s guide also emphasizes: eRačun is not a PDF and cannot be sent by email.  ￼

⸻

1) The ecosystem concepts you must understand (and implement)

Key roles (from the Fiscalization law)
	•	Informacijski posrednik: legal/natural person with OIB who provides issuing/receiving eRačun and supporting documents to others, and fiscalization; may also provide e‑reporting and/or metadata services (MPS).  ￼
	•	Pristupna točka (PT / access point): a taxpayer or intermediary that meets technical conditions for eRačun exchange and/or fiscalization and/or eIzvještavanje and/or MPS.  ￼

The Four-Corner model (Croatian eRačun AS4 network)

Croatia uses a decentralised “four corner” model (C1–C4) where access points exchange messages on behalf of senders/recipients.  ￼

How routing works: AMS + MPS + AS4 (this is core to your product)

High-level delivery steps (issuer side PT):
	1.	issuer produces eRačun and gives it to its access point (or intermediary)
	2.	issuer PT queries AMS via DNS
	3.	AMS returns MPS URL
	4.	issuer PT calls the recipient’s MPS via REST to get the recipient PT URL
	5.	issuer PT sends the eRačun via AS4 over HTTPS to recipient PT  ￼

Croatia’s official AMS spec is very explicit about identifiers:
	•	Use ISO6523 “participant identifiers”, e.g. OIB uses code 9934:
iso6523-actorid-upis::9934:<OIB>  ￼
	•	AMS DNS query name is derived by SHA‑256 → Base32 → strip ‘=’, then append:
.<scheme>.{demo|prod}.ams.porezna-uprava.hr  ￼

MPS responsibilities (what your intermediary must run)

MPS must:
	•	provide discovery data (endpoint URL for recipient PT), and
	•	publish and update participant data into AMS.  ￼

MPS service metadata includes an extension carrying ParticipantOIB and AccessPointOIB used for AMS registration flows.  ￼

AS4 profile requirement

Croatia’s eRačun exchange uses a specified eRačun-AS4 profile. Implementations must follow CEF eDelivery AS4 Profile v1.15, plus Croatian constraints.  ￼
It also standardises “four corner” message attributes:
	•	originalSender (C1) and finalRecipient (C4)
	•	trackingIdentifier for end-to-end tracking  ￼

⸻

2) Legal/operational obligations your app must support (minimum viable compliance)

2.1 Authenticity, integrity, readability, retention
	•	eRačun is a “vjerodostojna isprava”; authenticity/integrity/readability must be ensured throughout retention.  ￼
	•	Retention: taxpayer stores issued/received eRačuni 6 years after the end of the year of issuance, if fiscalization was performed.  ￼

2.2 Who must issue/receive eRačun (domestic)

The law defines categories of issuers with obligation to issue eRačun (incl. VAT taxpayers, and also others).  ￼

2.3 Mandatory KPD coding per line item

Every invoice line for goods/services must carry a 6-digit KPD code.  ￼
This is a product requirement, not an “optional enhancement”.

2.4 Fiscalization of eRačun (issuer AND recipient)
	•	Both issuer and recipient must fiscalize every issued/received eRačun.  ￼
	•	Data set for fiscalization is defined in law (12 categories, including due date, VAT bases, KPD, bank account/virtual account, etc.).  ￼
	•	Timing rules:
	•	issuer: at time of issuing; self-billing latest 5 working days after issue  ￼
	•	recipient: fiscalize received eRačun within 5 working days of receipt  ￼

Porezna explicitly describes the flow: each side extracts a data set from the eRačun and sends a fiscalization message; Porezna does near real-time cross-checking.  ￼

2.5 Publishing your receiving address (AMS)
	•	Recipient must publish identifier info before beginning to receive.  ￼
	•	If the recipient uses an intermediary, the identifier becomes public after confirmation in FiskAplikacija.  ￼
	•	Any changes must be updated immediately.  ￼

2.6 Fallback when recipient isn’t in AMS

If you can’t issue eRačun because the recipient identifier isn’t available in AMS:
	•	issuer isn’t liable for not issuing eRačun,
	•	can issue a paper invoice, and
	•	must send data via eIzvještavanje.  ￼

2.7 Monthly reporting obligations (eIzvještavanje)
	•	Rejections: recipient reports rejected eRačuni by the 20th of next month incl. reason; and this report counts as a statement they won’t claim input VAT on that invoice.  ￼
	•	Payments: issuer reports paid eRačUni by the 20th of next month (amount, method, date).  ￼

2.8 Liability + fines (don’t ignore)
	•	Intermediary is responsible for correctness of the software solution it offers.  ￼
	•	Taxpayer remains responsible for correct issuing/receiving/fiscalization/eIzvještavanje.  ￼
	•	The law includes fines for failing to issue/receive/fiscalize eRačun, failing KPD mapping, failing AMS identifier publication, etc.  ￼

⸻

3) Becoming an Information Intermediary (Fiscalization 2.0) — step-by-step checklist

This is the certification path under Zakon o fiskalizaciji (NN 89/25).

Step 1 — Decide your service scope (what you will be certified for)

Porezna expects you to declare whether you provide:
	•	eRačun exchange
	•	eFiskalizacija + eIzvještavanje messaging
	•	MPS registration/service  ￼

Step 2 — Build the required technical capabilities (minimum)

To pass conformance testing, you need:
	1.	AS4 Access Point implementation compliant with Croatia eRačun‑AS4 profile (CEF AS4 v1.15 + Croatian constraints).  ￼
	2.	AMS lookup implementation (DNS NAPTR query creation) for recipient discovery.  ￼
	3.	MPS (REST metadata service) that:
	•	returns endpoint data to other PTs, and
	•	can publish/update participants into AMS  ￼
	4.	Fiscalization web-service client that sends fiscalization data extracted from eRačun and handles responses. (Porezna’s fiscalization spec shows SOAP/TLS + signing requirements.)  ￼
	5.	eIzvještavanje capability for:
	•	“could not issue eRačun” cases, and
	•	monthly rejection and payment reports.  ￼

Step 3 — Put security & compliance foundations in place (non-negotiable)

Before final testing you must provide documentation proving:
	•	GDPR Article 32 security measures,
	•	a valid ISO/IEC 27001 certificate,
	•	a statement committing to manage your information systems from within the EU (no data transfer outside EU),
	•	and a statement of service scope.  ￼

Porezna provides statement templates (practical hint: use them):
	•	scope statement  ￼
	•	GDPR compliance statement  ￼
	•	EU-only data management statement  ￼

Step 4 — Use the official Portal for conformance testing
	•	Conformance testing is performed via the Portal za testiranje sukladnosti, accessible through ePorezna or via NIAS + eOvlaštenja.  ￼
	•	The portal supports both optional (iterative) tests and final (“završno”) tests; after passing final testing you can publish users in AMS via MPS.  ￼
	•	Portal roles: Administrator uploads documentation and manages testers.  ￼

Step 5 — Obtain “završno izvješće” → receive confirmation and be listed

If you (a) delivered required documentation and (b) passed conformance testing and obtained a final report:
	•	Porezna issues a potvrda o sukladnosti, and
	•	publishes you on the public Popis informacijskih posrednika with name, OIB, and scope.  ￼

Step 6 — Maintain your status (ongoing obligations)

After your ISO/IEC 27001 certificate expires, you must submit the new version within 60 days, or Porezna removes you from the list.  ￼

Special case — “Access point for yourself” (not a market intermediary)

If you run a PT only for your own company (not providing services to others), you can take a conformance test without submitting the intermediary documentation, and you won’t be published on the intermediary list.  ￼

⸻

4) Becoming an information intermediary for B2G eRačun (public procurement)

Under NN 94/2018:
	•	FINA is the central intermediary; other intermediaries connect to FINA’s central platform.  ￼

FINA’s onboarding (practical):
	•	implement integration per FINA’s technical specification for invoicing government; it describes message exchange and security expectations.  ￼
	•	follow FINA’s “How to become an information intermediary” process: implement integration, test, then register, uploading signed documentation to their system (OSPD) using an advanced e-signature based on a qualified certificate.  ￼

⸻

5) Product + engineering specification (Dropbox-simple, mobile-first, accountant-friendly)

5.1 Product principles (translate to build decisions)
	1.	One “Inbox/Outbox” mental model (like email/Dropbox)
	2.	Structured first, PDF second (generate a PDF view, but XML is source-of-truth)  ￼
	3.	Never make the user learn AMS/MPS/AS4 — hide it behind a “Can I send as eRačun?” check
	4.	Accountant as a first-class user type (read-only + export + audit-friendly)

5.2 Core user journeys (UX flows)

A) Onboarding (business)

Wizard steps
	1.	Company profile: name, address, OIB, VAT status, default bank account/virtual account
	2.	Invoice numbering scheme (law still cares about consistent numbering; you must support it)
	3.	KPD setup: pick top services/products → map to 6-digit KPD (AI can suggest; user must confirm)  ￼
	4.	eRačun setup:
	•	choose “Use our intermediary network” (you) OR “Use another certified intermediary”
	•	verify digital certificate requirements (see §5.4)
	5.	Invite accountant (role-based access)

B) Create & send invoice (mobile-first)
	1.	Tap “New invoice”
	2.	Pick customer (must store customer OIB + address; optional GLN)
	3.	Add line items (each has KPD code, VAT category/rate, unit price, qty)
	4.	Show “Compliance meter”:
	•	✅ mandatory fields for EN16931/CIUS
	•	✅ KPD present
	•	✅ domestic? recipient discoverable in AMS?
	5.	Send:
	•	If domestic + recipient in AMS → send as eRačun
	•	Else → offer fallback PDF/email + schedule eIzvještavanje if required  ￼

C) Receive invoices (inbox)
	•	Parse incoming UBL/CII → show human-readable view + allow download of original XML
	•	One swipe actions:
	•	“Accept”
	•	“Reject” (requires reason)
	•	Rejection triggers two things:
	1.	send rejection message back to issuer PT (ApplicationResponse profile)  ￼
	2.	queue monthly rejection reporting to Porezna by 20th  ￼

D) Accountant access

Accountant should be able to:
	•	see all client tenants they’re invited to
	•	export monthly “Accountant Pack” per client:
	•	all outbound/inbound eRačun XML (+ attachments)
	•	list of fiscalization events/statuses
	•	list of rejections + reasons (for VAT handling)
	•	list of payments reported (and their basis)
	•	audit log (who sent, who approved, timestamps)

⸻

5.3 System architecture (what the dev team should build)

Recommended high-level components
	1.	Frontend
	•	Mobile app (iOS/Android) + responsive web app
	2.	Core Backend API
	•	tenants, users, roles, invoices, contacts, products/KPD catalog, exports
	3.	Invoice Document Service
	•	canonical invoice model → generate UBL 2.1 (and optionally CII) conforming to EN16931 + Croatian CIUS/extensions
	4.	Validator Service
	•	validate XML against schemas + business rules (use official validator where available; keep versioned)  ￼
	5.	AS4 Access Point (PT)
	•	run an AS4 gateway (many implementers use Domibus; Croatia doc includes Domibus guidance)  ￼
	6.	MPS (metadata publisher/service)
	•	REST endpoints for SMP metadata + signed metadata, plus AMS management interface  ￼
	7.	AMS Resolver
	•	DNS NAPTR query builder per official algorithm, cache results  ￼
	8.	Fiscalization Connector
	•	SOAP/TLS client for fiscalization/eIzvještavanje; signs requests with required certificate/signature format  ￼
	9.	Archive + Audit
	•	immutable storage of original XML and attachments + append-only audit trail
	10.	Job queue + retry engine

	•	delivery retries, fiscalization retries, monthly reporting scheduler

	11.	Observability

	•	end-to-end tracing by trackingIdentifier  ￼

Critical design decision: decouple “exchange” from “fiscalization”

The law requires fiscalization to be performed separately from exchange (timed rules above).  ￼
So engineer it as two pipelines:
	•	Delivery pipeline: AS4 send/receive + delivery receipts
	•	Tax pipeline: fiscalization + eIzvještavanje + monthly reports
Link them by internal IDs + trackingIdentifier.

⸻

5.4 Crypto/certificates: what must be built and operated

Access point identity

During eRačun exchange, PT identity is proven using digital certificates with mandatory OIB used to sign the message containing the eRačun.  ￼

Fiscalization WS security (from the technical spec excerpt)

Porezna’s fiscalization spec describes:
	•	transport security (TLS versions/ciphers) and
	•	signing requests using XAdES-BES with an application certificate, where the certificate subject DN contains the OIB and the certificate is issued by a provider on a “trusted list”.  ￼

Dev requirements:
	•	certificate storage: HSM/KMS-backed (ideally)
	•	rotation, expiry monitoring, alerting
	•	multi-tenant mapping: each taxpayer’s signing identity vs your intermediary identity (depending on the model required by Porezna specs + portal tests)

⸻

5.5 Detailed engineering “to-do” list (epics → deliverables)

Epic 1 — Canonical invoice model + UI
	•	Data model includes: parties, addresses, VAT, due date, payment refs, lines, taxes, allowances, attachments
	•	Line-level mandatory KPD code
	•	Deterministic calculations (rounding rules)
	•	PDF renderer (view only)

Acceptance tests
	•	can create invoice from phone in <60 seconds
	•	cannot send eRačun if missing KPD / missing buyer OIB / missing due date

Epic 2 — UBL 2.1 / EN16931 / Croatian CIUS output
	•	Generate UBL Invoice/CreditNote
	•	Include correct identifiers and endpoint IDs consistent with ISO6523 participant identifiers (OIB → 9934)
	•	Embed required payment identifiers (bank/virtual account)
	•	Version the “CustomizationID/Profiles” you output (Croatia uses explicit URNs; keep configurable)

Epic 3 — Recipient discovery (AMS) + metadata (MPS)
	•	Implement AMS resolver exactly:
	•	canonical recipient ID: 9934:<OIB> (or GLN 0088)  ￼
	•	SHA‑256 → Base32 → strip ‘=’
	•	DNS NAPTR query: …iso6523-actorid-upis.{demo|prod}.ams.porezna-uprava.hr  ￼
	•	Implement MPS REST calls for endpoint resolution and signed metadata.
	•	Support the extension fields for OIBs.  ￼

Epic 4 — AS4 access point (send/receive)
	•	Implement eRačun‑AS4 profile, including:
	•	push C2→C3 model
	•	originalSender, finalRecipient, trackingIdentifier  ￼
	•	Inbound processing:
	•	verify signatures per profile
	•	persist raw AS4 + extracted business doc
	•	ack/error responses and retries

Epic 5 — Fiscalization + eIzvještavanje integrations
	•	From each outbound/inbound eRačun, extract the law-required fiscalization data set.  ￼
	•	Send fiscalization messages (issuer and recipient sides) and store responses.
	•	Implement eIzvještavanje:
	•	“unable to issue eRačun” cases  ￼
	•	monthly rejection reporting (20th)  ￼
	•	monthly payment reporting (20th)  ￼

Epic 6 — Rejection workflow
	•	Build UI for reject + reason
	•	Send UBL ApplicationResponse according to Croatian rejection model  ￼
	•	Record rejection for monthly report + VAT implications  ￼

Epic 7 — Accountant portal + exports
	•	Role model: owner/admin/user/accountant
	•	Cross-tenant accountant dashboard
	•	Exports:
	•	by month, by quarter, by VAT period
	•	include XML + attachments + fiscalization status summaries + rejection/payment logs

Epic 8 — Compliance & certification track (parallel workstream)
	•	ISO27001 programme + GDPR Article 32 security controls documentation  ￼
	•	EU-only processing policy and technical enforcement (data residency)  ￼
	•	Portal testing setup (admin/tester; upload docs; run optional then final tests)  ￼
	•	After success: obtain final report → request confirmation/listing  ￼

⸻

6) “AI magic” that won’t get you in trouble

Given the EU-only data requirement for intermediaries (and your own privacy posture), design AI as assistive + auditable, never “autonomous authority”.

Safe, high-value features:
	1.	Line item builder: user types “Consulting 10h @ 60€” → structured line suggestion (user confirms).
	2.	KPD suggestion: model suggests KPD code from text; user must pick (store mapping).
	3.	Invoice QA copilot: explains validator failures in plain Croatian/English (“Missing buyer OIB”, “KPD required per line”).
	4.	Inbox summarizer: “3 invoices due this week, one rejected (reason: …)”.

Hard rule: AI can propose, deterministic code decides. (And keep prompts/data in EU if you’re committing to EU-only processing.  ￼)

⸻

7) Phase 2: bank connectivity (payments & reconciliation)

Your law-driven “payment reporting by the 20th” makes bank integration extremely valuable.  ￼
Plan it as:
	•	AISP integration (via a licensed partner/aggregator) to pull statements and match payments to invoices (using amount + date + reference/virtual account).
	•	Then auto-generate the monthly payment eIzvještavanje payloads and let the user approve.

⸻

8) What I’d tell your dev team in one paragraph

Build a multi-tenant invoicing app where the “file” is a structured EN16931 eRačun, sent/received through a Croatian AS4 access-point network with discovery via AMS (DNS) + MPS (REST); run a tax pipeline that fiscalizes both outbound and inbound invoices and schedules mandatory monthly reports for rejections and payments; enforce KPD coding per line; and wrap it all in an inbox/outbox UX with accountant access and rock-solid audit trails—then pass Porezna’s portal conformance tests and submit ISO27001+GDPR+EU-data-residency documentation to be listed as a certified intermediary.  ￼

