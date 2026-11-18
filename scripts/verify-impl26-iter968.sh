#!/usr/bin/env bash
set -euo pipefail
printf '=== Iter968 signed batch preflight and prior regressions ===\n'
go test -count=30 ./cmd/scavium-faucet/internal/chain -run 'TestBatch(967|968|959|960|961|962|963)'
go test -race -count=3 ./cmd/scavium-faucet/internal/chain -run 'TestBatch(967|968|959|960|961|962|963)'
go test -count=1 ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
