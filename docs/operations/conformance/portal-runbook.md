# Conformance Portal Access Setup and Runbook
## Fisky e-Racun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Next Review:** 2026-04-20 (quarterly)
**Owner:** Head of Compliance
**Classification:** Internal Use

---

## 1. Purpose and Scope

This runbook defines how we set up access to the Croatian conformance testing portal and how we run optional and final tests. It covers:

- Portal access prerequisites and role assignments
- Credential handling and access reviews
- Optional test execution in demo environments
- Final test execution and evidence capture

## 2. Roles and Responsibilities

| Role | Responsibilities | Access Level |
|------|------------------|--------------|
| Portal Administrator | Manage portal access, upload documentation, assign testers | Admin |
| Tester | Execute optional and final tests, capture results | Tester |
| Engineering Lead | Prepare test environment, triage defects | No portal access required |
| Compliance Lead | Validate documentation and evidence retention | Read-only to evidence |

## 3. Access Prerequisites

### 3.1 Organizational Requirements

- Registered company OIB
- ePorezna or NIAS account(s) for designated staff
- eOvlastenja configured for portal access and roles
- Confirm whether we operate as a certified intermediary or a self-access point only

### 3.2 Account Requirements

- No shared accounts
- MFA enabled on all portal accounts
- Credentials stored in approved password manager
- Offboarding process documented and enforced

## 4. Access Setup Steps

1. **Select Portal Administrator(s)**
   - Assign primary and backup admins.
   - Confirm job responsibilities in HR access register.

2. **Create Accounts**
   - Create named accounts via ePorezna or NIAS.
   - Verify MFA enrollment.

3. **Request eOvlastenja**
   - Submit portal access requests for Admin and Tester roles.
   - Record approval IDs and dates.

4. **Verify Access**
   - Log in and confirm portal role visibility.
   - Capture a screenshot of successful access for evidence.

5. **Document Access**
   - Record accounts in the access register.
   - Store evidence in `docs/operations/conformance/access/`.

6. **Access Review**
   - Review access quarterly.
   - Revoke any inactive accounts within 5 business days.

## 5. Required Documentation Checklist

Prepare and store the following before any test runs:

- ISO27001 certificate and scope statement
- GDPR Article 32 measures pack
- EU-only data processing statement
- Service scope statement (e-invoicing, fiscalization, MPS)
- Security contact list and incident response references

Evidence location: `docs/operations/conformance/evidence/`.

## 6. Optional Tests Runbook (Demo Environment)

### 6.1 Pre-Flight Checklist

- Demo configuration enabled (non-production endpoints)
- Test certificates installed and mapped to a demo tenant
- Logging and tracing enabled for AS4, MPS, and fiscalization flows
- Test data set prepared (sample invoices, recipients)

### 6.2 Execution Steps

1. Log in to the portal as a Tester.
2. Upload required documentation if prompted.
3. Execute optional test cases in the portal.
4. For each test:
   - Capture portal result screenshot.
   - Export any report or result file.
   - Save logs and traces for the run window.
5. Record results in `docs/operations/conformance/test-results/optional-YYYY-MM-DD.md`.

### 6.3 Triage and Fix

- Open defects for any failed test cases.
- Link defects to portal test IDs and timestamps.
- Re-run only the failed tests after fixes.

## 7. Final Tests Runbook (Release Gate)

### 7.1 Preconditions

- All optional tests pass
- Change freeze in effect
- Monitoring and alerting verified
- Incident response contacts verified

### 7.2 Execution Steps

1. Log in as Portal Administrator.
2. Confirm final test window and scope.
3. Execute final tests with required portal guidance.
4. Capture:
   - Final report or confirmation number
   - Screenshots of each test outcome
   - Logs and traces for the full window
5. Store evidence in `docs/operations/conformance/test-results/final-YYYY-MM-DD.md`.

### 7.3 Post-Run Actions

- Archive the final report and portal confirmation.
- Notify Compliance Lead and Engineering Lead.
- Update release readiness checklist.

## 8. Evidence Storage and Retention

- Store portal artifacts in `docs/operations/conformance/`.
- Store sensitive copies in the secure compliance vault.
- Retain evidence for 6 years or as required by policy.

## 9. Access Offboarding

- Revoke portal access within 24 hours of role change or termination.
- Remove credentials from the password manager.
- Record offboarding in the access register.

## 10. Appendix - Quick Checklists

### 10.1 Optional Tests Checklist

- Access verified
- Docs uploaded
- Test cases completed
- Evidence stored
- Defects logged

### 10.2 Final Tests Checklist

- Optional tests pass
- Change freeze active
- Final report captured
- Evidence archived
- Release gate updated
