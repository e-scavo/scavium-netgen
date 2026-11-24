#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:?Set GOMODCACHE to the offline project module cache}"
go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -race -count=1 -timeout=900s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
go test -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter1862ConcurrentSuccessorConfirmationSingleCommit|TestFence1087SIGKILLThenCanonicalReorg|TestWatcher663ValidSignedJournalCanBeConfirmed|TestCampaign1190PendingThenKilledThenConfirmed'
go test -race -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestIter1862ConcurrentSuccessorConfirmationSingleCommit|TestWatcher663ValidSignedJournalCanBeConfirmed'
