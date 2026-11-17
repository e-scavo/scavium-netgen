#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter891 atomic confirmation rollback/restart fault injection ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery891' -timeout 900s
echo '=== Iter890 cumulative verification ==='
bash scripts/verify-impl26-iter890.sh
