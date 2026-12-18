#!/usr/bin/env bash
set -euo pipefail
# Launches kk-sandbox-app under Keykaav runtime secret delivery with zero-downtime SIGHUP rotation.
: "${KEYKAAV_URL:?Set KEYKAAV_URL}"
: "${KEYKAAV_SERVICE_TOKEN_FILE:?Set KEYKAAV_SERVICE_TOKEN_FILE}"
ENV_FILE="${KEYKAAV_ENV_FILE:-/tmp/kk-sandbox-app.env}"
ADDR="${ADDR:-127.0.0.1:8088}"

export KEYKAAV_ENV_FILE="$ENV_FILE"
export ADDR="$ADDR"

exec keykaav run --watch   --server "$KEYKAAV_URL"   --project sandbox-api   --env production   --identity sandbox-app-svc   --token-file "$KEYKAAV_SERVICE_TOKEN_FILE"   --env-file "$ENV_FILE"   --signal HUP   --health-url "http://$ADDR/readyz"   -- ./kk-sandbox-app
