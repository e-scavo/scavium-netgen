#!/usr/bin/env bash
# Impl26 6569.5: classified warnings and scoped formatting; local validation only.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
export GOPROXY=off GOSUMDB=off
export PYTHONDONTWRITEBYTECODE=1
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT-600s}"
export GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT-600s}"
GO_CMD="${GO_CMD:-go}"

"$GO_CMD" version
python3 scripts/impl26/verify_impl26_delivery_6569_5.py --check-cut-6569.5

echo '==> exact warning classification and preserved negative cases'
python3 scripts/impl26/verify_warnings_6569_5.py
python3 -m unittest -v scripts.impl26.test_verify_warnings_6569_5

python3 scripts/impl26/focused_go_runner_6569_5.py --passes 2 \
  --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT" --go "$GO_CMD"

echo '==> vet exact affected packages'
FOCAL_PACKAGE_LINES="$(python3 scripts/impl26/focused_go_runner_6569_5.py --list-packages)"
mapfile -t FOCAL_PACKAGES <<< "$FOCAL_PACKAGE_LINES"
"$GO_CMD" vet "${FOCAL_PACKAGES[@]}" \
  ./cmd/scavium-faucet-v0 ./cmd/scavium-faucet/maintenance/check-various \
  ./cmd/scavium-faucet/maintenance/rpc-rehearsal

echo '==> published canonicality guard'
"$GO_CMD" test -count=1 -timeout="$GO_TEST_TIMEOUT" ./scripts/impl26/canonicalguard
"$GO_CMD" run ./scripts/impl26/canonicalguard --root . --go "$GO_CMD" --timeout "$GO_TEST_TIMEOUT"

echo '==> controlled executable builds (no deployment)'
python3 scripts/impl26/go_build_6569_2.py --go "$GO_CMD" --timeout "$GO_BUILD_TIMEOUT" \
  --target ./cmd/scavium-faucet --target ./cmd/scavium-faucet-v0 \
  --target ./cmd/scavium-faucet/maintenance/check-various

echo '==> sealed bytes, pinned history and independent cross-device copies'
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6569_5
python3 scripts/impl26/verify_impl26_delivery_6569_5.py --check-cut-6569.5
echo 'PASS: Impl26 6569.5 x2; classified cleanup, preserved negative coverage and history; no deployment'
