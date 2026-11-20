#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1053 exact dequeue chronology and recovery regressions ==='
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestDequeue1053|TestReceivedRecovery1052|TestQueueChronology859|TestRecoverReceived'
