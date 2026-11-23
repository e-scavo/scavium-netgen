#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
PKG=./cmd/scavium-faucet/internal/store/sqlite
PATTERN='^TestAck211[23]'
go test -count=10 -timeout=180s "$PKG" -run "$PATTERN"
go test -race -count=1 -timeout=180s "$PKG" -run "$PATTERN"
go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet
