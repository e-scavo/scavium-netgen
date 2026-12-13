#!/usr/bin/env bash
# Impl26 6569.4: audited U1000 cleanup and live-control regression; local only.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
export GOPROXY=off GOSUMDB=off
export PYTHONDONTWRITEBYTECODE=1
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT-180s}"
export GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT-600s}"
GO_CMD="${GO_CMD:-go}"

"$GO_CMD" version
python3 scripts/impl26/verify_impl26_delivery_6569_4.py --check-cut-6569.4
python3 scripts/impl26/focused_go_runner_6569_4.py --passes 2 \
  --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT" --go "$GO_CMD"

echo '==> vet affected packages'
"$GO_CMD" vet ./cmd/scavium-faucet/internal/abuse \
  ./cmd/scavium-faucet/internal/admin ./cmd/scavium-faucet/internal/faucet \
  ./cmd/scavium-faucet/internal/httpapi ./cmd/scavium-faucet/internal/store/sqlite \
  ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal
echo '==> published canonicality guard'
"$GO_CMD" test -count=1 -timeout="$GO_TEST_TIMEOUT" ./scripts/impl26/canonicalguard
"$GO_CMD" run ./scripts/impl26/canonicalguard --root . --go "$GO_CMD" --timeout "$GO_TEST_TIMEOUT"

echo '==> final executable builds (no deployment)'
python3 scripts/impl26/go_build_6569_2.py --go "$GO_CMD" --timeout "$GO_BUILD_TIMEOUT" \
  --target ./cmd/scavium-faucet --target ./cmd/scavium-faucet/maintenance/sqlite-upgrade-rehearsal
echo '==> sealed bytes, historical replay, tamper and cross-device copies'
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6569_4
python3 scripts/impl26/verify_impl26_delivery_6569_4.py --check-cut-6569.4
echo 'PASS: Impl26 6569.4 x2; 15 obsolete declarations removed, active controls verified; no deployment'
