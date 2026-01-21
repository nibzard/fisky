# Final Conformance Test Results (Release Gate)
## Fisky e-Racun Platform

**Test Date:** YYYY-MM-DD
**Test Environment:** Production (Produkcijski okoliš)
**Tester:** [Name]
**Portal:** Portal za testiranje sukladnosti
**Execution ID:** [Portal-provided ID]
**Final Report ID:** [završno izvješće reference]

---

## 1. Preconditions Checklist

| Item | Status | Notes |
|------|--------|-------|
| Optional tests passed | [ ] | All demo tests completed |
| Change freeze active | [ ] | No code changes during window |
| Monitoring verified | [ ] | Alerts and dashboards operational |
| Incident contacts verified | [ ] | On-call rotation confirmed |
| Required documentation uploaded | [ ] | ISO27001, GDPR Article 32 |
| Final test certificates ready | [ ] | Issued by Porezna |

---

## 2. Documentation Upload Confirmation

### 2.1 Uploaded Documents

| Document | Uploaded | Portal Confirmation | Reference |
|----------|----------|---------------------|-----------|
| ISO27001 certificate | [ ] | | |
| Scope statement | [ ] | | |
| GDPR Article 32 measures | [ ] | | |
| EU data processing statement | [ ] | | |
| Service scope statement | [ ] | | |

### 2.2 Evidence Files

- ISO27001 certificate: `evidence/iso27001-certificate.pdf`
- GDPR Article 32 pack: `evidence/gdpr-article-32-pack.pdf`
- EU residency statement: `evidence/eu-residency-statement.pdf`
- Upload confirmations: `evidence/upload-confirmations/`

---

## 3. Final Test Cases

### 3.1 Sending Outbound Invoices

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| FINAL-01 | Send valid invoice to recipient | [ ] Pass / Fail | |
| FINAL-02 | Send invoice with attachment | [ ] Pass / Fail | |
| FINAL-03 | Send credit note | [ ] Pass / Fail | |
| FINAL-04 | Send corrective invoice | [ ] Pass / Fail | |

### 3.2 Receiving Inbound Invoices

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| FINAL-05 | Receive valid inbound invoice | [ ] Pass / Fail | |
| FINAL-06 | Reject invoice with reason | [ ] Pass / Fail | |
| FINAL-07 | Accept inbound invoice | [ ] Pass / Fail | |

### 3.3 Fiscalization

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| FINAL-08 | Issuer fiscalization | [ ] Pass / Fail | |
| FINAL-09 | Recipient fiscalization | [ ] Pass / Fail | |
| FINAL-10 | Self-billing invoice | [ ] Pass / Fail | |

### 3.4 AMS/MPS Routing

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| FINAL-11 | AMS NAPTR resolution | [ ] Pass / Fail | |
| FINAL-12 | MPS endpoint lookup | [ ] Pass / Fail | |
| FINAL-13 | Non-AMS recipient fallback | [ ] Pass / Fail | |

### 3.5 AS4 Messaging

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| FINAL-14 | AS4 outbound send | [ ] Pass / Fail | |
| FINAL-15 | AS4 inbound receive | [ ] Pass / Fail | |
| FINAL-16 | AS4 error handling | [ ] Pass / Fail | |

### 3.6 Monthly Reporting

| Test ID | Description | Status | Evidence |
|---------|-------------|--------|----------|
| FINAL-17 | Rejection report generation | [ ] Pass / Fail | |
| FINAL-18 | Payment report generation | [ ] Pass / Fail | |
| FINAL-19 | Report submission to Porezna | [ ] Pass / Fail | |

---

## 4. Final Report and Confirmation

### 4.1 Portal Confirmation

| Item | Value |
|------|-------|
| Final Report ID | |
| Report Date | |
| Confirmation Number | |
| Published on Intermediary List | [ ] Yes / No |
| Intermediary OIB | |
| Certified Scope | |

### 4.2 Certification Scope

- [ ] eRačun exchange
- [ ] eFiskalizacija + eIzvještavanje messaging
- [ ] MPS registration/service

---

## 5. Defects and Issues

| ID | Test ID | Description | Severity | Status |
|----|---------|-------------|----------|--------|
| | | | | |

---

## 6. Screenshots and Evidence

- Portal login: `evidence/portal-login.png`
- Final test summary: `evidence/final-test-summary.png`
- Final report: `evidence/final-report.pdf`
- Intermediary listing: `evidence/intermediary-listing.png`
- Individual test results: `evidence/test-FINAL-XX.png`

---

## 7. Log References

- AS4 logs: `[log path]`
- MPS logs: `[log path]`
- Fiscalization logs: `[log path]`
- Traces: `[trace IDs]`

---

## 8. Release Gate Sign-off

### 8.1 Tester Sign-off

**Tester Name:** __________________
**Date:** YYYY-MM-DD
**Overall Result:** [ ] Pass / Fail

### 8.2 Compliance Lead Review

**Compliance Lead:** __________________
**Date:** YYYY-MM-DD
**Documentation Verified:** [ ] Yes / No

### 8.3 Engineering Lead Review

**Engineering Lead:** __________________
**Date:** YYYY-MM-DD
**Production Readiness:** [ ] Yes / No

---

## 9. Post-Test Actions

- [ ] Archive final report in secure vault
- [ ] Update intermediary listing reference
- [ ] Schedule ISO27001 renewal reminder (60 days before expiry)
- [ ] Notify stakeholders of certification status
- [ ] Update production deployment checklist
- [ ] Document any operational procedures

---

## 10. Notes and Observations

```
[Additional notes, observations, or action items from the final test execution]
```
