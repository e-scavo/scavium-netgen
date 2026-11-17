#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter886 shared-snapshot preflight regressions ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecoveryPreflight886' -timeout 900s
echo '=== Iter885 cumulative regression ==='
bash scripts/verify-impl26-iter885.sh
