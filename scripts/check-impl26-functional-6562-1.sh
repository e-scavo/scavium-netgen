#!/usr/bin/env bash
# Impl26 6562.1: format-only manifest reconciliation, isolated cross-device QA.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: 6562 historical & 6562.1 negative/cross-device"
  python3 -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6562 \
    scripts.impl26.test_verify_impl26_delivery_6562_1
  echo "==> focused pass ${pass}: 6562.1 exact SHA256 / history"
  python3 scripts/impl26/verify_impl26_delivery_6562_1.py --check-cut-6562-1
  echo "==> focused pass ${pass}: 6562 historical CLI delegates to sealed 6562.1"
  python3 scripts/impl26/verify_impl26_delivery_6562.py --check-cut-6562
done
bash -n scripts/check-impl26-functional-6562-1.sh
echo 'PASS: focused implementation 6562.1 x2; integrity only; no remote side effects'
