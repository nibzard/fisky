# GDPR Article 32 Security Measures
## Fisky e-Račun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Next Review:** 2026-07-20
**Owner:** Chief Information Security Officer (CISO)
**Approval:** [Management Approval Required]

---

## 1. Overview

This document outlines the technical and organizational measures implemented by Fisky d.o.o. to comply with **GDPR Article 32** ("Security of Processing") for the Fisky e-Račun platform.

### 1.1 Legal Basis

GDPR Article 32 requires the controller and processor to implement appropriate technical and organizational measures to ensure a level of security appropriate to the risk, taking into account:

1. The state of the art
2. The costs of implementation
3. The nature, scope, context, and purposes of processing
4. The risk of varying likelihood and severity for the rights and freedoms of natural persons

### 1.2 Risk Assessment

The Fisky platform processes the following personal data:
- **Personal Identifiers:** OIB (Osobni identifikacijski broj - Croatian personal identification number)
- **Contact Information:** Email addresses, phone numbers, postal addresses
- **Business Data:** Company names, VAT numbers, financial transaction data
- **System Data:** Authentication credentials, session tokens, audit logs

**Risk Level:** HIGH (due to financial nature of data and legal requirements)

---

## 2. Technical Security Measures

### 2.1 Pseudonymization and Encryption

| Control | Implementation | Evidence |
|---------|---------------|----------|
| **Encryption at Rest** | All data stored in EU-region databases using AES-256 encryption | `src/internal/config/storage.go` |
| **Encryption in Transit** | TLS 1.3 only for all external and internal communications | `src/pkg/as4/client.go`, `src/pkg/fiscalization/client.go` |
| **Pseudonymization** | OIB hashed in audit logs; original only accessible with elevated permissions | `src/internal/models/audit.go` |
| **Key Management** | Cloud provider KMS with HSM backing; quarterly key rotation | `docs/policies/cryptography.md` |

**Automated Verification:**
```go
// TLS version check in residency enforcement
if !isTLS1_3(conn) {
    return ErrNonCompliantEndpoint
}
```

### 2.2 Confidentiality, Integrity, Availability, and Resilience

#### 2.2.1 Confidentiality

| Control | Implementation | Evidence |
|---------|---------------|----------|
| **Access Control** | RBAC with roles: Owner, Admin, User, Accountant | `src/internal/service/rbac.go` |
| **Tenant Isolation** | Database-level row security with tenant_id on all queries | `src/internal/service/isolation.go` |
| **Authentication** | MFA required for all users; password complexity enforced | `src/internal/service/auth.go` |
| **Data Minimization** | AI requests contain only necessary fields; no full XML to AI | `src/pkg/compliance/` |

#### 2.2.2 Integrity

| Control | Implementation | Evidence |
|---------|---------------|----------|
| **Immutable Audit Log** | Append-only audit trail for all material actions | `src/internal/models/audit.go` |
| **Artifact Hashing** | All stored artifacts (XML, receipts) SHA-256 hashed | `src/internal/models/artifact.go` |
| **Digital Signatures** | Fiscalization requests signed with XAdES-BES | `src/pkg/fiscalization/client.go` |
| **Code Signing** | All production deployments verified | `docs/operations/change-management.md` |

#### 2.2.3 Availability

| Control | Implementation | Evidence |
|---------|---------------|----------|
| **High Availability** | Multi-AZ deployment with automatic failover | `docs/infrastructure/high-availability.md` |
| **Backups** | Daily automated backups with quarterly restore tests | `docs/policies/backup.md` |
| **SLA Targets** | 99.9% uptime commitment; incident response < 1 hour | `docs/operations/sla.md` |
| **Job Queue** | Retry mechanism for failed deliveries/fiscalizations | `src/internal/queue/` |

#### 2.2.4 Resilience

| Control | Implementation | Evidence |
|---------|---------------|----------|
| **Circuit Breakers** | AS4 and fiscalization clients with circuit breaker pattern | `src/pkg/as4/client.go` |
| **Rate Limiting** | API endpoints protected against abuse | `src/internal/service/auth.go` |
| **Graceful Degradation** | Fallback to PDF/email when eRačun unavailable | `src/internal/service/fallback.go` |

---

## 3. Organizational Security Measures

### 3.1 Policies and Procedures

| Policy | Status | Location |
|--------|--------|----------|
| Information Security Policy | Implemented | `docs/policies/information-security-policy.md` |
| Access Control Policy | Implemented | `docs/policies/access-control.md` |
| Data Retention Policy | Implemented | `docs/policies/retention.md` |
| Incident Response Plan | **This document** | `docs/security/incident-response-plan.md` |
| Breach Notification Procedure | **This document** | `docs/gdpr/breach-notification.md` |

### 3.2 Staff Training and Awareness

| Control | Frequency | Evidence |
|---------|-----------|----------|
| Security Awareness Training | Annual, upon hire | `docs/hr/training-records/` |
| GDPR Training | Annual, upon hire | `docs/hr/training-records/` |
| Phishing Simulations | Quarterly | `docs/security/phishing/` |
| Policy Acknowledgments | Signed annually | `docs/hr/acknowledgments/` |

