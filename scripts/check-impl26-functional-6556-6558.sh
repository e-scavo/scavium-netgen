#!/usr/bin/env bash
# PhaseX Impl26 6556-6558: isolated, offline functional tests only.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> focused pass ${pass}: PX1 isolated offline backup restore 6556"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_rehearse_px1_first_install_restore_6556
  echo "==> focused pass ${pass}: PX6.1 supervised QBFT crypto acceptance 6557 (synthetic only)"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_accept_px61_qbftproof_6557
  echo "==> focused pass ${pass}: 6558 delivery/integrity negatives"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6558
done
python3 -m py_compile \
 scripts/impl26/rehearse_px1_first_install_restore_6556.py \
 scripts/impl26/test_rehearse_px1_first_install_restore_6556.py \
 scripts/impl26/accept_px61_qbftproof_6557.py \
 scripts/impl26/test_accept_px61_qbftproof_6557.py \
 scripts/impl26/verify_impl26_delivery_6558.py \
 scripts/impl26/test_verify_impl26_delivery_6558.py
bash -n scripts/check-impl26-functional-6556-6558.sh
printf 'PASS: focused implementation 6556-6558 x%s; synthetic/offline only\n' "$PASSES"
