#!/usr/bin/env bash
# Offline focused functional acceptance, no public RPC, live funds or write access.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.2 ambiguous payment recovery and token identity"
  node --check cmd/scavium-faucet/internal/frontend/web/static/faucet.js
  node scripts/impl26/test-ambiguous-claim-ledger-6505-6506.cjs
  node scripts/impl26/test-token-catalog-selection-6508.cjs
  echo "==> focused pass ${pass}: legacy public claim, wallet, captcha and address regressions"
  for test in \
    test-public-availability-6501.cjs \
    test-public-claim-identity-6502.cjs \
    test-captcha-post-reconciliation-6503.cjs \
    test-wallet-pause-before-post-6504.cjs \
    test-proof-context-6496.cjs \
    test-claim-result-reconciliation-6497-6498.cjs \
    test-address-lookup-isolation-6492.cjs \
    test-secure-idempotency-6493.cjs \
    test-submission-singleflight-6494.cjs \
    test-public-claim-polling-6488.26.cjs \
    test-public-claim-retry-6393.cjs \
    test-public-captcha-recaptcha-6430.cjs \
    test-public-claim-resume-6407.cjs \
    test-public-claim-session-6403.cjs \
    test-public-wallet-flow-6356.cjs \
    test-public-wallet-6963-6368.cjs \
    test-public-wallet-network-switch-6382.cjs \
    test-public-wallet-add-network-6465.cjs; do
      node "scripts/impl26/$test"
  done
  echo "==> focused pass ${pass}: PX1, PX5.1 and PX6.1 offline Python contracts"
  python3 -m unittest -q \
    scripts/impl26/test-release-accept-6499.py \
    scripts/impl26/test-qbft-observation-6500.py \
    scripts/test_px51_public_boundary_6489.py \
    scripts/test_accept_impl26_px1_legacy_upgrade_6491.py
done
bash -n scripts/check-impl26-functional-6505-6509.sh
printf '%s\n' 'PASS: focused 6505-6509 twice; no funds, VPS or writable DB access'
