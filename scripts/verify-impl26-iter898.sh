#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter898 physical restart with historical timestamp corruption ==='
go test -count=10 -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery898' -timeout 900s
echo '=== Iter897 cumulative verification ==='
bash scripts/verify-impl26-iter897.sh
