# Incident Response Plan
## Fisky e-Račun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Next Review:** 2026-04-20 (quarterly)
**Owner:** Chief Information Security Officer (CISO)
**Classification:** Internal Use

---

## 1. Purpose and Scope

### 1.1 Purpose

This Incident Response Plan (IRP) establishes the procedures for detecting, responding to, and recovering from information security incidents that affect the Fisky e-Račun platform. This plan is designed to:

1. Minimize the impact of security incidents on data subjects and business operations
2. Ensure timely notification to authorities and affected individuals when required
3. Facilitate rapid recovery and learning from incidents
4. Maintain compliance with GDPR Article 32 and Article 33 requirements

### 1.2 Scope

This plan applies to:

- All Fisky d.o.o. employees and contractors
- All systems and data processed by the Fisky platform
- All tenant data (invoicing, fiscalization, personal data)
- Third-party service providers handling Fisky data

### 1.3 Incident Categories

| Category | Description | Examples | Severity |
|----------|-------------|----------|----------|
| **Data Breach** | Unauthorized access, disclosure, or loss of personal data | Database exfiltration, stolen credentials | Critical |
| **Service Disruption** | Loss of availability for production services | DDoS attack, infrastructure failure | High |
| **Malware** | Malicious software infection | Ransomware, trojan, virus | Critical |
| **Policy Violation** | Intentional or accidental violation of security policies | Unauthorized access, data mishandling | Medium |
| **Physical** | Physical security incident affecting IT assets | Stolen equipment, data center breach | High |

---

## 2. Incident Response Team

### 2.1 Core Incident Response Team (IRT)

| Role | Primary | Backup | Responsibilities |
|------|---------|--------|------------------|
| **Incident Commander** | CISO | CTO | Overall coordination, decision-making |
| **Technical Lead** | DevOps Lead | Senior Backend Engineer | Technical investigation, containment |
| **Legal Counsel** | External Legal | Backup External Lawyer | Legal assessment, regulatory communication |
| **Data Protection Officer** | DPO | CISO (acting) | GDPR compliance, breach notification |
| **Communications** | CEO | Marketing Lead | External communications, PR |
| **HR Representative** | HR Manager | CEO | Employee-related incidents |

### 2.2 Contact Information

**Note:** Actual contact details to be populated in secure, separate document.

```yaml
incident_command_team:
  - role: Incident Commander
    primary: [encrypted contact]
    backup: [encrypted contact]

emergency_contacts:
  - Croatian Data Protection Agency (AZOP): +385 1 1234 567
  - CERT.hr: incident@cert.hr
  - Police (cybercrime): +385 1 9876 5432
```

---

## 3. Incident Response Phases

### 3.1 Phase 1: Preparation

#### 3.1.1 Tools and Resources

| Resource | Purpose | Status |
|----------|---------|--------|
| SIEM/Logging Platform | Centralized log aggregation and alerting | Planned (T057) |
| Incident Response Platform | Ticket tracking, workflow management | Planned |
| Isolated Analysis Environment | Malware analysis, forensic investigation | N/A (cloud provider) |
| Backup Restoration Capability | Quick recovery from data corruption | Implemented (T038) |
| Communication Channels | Secure team communication during incident | Slack/Teams + Signal |

#### 3.1.2 Training and Drills

| Activity | Frequency | Last Completed | Next Scheduled |
|----------|-----------|----------------|----------------|
| IRT Training | Quarterly | TBD | Q2 2026 |
| Tabletop Exercise | Semi-annual | TBD | Q3 2026 |
| Technical Drill | Annual | TBD | Q4 2026 |
| Awareness Training | Annual | TBD | Q2 2026 (A.6.3 blocker) |

### 3.2 Phase 2: Detection and Analysis

#### 3.2.1 Detection Sources

| Source | What It Detects | Alert Threshold |
|--------|----------------|-----------------|
| Authentication Logs | Failed logins, unusual access patterns | >10 failures per IP per hour |
| Access Logs | Unauthorized access attempts | Any tenant_id mismatch |
| Application Logs | Application errors, anomalies | Error rate >5% |
| Infrastructure Metrics | Service availability, performance | >99.9% SLA breach |
| External Reports | Reports from users, third parties | Any report requiring investigation |

#### 3.2.2 Incident Triage

When a potential incident is identified:

1. **Initial Assessment** (15 minutes)
   - Gather basic facts: what, when, who, how many affected
   - Determine if it meets the definition of a security incident
   - Assign preliminary severity level

2. **Severity Classification**

| Severity | Criteria | Response Time |
|----------|----------|---------------|
| **Critical** | Large-scale data breach, ransomware, >1000 data subjects | Immediate (< 30 min) |
| **High** | Limited data breach, service disruption, <1000 data subjects | < 1 hour |
| **Medium** | Policy violation, minor service impact | < 4 hours |
| **Low** | False positive, no real impact | < 24 hours |

3. **IRT Activation**
   - Critical/High: Full IRT activation
   - Medium: Incident Commander + Technical Lead
   - Low: Technical Lead only

#### 3.2.3 Evidence Collection

Priority: Preserve evidence while minimizing disruption to operations.

