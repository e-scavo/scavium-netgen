#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter908 canonical replay and failed-receipt regressions ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery908' -timeout 300s
echo '=== Iter908 focused race repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery908' -timeout 900s
echo '=== Iter908 inherited verification ==='
bash scripts/verify-impl26-iter907.sh
echo '=== Iter908 complete ==='
