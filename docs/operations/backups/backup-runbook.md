# Backup Runbook
## Fisky e-Račun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Owner:** DevOps Lead
**Related:** [Restore Runbook](restore-runbook.md) | [Backup Policy](../../policies/backup.md)

---

## 1. Overview

This runbook provides step-by-step procedures for performing backups of all Fisky e-Račun platform data and systems.

### 1.1 Backup Components

| Component | Type | Frequency | Command |
|-----------|------|-----------|---------|
| **PostgreSQL Database** | Full + WAL | Daily (Full), Continuous (WAL) | `pg_dump` / `pg_basebackup` |
| **Immutable Artifacts** | Object Storage | Continuous (replication) | S3/GCP/Azure sync |
| **Application Config** | Git + Secret Store | On change | Git push + Secret backup |
| **SSL Certificates** | Key Export | Monthly | Key export + secure storage |

---

## 2. Database Backup Procedures

### 2.1 PostgreSQL Full Backup (Daily)

**Prerequisites:**
- PostgreSQL 14+ installed
- Sufficient disk space for backup files
- Backup destination configured (EU region only)

**Procedure:**

```bash
# Set environment variables
export PGHOST="${DB_HOST:-localhost}"
export PGPORT="${DB_PORT:-5432}"
export PGDATABASE="${DB_NAME:-fisky}"
export PGUSER="${DB_USER:-fisky_admin}"
export BACKUP_DATE=$(date +%Y-%m-%d)
export BACKUP_PATH="/backups/database/${BACKUP_DATE}"

# Create backup directory
mkdir -p "${BACKUP_PATH}"

# Execute full database backup with custom format
pg_dump -h "${PGHOST}" \
        -p "${PGPORT}" \
        -U "${PGUSER}" \
        -d "${PGDATABASE}" \
        -F c \
        -f "${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.dump" \
        -v

# Generate checksum for integrity verification
sha256sum "${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.dump" > "${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.sha256"

# Log backup completion
echo "$(date -Iseconds) | INFO | Database backup completed: ${BACKUP_PATH}" >> /var/log/fisky/backups.log
```

**Verification:**

```bash
# Verify backup file was created
if [ ! -f "${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.dump" ]; then
    echo "ERROR: Backup file not created"
    exit 1
fi

# Verify checksum integrity
cd "${BACKUP_PATH}"
sha256sum -c "fisky_db_${BACKUP_DATE}.sha256"
if [ $? -ne 0 ]; then
    echo "ERROR: Checksum verification failed"
    exit 1
fi

# Verify backup can be restored (dry-run)
pg_restore -l "${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.dump" > /dev/null
if [ $? -ne 0 ]; then
    echo "ERROR: Backup file is corrupted"
    exit 1
fi
```

### 2.2 PostgreSQL Physical Backup (Weekly)

For faster recovery and point-in-time recovery (PITR):

```bash
export BACKUP_DATE=$(date +%Y-%m-%d)
export BACKUP_PATH="/backups/database/physical/${BACKUP_DATE}"

# Create physical backup using pg_basebackup
pg_basebackup -h "${PGHOST}" \
              -p "${PGPORT}" \
              -U "${PGUSER}" \
              -D "${BACKUP_PATH}" \
              -F t \
              -z \
              -P \
              -X stream \
              -c fast

# Generate manifest
cat > "${BACKUP_PATH}/backup-manifest.txt" << EOF
Backup Date: ${BACKUP_DATE}
Backup Type: Physical (pg_basebackup)
PostgreSQL Version: $(pg_config --version)
Hostname: $(hostname)
Checksums:
$(find "${BACKUP_PATH}" -type f -exec sha256sum {} \;)
EOF
```

### 2.3 Tenant-Level Backup (On-Demand)

For exporting a single tenant's data:

