#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(RecoveryHistoricalAmount1062|WorkerPreflight1063|RecoveryPreflight887|SendingInspection1060|WorkerPreflight1061)'
