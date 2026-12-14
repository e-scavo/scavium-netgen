#!/usr/bin/env bash
# Impl26 6569.7: canonical source + historical replay + complete suite.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
export GOPROXY=off GOSUMDB=off
export PYTHONDONTWRITEBYTECODE=1
export TEST_TIMEOUT="${TEST_TIMEOUT:-1800s}"
export TEST_PACKAGE_PARALLELISM="${TEST_PACKAGE_PARALLELISM:-1}"
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-600s}"
export GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT:-600s}"
GO_CMD="${GO_CMD:-go}"

"$GO_CMD" version
python3 scripts/impl26/verify_impl26_delivery_6569_7.py --check-cut-6569.7

echo '==> exact warning positions and preserved negative cases'
python3 scripts/impl26/verify_warnings_6569_7.py
python3 -m unittest -v scripts.impl26.test_verify_warnings_6569_6 \
  scripts.impl26.test_verify_warnings_6569_7 \
  scripts.impl26.test_run_go_integral_6569_6 \
  scripts.impl26.test_run_go_integral_6569_7 \
  scripts.impl26.test_verify_impl26_delivery_6569_7

echo '==> complete uncached Go suite, one test process per package'
# No nginx preflight: an optional integration test decides whether it can
# launch a private proxy; any real SKIP is reported as INCOMPLETE by inventory.
# The optional output path must not exist; keep raw JSON and summary outside
# the sealed source tree. No -run/-skip/-short, retries or test-level isolation.
integral_output=()
if [[ -n "${GO_INTEGRAL_OUTPUT:-}" ]]; then
  integral_output=(--output "$GO_INTEGRAL_OUTPUT")
fi
python3 scripts/impl26/run_go_integral_6569_7.py \
  --go "$GO_CMD" --timeout "$TEST_TIMEOUT" \
  --package-parallelism "$TEST_PACKAGE_PARALLELISM" "${integral_output[@]}"

echo '==> published canonicality guard'
# The guard tests already ran in ./...; this invokes its type-aware source scan.
"$GO_CMD" run ./scripts/impl26/canonicalguard --root . --go "$GO_CMD" --timeout "$GO_TEST_TIMEOUT"

echo '==> controlled executable builds'
python3 scripts/impl26/go_build_6569_2.py --go "$GO_CMD" --timeout "$GO_BUILD_TIMEOUT" \
  --target ./cmd/scavium-faucet --target ./cmd/scavium-faucet-v0 \
  --target ./cmd/scavium-faucet/maintenance/check-various

echo '==> sealed bytes, pinned history and independent cross-device copies'
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6569_7
python3 scripts/impl26/verify_impl26_delivery_6569_7.py --check-cut-6569.7
echo 'PASS: Impl26 6569.7; complete Go inventory, no failures or omitted tests, historical replay and builds'
