#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter1026 wallet challenge transactional validity ==='
go test -count=5 -timeout 180s -run 'TestChallenge1026|Test.*(WalletChallenge|Challenge|Registration)' ./cmd/scavium-faucet/internal/store/sqlite
echo '=== Iter1026 cross-package integration ==='
go test -count=1 -timeout 180s ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/faucet ./cmd/scavium-faucet/internal/httpapi
echo '=== Iter1026 full SQLite suite ==='
go test -count=1 -timeout 900s ./cmd/scavium-faucet/internal/store/sqlite
