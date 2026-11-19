#!/usr/bin/env bash
set -euo pipefail
# Execute from repository root, with module dependencies already available.
go test -count=5 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority1011|TestVerifyERC20'
go test -race -count=1 -timeout 240s ./cmd/scavium-faucet/internal/chain
go build ./cmd/scavium-faucet
