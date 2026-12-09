#!/usr/bin/env bash
# Impl26 6563.1: operator's import-only delta; no Go production or TESTNET changes.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: 6563 historical negatives and strict 6563.1 reconciliation"
  python3 -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6563 \
    scripts.impl26.test_verify_impl26_delivery_6563_1 \
    scripts.impl26.test_verify_impl26_delivery_6562_1
  echo "==> focused pass ${pass}: 6563.1 immutable hashes and historical shadow"
  python3 scripts/impl26/verify_impl26_delivery_6563_1.py --check-cut-6563-1
  python3 scripts/impl26/verify_impl26_delivery_6563.py --check-cut-6563
  python3 scripts/impl26/verify_impl26_delivery_6562_1.py --check-cut-6562-1
done
bash -n scripts/check-impl26-functional-6563-1.sh
if [ -n "$(gofmt -l cmd/scavium-faucet/internal/httpapi/campaign_funding_diagnostic_iter6563_test.go)" ]; then
  echo 'FAIL: sealed Go test is not gofmt-stable' >&2
  exit 1
fi
echo 'PASS: focused implementation 6563.1 x2; import-only integrity reconciliation, offline'
