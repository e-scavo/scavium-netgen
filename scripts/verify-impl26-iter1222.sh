#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== Chronology regression, 20 repeats ==='
go test -count=20 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery1220'
printf '%s\n' '=== Historical proof and commit regressions ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery121[0134578]'
printf '%s\n' '=== Race: chronology and proof ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery(1220|121[78])'
printf '%s\n' '=== All other Go packages ==='
mapfile -t packages < <(go list ./... | grep -v '/internal/store/sqlite$')
go test -count=1 -timeout=180s "${packages[@]}"
printf '%s\n' '=== PASS iter1222 ==='
