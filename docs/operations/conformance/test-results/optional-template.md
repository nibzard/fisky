# Optional Conformance Test Results (Demo Environment)
## Fisky e-Racun Platform

**Test Date:** YYYY-MM-DD
**Test Environment:** Demo (Testni okoliš)
**Tester:** [Name]
**Portal:** Portal za testiranje sukladnosti
**Execution ID:** [Portal-provided ID]

---

## 1. Pre-Flight Checklist

| Item | Status | Notes |
|------|--------|-------|
| Demo configuration enabled | [ ] | Non-production endpoints |
| Test certificates installed | [ ] | Mapped to demo tenant |
| Logging/tracing enabled | [ ] | AS4, MPS, fiscalization |
| Test data prepared | [ ] | Sample invoices, recipients |
| Required documentation uploaded | [ ] | ISO27001, GDPR Article 32 |

---

## 2. Documentation Upload Evidence

### 2.1 Uploaded Documents

| Document | Uploaded | Portal Confirmation |
|----------|----------|---------------------|
| ISO27001 certificate | [ ] | |
| Scope statement | [ ] | |
| GDPR Article 32 measures | [ ] | |
| EU data processing statement | [ ] | |
| Service scope statement | [ ] | |

### 2.2 Evidence Files

- ISO27001 certificate: `evidence/iso27001-certificate.pdf`
- GDPR Article 32 pack: `evidence/gdpr-article-32-pack.pdf`
- EU residency statement: `evidence/eu-residency-statement.pdf`

---

## 3. Test Cases

### 3.1 Sending Outbound Invoices

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| DEMO-01 | Send valid invoice to demo recipient | [ ] Pass / Fail | |
| DEMO-02 | Send invoice with attachment | [ ] Pass / Fail | |
| DEMO-03 | Send credit note | [ ] Pass / Fail | |
| DEMO-04 | Send corrective invoice | [ ] Pass / Fail | |

### 3.2 Receiving Inbound Invoices

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| DEMO-05 | Receive valid inbound invoice | [ ] Pass / Fail | |
| DEMO-06 | Reject invoice with reason | [ ] Pass / Fail | |
| DEMO-07 | Accept inbound invoice | [ ] Pass / Fail | |

### 3.3 Fiscalization

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| DEMO-08 | Issuer fiscalization | [ ] Pass / Fail | |
| DEMO-09 | Recipient fiscalization | [ ] Pass / Fail | |
| DEMO-10 | Self-billing invoice | [ ] Pass / Fail | |

### 3.4 AMS/MPS Routing

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| DEMO-11 | AMS NAPTR resolution | [ ] Pass / Fail | |
| DEMO-12 | MPS endpoint lookup | [ ] Pass / Fail | |
| DEMO-13 | Non-AMS recipient fallback | [ ] Pass / Fail | |

### 3.5 AS4 Messaging

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| DEMO-14 | AS4 outbound send | [ ] Pass / Fail | |
| DEMO-15 | AS4 inbound receive | [ ] Pass / Fail | |
| DEMO-16 | AS4 error handling | [ ] Pass / Fail | |

---

## 4. Defects and Issues

| ID | Test ID | Description | Severity | Status |
|----|---------|-------------|----------|--------|
| | | | | |

---

## 5. Screenshots and Evidence

- Portal login: `evidence/portal-login.png`
- Test summary: `evidence/test-summary.png`
- Individual test results: `evidence/test-XX.png`

---

## 6. Log References

- AS4 logs: `[log path]`
- MPS logs: `[log path]`
- Fiscalization logs: `[log path]`
- Traces: `[trace IDs]`

---

## 7. Tester Sign-off

**Tester Name:** __________________
**Date:** YYYY-MM-DD
**Overall Result:** [ ] Pass / Fail

**Notes:**
