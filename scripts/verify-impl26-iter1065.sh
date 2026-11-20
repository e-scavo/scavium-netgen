#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(RecoveryHistoricalRecipient1064|WorkerPreflight1065|RecoveryHistoricalAmount1062|WorkerPreflight1063)'
