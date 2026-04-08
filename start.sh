#!/bin/bash
set -e

# Start Next.js on port 3000 in background
cd /app/frontend
PORT=3000 node server.js &
NEXT_PID=$!
cd /app

# Conditional Litestream activation
if [ -n "$LITESTREAM_BUCKET" ]; then
  export DATA_DIR=${DATA_DIR:-/data}
  export LITESTREAM_PATH=${LITESTREAM_PATH:-dnd/dnd}
  echo "Litestream configured — restoring database if backup exists..."
  litestream restore -config /app/litestream.yml -if-db-not-exists -if-replica-exists ${DATA_DIR}/dnd.db || true
  echo "Starting with Litestream replication..."
  exec litestream replicate -config /app/litestream.yml -exec "run-app"
else
  echo "No Litestream config — running without backups"
  exec run-app
fi
