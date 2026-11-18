#!/usr/bin/env bash
set -euo pipefail
go test -count=10 ./cmd/scavium-faucet/internal/chain -run 'TestBatch(969|970)'
go test -count=1 ./cmd/scavium-faucet/internal/chain
go test -race -count=2 ./cmd/scavium-faucet/internal/chain -run 'TestBatch(969|970)'
go vet ./cmd/scavium-faucet/internal/chain
