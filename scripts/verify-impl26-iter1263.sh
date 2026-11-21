#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMODCACHE="${GOMODCACHE:-${HOME}/.cache/scavium-go-mod}"
shards="${SCAVIUM_RACE_SHARDS_DIR:-/mnt/data/scavium-impl26-1252/shards}"
logs="${SCAVIUM_RACE_LOGS_DIR:-/mnt/data/scavium-impl26-1252}"
python3 scripts/attest-impl26-iter1252-race-shards.py "$shards" "$logs" $(seq 0 10)
python3 scripts/test-impl26-iter1255-race-resume.py
python3 scripts/test-impl26-iter1258-race-package.py
go test -run '^$' ./...
