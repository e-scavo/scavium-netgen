#!/usr/bin/env bash
# Focused iterations 6519-6520: real local Go route + safe loopback probe tests.
# No live HTTP endpoint, wallet, SSH, RPC, SQLite writes, or funds.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export GOPROXY="${GOPROXY:-off}"
export GOSUMDB="${GOSUMDB:-off}"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.1 role introspection and registered-route guards"
  go test -count=1 -p=2 \
    -run 'TestAdmin6519WhoAmI|TestAdmin5307RegisteredHTTPRouteContract|TestAdmin5418RouteRoleDenialMatrix|TestAdmin4693DuplicateRoleTokenDenied|TestRoles4695PermissionMatrix|TestRole5129ReadResourceMatrix|TestRole5130MiddlewareFutureReadFailClosed|TestAdmin4687RoleMatrix|TestAdmin4688RoleMiddleware' \
    ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/app ./cmd/scavium-faucet/internal/admin
  echo "==> focused pass ${pass}: safe operational role observation"
  python3 -m unittest -q scripts.test_accept_impl26_px51_roles_6520
  python3 -m py_compile scripts/accept-impl26-px51-roles-readonly-6520.py scripts/test_accept_impl26_px51_roles_6520.py
  bash -n scripts/check-impl26-functional-6519-6520.sh
done
printf '%s\n' 'PASS: focused implementation 6519-6520 x2; no remote side effects'
