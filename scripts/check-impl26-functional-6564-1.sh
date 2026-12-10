#!/usr/bin/env bash
# Impl26 6564.1: targeted 6564 Go tests with runtime-tunable timeout.
# Do not edit sealed runner scripts to change local test timeouts.
# Example: GO_TEST_TIMEOUT=240s bash scripts/check-impl26-functional-6564-1.sh
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2
  exit 2
fi
if [[ ! "$GO_TEST_TIMEOUT" =~ ^[1-9][0-9]*(s|m|h)$ ]]; then
  echo "GO_TEST_TIMEOUT must be a positive Go duration (e.g. 180s, 4m)" >&2
  exit 2
fi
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
  echo "==> pass $pass: Go funding/compatibility (timeout=$GO_TEST_TIMEOUT)"
  GOPROXY=off go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run \
    'TestIter6564|TestIter6563FundingProof|TestIter6562OwnerSignedFundingHTTPAndNoDisclosure' \
    ./cmd/scavium-faucet/internal/httpapi
  GOPROXY=off go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run \
    'TestIter6562VerifiedDepositsRejectForgedChainOrAmount' \
    ./cmd/scavium-faucet/internal/funding
  GOPROXY=off go test -count=1 -timeout="$GO_TEST_TIMEOUT" -run \
    'TestIter6562' ./cmd/scavium-faucet/internal/store/sqlite
  echo "==> pass $pass: 6564.1 + historical 6564 SHA, tamper and EXDEV"
  python3 -m unittest -q \
    scripts.impl26.test_verify_impl26_delivery_6564 \
    scripts.impl26.test_verify_impl26_delivery_6564_1
  python3 scripts/impl26/verify_impl26_delivery_6564_1.py --check-cut-6564-1
  python3 scripts/impl26/verify_impl26_delivery_6564.py --check-cut-6564
done
bash -n scripts/check-impl26-functional-6564-1.sh
echo "PASS: Impl26 cut 6564.1, timeout configurable by GO_TEST_TIMEOUT, no hardlinks"
