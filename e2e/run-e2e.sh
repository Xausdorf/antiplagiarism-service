#!/usr/bin/env bash
set -uo pipefail

# Run e2e tests (Linux, MacOS)
# From repository root

trap 'docker-compose down' EXIT

docker-compose up -d --build
echo "Waiting for services to start..."
sleep 6

cd e2e
if ! command -v go >/dev/null 2>&1; then
  echo "Go not found in PATH"
  exit 1
fi

if ! go test -v ./...; then
  exit_code=$?
  exit $exit_code
fi
exit 0
