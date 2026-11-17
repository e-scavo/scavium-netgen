#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter887 historical journal invariants across operator preflight ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecoveryPreflight887' -timeout 900s
echo '=== Iter886 cumulative regression ==='
bash scripts/verify-impl26-iter886.sh
