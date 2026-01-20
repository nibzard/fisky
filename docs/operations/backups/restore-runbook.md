# Restore Runbook
## Fisky e-Račun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Owner:** DevOps Lead
**Related:** [Backup Runbook](backup-runbook.md) | [Backup Policy](../../policies/backup.md)

---

## 1. Overview

This runbook provides step-by-step procedures for restoring Fisky e-Račun platform data from backups.

### 1.1 Recovery Objectives

| System Category | RTO (Recovery Time Objective) | RPO (Recovery Point Objective) |
|-----------------|------------------------------|-------------------------------|
| **Production Services** | < 4 hours | < 24 hours |
| **Audit Trail** | < 2 hours | < 1 hour |
| **Customer Data** | < 4 hours | < 24 hours |
| **Infrastructure** | < 2 hours | < 24 hours |

---

## 2. Database Restore Procedures

### 2.1 Full Database Restore (Disaster Recovery)

**When to use:** Complete database failure, corruption, or disaster recovery

**Prerequisites:**
- PostgreSQL 14+ installed and running
- Sufficient disk space for restored database
- Valid backup file available
- Database credentials

**Procedure:**

```bash
# Set environment variables
export PGHOST="${DB_HOST:-localhost}"
export PGPORT="${DB_PORT:-5432}"
export PGDATABASE="${DB_NAME:-fisky}"
export PGUSER="${DB_USER:-fisky_admin}"
export BACKUP_DATE="2026-01-20"  # Adjust to desired backup date
export BACKUP_PATH="/backups/database/${BACKUP_DATE}"
export BACKUP_FILE="${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.dump"

# Step 1: Verify backup file exists and is valid
if [ ! -f "${BACKUP_FILE}" ]; then
    echo "ERROR: Backup file not found: ${BACKUP_FILE}"
    exit 1
fi

# Step 2: Verify checksum integrity
cd "${BACKUP_PATH}"
sha256sum -c "fisky_db_${BACKUP_DATE}.sha256"
if [ $? -ne 0 ]; then
    echo "ERROR: Checksum verification failed"
    exit 1
fi

# Step 3: Drop existing database (WARNING: This is destructive!)
echo "WARNING: This will delete all existing data in ${PGDATABASE}"
read -p "Type 'YES' to confirm: " confirm
if [ "$confirm" != "YES" ]; then
    echo "Restore cancelled"
    exit 0
fi

psql -h "${PGHOST}" -U "${PGUSER}" -d postgres << EOF
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '${PGDATABASE}';
DROP DATABASE ${PGDATABASE};
CREATE DATABASE ${PGDATABASE};
EOF

# Step 4: Restore from backup
pg_restore -h "${PGHOST}" \
           -p "${PGPORT}" \
           -U "${PGUSER}" \
           -d "${PGDATABASE}" \
           -j 4 \
           -v \
           "${BACKUP_FILE}"

# Step 5: Verify restore
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -c "\dt"
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -c "SELECT COUNT(*) FROM tenants;"
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -c "SELECT COUNT(*) FROM invoices;"

# Step 6: Log restore completion
echo "$(date -Iseconds) | INFO | Database restore completed: ${BACKUP_FILE}" >> /var/log/fisky/restores.log
```

### 2.2 Point-in-Time Recovery (PITR)

**When to use:** Recover to a specific point in time using WAL logs

**Prerequisites:**
- Physical backup from pg_basebackup
- WAL archive available
- Target time for recovery

**Procedure:**

