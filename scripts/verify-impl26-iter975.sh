#!/usr/bin/env bash
set -euo pipefail
export GOTOOLCHAIN=local
cd "$(dirname "$0")/.."
go test -count=20 ./cmd/scavium-faucet/internal/chain -run 'TestAuthority97(4|5)'
go test -count=1 ./cmd/scavium-faucet/internal/chain
go test -race -count=2 ./cmd/scavium-faucet/internal/chain -run 'TestAuthority97(4|5)'
go vet ./cmd/scavium-faucet/internal/chain
