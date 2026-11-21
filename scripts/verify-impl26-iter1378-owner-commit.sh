#!/usr/bin/env bash
# Iter1378: certify atomic Owner campaign + audit after exit and SIGKILL.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-iter1378}"
mkdir -p "$logdir"
go test -json -count=3 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestOwner130[2345]' > "$logdir/owner-commit.jsonl"
python3 - "$logdir/owner-commit.jsonl" <<'PY'
import collections,json,sys
runs=collections.Counter(); passes=collections.Counter(); failures=[]; package_pass=False
for line in open(sys.argv[1],encoding='utf8'):
 e=json.loads(line); t=e.get('Test'); a=e.get('Action')
 if not t:
  if a=='pass':package_pass=True
  if a=='fail':failures.append(('package',a))
 elif '/' not in t:
  if a=='run':runs[t]+=1
  if a=='pass':passes[t]+=1
  if a in ('skip','fail'):failures.append((t,a))
assert package_pass and len(runs)==5 and runs==passes and all(n==3 for n in runs.values()) and not failures,(runs,passes,failures,package_pass)
print('PASS Owner COMMIT: 4 exit/SIGKILL cases plus child harness x3 executions')
PY
