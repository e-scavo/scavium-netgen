#!/usr/bin/env bash
# Impl26 focused PX5.1 role stage/restart/rollback and PX6.1 evidence.
# All tests offline/local. No TESTNET, remote RPC, service restart,
# production DB, payment, integration suite or race suite.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export GOPROXY="${GOPROXY:-off}"
export GOSUMDB="${GOSUMDB:-off}"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.1 provisioning, role isolation and rollback"
  python3 -m unittest -q scripts.test_prepare_impl26_px51_team_roles_6525 scripts.test_accept_impl26_px51_roles_6520
  go test -count=1 -p=2 -run 'TestAdmin6519WhoAmI|TestAdmin5418RouteRoleDenialMatrix|TestRoles4695PermissionMatrix' \
    ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/admin
  echo "==> focused pass ${pass}: PX6.1 operator provenance and dual receipt"
  python3 -m unittest -q scripts/impl26/test-qbft-operator-evidence-6527.py \
    scripts/impl26/test-qbft-payout-receipt-6524.py scripts/impl26/test-qbft-observation-6500.py
done
python3 -m py_compile scripts/prepare-impl26-px51-team-roles-6525.py \
    scripts/test_prepare_impl26_px51_team_roles_6525.py \
    scripts/accept-impl26-px61-qbft-6500.py \
    scripts/impl26/test-qbft-operator-evidence-6527.py
bash -n scripts/check-impl26-functional-6525-6528.sh
printf '%s\n' 'PASS: 6525-6528 focused checks x2, no remote side effects'
