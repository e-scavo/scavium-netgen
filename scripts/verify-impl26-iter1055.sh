#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1055 unsigned sending inventory and chronology ==='
go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestStuckSending1055|TestListStuckSending|TestReceivedRecovery105[24]|TestDequeue1053'
