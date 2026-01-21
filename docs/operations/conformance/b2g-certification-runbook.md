# B2G Conformance Testing and Certification Runbook
## Fisky e-Racun Platform - FINA Central Platform Integration

**Document Version:** 1.0
**Last Updated:** 2026-01-21
**Next Review:** 2026-04-21 (quarterly)
**Owner:** Head of Compliance
**Classification:** Internal Use

---

## 1. Purpose and Scope

This runbook defines the steps to become a certified information intermediary for B2G e-invoicing with FINA's central platform for public procurement (javna nabava). It covers:

- Legal basis and requirements under NN 94/2018
- FINA onboarding and registration process
- Technical conformance testing
- Documentation and evidence requirements
- OSPD (Office of the State Prosecutor for Documents) integration
- Production go-live and ongoing maintenance

## 2. Legal Basis and Requirements

### 2.1 Applicable Law

- **Act on e-Invoicing in Public Procurement** (NN 94/2018)
- Defines FINA as the central information intermediary (central platform)
- Requires other intermediaries to connect to FINA's central platform
- Mandates structured electronic invoices (not PDF in email)

### 2.2 Service Scope

As a B2G intermediary, we provide:

1. **Invoice Exchange**: Send/receive e-invoices between suppliers and government buyers
2. **FINA Integration**: Connect to FINA's web services per technical specification
3. **Metadata Registration**: Publish supplier participant data
4. **Document Archival**: Store invoices per retention requirements

## 3. FINA Onboarding Process

### 3.1 Pre-Registration Checklist

Before starting FINA registration, ensure:

- [ ] Valid company OIB
- [ ] Qualified digital certificate for signing (for OSPD uploads)
- [ ] ISO27001 certificate (or plan to obtain)
- [ ] GDPR Article 32 documentation
- [ ] EU data residency commitment
- [ ] Technical implementation per FINA spec complete

### 3.2 Registration Steps

1. **Review Technical Specification**
   - Source: https://www.fina.hr/javne-usluge/e-racun-u-javnoj-nabavi/tehnicka-specifikacija/
   - Understand SOAP web service interface
   - Confirm support for UBL and CII formats
   - Review security requirements (TLS, signing)

2. **Contact FINA B2G Team**
   - Email: e-racun@fina.hr
   - Request onboarding package
   - Obtain test environment credentials

3. **Complete Registration Form**
   - Company details (name, OIB, address)
   - Contact person information
   - Technical contact information
   - Service scope declaration
   - Data processing agreement acceptance

4. **Upload Signed Documentation via OSPD**
   - Use advanced e-signature based on qualified certificate
   - Documents required (see Section 4)
   - Receive confirmation from FINA

5. **Receive Test Credentials**
   - Test environment endpoint access
   - Test certificates if required
   - Documentation on test cases

## 4. Required Documentation

### 4.1 Technical Documentation

- [ ] Technical specification compliance statement
- [ ] Security measures documentation (TLS versions, cipher suites)
- [ ] Certificate management procedures
- [ ] Data backup and recovery procedures
- [ ] Service availability commitments

### 4.2 Legal and Compliance Documentation

- [ ] ISO27001 certificate (scope covering B2G services)
- [ ] GDPR Article 32 security measures documentation
- [ ] EU-only data processing commitment statement
- [ ] Service scope statement (what B2G services are provided)
- [ ] Data processing agreement with FINA

### 4.3 Operational Documentation

- [ ] Contact information for technical issues
- [ ] Incident response procedures
- [ ] Service level objectives
- [ ] Maintenance window notifications

## 5. Technical Implementation Requirements

### 5.1 FINA Web Service Integration

The implementation must support FINA's B2G web services:

1. **Echo Service** (Ping)
   - Test connectivity
   - Verify endpoint accessibility

2. **SendB2GOutgoingInvoice Service**
   - Send invoices to government buyers
   - Support UBL 2.1 and UN/CEFACT CII D16B
   - Base64-encoded invoice envelope
   - ISO6523 participant identifiers (9934:OIB)

3. **GetB2GOutgoingInvoiceStatus Service**
   - Query invoice delivery status
   - Retrieve government buyer processing status

### 5.2 Message Format Requirements

- **UBL 2.1** with EN16931 and Croatian CIUS extensions
- **UN/CEFACT CII D16B** (optional, for inbound interoperability)
- CustomizationID: `urn:cen.eu:en16931:2017#compliant#urn:financijska-agencija.hr:profiles:2.1`
- ProfileID: `urn:financijska-agencija.hr:profiles:2.1`

### 5.3 Security Requirements

