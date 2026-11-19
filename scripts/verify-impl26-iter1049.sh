#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for i in 1 2 3 4 5; do
  echo "=== impl26 iter1049 claim state machine / cross-handle fence pass $i ==="
  go test -count=1 -timeout 150s -run 'Test(ClaimStatus1049|UpdateClaimStatus|AdminRetry|AdminCancel|ReconciliationFence|Exclusive|RecoverReceived|Enqueue)' ./cmd/scavium-faucet/internal/store/sqlite
done
