# Conformance Evidence Storage

This directory stores evidence for conformance testing with the Croatian Portal za testiranje sukladnosti.

## Directory Structure

```
evidence/
├── README.md                           # This file
├── iso27001/                           # ISO27001 certification evidence
│   ├── certificate.pdf                 # ISO27001 certificate
│   └── scope-statement.pdf             # Certification scope statement
├── gdpr/                               # GDPR Article 32 documentation
│   ├── article-32-pack.pdf             # Complete security measures pack
│   └── breach-notification-procedures.pdf
├── residency/                          # EU data residency evidence
│   └── eu-processing-statement.pdf
├── access/                             # Portal access evidence
│   ├── portal-screenshot.png           # Portal login screenshot
│   └── access-register-entry.pdf       # Authorization record
├── certificates/                       # Test certificates
│   └── demo-test-certs.zip             # Demo test certificates from Porezna
└── test-results/                       # Test execution evidence
    ├── optional-YYYY-MM-DD/            # Optional test results
    │   ├── portal-summary.png
    │   ├── test-cases/
    │   └── logs/
    └── final-YYYY-MM-DD/               # Final test results
        ├── portal-summary.png
        ├── confirmation.pdf
        └── logs/
```

## Retention Policy

- All evidence retained for 6 years from date of creation
- Sensitive copies stored in secure compliance vault
- Access logs maintained for all evidence access

## Upload Checklist

Before running optional conformance tests, ensure the following documentation is ready:

- [ ] ISO27001 certificate and scope statement
- [ ] GDPR Article 32 security measures documentation
- [ ] EU-only data processing statement
- [ ] Service scope statement (e-invoicing, fiscalization, MPS)
- [ ] Security contact list and incident response references
- [ ] Demo test certificates from Porezna

## Access Control

- Read access: Compliance Lead, Portal Administrator, Tester
- Write access: Portal Administrator only
- Audit logging enabled for all access
