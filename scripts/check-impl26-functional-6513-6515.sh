#!/usr/bin/env bash
# Impl26 focal-only gate: public historical claim/history, Phase30 hash,
# authenticated/anonymous admin boundaries, rollback, and PX1 regression.
# Local simulation only; never connects to real VPS or sends funds.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.2 strict read-only HTTP release gate"
  python3 -m unittest -q scripts.test_phase30_public_payment_6513
  echo "==> focused pass ${pass}: actual generated Phase30 remote script, rollback and admin controls"
  python3 -m unittest -q scripts.test_scavium_faucet_migration_6488_4
  echo "==> focused pass ${pass}: PX1 offline-copy and PX5.1 public boundary regressions"
  python3 -m unittest -q scripts.test_accept_impl26_px1_legacy_upgrade_6491 scripts.test_px51_public_boundary_6489
  bash -n scripts/migrate-scavium-faucet-phase30.sh
  python3 -m py_compile scripts/impl26/verify-phase30-public-payment-6513.py
done
printf '%s\n' 'PASS: 6513-6515 release gate focal; local only; no VPS, transfers or production SQLite writes'
