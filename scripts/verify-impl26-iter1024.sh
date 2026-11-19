#!/usr/bin/env bash
set -euo pipefail
# Execute from repository root. Go dependencies must be available locally.
go test -count=5 -timeout 180s -run 'TestWalletChallenge1024|TestWalletChallenge1023|TestWalletChallenge1022|TestConsumeWalletChallenge1021' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=2 -timeout 180s -run 'TestWalletChallenge|TestConsumeWalletChallenge|TestClaimWalletChallenge|TestCreateVerifiedToken' ./cmd/scavium-faucet/internal/store/sqlite
go test -race -count=1 -timeout 180s -run 'TestWalletChallenge1024|TestWalletChallenge1023|TestWalletChallenge1022' ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
go build -o /tmp/scavium-faucet-verify-1024 ./cmd/scavium-faucet
