#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
LOGDIR="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-crossphase-1338}"
mkdir -p "$LOGDIR"
go test -json -count=1 -timeout=900s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$LOGDIR/crossphase.jsonl"
python3 - "$LOGDIR/crossphase.jsonl" <<'PY'
import collections,json,sys
runs=collections.Counter(); passes=collections.Counter(); packages=set(); bad=[]
for line in open(sys.argv[1]):
 e=json.loads(line); p=e.get('Package',''); t=e.get('Test',''); a=e.get('Action','')
 if t and t.startswith('Test'):
  if a=='run': runs[p,t]+=1
  if a=='pass': passes[p,t]+=1
  if a in ('fail','skip'): bad.append((p,t,a))
 elif not t and a=='pass': packages.add(p)
expected={'scavium-netgen/cmd/scavium-faucet/internal/'+p for p in ('admin','chain','faucet','httpapi')}
assert packages==expected,(packages,expected)
assert runs and runs==passes and not bad,(len(runs),len(passes),bad)
assert all(n==1 for n in runs.values())
print('PASS crossphase',len(runs),'tests, 4 packages, no skip/fail')
PY
go test -json -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run '^(Test(RevalidateAndEnable|VerifiedActivation|VerifiedCampaign|DisableTokenCascades|Authority133[67]|FencedBatch|FencedRecovery|RecordedResolver|RecordedInspection|Recovery122))' > "$LOGDIR/sqlite-crossphase.jsonl"
python3 - "$LOGDIR/sqlite-crossphase.jsonl" <<'PY'
import json,sys
runs=set(); passed=set(); bad=[]; package_pass=False; package_fail=False
for line in open(sys.argv[1]):
 e=json.loads(line); t=e.get('Test',''); a=e.get('Action','')
 if not t:
  if a=='pass': package_pass=True
  if a=='fail': package_fail=True
  continue
 if '/' in t: continue
 if a=='run': runs.add(t)
 if a=='pass': passed.add(t)
 if a in ('fail','skip'): bad.append((t,a))
assert package_pass and not package_fail and len(runs)>=10 and runs==passed and not bad,(len(runs),len(passed),bad,package_pass,package_fail)
print('PASS sqlite',len(runs),'top-level tests')
PY
if [[ "${SCAVIUM_ACCEPTANCE_RACE:-0}" == 1 ]]; then
 go test -race -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestAuthority133[67]|TestFencedBatch|TestRecordedResolver)' > "$LOGDIR/sqlite-race.log"
fi
printf 'PASS crossphase evidence: %s\n' "$LOGDIR"
