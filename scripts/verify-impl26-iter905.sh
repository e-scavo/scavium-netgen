#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter905 restarted unknown RPC / reorg / canonical proof matrix ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery905RestartedUnknownReorgAndCanonicalResolution$' -timeout 300s
echo '=== Iter905 acceptance race repetition ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery905RestartedUnknownReorgAndCanonicalResolution$' -timeout 900s
echo '=== Iter905 inherited full verifier chain ==='
bash scripts/verify-impl26-iter904.sh
echo '=== Iter905 complete ==='
