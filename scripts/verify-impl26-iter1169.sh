#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Administrative cross-connection lifecycle (10 repetitions) ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestLifecycle116(3|4|5|7|8)'
printf '%s\n' '=== Race detector (2 repetitions) ==='
go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestLifecycle116(5|7|8)'
printf '%s\n' '=== Cross-package compilation ==='
go test -run '^$' -timeout=180s ./...
