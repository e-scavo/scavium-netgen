#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=120s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority110(4|5|6)'
go test -race -count=1 -timeout=120s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority110(4|5|6)'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain
go test -run '^$' -timeout=120s ./...