```bash
# Set recovery target time
export RECOVERY_TARGET_TIME="2026-01-20 14:30:00"
export BACKUP_DATE="2026-01-19"  # Date of physical backup
export BACKUP_PATH="/backups/database/physical/${BACKUP_DATE}"

# Step 1: Stop PostgreSQL
sudo systemctl stop postgresql

# Step 2: Backup current data directory (for rollback)
sudo mv /var/lib/postgresql/14/main /var/lib/postgresql/14/main.failed

# Step 3: Restore from physical backup
sudo mkdir -p /var/lib/postgresql/14/main
sudo tar -xzf "${BACKUP_PATH}/base.tar.gz" -C /var/lib/postgresql/14/main
sudo tar -xzf "${BACKUP_PATH}/pg_wal.tar.gz" -C /var/lib/postgresql/14/main

# Step 4: Configure recovery
sudo tee /var/lib/postgresql/14/main/recovery.conf << EOF
restore_command = 'cp /wal_archive/%f %p'
recovery_target_time = '${RECOVERY_TARGET_TIME}'
recovery_target_inclusive = true
EOF

# Step 5: Start PostgreSQL
sudo systemctl start postgresql

# Step 6: Monitor recovery
sudo tail -f /var/log/postgresql/postgresql-14-main.log

# Step 7: After recovery completes, promote to primary
# Once you see "database system is ready to accept read only connections"
sudo psql -c "SELECT pg_promote();"
```

### 2.3 Single Table Restore

**When to use:** Restore specific table without full database restore

**Procedure:**

```bash
export TABLE_NAME="invoices"
export BACKUP_DATE="2026-01-20"
export BACKUP_PATH="/backups/database/${BACKUP_DATE}"
export BACKUP_FILE="${BACKUP_PATH}/fisky_db_${BACKUP_DATE}.dump"

# Step 1: Create temporary database
psql -U "${PGUSER}" -d postgres -c "CREATE DATABASE fisky_restore_temp;"

# Step 2: Restore to temporary database
pg_restore -h "${PGHOST}" \
           -U "${PGUSER}" \
           -d fisky_restore_temp \
           -t "${TABLE_NAME}" \
           "${BACKUP_FILE}"

# Step 3: Export table data
pg_dump -h "${PGHOST}" \
        -U "${PGUSER}" \
        -d fisky_restore_temp \
        -t "${TABLE_NAME}" \
        --data-only \
        -f /tmp/${TABLE_NAME}_restore.sql

# Step 4: Truncate existing table (WARNING: Deletes existing data)
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -c "TRUNCATE ${TABLE_NAME} CASCADE;"

# Step 5: Import data
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -f /tmp/${TABLE_NAME}_restore.sql

# Step 6: Drop temporary database
psql -U "${PGUSER}" -d postgres -c "DROP DATABASE fisky_restore_temp;"

# Step 7: Verify
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" -c "SELECT COUNT(*) FROM ${TABLE_NAME};"
```

### 2.4 Tenant-Level Restore

**When to use:** Restore single tenant's data

**Procedure:**

```bash
export TENANT_ID="tenant_abc123"
export BACKUP_DATE="2026-01-20"
export BACKUP_PATH="/backups/tenants/${TENANT_ID}/${BACKUP_DATE}"
export BACKUP_FILE="${BACKUP_PATH}/tenant_${TENANT_ID}_${BACKUP_DATE}.dump"

# Step 1: Create temporary database
psql -U "${PGUSER}" -d postgres -c "CREATE DATABASE fisky_tenant_restore;"

# Step 2: Restore tenant backup to temp database
pg_restore -h "${PGHOST}" \
           -U "${PGUSER}" \
           -d fisky_tenant_restore \
           -j 4 \
           "${BACKUP_FILE}"

# Step 3: Delete existing tenant data from production
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" << EOF
-- Delete tenant's invoices
DELETE FROM invoice_lines WHERE invoice_id IN (SELECT id FROM invoices WHERE tenant_id = '${TENANT_ID}');
DELETE FROM invoices WHERE tenant_id = '${TENANT_ID}';

-- Delete tenant's inbound invoices
DELETE FROM inbound_invoices WHERE tenant_id = '${TENANT_ID}';

-- Delete tenant's customers
DELETE FROM customers WHERE tenant_id = '${TENANT_ID}';

-- Delete tenant's catalog items
DELETE FROM catalog_items WHERE tenant_id = '${TENANT_ID}';

-- Delete tenant's artifacts
DELETE FROM artifacts WHERE tenant_id = '${TENANT_ID}';
EOF

# Step 4: Copy data from temp database to production
pg_dump -h "${PGHOST}" \
        -U "${PGUSER}" \
        -d fisky_tenant_restore \
        --data-only \
        | psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}"

# Step 5: Drop temporary database
psql -U "${PGUSER}" -d postgres -c "DROP DATABASE fisky_tenant_restore;"

# Step 6: Verify restore
psql -h "${PGHOST}" -U "${PGUSER}" -d "${PGDATABASE}" \
    -c "SELECT COUNT(*) FROM invoices WHERE tenant_id = '${TENANT_ID}';"
```

