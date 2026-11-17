#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter901 focused regression checks ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestSignedUnresolved880CorruptPreparationBlocksAllRecoveryPaths|TestRecovery889FenceTransferDuringBlockedRPCFailsClosed' -timeout 900s
echo '=== Iter900 cumulative verification ==='
bash scripts/verify-impl26-iter900.sh
