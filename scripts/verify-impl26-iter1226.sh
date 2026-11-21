#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Iter1224-1225 chronology, 30 repeats ==='
go test -count=30 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery122[45]'
printf '%s\n' '=== Historical canonical proof and transaction regressions ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery(121[0134578]|1220)'
printf '%s\n' '=== Race: canonical proof chronology ==='
go test -race -count=2 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery(121[78]|122[045])'
printf '%s\n' '=== All packages compile ==='
go test -run '^$' ./...
printf '%s\n' '=== PASS iter1226 ==='
