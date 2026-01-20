# Backup and Recovery Policy
## Fisky e-Račun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Next Review:** 2026-07-20
**Owner:** DevOps Lead
**Classification:** Internal

---

## 1. Purpose

This policy establishes the requirements for backup and recovery of all Fisky e-Račun platform data and systems to ensure business continuity, data integrity, and compliance with legal and regulatory requirements.

### 1.1 Objectives

- Ensure data can be restored in the event of data loss, corruption, or disaster
- Maintain compliance with GDPR requirements for data availability and integrity
- Support ISO27001 control A.8.13 (Information backup)
- Enable recovery from security incidents without data loss

---

## 2. Scope

This policy applies to:

- All customer data stored in the Fisky platform
- Application data and configuration
- System logs and audit trails
- Code repositories and infrastructure configurations

---

## 3. Backup Requirements

### 3.1 Data Classification for Backup

| Data Type | Backup Frequency | Retention Period | Recovery Objective |
|-----------|------------------|------------------|-------------------|
| **Customer Data** | Daily | 6 years (per Croatian law) | RPO: 24h, RTO: 4h |
| **Audit Logs** | Real-time/Continuous | 7 years (ISO27001) | RPO: 1h, RTO: 2h |
| **System Configuration** | On change + Daily | 1 year | RPO: 24h, RTO: 2h |
| **Code Repositories** | Continuous (git) | Permanent | RPO: Immediate |
| **Immutable Artifacts** | On write + Daily | 10 years | RPO: 24h, RTO: 4h |

### 3.2 Backup Schedule

| Backup Type | Schedule | Retention | Location |
|-------------|----------|-----------|----------|
| **Full Backup** | Weekly (Sunday) | 12 weeks | EU-region cloud storage |
| **Incremental Backup** | Daily (other days) | 6 weeks | EU-region cloud storage |
| **Transaction Log Backup** | Hourly | 72 hours | EU-region cloud storage |
| **Long-term Archive** | Monthly | 6 years | Cold storage (EU region) |

### 3.3 Backup Storage Requirements

**All backups must:**

- Be stored in **EU-region only** (GDPR/Croatian law requirement)
- Be encrypted at rest using AES-256 or stronger
- Have redundant storage across multiple availability zones
- Be immutable (append-only, non-modifiable) once created
- Be hashed for integrity verification

**Storage Architecture:**

```
Production (EU Region)
    ↓
Primary Backup (EU Region, Hot Storage)
    ↓
Secondary Backup (EU Region, Warm Storage)
    ↓
Long-term Archive (EU Region, Cold Storage)
```

### 3.4 Backup Verification

**Integrity Checks:**

| Check Type | Frequency | Action on Failure |
|------------|-----------|-------------------|
| Hash Verification | After every backup | Re-run backup, alert DevOps |
| Automated Restore Test | Weekly | Alert DevOps, investigate |
| Manual Restore Test | Quarterly | Document results, remediate issues |
| Cross-region Replication Check | Daily | Alert if replication failed |

---

## 4. Recovery Requirements

### 4.1 Recovery Objectives

| System Category | RTO (Recovery Time Objective) | RPO (Recovery Point Objective) |
|-----------------|------------------------------|-------------------------------|
| **Production Services** | < 4 hours | < 24 hours |
| **Audit Trail** | < 2 hours | < 1 hour |
| **Customer Data** | < 4 hours | < 24 hours |
| **Infrastructure** | < 2 hours | < 24 hours |

### 4.2 Recovery Procedures

**Types of Recovery:**

| Recovery Type | Trigger | Procedure Location |
|---------------|---------|-------------------|
| **Single Item Recovery** | User requests restore | Runbook: `restore-single-item.md` |
| **Tenant Recovery** | Tenant-specific incident | Runbook: `restore-tenant.md` |
| **Full Disaster Recovery** | Complete system failure | Runbook: `disaster-recovery.md` |

### 4.3 Restore Testing

**Testing Schedule:**

| Test Type | Frequency | Scope | Success Criteria |
|-----------|-----------|-------|------------------|
| **Automated Test** | Weekly | Random sample of backups | 100% integrity check pass |
| **Functional Test** | Quarterly | Full restore to staging | System functional, data verified |
| **Disaster Drill** | Semi-annually | Full DR scenario | RTO/RPO targets met |

**Test Documentation:**

Each test must document:
- Test date and participants
- Backup version tested
- Restoration steps performed
- Verification results
- Issues identified and resolved
- Time to restore (actual vs target)

**Test Log Location:** `docs/operations/backups/restore-test-[YYYY]-[Q].md`

---

## 5. Backup and Recovery Responsibilities

| Role | Responsibilities |
|------|------------------|
| **DevOps Lead** | Overall ownership, policy compliance |
| **Site Reliability Engineer** | Daily backup operations, monitoring |
| **Security Engineer** | Backup encryption, access control |
| **Database Administrator** | Database backup procedures |
| **All Engineers** | Report backup issues immediately |

---

## 6. Backup Access and Security

### 6.1 Access Control

**Backup system access must:**

- Require privileged access approval
- Use MFA for all authentication
- Log all access attempts
- Be reviewed quarterly

**Access Levels:**

| Role | Read Access | Write/Modify | Delete |
|------|-------------|--------------|--------|
| **DevOps Lead** | Yes | Yes | No (immutable) |
| **SRE** | Yes | Yes | No (immutable) |
| **Security** | Yes | No | No |
| **Auditors** | Yes (read-only) | No | No |

