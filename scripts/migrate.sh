#!/usr/bin/env bash
# Apply every migrations/*.sql file in order, in lexical (numeric) order.
# Runs psql INSIDE the Postgres container, so no host psql client is needed.
set -euo pipefail

CONTAINER="${PG_CONTAINER:-sharingpoc-pg}"
DB="${POSTGRES_DB:-sharingpoc}"
USER="${POSTGRES_USER:-postgres}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MIGRATIONS_DIR="${SCRIPT_DIR}/../migrations"

if ! docker ps --format '{{.Names}}' | grep -qx "$CONTAINER"; then
  echo "Postgres container '$CONTAINER' is not running. Run scripts/db-up.sh first." >&2
  exit 1
fi

shopt -s nullglob
files=("$MIGRATIONS_DIR"/*.sql)
if [[ ${#files[@]} -eq 0 ]]; then
  echo "No migration files found in $MIGRATIONS_DIR" >&2
  exit 1
fi

for f in "${files[@]}"; do
  echo ">> applying $(basename "$f")"
  docker exec -i "$CONTAINER" psql -v ON_ERROR_STOP=1 -U "$USER" -d "$DB" < "$f"
done

echo "Migrations applied."
