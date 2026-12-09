#!/usr/bin/env bash
# Impl26/6560: wallet proof storage diagnostics, privacy and real WAL contention.
# Intentionally focal only. Never contacts TESTNET or mutates a live SQLite.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: 6560 SQLite real busy and single-use recovery + 6559 regression"
  go test -p=2 -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite \
    -run 'TestIter6560RealBusyOnChallengeCreateAndConsumeThenRecovery|TestIter6559'
  echo "==> focused pass ${pass}: 6560 service-stage attribution"
  go test -p=2 -count=1 -timeout=90s ./cmd/scavium-faucet/internal/faucet \
    -run 'TestWalletStoreStage6560'
  echo "==> focused pass ${pass}: 6560 HTTP diagnostics (redaction, busy/locked, 401/503)"
  go test -p=2 -count=1 -timeout=90s ./cmd/scavium-faucet/internal/httpapi \
    -run 'TestWalletInfra6560|TestOwnerCampaign5500StorageFaultIsUnavailableNotBadRequest|TestWalletChallenge5492BackendFailureIsRetryable503'
  echo "==> focused pass ${pass}: 6560 manifest integrity negative fixtures"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6560
done
python3 -m py_compile scripts/impl26/verify_impl26_delivery_6560.py scripts/impl26/test_verify_impl26_delivery_6560.py
bash -n scripts/check-impl26-functional-6560.sh
printf 'PASS: focused implementation 6560 x%s; synthetic/offline only\n' "$PASSES"
