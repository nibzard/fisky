# Information Security Policy
## Fisky e-Račun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Next Review:** 2027-01-20
**Owner:** Chief Information Security Officer (CISO)
**Classification:** Public

---

## 1. Policy Statement

Fisky d.o.o. is committed to protecting the confidentiality, integrity, and availability of all information assets entrusted to us by our customers, employees, and partners. This Information Security Policy establishes the framework for ensuring information security across all aspects of the Fisky e-Račun platform.

### 1.1 Policy Objective

To establish, implement, maintain, and continually improve an Information Security Management System (ISMS) that:

1. Protects customer personal data in accordance with GDPR requirements
2. Ensures the security of financial and business data processed on the platform
3. Maintains availability of critical services to support business operations
4. Complies with applicable laws, regulations, and contractual obligations
5. Supports Fisky's certification as an information intermediary under Croatian law

---

## 2. Scope

This policy applies to:

- **All Fisky d.o.o. employees** regardless of role or level
- **All contractors and third parties** with access to Fisky systems or data
- **All information assets** owned, managed, or processed by Fisky
- **All systems and platforms** used to deliver Fisky services
- **All business processes** involving information handling

---

## 3. Principles

### 3.1 Information Security Principles

Fisky's information security is based on the following core principles:

| Principle | Description |
|-----------|-------------|
| **Confidentiality** | Information is accessible only to those authorized to have access |
| **Integrity** | Information is accurate and complete, and protected from unauthorized modification |
| **Availability** | Information and systems are available when needed |
| **Accountability** | All security-relevant actions are attributable to individuals |
| **Privacy by Design** | Data protection is considered in all system designs and processes |

### 3.2 Risk-Based Approach

Security measures are implemented based on a risk assessment considering:

- Likelihood and impact of threats
- Regulatory requirements
- Business impact
- Cost of implementation

---

## 4. Information Security Requirements

### 4.1 Asset Management

**All information assets must be:**

- Classified according to their sensitivity and criticality
- Inventoried and assigned an owner
- Protected according to their classification level

| Asset Class | Examples | Protection Requirements |
|-------------|----------|-------------------------|
| **Confidential** | Personal data, financial data, credentials | Encryption at rest and in transit; strict access controls |
| **Internal** | Internal documentation, meeting notes | Internal access only; no external sharing |
| **Public** | Marketing materials, website content | No specific protection |

### 4.2 Access Control

**Access to Fisky systems and data must be:**

- Granted based on the principle of least privilege
- Approved by the asset owner or line manager
- Documented and reviewed regularly
- Revoked immediately when no longer required

**Requirements:**

| Requirement | Detail |
|-------------|--------|
| **Authentication** | All users must authenticate with MFA |
| **Authorization** | Role-based access control (RBAC) enforced |
| **Session Management** | Sessions timeout after inactivity |
| **Privileged Access** | Requires approval and full audit logging |

### 4.3 Cryptography

**Cryptographic controls must be used to:**

- Protect confidential data in storage and transmission
- Verify the authenticity of data and communications
- Support digital signatures for fiscalization requirements

**Standards:**

| Use Case | Standard | Key Management |
|----------|----------|----------------|
| Data at Rest | AES-256 | Cloud KMS with HSM |
| Data in Transit | TLS 1.3 only | Certificate management |
| Digital Signatures | XAdES-BES | Certificate service (T029) |

### 4.4 Physical and Environmental Security

**As a cloud-native platform, physical security is provided by:**

- Cloud provider's EU-region data centers
- Physical access controls at cloud facilities
- Environmental controls (power, cooling, fire suppression)

**Fisky's responsibilities:**

- Ensure cloud provider maintains appropriate certifications
- Monitor cloud provider security posture
- Maintain physical security for any company devices

### 4.5 Operations Security

**Operational procedures must ensure:**

- Secure change management for all systems
- Separation of development, testing, and production environments
- Logging of all security-relevant events
- Regular backups and tested restoration procedures

**Requirements:**

| Procedure | Frequency | Responsibility |
|-----------|-----------|----------------|
| Backup | Daily | DevOps |
| Backup Restoration Test | Quarterly | DevOps |
| Vulnerability Scanning | Weekly | Security Team |
| Patch Management | As needed, critical within 48h | DevOps |
| Log Review | Continuous (automated alerts) | Security Team |

### 4.6 Communications Security

**All communications must:**

- Use encrypted channels (TLS 1.3)
- Protect sensitive data from interception
- Prevent unauthorized access to network infrastructure

**Requirements:**

- All external API communications use HTTPS with valid certificates
- Internal communications use VPN or private network
- No unencrypted transmission of personal data

### 4.7 System Acquisition, Development, and Maintenance

**Security must be integrated into:**

- Requirements gathering for all new features
- Development processes (secure coding practices)
- Testing (including security testing)
- Deployment and maintenance

**Secure Development Lifecycle (SDL) requirements:**

