#!/usr/bin/env bash
# Iter1377: offline, fail-closed, cross-phase acceptance evidence.
# This script never sends EVM transactions. Run from any working directory.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
logdir="${SCAVIUM_ACCEPTANCE_LOGDIR:-/tmp/scavium-impl26-iter1377}"
mkdir -p "$logdir"
verify_json() {
  local input="$1" expected="$2" repetitions="$3"
  python3 - "$input" "$expected" "$repetitions" <<'PY'
import collections,json,sys
path,expected,count=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]); runs=collections.Counter(); passes=collections.Counter(); pkgs=collections.Counter(); bad=[]
with open(path,encoding='utf8') as f:
 for raw in f:
  e=json.loads(raw); action=e.get('Action'); pkg=e.get('Package'); name=e.get('Test')
  if name and '/' not in name:
   key=(pkg,name)
   if action=='run':runs[key]+=1
   elif action=='pass':passes[key]+=1
   elif action in ('skip','fail'):bad.append((key,action))
  elif not name and action=='pass':pkgs[pkg]+=1
  elif not name and action=='fail':bad.append((pkg,'package fail'))
assert len(pkgs)==expected,(pkgs,expected)
assert runs and runs==passes and all(v==count for v in runs.values()) and not bad,(len(runs),len(passes),bad)
print('PASS',len(runs),'top-level tests across',len(pkgs),'packages; repeats',count)
PY
}
# Authority X.7 and the application, chain and HTTP API boundaries.
go test -json -count=1 -timeout=900s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$logdir/crossphase.jsonl"
verify_json "$logdir/crossphase.jsonl" 4 1
# Recovery, finality and operator-authority contracts, including historical regression families.
go test -json -count=1 -timeout=900s ./cmd/scavium-faucet/internal/store/sqlite -run 'Test(RevalidateAndEnable|VerifiedActivation|VerifiedCampaign|Authority133[67]|OwnerCampaign|BatchProof|FencedBatch|FencedRecovery|RecordedResolver|RecordedInspection|Campaign120[257])' > "$logdir/sqlite.jsonl"
verify_json "$logdir/sqlite.jsonl" 1 1
# Actual SIGKILL and cross-process COMMIT atomicity, repeated, with package-pass verification.
bash scripts/verify-impl26-iter1339-multiprocess.sh
printf 'PASS transversal 1377: %s\n' "$logdir"
