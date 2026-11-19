#!/usr/bin/env bash
set -euo pipefail
# Set GOMODCACHE/GOPROXY/GOSUMDB/GOTOOLCHAIN externally for offline execution.
go test -count=5 -timeout 120s -run 'TestClaimChallenge1020|TestClaimWalletChallengeAtomicRollbackAndReplayIter50|TestVerifiedChallenge1019' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=3 -timeout 180s -run 'ClaimWallet|ClaimChallenge|WalletChallenge|RegistrationChallenge|VerifiedChallenge' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
