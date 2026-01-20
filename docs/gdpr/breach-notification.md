# Breach Notification Procedure
## GDPR Articles 33 and 34 Compliance

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Next Review:** 2026-04-20
**Owner:** Data Protection Officer (DPO)
**Related Documents:**
- Incident Response Plan: `../security/incident-response-plan.md`
- GDPR Article 32 Security Measures: `article-32-security-measures.md`

---

## 1. Legal Framework

### 1.1 Article 33: Notification to Supervisory Authority

GDPR Article 33(1) states:

> "In the case of a personal data breach, the controller shall without undue delay and, where feasible, not later than 72 hours after having become aware of it, notify the personal data breach to the supervisory authority..."

### 1.2 Article 34: Communication to Data Subject

GDPR Article 34(1) states:

> "When the personal data breach is likely to result in a high risk to the rights and freedoms of natural persons, the controller shall communicate the personal data breach to the data subject without undue delay..."

---

## 2. Key Definitions

### 2.1 Personal Data Breach

A personal data breach means a breach of security leading to the accidental or unlawful destruction, loss, alteration, unauthorized disclosure of, or access to, personal data transmitted, stored or otherwise processed.

### 2.2 Becoming Aware

The controller is considered to have become aware when:
- A confirmed breach is detected internally
- A credible report is received from a third party
- A notification is received from a processor or partner

### 2.3 High Risk to Rights and Freedoms

Indicators of high risk include:
- Identity theft or fraud
- Financial loss
- Discrimination
- Reputational damage
- Loss of confidentiality of sensitive data (health, finances)
- Other significant economic or social disadvantage

---

## 3. Notification Decision Tree

```
                    Personal Data Breach Detected
                              │
                              ▼
                    ┌─────────────────────┐
                    │ Document incident    │
                    │ Start 72-hour clock │
                    └─────────────────────┘
                              │
                              ▼
                    ┌─────────────────────┐
                    │ Assess scope & risk │
                    └─────────────────────┘
                              │
                ┌─────────────┴─────────────┐
                │                           │
                ▼                           ▼
        ┌───────────────┐           ┌──────────────┐
        │ Risk to data  │           │ No risk or   │
        │ subjects?     │           │ low risk     │
        └───────────────┘           └──────────────┘
                │                           │
        ┌───────┴────────┐         ┌────────┴────────┐
        │ YES            │         │ NO              │
        │                │         │                 │
        ▼                ▼         ▼                 ▼
   ┌─────────┐    ┌──────────┐  ┌─────────┐   ┌──────────┐
   │ Notify  │    │ Notify   │  │ Notify  │   │ Document│
   │ AZOP    │    │ AZOP +   │  │ AZOP    │   │ internal│
   │ < 72h   │    │ subjects │  │ < 72h   │   │ only    │
   └─────────┘    │ < 72h    │  └─────────┘   └──────────┘
                  └──────────┘
```

---

## 4. Notification to AZOP (Article 33)

### 4.1 Timeline

| Milestone | Timeframe | Action |
|-----------|-----------|--------|
| Detection | 0 hours | Document incident, start clock |
| Initial Assessment | < 4 hours | Determine if breach occurred |
| Notification to AZOP | < 72 hours | Submit breach notification |
| Follow-up | As needed | Provide additional information |

**Important:** The 72-hour clock starts when the organization becomes aware of the breach, not when it is fully understood. It is better to notify with partial information than to miss the deadline.

### 4.2 Notification Content

Per GDPR Article 33(3), notification to AZOP must include:

| Information Element | Description | Source |
|---------------------|-------------|--------|
| **Nature of the breach** | What happened (e.g., unauthorized access, data exfiltration) | Incident report |
| **Categories of data subjects** | Types of people affected (e.g., customers, employees) | Database analysis |
| **Approximate number of data subjects** | Best estimate if exact number unknown | Impact assessment |
| **Categories of personal data** | Types of data (e.g., OIB, names, addresses, financial) | Data classification |
| **Approximate number of records** | Best estimate | Database analysis |
| **Likely consequences** | Potential impact on individuals | Risk assessment |
| **Measures taken** | What has been done to address the breach | Incident response log |
| **Measures proposed** | What will be done to address/prevent | Remediation plan |
| **Contact point** | How AZOP can obtain more information | DPO contact |

