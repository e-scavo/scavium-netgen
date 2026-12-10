#!/usr/bin/env bash
# Impl26 6564: focus only Wallet handoff dependencies and source-integrity.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
# Complete before manifest sealing: file imports must never drift.
declare -a GO=(
  cmd/scavium-faucet/internal/funding/models.go
  cmd/scavium-faucet/internal/funding/service.go
  cmd/scavium-faucet/internal/funding/deposit_policy_iter6564.go
  cmd/scavium-faucet/internal/faucet/campaign_compatibility_iter6564.go
  cmd/scavium-faucet/internal/httpapi/campaign_compatibility_iter6564.go
  cmd/scavium-faucet/internal/httpapi/campaign_funding_6562.go
  cmd/scavium-faucet/internal/httpapi/handler.go
  cmd/scavium-faucet/internal/httpapi/campaign_guidance_iter6564_test.go
  cmd/scavium-faucet/internal/store/sqlite/campaign_funding_6562.go
)
if [[ -n "$(gofmt -l "${GO[@]}")" ]]; then
  echo "FAIL: Go source changed after SHA seal" >&2
  exit 1
fi
for ((pass=1; pass<=PASSES; pass++)); do
  echo "==> pass $pass: owner funding policy + public compatibility, 6562/6563 regressions"
  GOPROXY=off go test -count=1 -timeout=180s -run \
    'TestIter6564|TestIter6563FundingProof|TestIter6562OwnerSignedFundingHTTPAndNoDisclosure' \
    ./cmd/scavium-faucet/internal/httpapi
  GOPROXY=off go test -count=1 -timeout=180s -run \
    'TestIter6562VerifiedDepositsRejectForgedChainOrAmount' \
    ./cmd/scavium-faucet/internal/funding
  GOPROXY=off go test -count=1 -timeout=180s -run \
    'TestIter6562' ./cmd/scavium-faucet/internal/store/sqlite
  echo "==> pass $pass: SHA256 + history + tamper + EXDEV"
  python3 -m unittest -q scripts.impl26.test_verify_impl26_delivery_6564
  python3 scripts/impl26/verify_impl26_delivery_6564.py --check-cut-6564
done
bash -n scripts/check-impl26-functional-6564.sh
echo "PASS: SCAVIUM Faucet Impl26 6564, two focused passes and strict integrity"