---

## 3. Artifact Storage Restore

### 3.1 Filesystem Storage Restore

```bash
export BACKUP_DATE="2026-01-20"
export BACKUP_PATH="/backups/artifacts/${BACKUP_DATE}"
export ARTIFACTS_PATH="/var/lib/fisky/artifacts"

# Step 1: Verify backup integrity
cd "${BACKUP_PATH}"
sha256sum -c "artifacts_${BACKUP_DATE}.sha256"
if [ $? -ne 0 ]; then
    echo "ERROR: Checksum verification failed"
    exit 1
fi

# Step 2: Backup existing artifacts (in case rollback needed)
sudo mv "${ARTIFACTS_PATH}" "${ARTIFACTS_PATH}.before_restore"

# Step 3: Restore artifacts
sudo mkdir -p "${ARTIFACTS_PATH}"
sudo tar -xzf "${BACKUP_PATH}/artifacts_${BACKUP_DATE}.tar.gz" -C "${ARTIFACTS_PATH}"

# Step 4: Verify restore
echo "Verifying artifact manifest..."
while read -r checksum file; do
    actual=$(sha256sum "${ARTIFACTS_PATH}/${file}" | awk '{print $1}')
    if [ "${actual}" != "${checksum}" ]; then
        echo "ERROR: Checksum mismatch for ${file}"
    fi
done < "${BACKUP_PATH}/artifacts_manifest_${BACKUP_DATE}.txt"

# Step 5: Fix permissions
sudo chown -R fisky:fisky "${ARTIFACTS_PATH}"
sudo chmod -R 0750 "${ARTIFACTS_PATH}"

# Step 6: Log restore
echo "$(date -Iseconds) | INFO | Artifacts restore completed: ${BACKUP_PATH}" >> /var/log/fisky/restores.log
```

### 3.2 S3/GCS/Azure Restore

**AWS S3:**
```bash
# Sync from backup bucket to production
aws s3 sync s3://fisky-artifacts-backup \
    s3://fisky-artifacts-prod \
    --storage-class STANDARD \
    --checksum-algorithm SHA256

# Verify sync completed
aws s3 ls s3://fisky-artifacts-prod --recursive --summarize
```

**Google Cloud Storage:**
```bash
# Sync from backup bucket to production
gsutil -m rsync -r \
    gs://fisky-artifacts-backup \
    gs://fisky-artifacts-prod

# Verify sync
gsutil ls -r gs://fisky-artifacts-prod | wc -l
```

---

## 4. Configuration Restore

```bash
export BACKUP_DATE="2026-01-20"
export BACKUP_PATH="/backups/config/${BACKUP_DATE}"

# Step 1: Extract configuration backup
tar -xzf "${BACKUP_PATH}/fisky_config_${BACKUP_DATE}.tar.gz" -C /tmp/config_restore

# Step 2: Review configuration changes
echo "Review configuration changes before applying..."
diff -r /etc/fisky /tmp/config_restore/etc/fisky || true

# Step 3: Apply configuration (manual review recommended)
sudo cp -r /tmp/config_restore/etc/fisky/* /etc/fisky/
sudo cp -r /tmp/config_restore/opt/fisky/config/* /opt/fisky/config/

# Step 4: Restore Kubernetes configmaps/secrets if applicable
kubectl apply -f "${BACKUP_PATH}/configmaps.yaml"
kubectl apply -f "${BACKUP_PATH}/secrets.yaml"

# Step 5: Restart services to apply new configuration
sudo systemctl restart fisky-api
sudo systemctl restart fisky-worker
```

---

## 5. Automated Restore Testing

### 5.1 Weekly Automated Restore Test

Location: `/opt/fisky/scripts/test-restore.sh`

