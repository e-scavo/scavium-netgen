#!/usr/bin/env bash
# Focal only. No network, server, integration-suite or financial operations.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
PASSES="${FOCUSED_PASSES:-2}"
export GO_TEST_TIMEOUT="${GO_TEST_TIMEOUT-600s}"
export GO_BUILD_TIMEOUT="${GO_BUILD_TIMEOUT-600s}"
export PYTHONDONTWRITEBYTECODE=1 GOPROXY=off GOSUMDB=off
[[ "$PASSES" =~ ^[12]$ ]]
for duration in "$GO_TEST_TIMEOUT" "$GO_BUILD_TIMEOUT"; do
  [[ "$duration" =~ ^[1-9][0-9]*(s|m|h)$ ]] || { echo 'invalid positive timeout' >&2; exit 2; }
done
go version
python3 scripts/impl26/verify_impl26_delivery_6570_1.py --check-cut-6570.1
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6570_1
python3 scripts/impl26/focused_go_runner_6570.py --passes "$PASSES" --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT"
# Static checks and compilation have a separate wall clock budget.
python3 - <<'PY'
from pathlib import Path
from scripts.impl26.go_build_6569_2 import run_compilation
root=Path.cwd()
run_compilation(['go','vet','-p','2',*['./cmd/scavium-faucet/internal/'+p for p in ('httpapi','faucet','store/sqlite','chain','app','domain')]],cwd=root,label='vet affected packages')
PY
make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
python3 scripts/impl26/go_build_6569_2.py --timeout "$GO_BUILD_TIMEOUT" --target ./cmd/scavium-faucet --target ./cmd/scavium-faucet/maintenance/accounting-reconcile
python3 scripts/impl26/verify_impl26_delivery_6570_1.py --check-cut-6570.1
echo "PASS: Impl26 cut 6570.1 x$PASSES; 149 tests per pass; no remote side effects"
