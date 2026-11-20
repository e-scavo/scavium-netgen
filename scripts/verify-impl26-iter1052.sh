#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Use the operator's module cache. Offline mode does not depend on sandbox paths.
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1052 received recovery chronology, rollback and cross-handle ==='
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReceivedRecovery1052|TestRecoverReceived|TestQueueChronology859'
