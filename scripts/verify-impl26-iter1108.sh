#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOTOOLCHAIN:=local}"
export GOTOOLCHAIN
printf '%s\n' '=== X.7 pinned-block ERC20 value consistency ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority110(7|8)'
printf '%s\n' '=== Full chain package regression ==='
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain
