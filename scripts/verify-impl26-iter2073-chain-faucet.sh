#!/usr/bin/env bash
# Iter2073: deterministic offline chain/faucet integration and race gate.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
: "${GOMODCACHE:?Set GOMODCACHE to the populated offline Go module cache}"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
packages=(./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet)
go test -count=1 -timeout=180s "${packages[@]}"
go test -race -count=1 -timeout=180s "${packages[@]}"
echo 'PASS iter2073 chain/faucet normal + race'
