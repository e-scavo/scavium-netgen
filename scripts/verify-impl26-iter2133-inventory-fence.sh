#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:?Set GOMODCACHE to the shared offline Go module cache}"
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run '^TestWatcher213[12]'
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run '^TestWatcher213[12]'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
