#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter888 restart, RPC ambiguity, and independent recovery fences ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery888' -timeout 900s
echo '=== Iter887 cumulative regression ==='
bash scripts/verify-impl26-iter887.sh
