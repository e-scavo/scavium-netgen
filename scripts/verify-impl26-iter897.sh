#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter897 nanosecond chronology regression ==='
go test -count=10 -race ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSignedTimestamp897' -timeout 900s
echo '=== Iter896 cumulative verification ==='
bash scripts/verify-impl26-iter896.sh
