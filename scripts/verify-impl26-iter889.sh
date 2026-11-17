#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter889 stale fencing during blocked RPC ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery889' -timeout 900s
echo '=== Iter888 cumulative regression ==='
bash scripts/verify-impl26-iter888.sh
