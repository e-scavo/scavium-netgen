#!/usr/bin/env bash
set -euo pipefail
go test -count=5 -timeout 180s ./cmd/scavium-faucet/internal/chain
go test -race -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain
go test -count=2 -timeout 180s -run 'Authority|Activation|Revalidate' ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/store/sqlite
go build ./cmd/scavium-faucet
