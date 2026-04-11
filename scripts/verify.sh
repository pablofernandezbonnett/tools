#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$REPO_ROOT/dev-edge"

export GOCACHE="${GOCACHE:-/tmp/dev-edge-go-cache}"

temp_dir="$(mktemp -d)"
trap 'rm -rf "$temp_dir"' EXIT

echo "INFO running Go tests"
go test ./...

echo "INFO building CLI commands"
go build ./cmd/...

echo "INFO smoke checking CLI entrypoints"
go run ./cmd/dev-edge -h >/dev/null 2>&1
go run ./cmd/dev-edge-demo -h >/dev/null 2>&1
go run ./cmd/dev-edge-doctor -config ./dev-edge.example.json >/dev/null

echo "INFO smoke checking local TLS helpers"
go run ./cmd/dev-edge-cert -out-dir "$temp_dir/certs" >/dev/null
cp ./dev-edge.https.example.json "$temp_dir/dev-edge.https.example.json"
go run ./cmd/dev-edge-doctor -config "$temp_dir/dev-edge.https.example.json" >/dev/null

echo "INFO verification completed"