### 4.3 AZOP Contact Information

```yaml
# Croatian Personal Data Protection Agency (AZOP)
# Agencija za zaštitu osobnih podataka

agency:
  name: "Agencija za zaštitu osobnih podataka"
  name_en: "Croatian Personal Data Protection Agency"
  abbreviation: "AZOP"

contact:
  address: "Vlaska 78, 10000 Zagreb, Croatia"
  phone: "+385 1 4566 111"
  email: "azop@azop.hr"
  web: "https://azop.hr"

breach_notification:
  method: "Online form / Email"
  email: "oznaka.povrede@azop.hr"
  form: "https://azop.hr/oznaka-povrede-osobnih-podataka"
  24_7_contact: "+385 1 4566 111"  # For urgent breaches

documentation_requirements:
  - "Completed breach notification form"
  - "Incident report"
  - "Evidence of containment measures"
  - "Communication log"
```

### 4.4 Notification Template

**Subject:** GDPR Personal Data Breach Notification - [Company Name]

**To:** oznaka.povrede@azop.hr

**Date of Breach:** [YYYY-MM-DD]
**Date of Detection:** [YYYY-MM-DD HH:MM]
**Date of Notification:** [YYYY-MM-DD HH:MM]

---

**1. Nature of the Personal Data Breach**

[Brief description of what happened - e.g., "Unauthorized access to customer database due to compromised credentials"]

---

**2. Categories and Approximate Number of Data Subjects Concerned**

| Category | Approximate Number | Notes |
|----------|-------------------|-------|
| Customers | [Number] | [If known: which customer segments] |
| Employees | [Number] | [If applicable] |
| Other: [specify] | [Number] | [Details] |
| **Total** | **[Number]** | |

---

**3. Categories and Approximate Number of Personal Data Records Concerned**

| Data Category | Approximate Number | Description |
|---------------|-------------------|-------------|
| OIB (Personal ID) | [Number] | Croatian personal identification number |
| Names | [Number] | Full names |
| Contact details | [Number] | Email, phone, address |
| Financial data | [Number] | Invoice amounts, bank accounts |
| Other: [specify] | [Number] | [Details] |

---

**4. Likely Consequences of the Personal Data Breach**

[Assessment of potential impact - e.g., "Risk of identity theft", "Risk of financial fraud", "Reputational damage"]

---

**5. Measures Taken or Proposed to Address the Personal Data Breach**

| Measure | Status | Description |
|---------|--------|-------------|
| Containment | [Complete/In Progress] | [e.g., "Suspended compromised accounts"] |
| Investigation | [Complete/In Progress] | [e.g., "Forensic analysis ongoing"] |
| Notification to data subjects | [Yes/No/Planned] | [If applicable] |
| Technical remediation | [Complete/In Progress] | [e.g., "Patching vulnerability"] |
| Process improvements | [Complete/In Progress] | [e.g., "Additional monitoring"] |

---

**6. Contact Point for More Information**

**Data Protection Officer:**
- Name: [DPO Name]
- Email: [dpo@company.hr]
- Phone: [+385 XX XXX XXXX]

**Alternative Contact:**
- Name: [Backup Contact]
- Email: [backup@company.hr]

---

**7. Additional Information**

[Any other relevant information that may help AZOP understand the breach and the response]

---

### 4.5 Late Notification

If notification cannot be made within 72 hours:

1. **Document reasons** for delay (e.g., complexity of breach, ongoing investigation)
2. **Provide partial information** where possible
3. **Submit full notification** as soon as possible
4. **Include explanation** of delay in notification

Per GDPR Article 33(4): "The controller shall be able to demonstrate... that the notification was made without undue delay."

---

## 5. Communication to Data Subjects (Article 34)

### 5.1 When Required

Communication to data subjects is required **only if** the breach is **likely to result in a high risk** to their rights and freedoms.

**High Risk Indicators:**

