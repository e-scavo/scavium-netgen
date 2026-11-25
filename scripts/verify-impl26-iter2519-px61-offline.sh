#!/usr/bin/env bash
# Iter2519: explicit bounded PX6.1 package coverage. Offline only; no live EVM.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?offline module cache required}"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
[[ "$(go env GOTOOLCHAIN)" == local ]] || exit 2
# Keep SQLite separate: its historical full suite is not bounded enough for this gate.
packages=(
 ./cmd/scavium-faucet/internal/chain
 ./cmd/scavium-faucet/internal/worker
 ./cmd/scavium-faucet/internal/app
 ./cmd/scavium-faucet/internal/faucet
 ./cmd/scavium-faucet/internal/httpapi
 ./cmd/scavium-faucet/internal/admin
 ./cmd/scavium-faucet/internal/abuse
 ./cmd/scavium-faucet/internal/captcha
 ./cmd/scavium-faucet/internal/ready
 ./cmd/scavium-faucet/internal/iputil
 ./cmd/scavium-faucet/internal/observability
 ./cmd/scavium-faucet/internal/domain
 ./cmd/scavium-faucet/internal/config
)
go test -count=1 -timeout 90s "${packages[@]}"
# Real SQLite targeted tests (not a substitute for the complete SQLite suite).
go test -count=1 -timeout 90s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSender2471CancelledWorkerACKRecoveredFromDurableJournal|TestAck2437|TestAck2440'
go vet "${packages[@]}" ./cmd/scavium-faucet/internal/store/sqlite
printf 'PX61_OFFLINE_PARTIAL_PASS; full SQLite/global suites and E2E remain pending\n'