```bash
# Usage: ./backup-tenant.sh <tenant_id>
TENANT_ID=$1
export BACKUP_DATE=$(date +%Y-%m-%d)
export BACKUP_PATH="/backups/tenants/${TENANT_ID}/${BACKUP_DATE}"

mkdir -p "${BACKUP_PATH}"

# Export tenant-specific data
pg_dump -h "${PGHOST}" \
        -p "${PGPORT}" \
        -U "${PGUSER}" \
        -d "${PGDATABASE}" \
        -t "invoices" \
        -t "inbound_invoices" \
        -t "customers" \
        -t "catalog_items" \
        -t "audit_logs" \
        -t "artifacts" \
        -T "tenants" \
        -T "users" \
        --where="tenant_id = '${TENANT_ID}'" \
        -F c \
        -f "${BACKUP_PATH}/tenant_${TENANT_ID}_${BACKUP_DATE}.dump"
```

---

## 3. Artifact Storage Backup

### 3.1 Filesystem Storage Backup

```bash
export ARTIFACTS_PATH="/var/lib/fisky/artifacts"
export BACKUP_DATE=$(date +%Y-%m-%d)
export BACKUP_PATH="/backups/artifacts/${BACKUP_DATE}"

# Create archive of all artifacts
tar -czf "${BACKUP_PATH}/artifacts_${BACKUP_DATE}.tar.gz" \
      -C "${ARTIFACTS_PATH}" \
      .

# Generate checksum
sha256sum "${BACKUP_PATH}/artifacts_${BACKUP_DATE}.tar.gz" > \
    "${BACKUP_PATH}/artifacts_${BACKUP_DATE}.sha256"

# Generate file manifest
find "${ARTIFACTS_PATH}" -type f -exec sha256sum {} \; > \
    "${BACKUP_PATH}/artifacts_manifest_${BACKUP_DATE}.txt"
```

### 3.2 S3/GCS/Azure Replication

For cloud storage, enable cross-region replication:

**AWS S3:**
```bash
# Create replication rule
aws s3api put-bucket-replication \
    --bucket fisky-artifacts-prod \
    --replication-configuration file://replication-config.json

# Verify replication status
aws s3api get-bucket-replication \
    --bucket fisky-artifacts-prod
```

**Google Cloud Storage:**
```bash
# Configure object versioning and lifecycle
gsutil versioning set on gs://fisky-artifacts-prod

# Enable nearline storage for older objects
gsutil lifecycle set lifecycle-config.json gs://fisky-artifacts-prod
```

---

## 4. Configuration Backup

### 4.1 Application Configuration

```bash
export BACKUP_DATE=$(date +%Y-%m-%d)
export BACKUP_PATH="/backups/config/${BACKUP_DATE}"

mkdir -p "${BACKUP_PATH}"

# Backup configuration files
tar -czf "${BACKUP_PATH}/fisky_config_${BACKUP_DATE}.tar.gz" \
    /etc/fisky/ \
    /opt/fisky/config/ \
    /opt/fisky/.env \
    2>/dev/null

# Backup from config management system
kubectl get configmaps -n fisky -o yaml > "${BACKUP_PATH}/configmaps.yaml"
kubectl get secrets -n fisky -o yaml > "${BACKUP_PATH}/secrets.yaml"
```

### 4.2 Certificate Backup

```bash
export BACKUP_DATE=$(date +%Y-%m-%d)
export BACKUP_PATH="/backups/certificates/${BACKUP_DATE}"

mkdir -p "${BACKUP_PATH}"

# Export certificates (requires access to certificate storage)
# This is an example - actual commands depend on your HSM/KMS

# For filesystem-based certificates:
tar -czf "${BACKUP_PATH}/certificates_${BACKUP_DATE}.tar.gz" \
    -C /etc/fisky/certs \
    .

# Encrypt the backup
gpg --encrypt --recipient "backup@fisky.example" \
    "${BACKUP_PATH}/certificates_${BACKUP_DATE}.tar.gz"

# Secure delete original
shred -u "${BACKUP_PATH}/certificates_${BACKUP_DATE}.tar.gz"
```

---

## 5. Automated Backup Scripts

### 5.1 Daily Backup Script

Location: `/opt/fisky/scripts/backup-daily.sh`

