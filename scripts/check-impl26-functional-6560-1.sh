#!/usr/bin/env bash
# Impl26 6560.1: SHA256 seal reconciliation only; no Go/API/SQLite changes.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo "FAIL: FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: 6560.1 sealed manifest reconciliation, negative fixtures"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6560_1
  echo "==> focused pass ${pass}: 6560 manifest integrity negatives retained"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6560
  echo "==> focused pass ${pass}: 6560.1 delivery verifier"
  python3 scripts/impl26/verify_impl26_delivery_6560_1.py --check-cut-6560-1
done
python3 -m py_compile scripts/impl26/verify_impl26_delivery_6560_1.py scripts/impl26/test_verify_impl26_delivery_6560_1.py
bash -n scripts/check-impl26-functional-6560-1.sh
printf 'PASS: focused implementation 6560.1 x%s; integrity only, offline
' "$PASSES"
