#!/usr/bin/env bash
# Impl26 6569.2: bounded compilation for probes and focal binaries.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

PASSES="${FOCUSED_PASSES:-2}"
# An unset variable uses the default. An explicitly empty value is an error.
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT-180s}"
export GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT-600s}"
[[ "$PASSES" =~ ^[12]$ ]] || { echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2; }
for duration in "$GO_TEST_TIMEOUT" "$GO_BUILD_TIMEOUT"; do
  [[ "$duration" =~ ^[1-9][0-9]*(s|m|h)$ ]] || { echo "invalid positive timeout" >&2; exit 2; }
done
export GOPROXY=off GOSUMDB=off

go version
echo "==> compilation budget per command: $GO_BUILD_TIMEOUT (probe, focal binaries and final builds)"
echo "==> execution budget per top-level test and all subtests: $GO_TEST_TIMEOUT"
python3 scripts/impl26/verify_impl26_delivery_6569_2.py --check-cut-6569.2
python3 -m unittest -v \
  scripts.impl26.test_focused_go_runner_6568_1 \
  scripts.impl26.test_focused_go_runner_6569_1 \
  scripts.impl26.test_go_build_6569_2

# The 6569.1 inventory, event validation and independent execution remain exact.
python3 scripts/impl26/focused_go_runner_6569_1.py \
  --passes "$PASSES" --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT"

make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
python3 scripts/impl26/go_build_6569_2.py --timeout "$GO_BUILD_TIMEOUT" \
  --target ./cmd/scavium-faucet \
  --target ./cmd/scavium-faucet/maintenance/accounting-reconcile
python3 scripts/impl26/verify_impl26_delivery_6569_2.py --check-cut-6569.2
echo "PASS: Impl26 cut 6569.2 x$PASSES; 75 tests per pass; build budget=$GO_BUILD_TIMEOUT; test budget=$GO_TEST_TIMEOUT; no remote side effects"