| Phase | Security Activities |
|-------|---------------------|
| Requirements | Security and privacy requirements defined |
| Design | Threat modeling, security architecture review |
| Implementation | Secure coding standards, code review |
| Testing | Security testing, vulnerability scanning |
| Deployment | Security approval, change management |
| Maintenance | Vulnerability management, patching |

### 4.8 Supplier Relationships

**All suppliers and third parties must:**

- Undergo security assessment before engagement
- Contractually commit to security requirements
- Be regularly monitored for compliance

**Processor Due Diligence:**

| Assessment Type | Frequency |
|-----------------|-----------|
| Initial Security Assessment | Before engagement |
| Ongoing Monitoring | Annually |
| Re-assessment | Every 2 years or upon change |

### 4.9 Incident Management

**All security incidents must be:**

- Detected and reported promptly
- Investigated and contained
- Documented and learned from

**Requirements:**

- Incident Response Plan maintained and tested
- Breaches reported to AZOP within 72 hours
- Incident log maintained for 10 years

See: Incident Response Plan (`../security/incident-response-plan.md`)

### 4.10 Information Security Awareness and Training

**All personnel must:**

- Complete security awareness training upon hire
- Complete annual refresher training
- Acknowledge understanding of security policies

**Training Topics:**

| Topic | Frequency | Status |
|-------|-----------|--------|
| Security Awareness | Annual | Planned (A.6.3 blocker) |
| GDPR Training | Annual | Planned (A.6.3 blocker) |
| Phishing Simulation | Quarterly | Planned |
| Role-Specific Training | Upon role change | Planned |

### 4.11 Business Continuity

**Fisky must maintain:**

- Business continuity plans for critical services
- Disaster recovery capabilities with defined RTO/RPO
- Regular testing of continuity and recovery procedures

**Targets:**

| Metric | Target |
|--------|--------|
| Recovery Time Objective (RTO) | < 4 hours |
| Recovery Point Objective (RPO) | < 24 hours |
| Availability SLA | 99.9% |

### 4.12 Compliance

**Fisky must comply with:**

- GDPR and Croatian data protection laws
- ISO/IEC 27001:2022 (certification target)
- Croatian e-Račun and fiscalization regulations
- EU data residency requirements (EU-only processing)

---

## 5. Roles and Responsibilities

### 5.1 Management

- **Approve** the Information Security Policy
- **Provide** resources for security implementation
- **Demonstrate** commitment to security

### 5.2 Chief Information Security Officer (CISO)

- **Develop** and maintain the ISMS
- **Implement** security policies and procedures
- **Monitor** compliance and manage security risks
- **Coordinate** incident response

### 5.3 Data Protection Officer (DPO)

- **Advise** on GDPR compliance
- **Monitor** compliance with data protection requirements
- **Act** as contact point for data subjects and AZOP
- **Coordinate** breach notifications

### 5.4 All Employees

- **Comply** with all security policies
- **Report** security concerns promptly
- **Complete** required security training
- **Protect** information assets they handle

### 5.5 Asset Owners

- **Classify** their information assets
- **Approve** access to their assets
- **Monitor** appropriate use of their assets

---

## 6. Compliance Monitoring

### 6.1 Internal Audit

**Internal security audits will be conducted:**

- At least annually for all critical systems
- Following any significant security incident
- Prior to major system changes

### 6.2 Management Review

**Top management will review the ISMS:**

- At least annually
- To ensure continuing suitability, adequacy, and effectiveness
- To identify opportunities for improvement

### 6.3 Continuous Improvement

**The ISMS will be continually improved through:**

- Security objectives and metrics
- Audit results and findings
- Incident reviews and lessons learned
- Technology and threat landscape changes

---

## 7. Policy Violation

**Violations of this policy may result in:**

- Disciplinary action (up to and including termination)
- Legal action (where laws have been broken)
- Civil liability (for damages caused)

**All violations must be reported to:**

- Line manager
- CISO (security@fisky.hr)
- DPO (dpo@fisky.hr)

---

## 8. Related Documents

| Document | Location | Owner |
|----------|----------|-------|
| Access Control Policy | `docs/policies/access-control.md` | CISO |
| Data Retention Policy | `docs/policies/retention.md` | DPO |
| Incident Response Plan | `docs/security/incident-response-plan.md` | CISO |
| GDPR Article 32 Security Measures | `docs/gdpr/article-32-security-measures.md` | DPO |
| Breach Notification Procedure | `docs/gdpr/breach-notification.md` | DPO |
| ISO27001 Control Mapping | `docs/iso27001/control-mapping.yaml` | CISO |

---

## 9. Document Control

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T043) |

---

## 10. Approval

This policy must be reviewed and approved by:

- [ ] **CEO/Management:** _______________________ Date: _______
- [ ] **CISO:** _______________________ Date: _______
- [ ] **DPO:** _______________________ Date: _______

---

**This Information Security Policy is effective from:** 2026-01-20

**Next review date:** 2027-01-20
