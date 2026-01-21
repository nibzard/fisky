# ADR 0002: Bank integration architecture and vendor selection

Status: accepted
Date: 2026-01-21

## Context

### Business need
- Croatia's fiscalization law requires monthly payment reporting (eIzvještavanje) by the 20th of each month.
- Users must report paid eRačuni with amount, method, and date.
- Manual payment entry is error-prone and creates overhead; automation adds significant value.

### Regulatory landscape
- PSD2 (Payment Services Directive 2) regulates payment services across the EU.
- AISP (Account Information Service Provider) license is required to access bank account information.
- AISPs must be authorized by national competent authorities (in Croatia: HANFA - Croatian Financial Services Supervisory Agency).
- Strong Customer Authentication (SCA) and explicit user consent are required for each account access.

### Technical requirements
- Ingest and normalize bank statements across multiple Croatian banks.
- Match payments to invoices by amount, date, reference, and virtual account (OIB).
- Support partial payments, multiple payments per invoice, and payments spanning multiple invoices.
- Provide confidence scoring and manual override capabilities.
- Auto-generate monthly payment report drafts for user approval.

## Options considered

### Option 1: Direct bank APIs (Build)

**Approach:** Integrate directly with each Croatian bank's proprietary API.

**Pros:**
- No ongoing per-transaction costs
- Full control over implementation and roadmap
- Direct relationship with banks
- No vendor lock-in

**Cons:**
- Each Croatian bank has different API standards, authentication flows, and data formats
- High initial development cost (N integrations vs 1)
- Ongoing maintenance burden as banks change APIs
- No standardized PSD2 access flow - each bank implements differently
- Need to handle SCA flows, certificate management, and PSD2 compliance for each bank

**Banks to cover:** OTP, HPB (formerly PBZ), Addiko, Raiffeisen, Erste, Sparkasse, Zagrebačka banka, Splitska banka, Karlovačka banka, Veneto, and others. Estimated 10-15 integrations.

### Option 2: PSD2 aggregator/licensed partner (Buy)

**Approach:** Partner with a licensed AISP that provides unified API access to multiple banks.

**Pros:**
- Single integration point for all supported banks
- PSD2 license and compliance handled by partner
- Standardized data format across banks
- SCA and consent management built-in
- Faster time-to-market
- Partner handles bank API changes and certificate rotation

**Cons:**
- Ongoing per-transaction or subscription costs
- Vendor dependency
- May have limited coverage for smaller Croatian banks
- Data residency considerations (ensure EU-based processing)

**Potential partners:**
- **TrueLayer** (Pan-European, strong PSD2 coverage, UK-based with EU entity)
- **Nordigen** (Acquired by GoCardless, Baltic-origin, good EU coverage)
- **Tink** (Acquired by Visa, Swedish, Nordic focus but expanding)
- **Salt Edge** (Moldova-origin, EU-licensed, focused on open banking)
- **Plaid** (US-based, expanding EU but data residency concerns)

### Option 3: Hybrid (Manual + Select automation)

**Approach:** Start with manual payment entry, add bank file import (CAMT.053, CSV), and later integrate with aggregator for top banks.

**Pros:**
- Lowest initial cost and complexity
- Provides immediate value for users who can export statements
- Phased approach validates demand before significant investment
- Keeps PSD2 compliance as a later-stage concern

**Cons:**
- Requires users to manually download and upload files
- No real-time payment detection
- Still leaves the automation value on the table

### Option 4: PSD2-as-a-Service from Croatian banks

**Approach:** Leverage HUB/HANFA infrastructure if available for AISP intermediation.

**Pros:**
- Local regulatory alignment
- May have better coverage of Croatian banks

**Cons:**
- Maturity unclear for this use case
- May not offer standardized APIs
- Potential vendor lock-in with local solution

## Decision

**Use Option 2 (PSD2 aggregator/licensed partner) with Nordigen as the primary choice, structured as a phased rollout.**

### Rationale

1. **Time-to-value:** Single integration vs 15+ direct bank integrations. Estimated 3-4 months vs 12-18 months.

2. **PSD2 compliance:** Partner holds the AISP license; we avoid regulatory complexity and ongoing compliance burden.

3. **EU data residency:** Nordigen (GoCardless) is EU-based (Lithuania/UK) with EU data centers, satisfying our EU-only processing commitment.

4. **Coverage:** Nordigen covers major Croatian banks including OTP, HPB/PBZ, Addiko, Raiffeisen, Erste, Zagrebačka banka.

5. **Cost structure:** Pay-per-call or subscription model is predictable and scales with usage. Manual entry cost (user time) likely exceeds API costs.