- TLS 1.2 or higher for HTTPS connections
- Approved cipher suites per FINA specification
- Certificate validation for all connections
- Message signing per PKI method requirements
- Secure credential storage

### 5.4 Identifier Format

Use ISO6523 participant identifiers:

- **Supplier ID**: `9934:<OIB>` (where OIB is 11 digits)
- **Buyer ID**: `9934:<Government_OIB>`
- **Additional IDs**: GLN (0088), JUS codes supported

## 6. Conformance Testing Process

### 6.1 Test Environment Setup

1. Configure service for FINA test environment
2. Obtain and install test certificates
3. Set up test data:
   - Sample supplier invoices
   - Government buyer test IDs
   - Valid OIBs for testing

### 6.2 Test Cases

Execute the following test cases per FINA's test plan:

#### TC-001: Echo Test
- **Purpose**: Verify connectivity
- **Steps**: Send echo message, verify response
- **Expected**: Echo response with same text
- **Evidence**: Log of request/response

#### TC-002: Send Valid UBL Invoice
- **Purpose**: Verify invoice submission
- **Steps**: Send valid UBL invoice to test buyer
- **Expected**: Acknowledgment with Accepted status
- **Evidence**: Request/response logs, FINA invoice ID

#### TC-003: Send Valid CII Invoice
- **Purpose**: Verify CII format support
- **Steps**: Send valid CII invoice to test buyer
- **Expected**: Acknowledgment with Accepted status
- **Evidence**: Request/response logs

#### TC-004: Invalid OIB Format
- **Purpose**: Verify validation
- **Steps**: Send invoice with invalid OIB
- **Expected**: Rejection with appropriate error code
- **Evidence**: Error response

#### TC-005: Missing Required Fields
- **Purpose**: Verify schema validation
- **Steps**: Send invoice missing required fields
- **Expected**: Rejection with field error details
- **Evidence**: Error response

#### TC-006: Status Query
- **Purpose**: Verify status retrieval
- **Steps**: Query status of sent invoice
- **Expected**: Current status returned
- **Evidence**: Status response

#### TC-007: Credit Note Support
- **Purpose**: Verify credit note handling
- **Steps**: Send credit note in UBL format
- **Expected**: Acknowledgment with Accepted status
- **Evidence**: Request/response logs

### 6.3 Test Evidence Collection

For each test case, capture:

- Request payload (SOAP envelope)
- Response payload
- Timestamps
- Message IDs
- Status codes
- Screenshots of test interface (if applicable)

Store evidence in: `docs/operations/conformance/b2g/test-results/`

### 6.4 Test Results Documentation

Create a test results document:

```markdown
# B2G Conformance Test Results - YYYY-MM-DD

## Environment
- FINA Test Endpoint: [URL]
- Test Date: [Date]
- Tester: [Name]

## Test Case Summary
| TC ID | Description | Status | Evidence |
|-------|-------------|--------|----------|
| TC-001 | Echo Test | PASS | [link] |
| TC-002 | Send Valid UBL Invoice | PASS | [link] |
...

## Detailed Results
[Per-test-case details with request/response samples]

## Issues and Resolutions
[Any deviations or issues encountered]

## Sign-off
Tester: _________________ Date: ______
Technical Lead: _________________ Date: ______
```

## 7. Registration Workflow

Our B2G registration workflow follows these steps:

### 7.1 Workflow States

```
initial → configuration → connection_test → documentation_ready
→ documentation_uploaded → pending_approval → registered
```

### 7.2 Step Details

**Step 1: Initial**
- Workflow initiated
- Tenant identified
- Requirements document provided

**Step 2: Configuration**
- Supplier OIB configured
- Additional identifier set (if applicable)
- Certificate serial number recorded
- Test environment configured

**Step 3: Connection Test**
- Echo test executed against FINA
- Test invoice sent
- Connectivity verified
- Results recorded

**Step 4: Documentation Ready**
- All required documents prepared:
  - Scope statement
  - GDPR statement
  - EU data residency commitment
  - ISO27001 certificate
  - Technical specification compliance
- Documents validated for signatures

**Step 5: Documentation Uploaded**
- Documents uploaded to OSPD
- Upload confirmations received
- Document checksums verified

**Step 6: Pending Approval**
- FINA review in progress
- Awaiting confirmation from FINA

**Step 7: Registered**
- Registration complete
- Tenant can send B2G invoices
- Production access granted

## 8. Production Go-Live

### 8.1 Pre-Production Checklist

- [ ] All conformance tests passed
- [ ] FINA approval received
- [ ] Production credentials received
- [ ] Production endpoint configured
- [ ] Production certificates installed
- [ ] Monitoring and alerting configured
- [ ] Support runbooks prepared
- [ ] Customer communication ready

