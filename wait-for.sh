#!/usr/bin/env sh
set -eu

host="${1:?host required}"
port="${2:?port required}"
timeout="${3:-30}"

deadline=$(( $(date +%s) + timeout ))
while ! nc -z "$host" "$port" >/dev/null 2>&1; do
  if [ "$(date +%s)" -ge "$deadline" ]; then
    echo "timed out waiting for ${host}:${port}" >&2
    exit 1
  fi
  sleep 1
done