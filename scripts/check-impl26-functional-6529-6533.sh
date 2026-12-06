#!/usr/bin/env bash
# Offline focused PX5.1 role matrix, PX1 semantic migration proof, PX6.1 pinned native payout and PX5.4
# pre/post failover snapshot evidence; no deployed service, payment or RPC.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export GOPROXY="${GOPROXY:-off}"
export GOSUMDB="${GOSUMDB:-off}"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX1 offline source, immutable row identity and PX5.4 failover copies"
  python3 -m unittest -q \
    scripts.test_accept_impl26_px1_legacy_upgrade_6491 \
    scripts.impl26.test_verify_px1_row_identity_6530 \
    scripts.impl26.test_compare_px54_failover_copies_6532
  echo "==> focused pass ${pass}: PX6.1 two-RPC receipt + native transfer identity"
  python3 -m unittest -q \
    scripts.impl26.test_qbft_native_transfer_6533 \
    scripts/impl26/test-qbft-operator-evidence-6527.py \
    scripts/impl26/test-qbft-observation-6500.py
  echo "==> focused pass ${pass}: PX5.1 real registered-route role authorization matrix (httptest only)"
  timeout 40s go test -count=1 -p=2 -timeout=35s -run 'TestAdmin5418RouteRoleDenialMatrix|TestAdmin6519WhoAmI|TestRoles4695PermissionMatrix' \
    ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/admin
  echo "==> focused pass ${pass}: PX1 existing Go copy/restore contracts"
  timeout 40s go test -count=1 -p=2 -timeout=35s -run 'Test.*(6330|6333|6335|6336|6337|6466|6475)' \
    ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal
done
python3 -m py_compile scripts/accept-impl26-px1-legacy-upgrade-6491.py \
  scripts/impl26/verify_px1_row_identity_6530.py \
  scripts/impl26/compare_px54_failover_copies_6532.py \
  scripts/impl26/test_qbft_native_transfer_6533.py \
  scripts/accept-impl26-px61-qbft-6500.py
bash -n scripts/check-impl26-functional-6529-6533.sh
printf '%s\n' 'PASS: 6529-6533 focused x2; no remote side effects'
