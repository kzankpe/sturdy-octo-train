#!/usr/bin/env bash

set -euo pipefail

docker compose up -d postgres redis

echo "PostgreSQL and Redis are running."
echo
echo "Start API with:"
echo "  go run ./cmd/api"
echo
echo "Start worker with:"
echo "  go run ./cmd/worker"
