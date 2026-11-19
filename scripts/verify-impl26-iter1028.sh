#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority1028|TestAuthority1027|TestVerifyERC20AuthorityPolicy'
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
