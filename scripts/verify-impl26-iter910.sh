#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter910 cross-handle fencing and invalid confirmation thresholds ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery910' -timeout 300s
echo '=== Iter910 focused race repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery910' -timeout 900s
echo '=== Iter910 inherited verification ==='
bash scripts/verify-impl26-iter909.sh
echo '=== Iter910 complete ==='
