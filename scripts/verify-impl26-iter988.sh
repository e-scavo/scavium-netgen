#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=10 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestOwnerCampaign(985|986|988)'
go test -count=1 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
