#!/bin/sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

if [ ! -s "$ROOT_DIR/.env" ]; then
  printf 'Missing or empty .env; copy config/.env.example to .env and set your values.\n' >&2
  exit 1
fi

exec docker compose \
  --env-file "$ROOT_DIR/.env" \
  -f "$ROOT_DIR/deploy/docker-compose.yaml" \
  up --build --detach --wait --quiet-build "$@"
