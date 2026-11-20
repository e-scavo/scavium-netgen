#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/chain
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority1115|TestAuthority1114|TestAuthority1113'
