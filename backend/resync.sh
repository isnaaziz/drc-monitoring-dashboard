#!/usr/bin/env bash
set -euo pipefail

# CONFIG - Adjust these variables according to your setup
PRIMARY_HOST=${PRIMARY_HOST:-"192.168.4.4"}
PRIMARY_PORT=${PRIMARY_PORT:-"5432"}
REPL_USER=${REPL_USER:-"replicator"}
PGDATA=${PGDATA:-"/var/lib/postgresql/17/data"}
PG_SERVICE=${PG_SERVICE:-"postgresql"}

echo "=== DRC Resync Started at $(date) ==="
echo "Primary Host: $PRIMARY_HOST:$PRIMARY_PORT"
echo "Replication User: $REPL_USER"
echo "PGDATA: $PGDATA"
echo "PostgreSQL Service: $PG_SERVICE"

# Stop local postgres
echo "Stopping PostgreSQL service..."
systemctl stop ${PG_SERVICE}

# Backup current data directory (optional safety measure)
if [ -d "${PGDATA}" ]; then
    BACKUP_DIR="${PGDATA}.backup.$(date +%Y%m%d_%H%M%S)"
    echo "Creating backup of current data directory: $BACKUP_DIR"
    mv "${PGDATA}" "$BACKUP_DIR" || {
        echo "Warning: Could not create backup, continuing with removal..."
        rm -rf "${PGDATA}"
    }
fi

# Create new data directory
echo "Creating new data directory..."
mkdir -p ${PGDATA}
chown postgres:postgres ${PGDATA}
chmod 700 ${PGDATA}

# Run basebackup as postgres user
echo "Starting pg_basebackup from primary..."
sudo -u postgres pg_basebackup \
    -h ${PRIMARY_HOST} \
    -p ${PRIMARY_PORT} \
    -U ${REPL_USER} \
    -D ${PGDATA} \
    -R \
    -P \
    -X stream \
    --checkpoint=fast \
    -v

# Start postgres
echo "Starting PostgreSQL service..."
systemctl start ${PG_SERVICE}

# Wait a moment and check status
sleep 5
if systemctl is-active --quiet ${PG_SERVICE}; then
    echo "=== DRC Resync completed successfully at $(date) ==="
    echo "PostgreSQL service is running"
else
    echo "ERROR: PostgreSQL service failed to start after resync"
    exit 1
fi