### 6.2 Backup Encryption

**All backups must be encrypted:**

- **At Rest:** AES-256 or equivalent using cloud KMS
- **In Transit:** TLS 1.3 for backup transfers
- **Key Management:** Cloud provider KMS with HSM backing
- **Key Rotation:** Annual key rotation for new backups

### 6.3 Immutable Storage

**Backups must be stored using immutable (WORM) storage:**

- No modification possible after creation
- No deletion until retention period expires
- Tamper-evident (any access attempts logged)

---

## 7. Incident Response Integration

### 7.1 Backup Use in Incidents

Backups are critical for:

| Incident Type | Backup Use |
|---------------|------------|
| **Data Corruption** | Restore to last known good state |
| **Ransomware** | Restore from clean backup (do NOT pay ransom) |
| **Accidental Deletion** | Restore deleted items |
| **Data Breach** | Determine extent of exposure from historical data |

### 7.2 Backup Verification After Incidents

After any incident requiring restore:

1. Verify integrity of restored data
2. Confirm no malicious code in restored systems
3. Document restore process and results
3. Update incident response procedures if needed

---

## 8. Monitoring and Alerting

### 8.1 Backup Monitoring

**Metrics to Monitor:**

| Metric | Threshold | Alert Level |
|--------|-----------|-------------|
| Backup Success Rate | 100% | Critical if < 100% |
| Backup Duration | < 2 hours | Warning if > 2 hours |
| Backup Size | Expected range ± 20% | Warning if outside range |
| Replication Lag | < 1 hour | Warning if > 1 hour |

### 8.2 Alert Recipients

| Alert Type | Primary Recipient | Escalation |
|------------|-------------------|------------|
| Backup Failure | DevOps on-call | DevOps Lead after 1 hour |
| Restore Failure | DevOps on-call | DevOps Lead + CISO after 30 min |
| Integrity Check Failure | Security + DevOps | All after 15 min |

---

## 9. Documentation and Procedures

### 9.1 Required Documentation

| Document | Location | Owner | Update Frequency |
|----------|----------|-------|------------------|
| Backup Runbook | `docs/operations/backups/backup-runbook.md` | DevOps | Quarterly |
| Restore Runbook | `docs/operations/backups/restore-runbook.md` | DevOps | Quarterly |
| Test Results | `docs/operations/backups/restore-test-[date].md` | DevOps | Per test |
| Backup Log | Internal system | Automated | Continuous |

### 9.2 Runbook Contents

**Backup Runbook must include:**
- Step-by-step backup procedures
- Troubleshooting common issues
- Contact information for escalation
- Verification steps

**Restore Runbook must include:**
- Recovery procedures for each system
- Point-in-time recovery procedures
- Verification steps for different data types
- Rollback procedures if restore fails

---

## 10. Compliance and Audit

### 10.1 Regulatory Requirements

| Regulation | Requirement | How We Comply |
|------------|-------------|---------------|
| **GDPR** | Restore personal data if lost | Daily backups, 6-year retention |
| **Croatian e-Račun Law** | 6-year invoice retention | Invoice data retained 6 years |
| **ISO27001 A.8.13** | Backup copies created, stored, tested | This policy + testing |

### 10.2 Audit Evidence

**Evidence available for audit:**

- [ ] Backup schedules and configurations
- [ ] Backup execution logs (7 years)
- [ ] Restore test results and documentation
- [ ] Backup access logs
- [ ] Encryption and key management documentation
- [ ] EU-residency verification

---

## 11. Third-Party Backup Services

### 11.1 Cloud Provider Backup Services

**AWS/Azure/GCP Backup Services used:**

| Service | Data Type | Compliance Features |
|---------|-----------|---------------------|
| RDS/Azure Database Backup | Databases | EU region, encrypted, automated |
| S3 Blob Storage Backup | Object storage | Immutable, versioned |
| EBS/Azure Disk Snapshots | Volumes | Cross-AZ replication |

### 11.2 Cloud Provider SLA Compliance

**Verify cloud provider maintains:**
- 99.9% availability for backup services
- EU data residency for backup storage
- Security certifications (ISO27001, SOC 2)

---

## 12. Continuous Improvement

### 12.1 Metrics and KPIs

| Metric | Current Target | Actual Status | Updated |
|--------|---------------|---------------|---------|
| Backup Success Rate | 100% | To be measured | Monthly |
| Restore Test Success Rate | 100% | To be measured | Quarterly |
| Mean Time to Restore (MTTR) | < 4 hours | To be measured | Per test |
| Backup Storage Cost | Within budget | To be tracked | Monthly |

### 12.2 Quarterly Review

**Each quarter, review:**
- [ ] Backup and restore metrics
- [ ] Test results and lessons learned
- [ ] Cloud provider changes affecting backups
- [ ] Regulatory changes affecting retention
- [ ] Technology updates for backup/restore

---

## 13. Document Control

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T043) |

---

## 14. Related Documents

| Document | Location |
|----------|----------|
| Information Security Policy | `docs/policies/information-security-policy.md` |
| Incident Response Plan | `docs/security/incident-response-plan.md` |
| GDPR Article 32 Security Measures | `docs/gdpr/article-32-security-measures.md` |
| ISO27001 Control Mapping | `docs/iso27001/control-mapping.yaml` |

---

**Approved By:**
- [ ] DevOps Lead: _______________________ Date: _______
- [ ] CISO: _______________________ Date: _______
- [ ] Management: _______________________ Date: _______
