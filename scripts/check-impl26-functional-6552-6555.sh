#!/usr/bin/env bash
# Impl26/6552-6555: scoped offline Testnet gates + Flutter public preflight fixtures.
# Intentionally does not contact TESTNET, read SQLite production or run integral/race.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> focused pass ${pass}: 6552 Testnet/Mainnet acceptance criteria"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_acceptance_policy_6552
  echo "==> focused pass ${pass}: 6553 Wallet Flutter public GET contract (mock only)"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_check_flutter_testnet_public_6553
  echo "==> focused pass ${pass}: 6554 first-install offline SQLite backup (fixtures only)"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_px1_first_install_snapshot_6554
  echo "==> focused pass ${pass}: 6555 integrity negative tests"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6555
done
python3 -m py_compile \
  scripts/impl26/test_acceptance_policy_6552.py \
  scripts/impl26/check_flutter_testnet_public_6553.py \
  scripts/impl26/test_check_flutter_testnet_public_6553.py \
  scripts/impl26/verify_px1_first_install_snapshot_6554.py \
  scripts/impl26/test_verify_px1_first_install_snapshot_6554.py \
  scripts/impl26/verify_impl26_delivery_6555.py \
  scripts/impl26/test_verify_impl26_delivery_6555.py
bash -n scripts/check-impl26-functional-6552-6555.sh
printf 'PASS: focused implementation 6552-6555 x%s; offline only\n' "$PASSES"