| Indicator | Example | Applies to Fisky Platform? |
|-----------|---------|----------------------------|
| Identity theft | OIB + personal details exposed | YES |
| Financial fraud | Bank account + transaction data | YES |
| Discrimination | Special category data (not applicable) | NO |
| Reputational damage | Sensitive business data | MAYBE |
| Significant disadvantage | Loss of critical business data | MAYBE |

### 5.2 Exceptions (Article 34(3))

Communication to data subjects is **NOT required** if:

1. **Encryption or Pseudonymization** - Data was protected and key not exposed
2 **Post-remediation** - Measures taken prevent high risk
3. **Disproportionate effort** - Communication would require excessive effort and data subjects are better served by public communication

### 5.3 Notification Content

Per GDPR Article 34(2), communication to data subjects must include:

| Information Element | Description | Example |
|---------------------|-------------|---------|
| **Nature of breach** | What happened in clear language | "We detected unauthorized access to your account information" |
| **Likely consequences** | What could happen to them | "Your personal data may be exposed, potentially leading to identity theft" |
| **Measures taken** | What we've done to protect them | "We have suspended the affected accounts and enhanced security" |
| **Contact point** | How to get more information | "Contact our DPO at dpo@fisky.hr" |

### 5.4 Communication Method

| Method | When to Use | Notes |
|--------|-------------|-------|
| Direct email | Email addresses available | Must use secure channel |
| Registered mail | No email, or high sensitivity | Slower but more reliable |
| Public announcement | Large-scale breach, contact info unavailable | Must be clearly visible |
| Individual meeting | High-profile or high-risk cases | For VIP customers |

### 5.5 Notification Template

**Subject:** Important Security Notice Regarding Your Personal Data

**Dear [Customer Name],**

We are writing to inform you about a security incident that may have involved your personal data.

---

**What Happened**

On [date], we discovered that [clear description of breach - e.g., "an unauthorized person gained access to our customer database due to a security vulnerability"].

---

**What Information Was Affected**

The incident may have exposed the following types of information related to your account:
- [ ] Your OIB (personal identification number)
- [ ] Your name and contact details
- [ ] Your invoicing information
- [ ] Other: [specify]

---

**What We Are Doing**

We have taken the following actions to protect you:
1. [Immediate containment action - e.g., "Secured the affected systems"]
2. [Investigation action - e.g., "Engaged forensic experts to investigate"]
3. [Protective action - e.g., "Forced password resets for affected accounts"]
4. [Preventive action - e.g., "Enhanced our security monitoring"]

---

**What You Can Do**

As a precaution, we recommend:
1. [Action 1 - e.g., "Change your password if you use the same password elsewhere"]
2. [Action 2 - e.g., "Monitor your financial accounts for unusual activity"]
3. [Action 3 - e.g., "Be cautious of phishing attempts"]

---

**More Information**

If you have questions or concerns:
- **Data Protection Officer:** [DPO Name]
- **Email:** dpo@fisky.hr
- **Phone:** +385 XX XXX XXXX
- **Information:** [Link to FAQ page if available]

We sincerely apologize for any concern or inconvenience this may cause. We take the security of your personal data very seriously and are working to prevent similar incidents in the future.

Sincerely,

The Fisky Team

---

## 6. Documentation and Record Keeping

### 6.1 Internal Documentation

Even if a breach does not require notification to AZOP, it **must be documented** per GDPR Article 33(5):

| Document | Content | Retention |
|----------|---------|-----------|
| Breach Log | All breaches, including those not requiring notification | 10 years |
| Incident Report | Full investigation details | 10 years |
| Risk Assessment | Why notification was/was not required | 10 years |
| Decision Record | Who decided and rationale | 10 years |
| Communication Log | All notifications sent/received | 10 years |

### 6.2 Breach Register Template

