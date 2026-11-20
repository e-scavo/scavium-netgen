#!/usr/bin/env bash
set -euo pipefail
# Uses the operator's existing Go environment; no assistant-specific paths.
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSendingInspection1060|TestWorkerPreflight1061|TestWorkerPreflight1058|TestRecoveryPreflight1057'
