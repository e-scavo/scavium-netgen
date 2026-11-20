#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/chain
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain -run 'TestAuthority1113|TestAuthority1114'
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/abuse ./cmd/scavium-faucet/internal/captcha
