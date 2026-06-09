#!/usr/bin/env bash
# Stop and remove the POC Postgres container.
# Pass --purge to also delete the data volume.
set -euo pipefail

CONTAINER="${PG_CONTAINER:-sharingpoc-pg}"
VOLUME="${PG_VOLUME:-sharingpoc-pgdata}"

if docker ps -a --format '{{.Names}}' | grep -qx "$CONTAINER"; then
  echo "Removing container '$CONTAINER'."
  docker rm -f "$CONTAINER" >/dev/null
else
  echo "Container '$CONTAINER' not found."
fi

if [[ "${1:-}" == "--purge" ]]; then
  echo "Removing data volume '$VOLUME'."
  docker volume rm "$VOLUME" >/dev/null 2>&1 || true
fi

echo "Done."
