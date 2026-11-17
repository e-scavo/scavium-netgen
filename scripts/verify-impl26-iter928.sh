#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Impl26 iter928: reported SQLite regressions ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview923EmptyHistoryParentCorruption|TestPrepareSigned871RespectsReconciliationFence|TestResolution926HistoricalJournalCollision|TestResolution762RejectsResolvedJournalCollisionWithoutTransactionRow|TestResolution927SameClaimResolvedHistory|TestResolution774RejectsBlobEncodedHistoricalIdentities' -timeout 300s
echo '=== Impl26 iter928: full test suite ==='
go test -count=1 ./... -timeout 300s
echo '=== Impl26 iter928: race tests (SQLite) ==='
go test -race -count=1 ./cmd/scavium-faucet/internal/store/sqlite -timeout 300s
