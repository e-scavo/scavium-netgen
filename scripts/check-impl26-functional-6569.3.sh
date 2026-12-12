#!/usr/bin/env bash
# Correctivo 6569.3: advertencias estructurales sobre base 6569.2; sin despliegue.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
export GOPROXY=off GOSUMDB=off
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
TIMEOUT="$GO_TEST_TIMEOUT"
GO_CMD="${GO_CMD:-go}"
python3 scripts/impl26/verify_impl26_delivery_6569_3.py --check-cut-6569.3
for pass in 1 2; do
  echo "==> focused pass ${pass}: snapshot mutation tests"
  "$GO_CMD" test -count=1 -timeout="$TIMEOUT" ./cmd/scavium-faucet/internal/admin -run '^(TestIter5573AdminClaimInputAndReadSnapshotsAreIndependent|TestIter5574ClaimListSnapshotCannotBypassTransitions|TestAdmin4665PersistentTokenMutationsRequireAtomicAudit)$'
  echo "==> focused pass ${pass}: nonce and durable signed reconciliation"
  "$GO_CMD" test -count=1 -timeout="$TIMEOUT" ./cmd/scavium-faucet/internal/chain -run '^(TestLive|TestNonce|TestBatch9|TestInspect|TestSignedAttempt|TestJournal)'
  echo "==> focused pass ${pass}: bounded SQLite observation evidence"
  "$GO_CMD" test -count=1 -timeout="$TIMEOUT" ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestReconciliationObservationAudit|TestReconciliationObservationSnapshot|TestAudit999RejectsNilAndCancelledContext|TestRecoveryReaderBoundaries1047)'
  echo "==> focused pass ${pass}: canonicality guard"
  "$GO_CMD" test -count=1 -timeout="$TIMEOUT" ./scripts/impl26/canonicalguard
done
"$GO_CMD" vet ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/store/sqlite
export GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT:-600s}"
python3 scripts/impl26/go_build_6569_2.py --timeout "$GO_BUILD_TIMEOUT" --target ./cmd/scavium-faucet
python3 -m unittest -q scripts.impl26.test_verify_impl26_delivery_6569_3
python3 scripts/impl26/verify_impl26_delivery_6569_3.py --check-cut-6569.3
echo 'PASS: Impl26 6569.3 focused x2, integrity, canonical guard, vet and build; no deployment'
