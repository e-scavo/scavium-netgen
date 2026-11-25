#!/usr/bin/env bash
# Iter2510: deterministic, offline finality/reorg evidence. Not formal X.1-X.7 certification.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to the populated offline module cache}"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
PKG=./cmd/scavium-faucet/internal/chain
PATTERN='Test(WatcherRevertedReceiptRequiresConfirmationsIter105|WatcherRejectsInvalidReceiptBlocksIter106|WatcherRejectsNoncanonicalReceiptsIter107|Authority1102RejectsReorgAfterFinalGrant|Inspect1456RejectsReorgAfterFinalHead|Inspect1457AcceptsStableHeaderAfterFinalHead|InspectPersistedPayoutFinality229|PersistedPayoutCanonicalRecheck246|Persisted570FinalEvidenceFence|Persisted571FinalHeightEvidence|Recovery702CanonicalPendingDepth|Signed708RequiresCanonicalClientForTerminalEvidence|SignedAttemptRejectsOrphanReceipt87)'
go test -count=3 -timeout=180s "$PKG" -run "$PATTERN"
if [[ "${IMPL26_RACE:-0}" == 1 ]]; then
  go test -race -count=1 -timeout=240s "$PKG" -run "$PATTERN"
fi
