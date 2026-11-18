#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=20 -timeout 120s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority979|TestAuthority97'
go test -race -count=2 -timeout 120s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority979|TestAuthority97'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
