#!/usr/bin/env bash
# Impl26 6562: owner ERC20 campaign token + gas finance, read-only RPC, no live transfers.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo "FAIL: FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: owner ERC20 funding, SQLite, signed HTTP, receipt"
  # Serial package execution avoids noisy CGO/SQLite test concurrency on small DEV VMs.
  for pkg in funding store/sqlite chain httpapi; do
    go test -p 1 -count=1 -timeout=240s -run '^TestIter6562'       "./cmd/scavium-faucet/internal/${pkg}"
  done
  echo "==> focused pass ${pass}: SHA256, historical file archive and audit append-only"
  python3 -m unittest -q scripts.impl26.test_verify_impl26_delivery_6562
  python3 scripts/impl26/verify_impl26_delivery_6562.py --check-cut-6562
done
# Historic owner CRUD coverage is intentionally run once: it is unchanged
# and has passed standalone twice. New funding invariants run twice above.
echo '==> previous owner campaign 6561 regression (independent of new finance)'
for pkg in store/sqlite httpapi; do
  go test -p 1 -count=1 -timeout=240s     -run '^(TestIter6561PilotCreateDisabledAndAtomicAudit|TestOwnerCampaign3938HTTPToSQLiteLifecycle|TestOwnerCampaign5514SQLiteInvalidReplayKeyKeepsSignedChallenge)$'     "./cmd/scavium-faucet/internal/${pkg}"
done
bash -n scripts/check-impl26-functional-6562.sh
echo 'PASS: focused Impl26 6562 x2; offline only; no mainnet/testnet writes'
