#!/usr/bin/env bash
# Focal only: embedded UI, signed HTTP, isolated SQLite and synthetic RPC.
set -euo pipefail
cd "$(dirname "$0")/.."
passes=${FOCUSED_PASSES:-2}
timeout=${GO_TEST_TIMEOUT:-180s}
[[ "$passes" =~ ^[12]$ && "$timeout" =~ ^[1-9][0-9]*(s|m|h)$ ]]
export PYTHONDONTWRITEBYTECODE=1
go version
node --version
log=$(mktemp)
trap 'rm -f "$log"' EXIT
run_go(){
  local pkg=$1 names=$2
  go test -count=1 -timeout="$timeout" -v "./cmd/scavium-faucet/internal/$pkg" -run "^($names)$" | tee "$log"
  python3 - "$log" "$names" <<'PY'
import re,sys
from pathlib import Path
from collections import Counter
text=Path(sys.argv[1]).read_text()
expected=Counter(sys.argv[2].split('|'))
passed=Counter(re.findall(r'^--- PASS: (Test\S+) \(',text,re.M))
started=Counter(re.findall(r'^=== RUN\s+(Test\S+)$',text,re.M))
all_passed=Counter(re.findall(r'^\s*--- PASS: (Test\S+) \(',text,re.M))
if passed!=expected or started!=all_passed or re.search(r'^\s*--- (?:FAIL|SKIP):',text,re.M):
    raise SystemExit('FAIL exact Go inventory: missing, repeated, failed or skipped cases')
print(f'PASS exact Go inventory: {len(expected)} top-level, {sum(all_passed.values())-len(expected)} subtests, no skips')
PY
}
for ((i=1; i<=passes; i++)); do
  echo "==> focused pass $i: embedded admin frontend"
  node --check cmd/scavium-faucet/internal/frontend/admin/managed-lifecycle-6573.js
  node scripts/test-impl26-iter6573-managed-admin.js
  node scripts/test-impl26-iter1277-admin-decimals.js
  node scripts/test-impl26-iter1282-admin-invalid-decimals.js
  run_go frontend 'TestAdminERC20ZeroDecimals1274|TestAdmin1643NoSecretEditing|TestAdmin1644StaticDispatch|TestIter6573ManagedAdminEmbeddedControls'
  echo "==> focused pass $i: signed owner/admin HTTP"
  run_go httpapi 'TestIter6572ManagedHTTPEconomicRecovery|TestIter6572ManagedHTTPDraftReceiptHold|TestIter6569HTTPDiscoveryAndSignedOwnerRoutes|TestIter6572TimingExactRoutes'
  echo "==> focused pass $i: real SQLite, synthetic RPC lifecycle and private resources"
  run_go store/sqlite 'TestIter6573ManagedTransversalLifecycle|TestIter6572LifecycleDraftIntentAndReceipt|TestIter6572LifecycleAdminHoldRelease|TestIter6572LifecycleEconomicCreditActivation|TestIter6569PublicationIndependentFromDistribution|TestIter6569OwnerResourcesAtomicAndPrivate'
done
(cd docs/scavium-faucet/contrato-6572 && sha256sum -c SHA256SUMS-CONTRATO-6572 && python3 verify_contract_6572_fixtures.py)
if [[ -n $(gofmt -l cmd/scavium-faucet/internal/frontend/admin_lifecycle_iter6573_test.go cmd/scavium-faucet/internal/store/sqlite/owner_lifecycle_transversal_iter6573_test.go) ]]; then
  echo 'FAIL gofmt drift' >&2; exit 1
fi
echo 'PASS: focused 6573; no remote operations; no integral suite'