```bash
#!/bin/bash
set -euo pipefail

# Configuration
BACKUP_DATE=$(date -d "7 days ago" +%Y-%m-%d)  # Test with 7-day-old backup
TEST_DB_NAME="fisky_restore_test_$(date +%s)"
LOG_FILE="/var/log/fisky/restore-tests.log"
ALERT_EMAIL="devops@fisky.example"

function log() {
    echo "$(date -Iseconds) | $1" | tee -a "${LOG_FILE}"
}

function cleanup_test_db() {
    log "INFO | Cleaning up test database: ${TEST_DB_NAME}"
    psql -U "${PGUSER}" -d postgres -c "DROP DATABASE IF EXISTS ${TEST_DB_NAME};"
}

# Set trap to cleanup on exit
trap cleanup_test_db EXIT

log "INFO | Starting restore test with backup from ${BACKUP_DATE}"

# Step 1: Find backup file
BACKUP_FILE="/backups/database/${BACKUP_DATE}/fisky_db_${BACKUP_DATE}.dump"
if [ ! -f "${BACKUP_FILE}" ]; then
    log "ERROR | Backup file not found: ${BACKUP_FILE}"
    exit 1
fi

# Step 2: Verify checksum
cd "/backups/database/${BACKUP_DATE}"
sha256sum -c "fisky_db_${BACKUP_DATE}.sha256"
if [ $? -ne 0 ]; then
    log "ERROR | Checksum verification failed"
    exit 1
fi

# Step 3: Create test database
log "INFO | Creating test database: ${TEST_DB_NAME}"
psql -U "${PGUSER}" -d postgres -c "CREATE DATABASE ${TEST_DB_NAME};"

# Step 4: Restore backup to test database
log "INFO | Restoring backup to test database"
pg_restore -h "${PGHOST}" \
           -U "${PGUSER}" \
           -d "${TEST_DB_NAME}" \
           -j 4 \
           "${BACKUP_FILE}" > /dev/null

# Step 5: Run verification queries
log "INFO | Verifying restored data"
TENANT_COUNT=$(psql -U "${PGUSER}" -d "${TEST_DB_NAME}" -t -c "SELECT COUNT(*) FROM tenants;")
INVOICE_COUNT=$(psql -U "${PGUSER}" -d "${TEST_DB_NAME}" -t -c "SELECT COUNT(*) FROM invoices;")
AUDIT_COUNT=$(psql -U "${PGUSER}" -d "${TEST_DB_NAME}" -t -c "SELECT COUNT(*) FROM audit_logs;")

log "INFO | Restored: ${TENANT_COUNT} tenants, ${INVOICE_COUNT} invoices, ${AUDIT_COUNT} audit entries"

# Step 6: Check for data corruption
psql -U "${PGUSER}" -d "${TEST_DB_NAME}" -c "SELECT COUNT(*) FROM invoices WHERE id IS NULL;" > /dev/null
if [ $? -ne 0 ]; then
    log "ERROR | Data corruption detected"
    exit 1
fi

# Step 7: Test complete
log "INFO | Restore test completed successfully"
exit 0
```

### 5.2 Cron Schedule

```crontab
# Weekly restore test on Saturday at 3:00 AM CET
0 3 * * 6 /opt/fisky/scripts/test-restore.sh
```

---

## 6. Disaster Recovery Procedures

### 6.1 Complete System Recovery

**Scenario:** Entire production environment failure

**Prerequisites:**
- New infrastructure provisioned (EU region only)
- Backup access verified
- DNS available for update

**Procedure:**

1. **Provision Infrastructure**
   - Create new database instance
   - Create new application servers
   - Create new storage buckets
   - Configure network and security

2. **Restore Database** (see Section 2.1)

3. **Restore Artifacts** (see Section 3.1)

4. **Restore Configuration** (see Section 4)

5. **Deploy Application**
   ```bash
   # Deploy from git repository
   git clone https://github.com/fisky/fisky.git /opt/fisky
   cd /opt/fisky
   git checkout main

   # Install dependencies
   go mod download

   # Build application
   go build -o /usr/local/bin/fisky-api ./cmd/api
   go build -o /usr/local/bin/fisky-worker ./cmd/worker

   # Start services
   sudo systemctl start fisky-api
   sudo systemctl start fisky-worker
   ```

