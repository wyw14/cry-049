#!/usr/bin/env bash
# Run both backend and frontend in dev mode.
set -euo pipefail
trap 'kill %1 %2 2>/dev/null || true' EXIT

(cd "$(dirname "$0")/.." && go run ./cmd/server) &
BACK_PID=$!
(cd "$(dirname "$0")/../web" && npx vite) &
FRONT_PID=$!

wait $BACK_PID $FRONT_PID
