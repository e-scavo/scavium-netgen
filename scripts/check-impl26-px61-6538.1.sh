#!/usr/bin/env bash
# Corrective 6538.1: canonical synthetic QBFT RPC fixture, offline-only.
# Retains all read-only RPC checks, no TESTNET, SQLite, payments or production service.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused correction 6538.1 pass ${pass}: canonical QBFT fixture"
  python3 -W error::ResourceWarning -m unittest -q \
    scripts.impl26.test_qbft_canonical_fixture_6538_1 \
    scripts.impl26.test_qbft_native_transfer_6533 \
    scripts.impl26.test_qbft_window_recheck_6536 \
    scripts/impl26/test-qbft-observation-6500.py
 done
python3 -m py_compile \
  scripts/impl26/test-qbft-observation-6500.py \
  scripts/impl26/test_qbft_canonical_fixture_6538_1.py
bash -n scripts/check-impl26-px61-6538.1.sh
printf '%s\n' 'PASS: 6538.1 canonical QBFT fixture corrective x2; no remote side effects'
