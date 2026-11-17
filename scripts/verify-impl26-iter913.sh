#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter913 OS-process signed recovery and contention acceptance ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery913' -timeout 900s
echo '=== Iter913 race acceptance ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery913' -timeout 900s
echo '=== Iter913 inherited acceptance ==='
bash scripts/verify-impl26-iter912.sh
echo '=== Iter913 complete ==='
