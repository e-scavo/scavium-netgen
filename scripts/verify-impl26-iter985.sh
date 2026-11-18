#!/usr/bin/env bash
set -euo pipefail
go test -count=10 -run TestOwnerCampaign985 ./cmd/scavium-faucet/internal/store/sqlite
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