| Evidence Type | Collection Method | Retention |
|---------------|-------------------|-----------|
| System Logs | Export from logging platform | 7 years |
| Database State | Point-in-time snapshot | Until incident closed |
| Network Traffic | Packet capture (if available) | 90 days |
| Memory Images | For compromised systems | As needed |
| Screenshots/Notes | Manual documentation | Permanent |

### 3.3 Phase 3: Containment, Eradication, and Recovery

#### 3.3.1 Containment Strategies

| Strategy | When to Use | Implementation |
|----------|-------------|----------------|
| **Account Suspension** | Compromised credentials | Disable user account, require password reset |
| **Service Isolation** | Ongoing active attack | Disable affected service temporarily |
| **Network Isolation** | Spreading malware | Block affected IPs/network segments |
| **Tenant Isolation** | Single-tenant breach | Disable specific tenant access |
| **Read-Only Mode** | Uncertain scope | Prevent mutations until investigation complete |

**Containment Decision Tree:**

```
Is the attack ongoing?
├─ Yes → Is the attacker authenticated?
│   ├─ Yes → Suspend accounts, rotate credentials
│   └─ No → Block IPs, enable rate limiting
└─ No → What's the scope?
    ├─ Single tenant → Tenant isolation
    ├─ Multiple tenants → Service isolation
    └─ Unknown → Read-only mode
```

#### 3.3.2 Eradication

1. **Identify Root Cause** - How did the incident occur?
2. **Remove Threat** - Delete malware, close vulnerabilities
3. **Sanitization** - Ensure no backdoors or persistence mechanisms
4. **Validation** - Verify threat is fully removed

#### 3.3.3 Recovery

| Step | Action | Target Time |
|------|--------|-------------|
| 1 | Restore from clean backup if needed | < 4 hours |
| 2 | Apply security patches to prevent recurrence | < 24 hours |
| 3 | Gradually restore services with monitoring | < 8 hours |
| 4 | Monitor for recurrence | 30 days |
| 5 | Document lessons learned | < 2 weeks |

### 3.4 Phase 4: Post-Incident Activity

#### 3.4.1 Notification Requirements

| Situation | Authority | Timeline | Template |
|-----------|-----------|----------|----------|
| Personal data breach | AZOP (Croatian DPA) | < 72 hours | `breach-notification-dpa.md` |
| High risk to data subjects | Affected individuals | Without delay | `breach-notification-individual.md` |
| Service disruption > 1 hour | All customers | Within 1 hour | `service-disruption-notification.md` |

#### 3.4.2 Documentation Requirements

Every incident must have:

1. **Incident Report** (complete within 48 hours)
   - Timeline of events
   - Root cause analysis
   - Impact assessment
   - Actions taken
   - Follow-up requirements

2. **Incident Log Entry** (in audit trail)
   - Incident ID
   - Type and severity
   - Affected systems/data
   - Resolution status

3. **Lessons Learned** (within 2 weeks)
   - What went well
   - What could be improved
   - Action items for prevention

---

## 4. Specific Incident Procedures

### 4.1 Data Breach Response

**Trigger:** Confirmed unauthorized access to, loss of, or disclosure of personal data.

**Immediate Actions:**
1. Activate full IRT
2. Assess scope (number of data subjects affected)
3. Begin containment (suspend accounts, isolate services)
4. Preserve evidence
5. Determine if AZOP notification is required (< 72 hour clock starts)

**Decision Tree for Notification:**
```
Does the breach pose a risk to data subjects?
├─ Yes → Notify AZOP (< 72 hours)
│   └─ High risk? → Also notify affected individuals
└─ No → Document internally, review if risk changes
```

### 4.2 Ransomware Response

**Trigger:** Detection of ransomware or malware encrypting data.

**Immediate Actions:**
1. **DO NOT PAY RANSOM** (following ENISA and law enforcement guidance)
2. Isolate affected systems immediately
3. Activate full IRT
4. Contact CERT.hr for assistance
5. Assess data exfiltration risk
6. Restore from clean backups
7. Report to law enforcement if applicable

### 4.3 Service Disruption Response

**Trigger:** Production service unavailable or degraded.

**Immediate Actions:**
1. Assess impact and scope
2. Check if security-related (could be attack)
3. Initiate failover if needed
4. Communicate with affected customers
5. Restore service using backup/redundancy
6. Investigate root cause

### 4.4 Unauthorized Access Attempt

**Trigger:** Detection of attempted unauthorized access.

**Immediate Actions:**
1. Block source IP/address
2. If successful breach, follow Data Breach procedure
3. If unsuccessful, document and enhance monitoring
4. Review access logs for related attempts
5. Consider proactive notification if pattern suggests organized threat

---

## 5. Communication Procedures

### 5.1 Internal Communication

| Situation | Channel | Frequency |
|-----------|---------|-----------|
| IRT Activation | Secure channel (Signal/encrypted) | Immediate |
| Status Updates | IRT channel | Hourly (active incident) |
| All-Hands | Email/all-hands meeting | For major incidents |
| Executive Summary | Email to leadership | Daily until resolved |

### 5.2 External Communication

