#!/usr/bin/env bash
# Impl26 6566: signed reconciliation by global hash, exact audit and history.
# All runs are local/offline. Never edit a sealed test script to change a timeout.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2
fi
if [[ ! "$GO_TEST_TIMEOUT" =~ ^[1-9][0-9]*(s|m|h)$ ]]; then
  echo "GO_TEST_TIMEOUT must be a positive duration (e.g. 180s)" >&2; exit 2
fi
export GOPROXY=off GOSUMDB=off
python3 scripts/impl26/verify_impl26_delivery_6566.py --check-cut-6566
mapfile -t GO_FILES < <(python3 - <<'PY'
from scripts.impl26 import verify_impl26_delivery_6566 as delivery
for name in sorted(delivery.REQUIRED):
    if name.endswith('.go'):
        print(name)
PY
)
if [[ ${#GO_FILES[@]} == 0 ]]; then echo "missing sealed Go source set" >&2; exit 1; fi
UNFORMATTED="$(gofmt -l "${GO_FILES[@]}")"
if [[ -n "$UNFORMATTED" ]]; then
  printf 'FAIL: gofmt changed after SHA sealing:\n%s\n' "$UNFORMATTED" >&2; exit 1
fi
run_focus() {
  local package="$1" pattern="$2" found
  found="$(go test -list "$pattern" "$package")"
  if [[ ! "$found" =~ (^|$'\n')Test[A-Za-z0-9_] ]]; then
    echo "FAIL: empty focal selection for $package" >&2; return 1
  fi
  go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run "$pattern" "$package"
}
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> pass $pass: signed hash reconciliation HTTP and previous Wallet contracts"
  run_focus ./cmd/scavium-faucet/internal/httpapi \
    '^TestIter6566|^TestIter6565SignedFundingCanonicalCreditAndDuplicate$|^TestIter6564OwnerPolicyProofAndRotation$|^TestIter6564PublicCampaignCompatibility$|^TestIter6563ForeignOwnerCannotReadFundingNoMutation$|^TestIter6562OwnerSignedFundingHTTPAndNoDisclosure$'
  echo "==> pass $pass: authoritative SQLite global uniqueness and concurrency"
  run_focus ./cmd/scavium-faucet/internal/store/sqlite \
    '^TestIter6566|^TestIter6562OwnerFundingAtomicDepositAndIsolation$|^TestIter6562InvalidMoneyAndSharedLedger$'
  echo "==> pass $pass: Besu/QBFT canonical deposits remain unchanged"
  run_focus ./cmd/scavium-faucet/internal/funding '^TestIter6565|^TestIter6562'
  run_focus ./cmd/scavium-faucet/internal/canonicalrpc '6565'
  echo "==> pass $pass: canonicality architecture guard"
  run_focus ./scripts/impl26/canonicalguard 'TestCanonicalGuard6565'
  go run ./scripts/impl26/canonicalguard --root . --timeout "$GO_TEST_TIMEOUT"
  echo "==> pass $pass: sealed bytes, history, tamper and cross-device"
  python3 -m unittest -q scripts.impl26.test_verify_impl26_delivery_6566
  python3 scripts/impl26/verify_impl26_delivery_6566.py --check-cut-6566
done
printf '==> final: go build Faucet (not deployed)\n'
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/scavium-6566-build.XXXXXX")"
trap 'rm -rf "$BUILD_DIR"' EXIT
go build -p 1 -buildvcs=false -o "$BUILD_DIR/scavium-faucet" ./cmd/scavium-faucet
bash -n scripts/check-impl26-functional-6566.sh
printf 'PASS: Impl26 cut 6566 x%s; owner signed global reconciliation; no transfers or deployment\n' "$PASSES"
