#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for i in 1 2 3 4 5; do
  echo "=== impl26 iter1050 exact-time stranded reservation selection pass $i ==="
  go test -count=1 -timeout 150s -run 'Test(StuckPrecision1050|QueueChronology859StuckSendingAndBoundaries|ListStuckSending|RecoverReceivedClaimsIter60|RecoverReceivedClaims)' ./cmd/scavium-faucet/internal/store/sqlite
done
