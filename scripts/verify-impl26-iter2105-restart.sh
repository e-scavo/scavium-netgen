#!/usr/bin/env bash
# Iter2105: focused signed-journal restart and concurrent handle acceptance.
set -euo pipefail
export GOMODCACHE="${GOMODCACHE:-/mnt/data/scavium-work/gomod}"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
pkg=./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout=180s "$pkg" -run 'TestPrepare(2104|1435|1436)'
go test -race -count=1 -timeout=180s "$pkg" -run 'TestPrepare(2104|1435|1436)'
