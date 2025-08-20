#!/usr/bin/env bash
set -euo pipefail

IMAGE="sen:latest"

# Create .env template if missing
if [[ ! -f .env ]]; then
  cat > .env <<'EOT'
# Comma-separated endpoints (port optional, default 443)
TLS_ENDPOINTS=google.com:443,api.github.com:443

# Optional configs
INTERVAL=2m
TIMEOUT=5s
WARN_DAYS=14
CRITICAL_DAYS=7
PANIC_DAYS=3
DEDUP_HOURS=12

# Slack webhook (optional). If empty, logs only.
SLACK_WEBHOOK_URL=
EOT
  echo "[build] wrote .env (edit it if needed)."
fi

echo "[build] building image..."
docker build -t "$IMAGE" .

echo "[build] running container..."
docker run --rm --env-file .env "$IMAGE"
