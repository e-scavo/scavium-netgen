#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter906 restarted canonicality and confirmation-depth acceptance ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery(905|906)' -timeout 300s
echo '=== Iter906 targeted race repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery(905|906)' -timeout 900s
echo '=== Iter906 inherited full verifier chain ==='
bash scripts/verify-impl26-iter905.sh
echo '=== Iter906 complete ==='
