#!/usr/bin/env bash
# RC1/RC2 regression + RC3 transport and independent real-router role matrix.
# Local fixtures only; does not launch a server, mutate TESTNET or run suite integral.
set -euo pipefail
cd "$(dirname "$0")/.."
passes=${FOCUSED_PASSES:-2}
timeout=${GO_TEST_TIMEOUT:-180s}
[[ "$passes" =~ ^[12]$ && "$timeout" =~ ^[1-9][0-9]*(s|m|h)$ ]]
export PYTHONDONTWRITEBYTECODE=1
FOCUSED_PASSES="$passes" GO_TEST_TIMEOUT="$timeout" bash scripts/check-impl26-functional-6573.sh
names='TestIter6574WalletBrowserPreflight|TestIter6574BrowserSignedOwnerAndAdminRoles|TestAdmin5418RouteRoleDenialMatrix|TestAdmin6519WhoAmIRolesReadOnly|TestAdmin6519WhoAmIFailClosedAndLegacy|TestCORSDisabledByDefault|TestCORSAllowsExactOrigin|TestCORSRejectsNonExactOrigin|TestCORSPreflightForAllowedOrigin|TestCORSPreflightPreservesIncomingRequestID|TestCORSSkipsAdminPaths|TestIter1492AdminRootIsNotPublicCORS|TestIter1493CORSNamespaceBoundaries|TestIter1494AdminCORSDoesNotBypassAuth|TestIter1495PublicCORSUnchanged|TestIter6568HTTPRecoveryCORSRemainsExactOrigin'
log=$(mktemp)
trap 'rm -f "$log"' EXIT
for ((i=1; i<=passes; i++)); do
    echo "==> RC2 roles / RC3 CORS pass $i"
    go test -count=1 -timeout="$timeout" -v ./cmd/scavium-faucet/internal/httpapi -run "^($names)$" | tee "$log"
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
    python3 -B scripts/test_accept_impl26_rc_web_readonly_6574.py -v
done
[[ -z $(gofmt -l cmd/scavium-faucet/internal/httpapi/{cors.go,rc_browser_roles_iter6574_test.go}) ]]
echo 'PASS: focused 6574; no remote operations; no integral or race suite'
