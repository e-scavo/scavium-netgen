#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 120s -run 'TestWalletChallenge1023|TestConsumeWalletChallenge1023|TestGetWalletChallenge1022|TestConsumeWalletChallenge1021|TestWalletChallengesPersistExpireAndReplay' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=2 -timeout 150s -run 'TestWalletChallenge|TestConsumeWalletChallenge|TestGetWalletChallenge|TestClaimWalletChallenge|TestRegistrationChallenge|TestVerifiedTokenRegistration' ./cmd/scavium-faucet/internal/store/sqlite
go test -race -count=1 -timeout 180s -run 'TestWalletChallenge1023|TestConsumeWalletChallenge1023|TestGetWalletChallenge1022|TestConsumeWalletChallenge1021' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
go build -o /tmp/scavium-faucet-impl26-1023 ./cmd/scavium-faucet
