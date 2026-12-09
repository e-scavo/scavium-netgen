#!/usr/bin/env bash
# Impl26 6560.2: integrity-only correction; no production Go changed.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo "FAIL: FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: 6560.1 repaired chain + original negative fixtures"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6560_1
  echo "==> focused pass ${pass}: 6560 manifest negative fixtures"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6560
  echo "==> focused pass ${pass}: 6560.2 strict reconciliation"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6560_2
  python3 scripts/impl26/verify_impl26_delivery_6560_2.py --check-cut-6560-2
done
python3 -m py_compile scripts/impl26/verify_impl26_delivery_6560_1.py scripts/impl26/verify_impl26_delivery_6560_2.py scripts/impl26/test_verify_impl26_delivery_6560_2.py
bash -n scripts/check-impl26-functional-6560-2.sh
printf 'PASS: focused implementation 6560.2 x%s; integrity only, offline
' "$PASSES"
