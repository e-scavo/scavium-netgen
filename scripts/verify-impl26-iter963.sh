#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=50 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestBatch(959|960|961|962|963)'
go test -race -count=3 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestBatch(962|963)'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
