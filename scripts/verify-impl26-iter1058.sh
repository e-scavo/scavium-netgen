#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter1057-1058 sending reservation recovery preflight integrity ==='
go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(RecoveryPreflight1057|WorkerPreflight1058|StuckSending105[56]|WorkerPreflight422)'
