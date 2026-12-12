#!/usr/bin/env bash
# Impl26 6569.1: complete 6569 coverage with independent per-test budgets.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT:-600s}"
[[ "$PASSES" =~ ^[12]$ ]] || { echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2; }
for duration in "$GO_TEST_TIMEOUT" "$GO_BUILD_TIMEOUT"; do
  [[ "$duration" =~ ^[1-9][0-9]*(s|m|h)$ ]] || { echo "invalid positive timeout" >&2; exit 2; }
done
export GOPROXY=off GOSUMDB=off
go version
python3 scripts/impl26/verify_impl26_delivery_6569_1.py --check-cut-6569.1
python3 -m unittest -v scripts.impl26.test_focused_go_runner_6568_1 scripts.impl26.test_focused_go_runner_6569_1
echo "==> timeout applies to ONE top-level test and all its subtests, not the package"
python3 scripts/impl26/focused_go_runner_6569_1.py --passes "$PASSES" --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT"
make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
go build -p 2 -buildvcs=false -o /dev/null ./cmd/scavium-faucet
go build -p 2 -buildvcs=false -o /dev/null ./cmd/scavium-faucet/maintenance/accounting-reconcile
python3 scripts/impl26/verify_impl26_delivery_6569_1.py --check-cut-6569.1
echo "PASS: Impl26 cut 6569.1 x$PASSES; 63 original + 4 durable-fixture + 8 rate-limit tests per pass; no remote side effects"
