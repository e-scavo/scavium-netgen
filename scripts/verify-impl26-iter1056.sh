#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1056 unsigned sending inventory fail-closed integrity ==='
go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(StuckSending105[56]|ListStuckSending|ReceivedRecovery105[24]|Dequeue1053)'
