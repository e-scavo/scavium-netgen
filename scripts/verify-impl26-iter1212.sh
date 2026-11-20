#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1210-1211 cross-handle atomic confirmation rollback ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[01]'
echo '=== Race focused ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[01]'
echo '=== Prior recovery atomicity ==='
go test -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery(891|910)'
echo '=== All Go packages compile ==='
go test -run '^$' ./...
echo '=== PASS iter1212 ==='
