#!/usr/bin/env bash
set -euo pipefail
# Configure GOMODCACHE and GOPROXY externally for offline execution.
go test -count=20 ./cmd/scavium-faucet/internal/chain -run 'TestAuthority97[23]'
go test -race -count=3 ./cmd/scavium-faucet/internal/chain -run 'TestAuthority97[23]'
go test -count=1 ./cmd/scavium-faucet/internal/chain
go vet ./cmd/scavium-faucet/internal/chain
