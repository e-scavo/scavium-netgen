#!/usr/bin/env bash
# Impl26 6521-6524 focal acceptance. No real RPC, no live browser, no
# transfer, no production SQLite, no SSH, no suite integral and no race suite.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOMAXPROCS="${GOMAXPROCS:-2}"
export GOPROXY="${GOPROXY:-off}"
export GOSUMDB="${GOSUMDB:-off}"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.2 existing historical claim browser GET-only"
  node --check cmd/scavium-faucet/internal/frontend/web/static/faucet.js
  node scripts/impl26/test-existing-claim-lookup-6521-6522.cjs
  node scripts/impl26/test-public-claim-identity-6502.cjs
  node scripts/impl26/test-claim-status-reconciliation-6517.cjs
  node scripts/impl26/test-claim-result-reconciliation-6497-6498.cjs
  node scripts/impl26/test-address-lookup-isolation-6492.cjs
  echo "==> focused pass ${pass}: PX6.1 historical receipt, two synthetic RPCs"
  python3 -m unittest -q scripts/impl26/test-qbft-payout-receipt-6524.py scripts/impl26/test-qbft-observation-6500.py
  echo "==> focused pass ${pass}: embedded public HTML and script"
  go test -count=1 -p=2 -run 'TestPublicExistingClaimEmbeddedHTML6524|TestPhase30PublicFaucetJSMatchesSource6518|TestHandlerServesStaticJS' ./cmd/scavium-faucet/internal/frontend
done
python3 -m py_compile scripts/accept-impl26-px61-qbft-6500.py scripts/impl26/test-qbft-payout-receipt-6524.py
bash -n scripts/check-impl26-functional-6521-6524.sh
printf '%s\n' 'PASS: 6521-6524 focused checks x2; no remote side effects'
