#!/usr/bin/env bash
# Iter2475: reproducible offline, bounded validation of the production sender,
# worker and persistence recovery seam. Never connects to a blockchain node.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to the project offline Go module cache}"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
if [[ "$(go env GOTOOLCHAIN)" != "local" ]]; then
  echo 'Go toolchain must be local' >&2
  exit 2
fi
run() { printf '\n>>> '; printf '%q ' "$@"; printf '\n'; "$@"; }
run go test -count=1 -timeout 90s \
  ./cmd/scavium-faucet/internal/chain \
  ./cmd/scavium-faucet/internal/worker \
  ./cmd/scavium-faucet/internal/app \
  ./cmd/scavium-faucet/internal/faucet
run go test -count=1 -timeout 90s \
  ./cmd/scavium-faucet/internal/httpapi \
  ./cmd/scavium-faucet/internal/admin \
  ./cmd/scavium-faucet/internal/abuse \
  ./cmd/scavium-faucet/internal/captcha \
  ./cmd/scavium-faucet/internal/ready \
  ./cmd/scavium-faucet/internal/iputil \
  ./cmd/scavium-faucet/internal/observability \
  ./cmd/scavium-faucet/internal/domain \
  ./cmd/scavium-faucet/internal/config
# Explicitly scoped: full SQLite suite is deliberately NOT silently declared PASS.
run go test -count=1 -timeout 90s ./cmd/scavium-faucet/internal/store/sqlite \
  -run 'TestSender2471CancelledWorkerACKRecoveredFromDurableJournal|TestAck2437|TestAck2440'
run go vet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/store/sqlite
if [[ "${IMPL26_RACE:-0}" == 1 ]]; then
  run go test -race -count=1 -timeout 90s \
    ./cmd/scavium-faucet/internal/chain \
    ./cmd/scavium-faucet/internal/worker \
    ./cmd/scavium-faucet/internal/app \
    ./cmd/scavium-faucet/internal/faucet
fi
printf '\nITER2475_OFFLINE_SEGMENTS_PASS (full SQLite and global suites not included)\n'
