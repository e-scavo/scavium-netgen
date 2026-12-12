#!/usr/bin/env bash
# Impl26 6568: funded ERC20 ACK, receipt accounting and existing-claim recovery.
# Synthetic local tests only; never deploy, migrate a live DB, claim or send.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2
fi
if [[ ! "$GO_TEST_TIMEOUT" =~ ^[1-9][0-9]*(s|m|h)$ ]]; then
  echo "GO_TEST_TIMEOUT must be a positive duration such as 180s" >&2; exit 2
fi
export GOPROXY=off GOSUMDB=off
python3 scripts/impl26/verify_impl26_delivery_6568.py --check-cut-6568
mapfile -t GO_FILES < <(python3 - <<'PYFILES'
from scripts.impl26 import verify_impl26_delivery_6568 as v
for name in sorted(v.REQUIRED):
    if name.endswith('.go'):
        print(name)
PYFILES
)
if [[ ${#GO_FILES[@]} == 0 ]]; then echo "missing sealed Go source set" >&2; exit 1; fi
UNFORMATTED="$(gofmt -l "${GO_FILES[@]}")"
if [[ -n "$UNFORMATTED" ]]; then
  printf 'FAIL: Go source changed after SHA sealing:\n%s\n' "$UNFORMATTED" >&2; exit 1
fi
run_focus() {
  local package="$1" pattern="$2" found
  found="$(go test -list "$pattern" "$package")"
  if [[ ! "$found" =~ (^|$'\n')Test[A-Za-z0-9_] ]]; then
    echo "FAIL: empty focal selection for $package" >&2; return 1
  fi
  go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run "$pattern" -v "$package"
}
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> pass $pass: asset-aware ACK, all funded terminal paths, historical atomic plan/apply and result identity"
  run_focus ./cmd/scavium-faucet/internal/store/sqlite '^TestIter6568|^TestAck(2024|256[7-9]|2749|2751|625[029]|626[135])|^TestResolveConfirmedSignedAttemptAtomicAndFailClosed$|^TestReconcile(DurableJournalRecovery86|RevertedNeverRequeues86)$|^TestFencedRPCRecoveryConfirmsCanonicalReceipt313$|^TestFencedConfirmedResolutionAtomic312$|^TestFencedBatch321ConfirmedAndIdempotent$|^TestFencedConfirmationProof|^TestProofReader1384|^TestTerminal2155|^TestLegacy2893|^TestRecovery699|^TestIter6562|^TestMigration601[23]'
  echo "==> pass $pass: postcommit race, readback failure, cancellation and original request scope"
  run_focus ./cmd/scavium-faucet/internal/faucet '^TestIter6568|^TestIter6567|^TestIter155[1-4]|^Test.*1899|^TestPersistentReadServicePreservesCommitted'
  echo "==> pass $pass: GET recovery, consumed proof, funded admission, compatibility and safe errors"
  run_focus ./cmd/scavium-faucet/internal/httpapi '^TestIter6568|^TestIter6567Admission|^TestIter6566|^TestClaim5551|^TestCORS|^TestIter6565SignedFundingCanonicalCreditAndDuplicate$|^TestIter6564OwnerPolicyProofAndRotation$|^TestIter6564PublicCampaignCompatibility$'
  echo "==> pass $pass: immutable canonical receipt fees and published block identity"
  run_focus ./cmd/scavium-faucet/internal/chain '^TestIter6568|6565'
  run_focus ./cmd/scavium-faucet/internal/funding '^TestIter6565|^TestIter6562'
  run_focus ./cmd/scavium-faucet/internal/canonicalrpc '6565'
  echo "==> pass $pass: CLI is read-only by default and cannot create a missing database"
  run_focus ./cmd/scavium-faucet/maintenance/accounting-reconcile '^TestIter6568AccountingCLI'
  echo "==> pass $pass: genuine persistence failures still fail-stop; no unsafe restart relaxation"
  run_focus ./cmd/scavium-faucet/internal/worker '^TestWorkerReportsAckPersistenceFailure$|^TestWorkerStopsBatchOnAckPersistenceError$|^TestRunStopsAfterAckPersistenceFailure$|^TestWorker3841AckSuccessRequiresDurableReadback$'
  run_focus ./cmd/scavium-faucet/internal/app '^TestBackground(FailureStopsApplication471|NormalCancellationDoesNotReportFailure471)$|^TestLiveStartupRecovery477|^Test6565Startup'
  echo "==> pass $pass: canonicality architecture guard"
  make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
  echo "==> pass $pass: immutable incremental, complete historical replay and cross-filesystem negatives"
  python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6568
  python3 scripts/impl26/verify_impl26_delivery_6568.py --check-cut-6568
done
echo "==> final: compile service and official maintenance command without deployment"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/scavium-6568-build.XXXXXX")"
trap 'rm -rf "$BUILD_DIR"' EXIT
go build -p 1 -buildvcs=false -o "$BUILD_DIR/scavium-faucet" ./cmd/scavium-faucet
go build -p 1 -buildvcs=false -o "$BUILD_DIR/accounting-reconcile" ./cmd/scavium-faucet/maintenance/accounting-reconcile
"$BUILD_DIR/accounting-reconcile" --help
bash -n scripts/check-impl26-functional-6568.sh
echo "PASS: Impl26 cut 6568 x$PASSES; ERC20 ACK, actual gas and existing-result recovery; no remote side effects"
