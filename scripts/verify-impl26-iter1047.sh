#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=${GOPROXY:-off}
export GOSUMDB=${GOSUMDB:-off}
export GOTOOLCHAIN=${GOTOOLCHAIN:-local}
for pass in 1 2 3 4 5; do
 echo "=== Iter1047 recovery evidence readers pass $pass ==="
 go test -count=1 -timeout 120s -run 'TestRecoveryReaderBoundaries1047|TestFencedConfirmationProof|TestReconciliationObservation|TestLoadUnresolvedSendingPayout' ./cmd/scavium-faucet/internal/store/sqlite
done
