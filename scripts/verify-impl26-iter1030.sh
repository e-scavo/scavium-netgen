#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=5 -timeout 180s -run 'TestAuthority1030' ./cmd/scavium-faucet/internal/chain
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
