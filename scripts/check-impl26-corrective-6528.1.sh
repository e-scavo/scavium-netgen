#!/usr/bin/env bash
# Impl26 6528.1: verify root-only policy and unprivileged DEV fixtures.
# Offline only: no TESTNET, systemd, wallet, SQLite production or payments.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export GOPROXY="${GOPROXY:-off}"
export GOSUMDB="${GOSUMDB:-off}"
for pass in 1 2; do
  echo "==> focused 6528.1 pass ${pass}: PX5.1 ownership fixture + identity"
  python3 -m unittest -q scripts.test_prepare_impl26_px51_team_roles_6525 scripts.test_accept_impl26_px51_roles_6520
  echo "==> focused 6528.1 pass ${pass}: Go role authorization"
  go test -count=1 -p=2 -run 'TestAdmin6519WhoAmI|TestAdmin5418RouteRoleDenialMatrix|TestRoles4695PermissionMatrix' \
    ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/admin
done
python3 -m py_compile scripts/prepare-impl26-px51-team-roles-6525.py \
  scripts/test_prepare_impl26_px51_team_roles_6525.py
bash -n scripts/check-impl26-corrective-6528.1.sh
printf '%s\n' 'PASS: focused corrective 6528.1 x2, no remote side effects'
