#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1054 received chronology and cross-process recovery regressions ==='
go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReceivedRecovery105[24]|TestDequeue1053|TestReconciliationFence795CrossProcessOwnership|TestFencedRecovery812SubprocessRestartAndStaleOwner'
