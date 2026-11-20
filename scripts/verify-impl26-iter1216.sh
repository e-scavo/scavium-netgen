#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Commit boundaries and durable production resolver ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[345]'
echo '=== Race: commit boundaries ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[345]'
echo '=== Previous cross-handle atomicity ==='
go test -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[01]'
echo '=== Compile all packages ==='
go test -run '^$' ./...
echo '=== PASS iter1216 ==='
