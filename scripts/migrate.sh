#!/usr/bin/env bash
# Apply forward-only SQL migrations across services to the local Postgres.
set -euo pipefail

DB_URL="${DATABASE_URL:-postgres://scvn:scvn@localhost:5432/scvn?sslmode=disable}"
DIR="${1:-up}"

if [[ "$DIR" != "up" && "$DIR" != "down" ]]; then
  echo "usage: $0 [up|down]" >&2
  exit 2
fi

if ! command -v psql >/dev/null; then
  echo "psql is required (apt install postgresql-client / brew install libpq)" >&2
  exit 1
fi

apply() {
  local svc="$1"
  local mig_dir="$2"
  shopt -s nullglob
  if [[ "$DIR" == "down" ]]; then
    echo "down migrations are intentionally unsupported (forward-only schema)"
    return 1
  fi
  for f in "$mig_dir"/*.sql; do
    echo "==> $svc :: applying $(basename "$f")"
    psql "$DB_URL" -v ON_ERROR_STOP=1 -f "$f"
  done
}

apply api         apps/api/migrations
apply billing     services/billing/migrations
apply compliance  services/compliance/migrations

echo "migrations complete"
