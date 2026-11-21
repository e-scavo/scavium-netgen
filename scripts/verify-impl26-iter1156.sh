#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
printf '%s\n' '=== All SQLite tests in deterministic shards ==='
SCAVIUM_SQLITE_START=0 SCAVIUM_SQLITE_END=16 SCAVIUM_SQLITE_SHARDS=16 bash scripts/verify-impl26-iter1155-sharded-sqlite.sh
printf '%s\n' '=== All other repository packages ==='
mapfile -t packages < <(go list ./... | grep -v '/internal/store/sqlite$')
go test -count=1 -timeout=180s "${packages[@]}"
printf '%s\n' '=== Focused multiprocess race detector ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestFence(1153|1149)'
printf '%s\n' '=== All SQLite shards and other packages passed ==='
