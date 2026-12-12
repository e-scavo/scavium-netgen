#!/usr/bin/env bash
# Impl26 6568.1: complete 6568 coverage with independent per-test budgets.
# Synthetic local tests only; no deployment, live migration, claim or send.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
PASSES="${FOCUSED_PASSES:-2}"
GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-180s}"
GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT:-300s}"
if [[ "$PASSES" != 1 && "$PASSES" != 2 ]]; then
  echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2
fi
for duration in "$GO_TEST_TIMEOUT" "$GO_BUILD_TIMEOUT"; do
  if [[ ! "$duration" =~ ^[1-9][0-9]*(s|m|h)$ ]]; then
    echo "timeouts must be positive durations such as 180s" >&2; exit 2
  fi
done
export GOPROXY=off GOSUMDB=off
go version
python3 --version
python3 scripts/impl26/verify_impl26_delivery_6568_1.py --check-cut-6568.1
mapfile -t GO_FILES < <(python3 - <<'PYFILES'
from scripts.impl26 import verify_impl26_delivery_6568 as baseline
from scripts.impl26 import verify_impl26_delivery_6568_1 as current
for name in sorted(baseline.REQUIRED | current.REQUIRED):
    if name.endswith('.go'):
        print(name)
PYFILES
)
if [[ ${#GO_FILES[@]} == 0 ]]; then echo "missing sealed Go source set" >&2; exit 1; fi
UNFORMATTED="$(gofmt -l "${GO_FILES[@]}")"
if [[ -n "$UNFORMATTED" ]]; then
  printf 'FAIL: Go source changed after SHA sealing:\n%s\n' "$UNFORMATTED" >&2; exit 1
fi
echo "==> runner safety: real timeout reproduction, exact inventory, failure/skip detection and package cwd"
python3 -m unittest -v scripts.impl26.test_focused_go_runner_6568_1
echo "==> incremental integrity and complete historical replay"
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6568_1
echo "==> focused validation: 125 original tests + 4 durable-fixture tests per pass"
echo "==> timeout applies to ONE top-level test and all its subtests; total run may exceed $GO_TEST_TIMEOUT"
python3 scripts/impl26/focused_go_runner_6568_1.py --passes "$PASSES" --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT"
echo "==> canonicality architecture guard"
make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
echo "==> final incremental verification"
python3 scripts/impl26/verify_impl26_delivery_6568_1.py --check-cut-6568.1
echo "==> final: compile service and official maintenance command without deployment"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/scavium-6568.1-build.XXXXXX")"
trap 'rm -rf "$BUILD_DIR"' EXIT
go build -p 1 -buildvcs=false -o "$BUILD_DIR/scavium-faucet" ./cmd/scavium-faucet
go build -p 1 -buildvcs=false -o "$BUILD_DIR/accounting-reconcile" ./cmd/scavium-faucet/maintenance/accounting-reconcile
"$BUILD_DIR/accounting-reconcile" --help
bash -n scripts/check-impl26-functional-6568.1.sh
echo "PASS: Impl26 cut 6568.1 x$PASSES; 125 original + 4 added tests per pass; no remote side effects"
