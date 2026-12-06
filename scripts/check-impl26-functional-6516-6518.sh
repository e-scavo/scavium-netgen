#!/usr/bin/env bash
# Impl26 focal-only: browser stale response & idempotent claim reconciliation,
# Phase30 served web JS SHA, historical public payment and safe rollback.
# No live HTTP endpoint, wallet, payment, SSH, or writable production DB.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for pass in 1 2; do
  echo "==> focused pass ${pass}: PX5.2 browser stale catalog and claim reconciliation"
  node scripts/impl26/test-token-catalog-network-race-6516.cjs
  node scripts/impl26/test-claim-status-reconciliation-6517.cjs
  node scripts/impl26/test-token-catalog-selection-6508.cjs
  node scripts/impl26/test-claim-result-reconciliation-6497-6498.cjs
  node scripts/impl26/test-public-availability-6501.cjs
  node scripts/impl26/test-public-claim-identity-6502.cjs
  node scripts/impl26/test-proof-context-6496.cjs
  node scripts/impl26/test-submission-singleflight-6494.cjs

  echo "==> focused pass ${pass}: PX5.1/PX5.2 Phase30 live remote-script simulation + rollback"
  python3 -m unittest -q scripts.test_scavium_faucet_migration_6488_4 scripts.test_phase30_public_payment_6513
  echo "==> focused pass ${pass}: PX1 SQLite acceptance and PX5.1 public boundary"
  python3 -m unittest -q scripts.test_accept_impl26_px1_legacy_upgrade_6491 scripts.test_px51_public_boundary_6489
  echo "==> focused pass ${pass}: actual frontend embedded asset matches DEV source"
  GOPROXY=off GOSUMDB=off go test -count=1 -run 'TestPhase30PublicFaucetJSMatchesSource6518|TestHandlerServesStaticJS' ./cmd/scavium-faucet/internal/frontend
  bash -n scripts/migrate-scavium-faucet-phase30.sh
  node --check cmd/scavium-faucet/internal/frontend/web/static/faucet.js
done
printf '%s\n' 'PASS: focused implementation 6516-6518 x2; no transfers, VPS changes or writable production database'
