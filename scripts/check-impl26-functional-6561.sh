#!/usr/bin/env bash
# Impl26 6561: focused owner campaign POST WAL/atomicity + delivery.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo "FAIL: FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: real SQLite owner WAL/atomicity and prior contract"
  go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestIter6561|TestIter5842|TestIter5845|TestIter5850|TestIter5861|TestIter5874|TestIter5881|TestIter5837)'
  echo "==> focused pass ${pass}: signed owner HTTP, compatibility and safe diagnostics"
  go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/httpapi -run '^(TestIter6561|TestIter5832|TestIter5785|TestWalletInfra6560|TestOwnerCampaign4113)'
  echo "==> focused pass ${pass}: read-only inspector and sealed 6561 integrity"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_inspect_owner_campaign_6561_readonly scripts.impl26.test_verify_impl26_delivery_6561
  python3 scripts/impl26/verify_impl26_delivery_6561.py --check-cut-6561
done
python3 -m py_compile scripts/impl26/inspect_owner_campaign_6561_readonly.py scripts/impl26/verify_impl26_delivery_6561.py
bash -n scripts/check-impl26-functional-6561.sh
printf 'PASS: focused implementation 6561 x%s; offline, no network/production writes\n' "$PASSES"
