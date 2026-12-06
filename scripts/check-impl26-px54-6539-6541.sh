#!/usr/bin/env bash
# Offline fixtures only. Does not read/modify live DB, use RPC, or restart services.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.4 online backup -> private paused review -> offline preflight"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_capture_px54_online_backup_6539 \
    scripts.impl26.test_inventory_px54_paused_6540 \
    scripts.impl26.test_px54_capture_review_integration_6541
  echo "==> focused pass ${pass}: PX5.4 prior quiet/evidence regression"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_preflight_px54_quiet_6534 \
    scripts.impl26.test_verify_px54_failover_evidence_6535
done
python3 -m py_compile \
  scripts/impl26/capture_px54_online_backup_6539.py \
  scripts/impl26/inventory_px54_paused_6540.py \
  scripts/impl26/test_capture_px54_online_backup_6539.py \
  scripts/impl26/test_inventory_px54_paused_6540.py \
  scripts/impl26/test_px54_capture_review_integration_6541.py
bash -n scripts/check-impl26-px54-6539-6541.sh
printf '%s\n' 'PASS: focused PX5.4 6539-6541 x2, no remote side effects'
