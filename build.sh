#!/usr/bin/env bash
# Builds the frontend, then one self-contained binary: bin/academy
set -euo pipefail
cd "$(dirname "$0")"

(cd frontend && bun install --frozen-lockfile && bun run build)
(cd backend && go build -o ../bin/academy ./cmd/server)

echo "built bin/academy ($(du -h bin/academy | cut -f1))"
