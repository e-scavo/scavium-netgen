#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter894 physical restart and ambiguous RPC preflight ==='
go test -count=10 -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery894' -timeout 900s
echo '=== Iter893 cumulative verification ==='
bash scripts/verify-impl26-iter893.sh
