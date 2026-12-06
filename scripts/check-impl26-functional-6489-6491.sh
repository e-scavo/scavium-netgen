#!/usr/bin/env bash
# Focal checks only: no network probes, no service restart, no funds, no DB writes.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
echo '==> PX5.1 public security/anonymous admin + historical preflight (2 passes)'
for _ in 1 2; do
  python3 -m unittest -q scripts/test_scavium_faucet_deployment_preflight.py scripts/test_px51_public_boundary_6489.py
done
echo '==> PX5.2 confirmed payment and public wallet address parity (2 passes)'
for _ in 1 2; do
  python3 -m unittest -q scripts/test-verify-scavium-faucet-confirmed-e2e.py
done
echo '==> PX1 offline source/upgrade/restore acceptance (2 passes)'
for _ in 1 2; do
  python3 -m unittest -q scripts/test_accept_impl26_px1_legacy_upgrade_6491.py
done
echo 'PASS: cross-phase functional acceptance focal checks; no VPS or funds changed'
