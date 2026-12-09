#!/usr/bin/env bash
# Impl26 6563: owner funding GET/POST safe stage diagnostics and read-only isolation.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: funding proof stage diagnostics / owner isolation"
  GOPROXY=off go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi \
    -run '^(TestIter6563|TestWalletInfra6560LiveHTTPErrorContract|TestIter6562OwnerSignedFundingHTTPAndNoDisclosure)$'
  echo "==> focused pass ${pass}: 6563 tamper/EXDEV and historical 6562.1"
  python3 -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6563 \
    scripts.impl26.test_verify_impl26_delivery_6562_1
  echo "==> focused pass ${pass}: sealed SHA256 and append-only verification"
  python3 scripts/impl26/verify_impl26_delivery_6563.py --check-cut-6563
  python3 scripts/impl26/verify_impl26_delivery_6562_1.py --check-cut-6562-1
done
bash -n scripts/check-impl26-functional-6563.sh
if ! diff -u <(gofmt -l cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go cmd/scavium-faucet/internal/httpapi/campaign_funding_diagnostic_iter6563_test.go cmd/scavium-faucet/internal/httpapi/campaign_funding_owner_isolation_iter6563_test.go) /dev/null; then
  echo 'FAIL: Go source is not gofmt-stable' >&2
  exit 1
fi
echo 'PASS: focused implementation 6563 x2; diagnostics only; offline and no remote side effects'
