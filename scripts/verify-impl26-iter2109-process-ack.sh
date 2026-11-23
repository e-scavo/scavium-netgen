#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:?Set GOMODCACHE to the offline Go module cache}"
go test -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestAck2108CrossProcessLeaseBlocksSignedAck|TestAck2106CrossHandleFencePreservesSignedJournal|TestAck2107CrossHandleFenceHandover|TestReconciliationFence795CrossProcessOwnership)$'
go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestAck2108CrossProcessLeaseBlocksSignedAck|TestAck2106CrossHandleFencePreservesSignedJournal|TestAck2107CrossHandleFenceHandover|TestReconciliationFence795CrossProcessOwnership)$'
