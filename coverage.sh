#!/usr/bin/env bash
set -euo pipefail

echo "Running wyoloservice2_tower Go coverage in Docker..."
docker run --rm \
  -v "$(pwd):/app" \
  -w /app \
  golang:1.22-bookworm \
  bash -c "go test -coverprofile=/tmp/coverage.out ./pkg/... ./cmd/wtower/... && go tool cover -func=/tmp/coverage.out"
