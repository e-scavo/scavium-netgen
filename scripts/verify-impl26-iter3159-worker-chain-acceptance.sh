#!/usr/bin/env bash
# Impl26/3159: reproducible offline gate for worker/chain integration packages.
# This is not a substitute for SQLite full-suite or live EVM acceptance.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to the offline Go module cache}"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
packages=(./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain)
printf 'impl26/3159 acceptance: go=%s\n' "$(go version)"
printf 'impl26/3159 acceptance: normal worker+chain\n'
go test -count=1 -timeout=180s "${packages[@]}"
printf 'impl26/3159 acceptance: race worker+chain\n'
go test -race -count=2 -timeout=240s "${packages[@]}"
printf 'impl26/3159 acceptance: vet worker+chain\n'
go vet "${packages[@]}"
printf 'impl26/3159 acceptance: PASS (worker+chain only)\n'