```yaml
breach_register:
  - incident_id: "BREACH-2026-001"
    detected_at: "2026-01-20T10:30:00Z"
    reported_at: "2026-01-20T11:00:00Z"
    severity: "High"
    nature: "Unauthorized access to customer database"
    data_subjects_affected: 150
    data_categories:
      - "OIB"
      - "Names"
      - "Addresses"
    records_affected: 150
    high_risk_to_subjects: true
    azop_notified: true
    azop_notification_date: "2026-01-20T14:00:00Z"
    subjects_notified: true
    subjects_notification_date: "2026-01-20T16:00:00Z"
    containment_measures:
      - "Suspended compromised accounts"
      - "Rotated credentials"
    remediation_measures:
      - "Patched vulnerability CVE-2026-XXXX"
      - "Enhanced monitoring"
    status: "Closed"
    closed_at: "2026-01-25T17:00:00Z"
```

---

## 7. Coordination with Incident Response

### 7.1 IRT Roles in Breach Notification

| IRT Role | Breach Notification Responsibilities |
|----------|-------------------------------------|
| **Incident Commander** | Trigger notification process, coordinate timing |
| **DPO** | Assess notification requirements, prepare submissions |
| **Legal Counsel** | Review notification content, ensure legal compliance |
| **Technical Lead** | Provide accurate technical information for notifications |
| **Communications** | Draft and send communications to data subjects |

### 7.2 Timeline Integration

| Incident Response Phase | Breach Notification Activity |
|-------------------------|------------------------------|
| Detection | Document detection time (72h clock starts) |
| Analysis | Assess if personal data breach occurred |
| Containment | Document measures taken for notification |
| Eradication | Document remediation measures |
| Recovery | Prepare and submit notifications |
| Post-Incident | Complete breach register, lessons learned |

---

## 8. Data Processor Breaches

### 8.1 Processor Notification to Controller

Per GDPR Article 33(2), if a personal data breach occurs at a processor:

1. **Processor** must notify controller **without undue delay**
2. **Controller** then assesses notification requirements
3. **Controller** notifies AZOP (not processor directly, unless required by separate law)

### 8.2 Fisky as Controller

When Fisky uses subprocessors (cloud providers, AS4 gateways):

| Subprocessor | Notification Clause | Evidence |
|--------------|---------------------|----------|
| Cloud Provider | Contract requires breach notification within 24h | DPA |
| AS4 Gateway Partners | Contract requires breach notification within 24h | DPA |

---

## 9. Testing and Drills

### 9.1 Notification Drill Scenarios

| Scenario | Frequency | Last Run | Next Scheduled |
|----------|-----------|----------|----------------|
| Simulated data breach with AZOP notification | Semi-annual | TBD | Q3 2026 |
| Simulated high-risk breach with subject notification | Semi-annual | TBD | Q3 2026 |
| Late notification scenario | Annually | TBD | Q4 2026 |

### 9.2 Drill Evaluation Checklist

After each drill, evaluate:
- [ ] 72-hour deadline met
- [ ] All required information included in notification
- [ ] Correct authority contacted
- [ ] Decision to notify/not notify documented
- [ ] Subject notification (if required) sent appropriately
- [ ] Communication to affected stakeholders effective

---

## 10. Regulatory Contacts Reference

### 10.1 Croatian Authorities

| Authority | Purpose | Contact |
|-----------|---------|---------|
| **AZOP** | Data protection authority, breach notifications | oznaka.povrede@azop.hr |
| **CERT.hr** | Cybersecurity incidents | incident@cert.hr |
| **Police (cybercrime)** | Criminal matters requiring law enforcement | +385 1 9876 5432 |

### 10.2 Cross-Border Considerations

If data subjects from other EEA countries are affected:

| Consideration | Action |
|---------------|--------|
| One-Stop-Shop mechanism | AZOP coordinates with other national authorities |
| Non-EEA data subjects | May require notification to other authorities |
| International transfers | Additional compliance requirements may apply |

---

## 11. Document Control

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T043) |

---

**Related Documents:**
- Incident Response Plan: `../security/incident-response-plan.md`
- GDPR Article 32 Security Measures: `article-32-security-measures.md`
- ISO27001 Control Mapping: `../iso27001/control-mapping.yaml`

**Document Owner:** Data Protection Officer (DPO)

**Approved By:**
- [ ] DPO: _______________________ Date: _______
- [ ] Legal: _______________________ Date: _______
- [ ] Management: _______________________ Date: _______
