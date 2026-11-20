#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(SendingEvidence1059|RecoveryPreflight1057|WorkerPreflight1058)'