6. **Maintainability:** Partner handles bank API changes, SCA flow updates, and certificate rotation.

7. **Fiscalization alignment:** Automated payment detection directly feeds monthly eIzvještavanje requirements.

### Phased implementation

**Phase 1 (Current): Manual payment entry**
- Users manually record payments via UI
- Foundation: Payment model, repository, and reporting already implemented (T036)

**Phase 2 (Next): File import**
- Support CAMT.053 (ISO 20022) and CSV statement upload
- Parse and match payments to invoices
- Lower technical barrier, immediate value

**Phase 3 (Future): PSD2 aggregator integration**
- Integrate Nordigen API for top 5-7 Croatian banks
- Real-time payment detection and matching
- User consent flow via OAuth/redirect
- Confidence scoring and auto-reconciliation

**Phase 4 (Future): Full automation**
- Scheduled bank polling for new transactions
- Auto-generated payment report drafts
- User review and approval workflow

## Technical architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                         User Interface                               │
│  ┌───────────────┐  ┌──────────────────────────────────────────┐  │
│  │ Manual Entry  │  │ Bank Connection Settings (Nordigen)      │  │
│  └───────────────┘  │ - Link accounts (OAuth flow)             │  │
│                     │ - Manage consents                         │  │
│                     │ - Configure polling schedule              │  │
│                     └──────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      Payment Ingestion Service                       │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │ PaymentSourceType: manual | file_import | bank_api           │  │
│  └──────────────────────────────────────────────────────────────┘  │
│  ┌───────────────┐  ┌───────────────┐  ┌──────────────────────┐   │
│  │ Manual        │  │ File Parser   │  │ Nordigen Client      │   │
│  │ Payment       │  │ (CAMT.053,    │  │ - List accounts      │   │
│  │ Entry Handler │  │  CSV)         │  │ - Fetch transactions │   │
│  └───────────────┘  └───────────────┘  │ - Manage consents     │   │
│                                            - Reconcile          │   │
│                                            └──────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                   Payment Matching Engine                            │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │ Match by: reference/IBAN/virtual_account + amount + date      │  │
│  │ Confidence scoring: exact_match | strong_match | weak_match  │  │
│  │ Handle: partial payments, overpayments, split payments        │  │
│  └──────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                     Payment Report Service                          │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │ Generate monthly drafts from matched payments                 │  │
│  │ User approval workflow before eIzvještavanje submission      │  │
│  └──────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

## Security and privacy considerations

1. **EU data residency:** Nordigen processes data in EU; confirm data location before production.

2. **User consent:** Implement OAuth 2.0 flow with explicit consent per account. Consent must be renewable (PSD2 requires re-authentication every 90 days).

3. **Data minimization:** Only retrieve payment-relevant data (transactions, balances). Do not fetch or store unnecessary account details.

4. **Credential storage:** Nordigen API tokens and user secrets stored in secure vault (HSM/KMS). Never in plaintext.

5. **Audit logging:** All bank API calls, consent grants, and payment matches logged for accountant review.

6. **Reversible access:** Users can revoke bank access at any time; consent revocation immediately stops API calls.

## Consequences

**Positive:**
- Automated payment reconciliation reduces manual entry errors
- Faster monthly payment reporting preparation
- Competitive advantage over manual-only solutions
- Extensible to other European markets

**Negative:**
- Ongoing per-API-call costs (estimate: €0.01-0.05 per call)
- Dependency on third-party for critical functionality
- Need to handle consent expiry and re-authentication UX

**Mitigations:**
- Monitor costs and implement caching to minimize API calls
- Maintain file import as fallback for users not wanting bank linking
- Design for multi-aggregator support to avoid lock-in
- Transparent pricing to users (may pass through costs as premium feature)

## Open questions

1. **Nordigen Croatia coverage:** Verify exact coverage of top 10 Croatian banks before committing.

2. **Cost model:** Confirm Nordigen pricing structure for production volume estimates.

3. **PSD2 license exemption:** Clarify if we qualify for exemption as "account information service provided on a non-hostile basis" for our own invoicing system, vs. general-purpose AISP.

4. **Virtual account matching:** Confirm if bank APIs return payment references (OIB-based virtual accounts) reliably.

## References

- PSD2 Directive: https://eur-lex.europa.eu/legal-content/EN/TXT/?uri=CELEX:32016L2341
- Nordigen: https://nordigen.com/en/account_information_doc/
- HANFA (Croatian financial regulator): https://www.hanfa.hr/
- PROJECT.md section 7: Phase 2 bank connectivity
