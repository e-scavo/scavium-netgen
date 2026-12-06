#!/usr/bin/env bash
# Impl26 focal-only acceptance: SQLite offline copy integrity + Phase30 binary
# provenance + anonymous admin deployment smoke/rollback. Never uses VPS.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX1 offline source, migration identity and sidecars"
  python3 -m unittest -q scripts/test_accept_impl26_px1_legacy_upgrade_6491.py
  echo "==> focused pass ${pass}: Phase30 real generated remote script, SHA256, smoke and rollback"
  python3 -m unittest -q scripts/test_scavium_faucet_migration_6488_4.py
  echo "==> focused pass ${pass}: existing PX5.1 public boundary / deployment preflight"
  python3 -m unittest -q scripts/test_px51_public_boundary_6489.py
  bash -n scripts/migrate-scavium-faucet-phase30.sh
  python3 -m py_compile scripts/accept-impl26-px1-legacy-upgrade-6491.py
 done
printf '%s\n' 'PASS: 6510-6512 focal acceptance; offline only, no funds/VPS/production DB access'
