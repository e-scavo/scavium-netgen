#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter926 historical journal collision and payout invariants ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestResolution926' -timeout 900s
echo '=== Iter926 race and signed resolution regressions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestResolution926|TestResolveConfirmedSignedAttemptAtomicAndFailClosed)' -timeout 900s
echo '=== Iter926 inherited verification ==='
bash scripts/verify-impl26-iter925.sh
