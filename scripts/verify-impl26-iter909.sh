#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter909 finality transition across physical SQLite reopenings ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery909' -timeout 300s
echo '=== Iter909 focused race repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery909' -timeout 900s
echo '=== Iter909 inherited verification ==='
bash scripts/verify-impl26-iter908.sh
echo '=== Iter909 complete ==='
