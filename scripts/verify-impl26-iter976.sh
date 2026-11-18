#!/usr/bin/env bash
set -euo pipefail
go test -count=10 -timeout 180s ./cmd/scavium-faucet/internal/chain -run TestAuthority976
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
