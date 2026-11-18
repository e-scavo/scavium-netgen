#!/usr/bin/env bash
set -euo pipefail
go test -count=30 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority(977|978)'
go test -count=3 -timeout 180s ./cmd/scavium-faucet/internal/chain
go test -race -count=2 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority(977|978)'
go vet ./cmd/scavium-faucet/internal/chain
