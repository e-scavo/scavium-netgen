#!/usr/bin/env bash
# Impl26 6515.1: verify the canonical PX1 SQLite fixture after 6510 validation.
# Offline only: uses a disposable real SQLite database and a mocked rehearsal CLI.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> PX1 canonical SQLite fixture regression pass ${pass}"
  python3 -m unittest -q scripts.test_accept_impl26_px1_legacy_upgrade_6491
  echo "==> PX1 public boundary compatibility pass ${pass}"
  python3 -m unittest -q scripts.test_px51_public_boundary_6489
  python3 -m py_compile scripts/test_accept_impl26_px1_legacy_upgrade_6491.py \
    scripts/accept-impl26-px1-legacy-upgrade-6491.py
done
printf '%s\n' 'PASS: 6515.1 canonical PX1 SQLite fixture and public boundary, 2 rounds'
