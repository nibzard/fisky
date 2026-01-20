# Certificate Alerts Schema

This document defines the database schema for certificate expiry alerts.

## Table: `certificate_alerts`

Stores alerts for certificates approaching expiry.

```sql
CREATE TABLE certificate_alerts (
    -- Primary key
    id TEXT PRIMARY KEY,

    -- Tenant ownership
    tenant_id TEXT NOT NULL,

    -- Certificate reference
    certificate_id TEXT NOT NULL,
    certificate_type TEXT NOT NULL, -- 'fiscalization', 'intermediary', 'tls', 'client_auth'

    -- Alert classification
    severity TEXT NOT NULL, -- 'critical', 'warning', 'notice', 'info'
    status TEXT NOT NULL, -- 'active', 'acked', 'resolved'

    -- Certificate expiry info
    not_after TIMESTAMP NOT NULL,
    days_until_expiry INTEGER NOT NULL,

    -- Alert content
    message TEXT NOT NULL,
    action_required TEXT NOT NULL,

    -- Timestamps
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    resolved_at TIMESTAMP,
    acked_at TIMESTAMP,

    -- Audit fields
    acked_by TEXT,
    resolved_by TEXT,

    -- Certificate details (denormalized for query efficiency)
    common_name TEXT NOT NULL,
    issuer TEXT NOT NULL,

    -- Indexes
    CONSTRAINT fk_certificate
        FOREIGN KEY (certificate_id)
        REFERENCES certificates(id)
        ON DELETE CASCADE,

    CONSTRAINT fk_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES tenants(id)
        ON DELETE CASCADE
);

-- Indexes for common queries
CREATE INDEX idx_certificate_alerts_tenant_status ON certificate_alerts(tenant_id, status);
CREATE INDEX idx_certificate_alerts_certificate ON certificate_alerts(certificate_id);
CREATE INDEX idx_certificate_alerts_severity ON certificate_alerts(severity, status);
CREATE INDEX idx_certificate_alerts_created_at ON certificate_alerts(created_at DESC);
CREATE INDEX idx_certificate_alerts_not_after ON certificate_alerts(not_after);
CREATE INDEX idx_certificate_alerts_type_status ON certificate_alerts(certificate_type, status);

-- Composite index for active alert lookups
CREATE INDEX idx_certificate_alerts_active ON certificate_alerts(status, severity DESC, days_until_expiry ASC) WHERE status = 'active';
```

## Index Usage

| Index | Purpose |
|-------|---------|
| `idx_certificate_alerts_tenant_status` | Querying active alerts for a tenant |
| `idx_certificate_alerts_certificate` | Finding existing alerts for a certificate |
| `idx_certificate_alerts_severity` | Platform-wide alert dashboards by severity |
| `idx_certificate_alerts_created_at` | Historical alert reports |
| `idx_certificate_alerts_not_after` | Sorting by expiry date |
| `idx_certificate_alerts_type_status` | Filtering by certificate type |
| `idx_certificate_alerts_active` | Optimized active alert queries |

## Alert Severity Levels

| Severity | Days Until Expiry | Action Required |
|----------|-------------------|-----------------|
| `critical` | ≤14 days | Immediate rotation required |
| `warning` | ≤30 days | Rotation should be in progress |
| `notice` | ≤60 days | Initiate rotation process |
| `info` | >60 days | General information |

## Alert Status Flow

```
active → acked → resolved
   ↓
resolved (certificate rotated or expired)
```

## Related Tables

- `certificates` - Stores certificate metadata
- `tenants` - Tenant information
- `audit_log` - Alert operations are logged

## Cleanup Policy

Resolved alerts older than 1 year should be archived or deleted:

```sql
DELETE FROM certificate_alerts
WHERE resolved_at IS NOT NULL
  AND resolved_at < NOW() - INTERVAL '1 year';
```
