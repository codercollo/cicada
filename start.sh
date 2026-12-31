#!/usr/bin/env sh
set -eu

if [ -n "${DB_DSN:-}" ] && command -v migrate >/dev/null 2>&1; then
  migrate -path /app/db/migration -database "$DB_DSN" up
fi

exec /app/cicada "$@"