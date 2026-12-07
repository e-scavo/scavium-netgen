#!/usr/bin/env bash
# Focused and offline: NO real RPC requests, DB migrations, live service or transfers.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> focused pass ${pass}: PX6.1 offline acceptance evidence"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_attest_px61_dual_evidence_6546
  echo "==> focused pass ${pass}: PX6.1 QBFT committed-seal structure"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_inspect_px61_qbft_seals_6547
  echo "==> focused pass ${pass}: incremental delivery integrity"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6548
done
python3 -m py_compile \
  scripts/impl26/attest_px61_dual_evidence_6546.py \
  scripts/impl26/test_attest_px61_dual_evidence_6546.py \
  scripts/impl26/inspect_px61_qbft_seals_6547.py \
  scripts/impl26/test_inspect_px61_qbft_seals_6547.py \
  scripts/impl26/verify_impl26_delivery_6548.py \
  scripts/impl26/test_verify_impl26_delivery_6548.py
bash -n scripts/check-impl26-functional-6546-6548.sh
printf 'PASS: focused implementation 6546-6548 x%s; offline only\n' "$PASSES"
