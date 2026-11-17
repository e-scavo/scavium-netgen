#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter911 durable fence generation and malformed input acceptance ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery911' -timeout 300s
echo '=== Iter911 focused race repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery911' -timeout 900s
echo '=== Iter911 inherited verification ==='
bash scripts/verify-impl26-iter910.sh
echo '=== Iter911 complete ==='
