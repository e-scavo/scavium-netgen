#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter890 restart reorg and fence generation ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery890' -timeout 900s
echo '=== Iter889 cumulative regression ==='
bash scripts/verify-impl26-iter889.sh