### 3.3 Access Management

| Control | Implementation | Evidence |
|---------|---------------|----------|
| Role-Based Access Control | Enforced at API and database level | `src/internal/service/rbac.go` |
| Privileged Access | Requires MFA + approval; full audit trail | `src/policies/privileged-access.md` |
| Access Review | Quarterly access reviews | `docs/compliance/access-reviews/` |
| Offboarding | Access revoked within 24 hours | `docs/hr/offboarding-checklist.md` |

---

## 4. Testing and Assessment

### 4.1 Regular Security Testing

| Test Type | Frequency | Evidence Location |
|-----------|-----------|-------------------|
| Vulnerability Scanning | Weekly | `docs/security/scans/` |
| Penetration Testing | Annual (external) | `docs/security/pentest/` |
| Code Security Review | Per PR | Git commit history |
| Dependency Scanning | Per build | CI/CD logs |
| Configuration Audit | Monthly | `docs/operations/config-audit/` |

### 4.2 Disaster Recovery Testing

| Test Type | Frequency | Evidence Location |
|-----------|-----------|-------------------|
| Backup Restore Test | Quarterly | `docs/operations/backups/restore-test-` |
| Incident Response Drill | Semi-annual | `docs/security/incidents/drill-` |
| Failover Test | Semi-annual | `docs/operations/failover-test-` |

---

## 5. Data Breach Response Capability

### 5.1 Detection and Analysis

| Capability | Implementation |
|------------|----------------|
| **Anomaly Detection** | Monitoring alerts for unusual access patterns |
| **Log Analysis** | Centralized logging with 7-year retention |
| **SIEM Integration** | Real-time threat detection (planned Q2 2026) |

### 5.2 Containment and Eradication

| Capability | Implementation |
|------------|----------------|
| **Account Suspension** | Immediate suspension of compromised accounts |
| **Service Isolation** | Ability to isolate affected tenant(s) |
| **Backup Restoration** | Verified restore capability for all data types |

### 5.3 Notification and Communication

See [Breach Notification Procedure](breach-notification.md) for detailed timelines and templates.

---

## 6. Vendor and Third-Party Management

### 6.1 Processors

| Processor | Data Type | Safeguards | Review Frequency |
|-----------|-----------|------------|------------------|
| Cloud Provider (EU) | All data | GDPR-compliant DPA, EU-only processing | Annual |
| AS4 Gateway Partners | Invoice XML | eDelivery AS4 Profile compliance | Annual |

### 6.2 Supplier Security Assessments

| Category | Status | Evidence |
|----------|--------|----------|
| Initial Assessment | Partial | `docs/compliance/supplier-assessments/` |
| Ongoing Monitoring | Partial | `docs/compliance/supplier-monitoring/` |

**Blocker:** Complete assessments for all suppliers (Q2 2026)

---

## 7. Compliance with Other ISO27001 Controls

This Article 32 implementation maps to the following ISO27001:2022 controls:

- **A.8.24** Use of cryptography
- **A.8.13** Information backup
- **A.8.15** Logging
- **A.8.16** Monitoring activities
- **A.8.2** Privileged access rights
- **A.8.3** Information access restriction
- **A.6.3** Information security awareness, education and training

See `docs/iso27001/control-mapping.yaml` for full mapping.

---

## 8. Continuous Improvement

### 8.1 Review Schedule

| Review Type | Frequency | Responsibility |
|-------------|-----------|----------------|
| Security Measures Review | Annual | CISO |
| Risk Assessment | Annual or upon change | DPO |
| Incident Response Review | After each incident | CISO |
| Policy Updates | As needed, at least annually | Management |

### 8.2 Metrics

| Metric | Target | Current Status |
|--------|--------|----------------|
| Time to Detect Incidents | < 4 hours | TBD (T057 pending) |
| Time to Contain Incidents | < 1 hour | Documented in IRP |
| Time to Notify Supervisory Authority | < 72 hours | Documented in breach procedure |
| Security Training Completion | 100% | 60% (blocker: training curriculum) |
| Vulnerability Remediation (Critical) | < 48 hours | Automated checks in place |

---

## 9. Appendix: Evidence Checklist

For GDPR compliance verification, the following evidence shall be available:

- [ ] Approved Information Security Policy
- [ ] Risk Assessment documentation
- [ ] Data Protection Impact Assessment (DPIA)
- [ ] Data Processing Agreement with all processors
- [ ] Incident Response Plan (see separate document)
- [ ] Breach Notification Procedure (see separate document)
- [ ] Staff training records
- [ ] Access review logs
- [ ] Vulnerability scan reports
- [ ] Penetration test results
- [ ] Backup and restore test logs
- [ ] Incident log (including any data breaches)
- [ ] Data retention and deletion logs

---

## 10. Change History

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T043) |

---

**Approval Signatures:**

- [ ] CISO: _______________________ Date: _______
- [ ] DPO: _______________________ Date: _______
- [ ] Management: _______________________ Date: _______
