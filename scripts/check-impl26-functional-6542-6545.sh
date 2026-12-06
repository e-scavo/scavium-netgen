#!/usr/bin/env bash
# Offline focal: never accesses real RPC, live SQLite or remote services.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> focused pass ${pass}: PX6.1 protected configured-RPC bridge"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_accept_px61_configured_rpc_6542
  echo "==> focused pass ${pass}: PX6.1 canonical QBFT regression"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_qbft_native_transfer_6533 \
    scripts.impl26.test_qbft_window_recheck_6536
  python3 -W error::ResourceWarning scripts/impl26/test-qbft-operator-evidence-6527.py -q
  echo "==> focused pass ${pass}: PX1 offline source eligibility"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_inspect_px1_legacy_source_6544
done
python3 -m py_compile \
  scripts/impl26/accept_px61_configured_rpc_6542.py \
  scripts/impl26/test_accept_px61_configured_rpc_6542.py \
  scripts/impl26/inspect_px1_legacy_source_6544.py \
  scripts/impl26/test_inspect_px1_legacy_source_6544.py
bash -n scripts/check-impl26-functional-6542-6545.sh
printf 'PASS: focused implementation 6542-6545 x%s; synthetic RPCs only; no TESTNET or live DB side effects\n' "$PASSES"
