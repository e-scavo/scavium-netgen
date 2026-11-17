#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter896 strict RFC3339 signed journal timestamps ==='
go test -count=10 -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSignedTimestamp896' -timeout 900s
echo '=== Iter895 cumulative verification ==='
bash scripts/verify-impl26-iter895.sh
