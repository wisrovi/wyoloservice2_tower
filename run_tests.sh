#!/usr/bin/env bash
set -euo pipefail

echo "Running wyoloservice2_tower Go unit tests in Docker..."
docker run --rm \
  -v "$(pwd):/app" \
  -w /app \
  golang:1.22-bookworm \
  bash -c "go test -v ./pkg/... ./cmd/wtower/..."