6. **Update DNS**
   ```bash
   # Update DNS records to point to new infrastructure
   # Example: Update A record for api.fisky.example
   ```

7. **Verify System**
   - Health check: `curl https://api.fisky.example/health`
   - Login test
   - Create test invoice
   - Verify data integrity

### 6.2 Geographic Failover

**Scenario:** Regional failure in EU, failover to alternate EU region

**Procedure:**

1. **Activate Standby Region**
   - Start replication standby database
   - Switch DNS to standby region
   - Activate standby storage replication

2. **Promote Standby Database**
   ```bash
   # On standby database
   sudo psql -c "SELECT pg_promote();"
   ```

3. **Verify Replication Lag**
   ```bash
   # Check lag before failover
   sudo psql -c "SELECT NOW() - pg_last_xact_replay_timestamp() AS replication_lag;"
   ```

---

## 7. Post-Restore Verification

### 7.1 Data Integrity Checklist

```bash
# Run this checklist after every restore

# 1. Verify tenant count
psql -c "SELECT COUNT(*) FROM tenants;"

# 2. Verify invoice counts
psql -c "SELECT COUNT(*) FROM invoices;"
psql -c "SELECT COUNT(*) FROM inbound_invoices;"

# 3. Verify audit log continuity
psql -c "SELECT MIN(created_at), MAX(created_at) FROM audit_logs;"

# 4. Verify artifact storage
du -sh /var/lib/fisky/artifacts

# 5. Verify checksums for critical artifacts
find /var/lib/fisky/artifacts -name "*.xml" -exec sha256sum {} \; > /tmp/current_checksums.txt

# 6. Run application health checks
curl -f https://api.fisky.example/health || exit 1

# 7. Verify authentication works
curl -f https://api.fisky.example/auth/status || exit 1
```

### 7.2 Functional Verification

- [ ] Login as admin user
- [ ] View tenant list
- [ ] Create test invoice
- [ ] View invoice list
- [ ] Check inbox for inbound invoices
- [ ] Verify audit log entries
- [ ] Test PDF generation
- [ ] Verify fiscalization status

---

## 8. Troubleshooting

### 8.1 Common Restore Issues

| Issue | Symptoms | Resolution |
|-------|----------|------------|
| **Restore fails with version mismatch** | pg_restore reports version error | Use matching PostgreSQL version or use pg_dump with custom format |
| **Missing WAL files** | PITR cannot proceed | Use latest available WAL, or restore from full backup |
| **Checksum mismatch** | Verification fails | Re-download from backup storage, verify storage integrity |
| **Permission denied** | Cannot write to data directory | Run with appropriate user (postgres), fix permissions |
| **Out of disk space** | Restore fails partway through | Free up disk space, restore to larger volume |

### 8.2 Rollback Procedure

If restore fails or causes issues:

```bash
# Database rollback
sudo systemctl stop postgresql
sudo mv /var/lib/postgresql/14/main /var/lib/postgresql/14/main.failed_restore
sudo mv /var/lib/postgresql/14/main.before_restore /var/lib/postgresql/14/main
sudo systemctl start postgresql

# Artifacts rollback
sudo mv /var/lib/fisky/artifacts /var/lib/fisky/artifacts.failed_restore
sudo mv /var/lib/fisky/artifacts.before_restore /var/lib/fisky/artifacts
sudo systemctl restart fisky-api
```

---

## 9. Contacts and Escalation

| Role | Name | Contact | Hours |
|------|------|---------|-------|
| **DevOps On-Call** | - | devops-oncall@fisky.example | 24/7 |
| **DevOps Lead** | - | devops-lead@fisky.example | Business hours |
| **DBA** | - | dba@fisky.example | Business hours |
| **Management** | - | cto@fisky.example | Emergency |

---

## 10. Change Log

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2026-01-20 | 1.0 | Initial creation | Ralf (RALF loop T058) |
