#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Operator may set GOPROXY/GOMODCACHE for offline environments.
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority|TestVerifyERC20'
go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority110(2|3)'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain
go test -run '^$' -timeout=120s ./...
