#!/usr/bin/env bash
# Impl26 6561.1: cross-filesystem integrity-only repair. Go production unchanged.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo "FAIL: FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: original 6561 negative fixtures + cross-device repair"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6561 \
    scripts.impl26.test_verify_impl26_delivery_6561_1 \
    scripts.impl26.test_inspect_owner_campaign_6561_readonly
  echo "==> focused pass ${pass}: sealed 6561.1 delivery"
  python3 scripts/impl26/verify_impl26_delivery_6561_1.py --check-cut-6561-1
  echo "==> focused pass ${pass}: 6561 historical CLI still succeeds"
  python3 scripts/impl26/verify_impl26_delivery_6561.py --check-cut-6561
done
python3 -m py_compile scripts/impl26/verify_impl26_delivery_6561.py \
  scripts/impl26/test_verify_impl26_delivery_6561.py \
  scripts/impl26/verify_impl26_delivery_6561_1.py \
  scripts/impl26/test_verify_impl26_delivery_6561_1.py
bash -n scripts/check-impl26-functional-6561-1.sh
printf 'PASS: focused implementation 6561.1 x%s; integrity only, offline\n' "$PASSES"
