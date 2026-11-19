#!/usr/bin/env bash
set -euo pipefail
go test -count=5 -timeout 180s -run 'TestAuthority1013|TestAuthority1012' ./cmd/scavium-faucet/internal/chain
go test -race -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go test -count=1 -timeout 240s ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
go build ./cmd/scavium-faucet
