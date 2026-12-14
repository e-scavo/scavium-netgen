#!/usr/bin/env bash
# Cut 6571.1: retained focal inventory; Go suite acceptance is a separate make test.
# All tests use local fixtures. Never invokes TESTNET or mutates production data.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
PASSES="${FOCUSED_PASSES:-2}"
export PYTHONDONTWRITEBYTECODE=1 GOPROXY=off GOSUMDB=off
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT:-600s}" GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT:-600s}"
[[ "$PASSES" =~ ^[12]$ ]] || { echo "FOCUSED_PASSES must be 1 or 2" >&2; exit 2; }
for duration in "$GO_TEST_TIMEOUT" "$GO_BUILD_TIMEOUT"; do
  [[ "$duration" =~ ^[1-9][0-9]*(s|m|h)$ ]] || { echo "invalid positive timeout: $duration" >&2; exit 2; }
done
go version
python3 scripts/impl26/verify_impl26_delivery_6571_1.py --check-cut-6571.1
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6571_1
python3 scripts/impl26/focused_go_runner_6571_1.py \
  --passes "$PASSES" --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT"
go vet -p 2 ./cmd/scavium-faucet/internal/store/sqlite
make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
python3 scripts/impl26/verify_impl26_delivery_6571_1.py --check-cut-6571.1
printf 'PASS: Impl26 cut 6571.1, %s focused pass(es), no remote side effects.\\n' "$PASSES"
