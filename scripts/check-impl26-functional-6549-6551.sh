#!/usr/bin/env bash
# Offline focused checks: capture mocks + actual Go secp256k1 crypto, no RPC.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != "1" && "$PASSES" != "2" ]]; then
  echo 'FAIL: FOCUSED_PASSES must be 1 or 2' >&2
  exit 2
fi
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> focused pass ${pass}: PX6.1 6549 pinned header capture (mock RPC)"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_capture_px61_qbft_header_6549
  echo "==> focused pass ${pass}: PX6.1 6550 real ECDSA signer recovery (synthetic headers)"
  GOPROXY=off GOSUMDB=off go test -count=1 ./scripts/impl26/qbftproof
  echo "==> focused pass ${pass}: 6551 delivery validator negatives"
  python3 -W error::ResourceWarning -m unittest -q scripts.impl26.test_verify_impl26_delivery_6551
done
python3 -m py_compile \
  scripts/impl26/capture_px61_qbft_header_6549.py \
  scripts/impl26/test_capture_px61_qbft_header_6549.py \
  scripts/impl26/verify_impl26_delivery_6551.py \
  scripts/impl26/test_verify_impl26_delivery_6551.py
bash -n scripts/check-impl26-functional-6549-6551.sh
printf 'PASS: focused implementation 6549-6551 x%s; offline only\n' "$PASSES"
