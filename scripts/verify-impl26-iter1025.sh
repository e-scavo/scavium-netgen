#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=${GOTOOLCHAIN:-local}
go test -count=5 -timeout 180s -run 'TestWalletChallenge102[2-5]|TestConsumeWalletChallenge102[1-3]' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=2 -timeout 180s -run 'WalletChallenge|WalletChallenges|VerifiedTokenRegistration|ClaimWallet' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
