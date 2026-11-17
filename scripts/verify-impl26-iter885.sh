#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter885 concurrent WAL snapshot regression ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSignedSnapshot885' -timeout 900s
echo '=== Iter884 cumulative regression ==='
bash scripts/verify-impl26-iter884.sh