| Audience | Spokesperson | Channel | Timing |
|----------|--------------|---------|--------|
| Customers | CEO/Communications | Email, status page | As appropriate |
| Media | CEO/Communications | Press release | If public interest |
| Authorities | Legal/DPO | Official channels | Per regulatory requirements |
| Data Subjects | DPO/Legal | Direct notification | If high risk |

**Communication Principles:**
1. **Accuracy over speed** - Don't speculate
2. **Transparency** - Be honest about what is known
3. **Consistency** - Single source of truth
4. **Empathy** - Acknowledge impact on customers

---

## 6. Integration with GDPR Requirements

### 6.1 Article 33: Notification to Supervisory Authority

**Requirements:**
- Notify AZOP without undue delay, and **where feasible, not later than 72 hours** after becoming aware
- Notification must include:
  - Nature of breach
  - Categories and approximate number of data subjects concerned
  - Categories and approximate number of personal data records concerned
  - Likely consequences
  - Measures taken or proposed to address
  - Contact point for more information

### 6.2 Article 34: Communication to Data Subject

**When Required:** Breach is likely to result in a **high risk to the rights and freedoms** of individuals.

**High Risk Indicators:**
- Identity theft or fraud
- Financial loss
- Discrimination
- Reputational damage
- Loss of confidentiality

**Notification Contents:**
- Clear description of breach
- Likely consequences
- Measures taken to address
- Contact point for more information

---

## 7. Continuous Improvement

### 7.1 Metrics

Track and review the following metrics quarterly:

| Metric | Target | Current |
|--------|--------|---------|
| Mean Time to Detect (MTTD) | < 4 hours | TBD (T057) |
| Mean Time to Contain (MTTC) | < 1 hour | Documented |
| Mean Time to Recover (MTTR) | < 8 hours | Based on drills |
| False Positive Rate | < 20% | TBD |
| Training Completion | 100% | 60% (A.6.3 blocker) |

### 7.2 Plan Review Schedule

| Review Type | Frequency | Next Review |
|-------------|-----------|-------------|
| Full IRP Review | Quarterly | 2026-04-20 |
| Contact Information Update | Monthly | 2026-02-20 |
| Lessons Learned Integration | After each incident | N/A |
| Regulatory Update Check | Annually | 2027-01-20 |

---

## 8. Appendix: Templates

### 8.1 Incident Report Template

```markdown
# Incident Report: [INC-YYYY-NNN]

**Date Detected:** [YYYY-MM-DD HH:MM]
**Date Reported:** [YYYY-MM-DD HH:MM]
**Reporter:** [Name]
**Severity:** [Critical/High/Medium/Low]
**Status:** [Open/Contained/Closed]

## Executive Summary
[Brief 2-3 sentence summary for management]

## Timeline
| Time | Event |
|------|-------|
| HH:MM | [Initial detection] |
| HH:MM | [IRT activated] |
| HH:MM | [Containment action] |
| ... | ... |

## Impact Assessment
- **Data Subjects Affected:** [Number]
- **Data Types Involved:** [OIB, names, addresses, etc.]
- **Systems Affected:** [List]
- **Business Impact:** [Description]

## Root Cause Analysis
[How and why the incident occurred]

## Actions Taken
1. [Containment actions]
2. [Eradication actions]
3. [Recovery actions]

## Notification Status
- [ ] AZOP notified (Date: ___________)
- [ ] Data subjects notified (Date: ___________)
- [ ] Customers notified (Date: ___________)

## Lessons Learned
[What went well, what could be improved]

## Follow-Up Actions
- [ ] [Action 1] - Owner: ___ - Due: ___
- [ ] [Action 2] - Owner: ___ - Due: ___
```

### 8.2 Quick Reference Card

```
┌─────────────────────────────────────────────────────────┐
│           INCIDENT RESPONSE QUICK REFERENCE              │
├─────────────────────────────────────────────────────────┤
│ 1. DETECT: Unusual activity in logs, alerts, reports    │
│ 2. ASSESS: What happened? How severe? Who is affected?  │
│ 3. CONTAIN: Suspend accounts, isolate services          │
│ 4. NOTIFY: IRT, DPO, Legal (if data breach)             │
│ 5. INVESTIGATE: Root cause, evidence collection         │
│ 6. ERADICATE: Remove threat, patch vulnerabilities      │
│ 7. RECOVER: Restore from backup, monitor                │
│ 8. DOCUMENT: Complete incident report                   │
│ 9. LEARN: Update procedures, prevent recurrence         │
├─────────────────────────────────────────────────────────┤
│ CRITICAL: Full IRT + AZOP < 72h + possibly notify users │
│ HIGH: IRT core + investigate + consider notification    │
│ MEDIUM: Technical lead + document                       │
│ LOW: Document and log                                   │
└─────────────────────────────────────────────────────────┘
```

---

## 9. Document Control

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T043) |

---

**Distribution:**
- Incident Response Team
- Executive Leadership
- Data Protection Officer
- Internal Audit

**Classification:** Internal Use

**Approved By:**
- [ ] CISO: _______________________ Date: _______
- [ ] CEO: _______________________ Date: _______
