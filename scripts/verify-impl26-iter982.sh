#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=20 -timeout 90s ./cmd/scavium-faucet/internal/chain -run '^TestAuthority982TypedNilRPCFailsClosed$'
go test -count=3 -timeout 90s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker
go test -race -count=2 -timeout 90s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority(982|979)'
go vet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker
