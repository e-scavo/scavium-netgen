#!/usr/bin/env bash
# Operator-only: tests SIGKILL fencing and transaction atomicity without chain sends.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=$(go env GOMODCACHE)}"
export GOMODCACHE
LOGDIR="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-crossphase-1339}"
mkdir -p "$LOGDIR"
# Each named scenario is run repeatedly, including subprocess exits and SIGKILL.
go test -json -count=3 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite \
 -run '^TestCampaign(1202AuthorizedClaimSIGKILLDuringSQLiteWriteThenRecover|1205StaleKilledWriterCannotResolveAuthorizedClaim|1207StaleKilledWriterCannotResolveAfterSuccessorRelease)$' \
 > "$LOGDIR/sigkill.jsonl"
python3 - "$LOGDIR/sigkill.jsonl" <<'PY'
import collections,json,sys
runs=collections.Counter(); passes=collections.Counter(); failed=[]; package_pass=False; package_fail=False
for line in open(sys.argv[1]):
 e=json.loads(line); t=e.get('Test',''); a=e.get('Action','')
 if not t:
  if a=='pass': package_pass=True
  if a=='fail': package_fail=True
  continue
 if '/' in t: continue
 if a=='run': runs[t]+=1
 if a=='pass': passes[t]+=1
 if a in ('skip','fail'): failed.append((t,a))
assert package_pass and not package_fail and len(runs)==3 and runs==passes and not failed,(runs,passes,failed,package_pass,package_fail)
assert all(n==3 for n in runs.values()),runs
print('PASS: 3 multiprocess SIGKILL scenarios x3 executions')
PY
printf 'PASS multiprocess evidence: %s\n' "$LOGDIR"
