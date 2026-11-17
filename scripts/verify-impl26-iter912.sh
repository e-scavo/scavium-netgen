#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter912 contended independent-handle durable fence ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery912' -timeout 900s
echo '=== Iter912 race acceptance ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery912' -timeout 900s
echo '=== Iter912 inherited acceptance ==='
bash scripts/verify-impl26-iter911.sh
echo '=== Iter912 complete ==='
