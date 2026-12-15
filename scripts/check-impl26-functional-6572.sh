#!/usr/bin/env bash
# Focal only. All RPC calls are loopback fixtures, no TESTNET mutation.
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
( cd docs/scavium-faucet/contrato-6572; sha256sum -c SHA256SUMS-CONTRATO-6572; python3 verify_contract_6572_fixtures.py SCAVIUM_Faucet_Impl26_FIXTURES_OWNER_ECONOMICO_Corte6572.json )
python3 scripts/impl26/verify_impl26_delivery_6572.py --check-cut-6572
python3 -m unittest -v scripts.impl26.test_verify_impl26_delivery_6572
python3 scripts/impl26/focused_go_runner_6572.py --passes "$PASSES" --timeout "$GO_TEST_TIMEOUT" --build-timeout "$GO_BUILD_TIMEOUT"
python3 - <<'PY'
from pathlib import Path
from scripts.impl26.go_build_6569_2 import run_compilation
from scripts.impl26.verify_impl26_delivery_6572 import REQUIRED
root=Path.cwd()
import subprocess
sources=sorted(n for n in REQUIRED if n.endswith('.go'))
result=subprocess.run(['gofmt','-l',*sources],cwd=root,text=True,capture_output=True,check=True)
if result.stdout.strip(): raise SystemExit('gofmt drift: '+result.stdout)
run_compilation(['go','vet','-p','2','./cmd/scavium-faucet',*['./cmd/scavium-faucet/internal/'+p for p in ('httpapi','faucet','store/sqlite','chain','app','domain','ownerintent','funding','observability','admin')]],cwd=root,timeout=__import__('os').environ['GO_BUILD_TIMEOUT'],label='vet affected packages')
PY
make check-canonicality GO_TEST_TIMEOUT="$GO_TEST_TIMEOUT"
python3 scripts/impl26/go_build_6569_2.py --timeout "$GO_BUILD_TIMEOUT" --target ./cmd/scavium-faucet --target ./cmd/scavium-faucet/maintenance/accounting-reconcile
python3 scripts/impl26/verify_impl26_delivery_6572.py --check-cut-6572
echo "PASS: Impl26 cut 6572 x$PASSES; 328 tests per pass; no remote side effects"
