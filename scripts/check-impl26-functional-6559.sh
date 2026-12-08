#!/usr/bin/env bash
# Impl26/6559: focused WAL wallet challenge safety and manifest tests only.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1;pass<=PASSES;pass++)); do
  echo "==> focused pass ${pass}: 6559 SQLite wallet challenge WAL writer/one-use"
  go test -p=2 -count=1 -timeout=90s ./cmd/scavium-faucet/internal/store/sqlite \
    -run 'TestIter6559|TestWalletChallenge1025|TestConsumeWalletChallenge1021|TestIter5769WalletChallengeRejectsBlobEvidenceAcrossReadersAndWriters|TestWalletChallenge1023|TestWalletChallenge1026|TestIter1813|TestIter5771|TestIter5751'
  echo "==> focused pass ${pass}: owner campaign 401/503 transport contracts"
  go test -p=2 -count=1 -timeout=90s ./cmd/scavium-faucet/internal/httpapi \
    -run 'TestOwnerCampaign5500StorageFaultIsUnavailableNotBadRequest|TestOwnerCampaign3923|TestOwnerCampaign3938|TestOwnerCampaign5801'
  echo "==> focused pass ${pass}: 6559 manifest negative fixtures"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6559
done
python3 -m py_compile scripts/impl26/verify_impl26_delivery_6559.py scripts/impl26/test_verify_impl26_delivery_6559.py
bash -n scripts/check-impl26-functional-6559.sh
printf 'PASS: focused implementation 6559 x%s; synthetic/offline only\n' "$PASSES"
