#!/usr/bin/env bash
# Incremental 6534–6538. Offline-only focused evidence checks, two real passes.
# Intentionally no end-to-end Go suite, no race, no live DB, RPC, TESTNET or new payment.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export GOPROXY="${GOPROXY:-off}"
export GOSUMDB="${GOSUMDB:-off}"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.4 offline quiescence and joined pre/post evidence"
  python3 -m unittest -q \
    scripts.impl26.test_preflight_px54_quiet_6534 \
    scripts.impl26.test_verify_px54_failover_evidence_6535 \
    scripts.impl26.test_compare_px54_failover_copies_6532
  echo "==> focused pass ${pass}: PX6.1 reorg-window canonical repeat and native payout identity"
  python3 -m unittest -q \
    scripts.impl26.test_qbft_window_recheck_6536 \
    scripts.impl26.test_qbft_native_transfer_6533
  echo "==> focused pass ${pass}: PX1 legacy SQLite semantic proof and mandatory base tables"
  python3 -m unittest -q \
    scripts.impl26.test_px1_minimum_source_schema_6537 \
    scripts.impl26.test_verify_px1_row_identity_6530 \
    scripts.test_accept_impl26_px1_legacy_upgrade_6491
done
python3 -m py_compile \
  scripts/impl26/preflight_px54_quiet_6534.py \
  scripts/impl26/verify_px54_failover_evidence_6535.py \
  scripts/impl26/test_preflight_px54_quiet_6534.py \
  scripts/impl26/test_verify_px54_failover_evidence_6535.py \
  scripts/impl26/test_qbft_window_recheck_6536.py \
  scripts/impl26/test_px1_minimum_source_schema_6537.py \
  scripts/impl26/verify_px1_row_identity_6530.py \
  scripts/accept-impl26-px61-qbft-6500.py
bash -n scripts/check-impl26-functional-6534-6538.sh
printf '%s\n' 'PASS: focused implementation 6534-6538 x2; no remote side effects'
