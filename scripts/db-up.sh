#!/usr/bin/env bash
# Start a PostgreSQL container for the sharing POC.
# Idempotent: starts the existing container if it already exists.
set -euo pipefail

CONTAINER="${PG_CONTAINER:-sharingpoc-pg}"
IMAGE="${PG_IMAGE:-postgres:17}"
VOLUME="${PG_VOLUME:-sharingpoc-pgdata}"
PORT="${PG_PORT:-5432}"
DB="${POSTGRES_DB:-sharingpoc}"
USER="${POSTGRES_USER:-postgres}"
PASS="${POSTGRES_PASSWORD:-postgres}"

if docker ps -a --format '{{.Names}}' | grep -qx "$CONTAINER"; then
  echo "Container '$CONTAINER' already exists — starting it."
  docker start "$CONTAINER" >/dev/null
else
  echo "Creating container '$CONTAINER' from $IMAGE on port $PORT."
  docker run -d \
    --name "$CONTAINER" \
    -e POSTGRES_DB="$DB" \
    -e POSTGRES_USER="$USER" \
    -e POSTGRES_PASSWORD="$PASS" \
    -p "${PORT}:5432" \
    -v "${VOLUME}:/var/lib/postgresql/data" \
    "$IMAGE" >/dev/null
fi

echo -n "Waiting for Postgres to be ready"
for _ in $(seq 1 60); do
  if docker exec "$CONTAINER" pg_isready -U "$USER" -d "$DB" >/dev/null 2>&1; then
    echo " — ready."
    echo
    echo "DATABASE_URL=postgres://${USER}:${PASS}@localhost:${PORT}/${DB}?sslmode=disable"
    exit 0
  fi
  echo -n "."
  sleep 1
done

echo " — timed out." >&2
exit 1
