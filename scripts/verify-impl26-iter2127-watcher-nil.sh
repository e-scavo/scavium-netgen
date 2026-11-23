#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:?Set GOMODCACHE to the project offline module cache}"
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
