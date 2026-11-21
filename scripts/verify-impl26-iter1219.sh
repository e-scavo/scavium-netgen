#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Canonical confirmation proof boundary 1217-1218 ==='
go test -count=10 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[78]'
printf '%s\n' '=== Race: proof boundary ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[78]'
printf '%s\n' '=== Commit boundary and atomicity regressions ==='
go test -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[01345]'
printf '%s\n' '=== Compile all Go packages ==='
go test -run '^$' ./...
printf '%s\n' '=== PASS iter1219 ==='
