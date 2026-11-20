#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/chain
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority1111|TestAuthority1112|TestAuthority1109|TestAuthority1110'
go test -run '^$' -timeout=180s ./...