### 8.2 Cutover Steps

1. **Configure Production Endpoint**
   - Update B2GConfig for production URLs
   - Switch from demo to prod environment
   - Verify TLS certificate chain

2. **Install Production Certificates**
   - Import FINA-issued certificates
   - Verify certificate validity period
   - Test certificate chain

3. **Run Smoke Tests**
   - Execute echo test
   - Send test invoice (if allowed)
   - Verify status query

4. **Enable Tenant Access**
   - Mark registration as complete
   - Enable B2G invoice sending for tenant
   - Notify tenant of go-live

5. **Monitor Initial Transactions**
   - Observe first 10 B2G invoices
   - Verify successful delivery
   - Check status query results

### 8.3 Post-Launch Actions

- [ ] Document first successful invoice
- [ ] Verify all monitoring working
- [ ] Confirm alert thresholds appropriate
- [ ] Update operations documentation
- [ ] Train support team

## 9. Ongoing Operations

### 9.1 Monitoring

Monitor the following metrics:

- Invoice submission success rate
- Invoice delivery success rate
- Response times for FINA web services
- Certificate expiry dates
- Error rates by type

### 9.2 Maintenance

**Certificate Rotation**
- Monitor expiry dates (60/30/14/7 day alerts)
- Coordinate with FINA for certificate updates
- Plan rotation during maintenance windows

**FINA Updates**
- Monitor for FINA specification changes
- Test updates in demo environment first
- Plan deployment for production

**Service Updates**
- Coordinate maintenance windows with FINA
- Provide advance notice to customers
- Document all changes

### 9.3 Incident Response

For FINA-related incidents:

1. **Detection**
   - Monitor for unusual error rates
   - Check FINA status page
   - Review alert notifications

2. **Assessment**
   - Determine scope (all tenants vs specific)
   - Identify root cause
   - Estimate impact

3. **Response**
   - Contact FINA support if needed
   - Implement workaround if available
   - Communicate status to affected tenants

4. **Recovery**
   - Verify service restored
   - Clear any backlog
   - Document incident

## 10. Evidence Storage and Retention

### 10.1 Evidence Location

- **Test Results**: `docs/operations/conformance/b2g/test-results/`
- **Registration Documents**: `docs/operations/conformance/b2g/registration/`
- **FINA Correspondence**: `docs/operations/conformance/b2g/correspondence/`
- **Certificates**: Secure vault (separate from repo)

### 10.2 Retention Period

- Test evidence: 6 years
- Registration documents: 6 years after de-registration
- FINA correspondence: 6 years
- Certificates: Until expired + 1 year

## 11. Contacts and References

### 11.1 FINA Contacts

- **B2G Team**: e-racun@fina.hr
- **Technical Support**: [To be provided]
- **Registration Inquiries**: [To be provided]

### 11.2 Internal Contacts

- **B2G Product Owner**: [To be assigned]
- **Engineering Lead**: [To be assigned]
- **Compliance Lead**: [To be assigned]
- **Security Lead**: [To be assigned]

### 11.3 References

- FINA Technical Specification: https://www.fina.hr/javne-usluge/e-racun-u-javnoj-nabavi/tehnicka-specifikacija/
- NN 94/2018 Act: Official Gazette
- EN16931: https://en.europa.eu/en16931
- UBL 2.1: https://docs.oasis-open.org/ubl/UBL-2.1.html
- CII D16B: https://unece.org/trade/cefact/UNLOCODE-Download

## 12. Appendix: Quick Reference

### 12.1 FINA Service Endpoints

| Environment | Echo | Send Invoice | Get Status |
|-------------|------|--------------|------------|
| Demo | [Demo URL] | [Demo URL] | [Demo URL] |
| Production | [Prod URL] | [Prod URL] | [Prod URL] |

### 12.2 Message Types

| Message Type | Description |
|--------------|-------------|
| EchoMsg | Test connectivity |
| SendB2GOutgoingInvoiceMsg | Submit invoice |
| GetB2GOutgoingInvoiceStatusMsg | Query status |

### 12.3 Status Codes

| Code | Description |
|------|-------------|
| 0 | Accepted |
| 100 | Invalid signature |
| 200 | System error |
| 300 | Invalid message format |

### 12.4 Document Types for Registration

| Type | Description |
|------|-------------|
| Scope Statement | Service scope declaration |
| GDPR Statement | GDPR Article 32 compliance |
| EU Residency | EU-only data commitment |
| ISO27001 | Information security certificate |
| Technical Spec | Technical compliance statement |
