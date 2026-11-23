#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:?Set GOMODCACHE to the offline project cache}"
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -race -count=1 -timeout=240s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
