#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local
go test -count=10 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run "Test(Audit999|ExclusiveSnapshot1000)"
go test -count=1 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/store/sqlite ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/chain
