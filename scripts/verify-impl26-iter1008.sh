#!/usr/bin/env bash
set -euo pipefail
# Uses the caller's prepared Go module cache; does not fetch modules.
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go test -count=3 -timeout 120s -run 'TestRenewingBatch1008|TestRenewingBatch352SurvivesSlowReceipt|TestReconciliationFence794TransientWriterContentionPreservesOwner' ./cmd/scavium-faucet/internal/store/sqlite
