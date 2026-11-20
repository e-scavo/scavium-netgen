#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(SendingRecipient1066|WorkerPreflight1067|RecoveryHistoricalRecipient1064|WorkerPreflight1065)'
