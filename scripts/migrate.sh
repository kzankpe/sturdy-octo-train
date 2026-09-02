#!/usr/bin/env bash

set -euo pipefail

if ! command -v migrate >/dev/null 2>&1; then
    echo "Error: migrate command is not installed."
    echo "Install golang-migrate first."
    exit 1
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
    echo "Error: DATABASE_URL is not set."
    exit 1
fi

migrate \
    -path migrations \
    -database "$DATABASE_URL" \
    up
