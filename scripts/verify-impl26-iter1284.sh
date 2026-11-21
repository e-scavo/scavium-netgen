#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
node scripts/test-impl26-iter1277-admin-decimals.js
node scripts/test-impl26-iter1282-admin-invalid-decimals.js
go test -count=1 ./cmd/scavium-faucet/internal/config ./cmd/scavium-faucet/internal/frontend
go test -race -count=1 -timeout=300s ./cmd/scavium-faucet/internal/config ./cmd/scavium-faucet/internal/frontend ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
go test -run '^$' ./...
echo 'PASS: iter1284 verification'
