#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=20 -timeout 120s ./cmd/scavium-faucet/internal/chain -run 'TestBatch(980|981)'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker
go vet ./cmd/scavium-faucet/internal/chain