```bash
#!/bin/bash
set -euo pipefail

# Configuration
BACKUP_ROOT="/backups"
RETENTION_DAYS=90
LOG_FILE="/var/log/fisky/backups.log"

function log() {
    echo "$(date -Iseconds) | $1" | tee -a "${LOG_FILE}"
}

function cleanup_old_backups() {
    local path=$1
    local days=$2
    log "INFO | Cleaning up backups older than ${days} days in ${path}"
    find "${path}" -type f -mtime +${days} -delete
    find "${path}" -type d -empty -delete
}

# Main backup flow
log "INFO | Starting daily backup"

# Database backup
log "INFO | Backing up database"
/opt/fisky/scripts/backup-database.sh || {
    log "ERROR | Database backup failed"
    exit 1
}

# Artifacts backup
log "INFO | Backing up artifacts"
/opt/fisky/scripts/backup-artifacts.sh || {
    log "ERROR | Artifacts backup failed"
    exit 1
}

# Configuration backup
log "INFO | Backing up configuration"
/opt/fisky/scripts/backup-config.sh || {
    log "ERROR | Configuration backup failed"
    exit 1
}

# Cleanup old backups
cleanup_old_backups "${BACKUP_ROOT}/database" ${RETENTION_DAYS}
cleanup_old_backups "${BACKUP_ROOT}/artifacts" ${RETENTION_DAYS}
cleanup_old_backups "${BACKUP_ROOT}/config" ${RETENTION_DAYS}

log "INFO | Daily backup completed successfully"
```

### 5.2 Cron Configuration

Add to crontab (`crontab -e`):

```crontab
# Fisky e-Račun Backup Schedule
# Daily backup at 2:00 AM CET
0 2 * * * /opt/fisky/scripts/backup-daily.sh

# Weekly full physical backup on Sunday at 3:00 AM CET
0 3 * * 0 /opt/fisky/scripts/backup-physical.sh

# Monthly certificate backup on 1st at 4:00 AM CET
0 4 1 * * /opt/fisky/scripts/backup-certificates.sh
```

---

## 6. Troubleshooting

### 6.1 Common Issues

| Issue | Symptoms | Resolution |
|-------|----------|------------|
| **Insufficient disk space** | Backup fails with "No space left" | Check disk usage, clean old backups, expand storage |
| **Database connection refused** | pg_dump fails with connection error | Verify PostgreSQL is running, check credentials |
| **Checksum mismatch** | Verification fails | Re-run backup, check storage integrity |
| **Permission denied** | Cannot write to backup directory | Verify user permissions, check directory ownership |

### 6.2 Recovery Procedures

If backup fails:

1. Check log file: `tail -f /var/log/fisky/backups.log`
2. Verify disk space: `df -h`
3. Verify database connectivity: `pg_isready`
4. Verify backup directory exists and is writable: `ls -la /backups`
5. Re-run backup manually to identify specific error

---

## 7. Backup Verification

### 7.1 Automated Integrity Check

Run weekly:

```bash
#!/bin/bash
BACKUP_ROOT="/backups"
ALERT_EMAIL="devops@fisky.example"

function check_backup_integrity() {
    local backup_file=$1
    local checksum_file="${backup_file}.sha256"

    if [ ! -f "${checksum_file}" ]; then
        echo "WARNING | Checksum file missing: ${checksum_file}"
        return 1
    fi

    sha256sum -c "${checksum_file}"
    return $?
}

# Check all backups from past 7 days
find "${BACKUP_ROOT}" -name "*.sha256" -mtime -7 | while read checksum; do
    backup="${checksum%.sha256}"
    if ! check_backup_integrity "${backup}"; then
        echo "CRITICAL | Backup integrity check failed: ${backup}" | \
            mail -s "Backup Integrity Failure" "${ALERT_EMAIL}"
    fi
done
```

### 7.2 Weekly Restore Test

See [Restore Runbook](restore-runbook.md) for automated restore test procedures.

---

## 8. Contacts and Escalation

| Role | Name | Contact | Hours |
|------|------|---------|-------|
| **DevOps On-Call** | - | devops-oncall@fisky.example | 24/7 |
| **DevOps Lead** | - | devops-lead@fisky.example | Business hours |
| **DBA** | - | dba@fisky.example | Business hours |

---

## 9. Change Log

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T058) |
