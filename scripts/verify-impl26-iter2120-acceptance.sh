#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/impl26-offline-env.sh
go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -race -count=1 -timeout=900s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter1862ConcurrentSuccessorConfirmationSingleCommit|TestFence1087SIGKILLThenCanonicalReorg|TestWatcher663ValidSignedJournalCanBeConfirmed|TestCampaign1190PendingThenKilledThenConfirmed'
go test -race -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter1862ConcurrentSuccessorConfirmationSingleCommit|TestWatcher663ValidSignedJournalCanBeConfirmed'
