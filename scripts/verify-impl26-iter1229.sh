#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
LOGDIR="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-acceptance-1229}"
mkdir -p "$LOGDIR"
printf '%s\n' '=== X.2-X.7 cross-package execution with JSON attestation ==='
go test -json -count=1 -timeout=180s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$LOGDIR/cross-phase.jsonl"
python3 - "$LOGDIR/cross-phase.jsonl" <<'PY'
import json,sys,collections
p=sys.argv[1]; runs=collections.Counter(); passes=collections.Counter(); skipped=[]; failures=[]; packages=set()
for line in open(p):
    event=json.loads(line); action=event.get('Action'); package=event.get('Package',''); test=event.get('Test','')
    if test and '/' not in test and test.startswith('Test'):
        key=(package,test)
        if action=='run': runs[key]+=1
        if action=='pass': passes[key]+=1
        if action=='skip': skipped.append(key)
        if action=='fail': failures.append(key)
    elif not test and action=='pass': packages.add(package)
assert len(packages)==4, ('packages',packages)
assert runs and runs==passes and not skipped and not failures,(len(runs),len(passes),skipped,failures)
assert all(n==1 for n in runs.values())
print('PASS',len(runs),'unique top-level tests, 4 packages, no SKIP/omissions')
PY
printf '%s\n' '=== Integrated authorized ERC20 campaign, journal, recovery, proof ==='
go test -count=3 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestCampaign(117[0289]|118[3467]|120[235678])|TestRecovery122[045])' 
printf '%s\n' '=== Focused race: authority and canonical evidence ==='
go test -race -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery122[045]'
printf '%s\n' '=== Compile all Go packages ==='
go test -run '^$' ./...
printf '%s\n' '=== PASS iter1229 ==='
