#!/usr/bin/env bash
# Impl26/3179: cross-component regression gate spanning intake, startup,
# reservation/ACK and chain reconciliation. Not live EVM or full SQLite E2E. App race is deliberately focused;
# the full app race suite may exceed bounded execution time.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to the offline Go module cache}"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
packages=(
  ./cmd/scavium-faucet/internal/app
  ./cmd/scavium-faucet/internal/faucet
  ./cmd/scavium-faucet/internal/worker
  ./cmd/scavium-faucet/internal/chain
)
printf 'impl26/3179 four-package gate: %s\n' "$(go version)"
printf 'normal suite\n'
go test -count=1 -timeout=180s "${packages[@]}"
printf 'race suite: worker, chain and faucet (full)\n'
go test -race -count=1 -timeout=180s "${packages[@]:1}"
printf 'race suite: app broadcast/startup/recovery (focused)\n'
go test -race -count=1 -timeout=120s -run 'Test.*(Broadcast|Startup|Recovery)' ./cmd/scavium-faucet/internal/app
printf 'vet\n'
go vet "${packages[@]}"
printf 'impl26/3179 four-package gate: PASS\n'
