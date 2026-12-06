#!/usr/bin/env bash
# Offline focal functional regressions only. No live RPC, new funds, DB writes,
# production migration, integral Go suite or race suite.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.2 wallet proof, ambiguous claim and previous UX"
  node --check cmd/scavium-faucet/internal/frontend/web/static/faucet.js
  node scripts/impl26/test-proof-context-6496.cjs
  node scripts/impl26/test-claim-result-reconciliation-6497-6498.cjs
  node scripts/impl26/test-address-lookup-isolation-6492.cjs
  node scripts/impl26/test-secure-idempotency-6493.cjs
  node scripts/impl26/test-submission-singleflight-6494.cjs
  node scripts/impl26/test-public-claim-polling-6488.26.cjs
  node scripts/impl26/test-public-claim-retry-6393.cjs
  echo "==> focused pass ${pass}: PX5.1/PX5.2 release gate (mocked network)"
  python3 -m unittest -q scripts/impl26/test-release-accept-6499.py
  echo "==> focused pass ${pass}: PX6.1 QBFT two-node synthetic RPC"
  python3 -m unittest -q scripts/impl26/test-qbft-observation-6500.py
  echo "==> focused pass ${pass}: existing PX5.1 public boundary and PX1 legacy contracts"
  python3 -m unittest -q scripts/test_px51_public_boundary_6489.py scripts/test_accept_impl26_px1_legacy_upgrade_6491.py
done
bash -n scripts/accept-impl26-px51-px52-live-6499.sh \
  scripts/accept-impl26-px52-public-history-6488.28.sh \
  scripts/check-impl26-functional-6496-6500.sh
python3 -m py_compile scripts/accept-impl26-px61-qbft-6500.py
printf '%s\n' 'PASS: offline functional checks 6496-6500; no funds, VPS or writable DB access'
