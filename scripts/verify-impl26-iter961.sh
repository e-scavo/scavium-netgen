#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=30 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestBatch(958|959|960|961)'
go test -race -count=2 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestBatch(958|959|960|961)'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
