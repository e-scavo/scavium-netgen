#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter907 adversarial receipt evidence matrix ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery90(5|6|7)' -timeout 300s
echo '=== Iter907 adversarial receipt race repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery90(5|6|7)' -timeout 900s
echo '=== Iter907 inherited verifier chain ==='
bash scripts/verify-impl26-iter906.sh
echo '=== Iter907 complete ==='
