#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
echo '=== Iter900 corrected legacy regression cases ==='
go test -count=1 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery889FenceTransferDuringBlockedRPCFailsClosed|TestSignedUnresolved880CorruptPreparationBlocksAllRecoveryPaths|TestSendingRecovery|TestStartupInspector|TestSignedJournalBlobHistory|TestSendingInspector' -timeout 900s
# echo '=== Iter900 full suite ==='
# go test -count=1 ./... -timeout 900s
echo '=== Iter899 historical chained verification ==='
bash scripts/verify-impl26-iter899.sh
