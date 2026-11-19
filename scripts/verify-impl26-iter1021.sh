#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 120s -run 'TestConsumeWalletChallenge1021|TestWalletChallengesPersistExpireAndReplay|TestClaimChallenge1020|TestRegistrationChallengeAndAuditRollbackIter46' ./cmd/scavium-faucet/internal/store/sqlite
go test -race -count=1 -timeout 180s -run 'TestConsumeWalletChallenge1021|TestWalletChallengesPersistExpireAndReplay|TestClaimChallenge1020' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
