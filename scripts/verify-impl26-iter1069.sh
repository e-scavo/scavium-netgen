#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(SendingRecoveryControlWhitespace1068|WorkerPreflight1069RejectsHiddenSendingStateAcrossHandles)$'
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(SendingRecoveryControlWhitespace1068|WorkerPreflight1069RejectsHiddenSendingStateAcrossHandles)$'
