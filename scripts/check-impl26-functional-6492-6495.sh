#!/usr/bin/env bash
# Offline focal checks only. No payments, RPC, production database or VPS changes.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
: "${GOPROXY:=off}"
export GOPROXY
for pass in 1 2; do
  echo "==> focused pass ${pass}: web concurrency, idempotency, historical browser flows"
  node --check cmd/scavium-faucet/internal/frontend/web/static/faucet.js
  node scripts/impl26/test-address-lookup-isolation-6492.cjs
  node scripts/impl26/test-secure-idempotency-6493.cjs
  node scripts/impl26/test-submission-singleflight-6494.cjs
  node scripts/impl26/test-public-claim-polling-6488.26.cjs
  node scripts/impl26/test-public-claim-retry-6393.cjs
  echo "==> focused pass ${pass}: PX5.3 dual-custodian signature artifact and compatibility"
  go test -count=1 -timeout=90s ./cmd/scavium-faucet/maintenance/approver-rollover \
    -run 'Test(DualCustodianSignatureFiles6495|ApproverRolloverDualCustodian6437|ApproverRollover6340ActualEd25519Stages)$'
done
echo 'PASS: four implementation iterations focal; no new claim, no VPS operations'
