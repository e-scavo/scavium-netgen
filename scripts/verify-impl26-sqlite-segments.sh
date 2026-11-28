#!/usr/bin/env bash
# Iter3745: bounded, reproducible SQLite test segments; does not claim full-suite PASS.
set -euo pipefail
cd "$(dirname "$0")/.."
label="${1:-impl26.3745}"
segment="${2:-accounting}"
case "$segment" in
  accounting) pattern='^Test(Accounting|ClaimAccounting|DailyClaim)' ;;
  campaigns) pattern='^Test(Campaign|Invitation|ClaimCampaign)' ;;
  budgets) pattern='^Test(ClaimBudget|Budget|DailyBudget)' ;;
  renewal) pattern='^Test(RenewingBatch|FencedBatch)' ;;
  recovery) pattern='^Test(Recovery|RenewingBatch)' ;;
  contention) pattern='^TestFence(3761|3763|3766)';;
  admin) pattern='^Test(Admin|Allowlist|Blocklist)' ;;
  approval) pattern='^Test(Approval|Claim35|Claim36)' ;;
  authority) pattern='^Test(Authority|Activation)' ;;
  worker) pattern='^TestWorker' ;;
  verified) pattern='^TestVerified' ;;
  unowned) pattern='^Test(Unowned|Unsent|Unsigned)' ;;
  inventory) pattern='^Test(Store|Migration|Schema|Legacy|SQLite|Reconciliation|Faucet)' ;;
  journal) pattern='^Test(Journal|Ack|Broadcast|Prepare|Sender)' ;;
  watcher) pattern='^Test(Watcher|Observation|Canonical|Confirmed|Reorg)' ;;
  lease366) pattern='^TestRenewingBatch366MaintainsLeaseThroughCompletion$' ;;
  lease-stability) pattern='^Test(RenewingBatch366MaintainsLeaseThroughCompletion|Fence3761|Fence3763|Fence3766)' ;;
  all) pattern='^Test' ;;
  *) echo "Unknown segment: $segment (accounting|campaigns|budgets|renewal|recovery|contention|admin|approval|authority|worker|verified|unowned|inventory|journal|watcher|lease366|lease-stability|all)" >&2; exit 2 ;;
esac
race_args=()
race_suffix=""
if [[ "${SQLITE_SEGMENT_RACE:-0}" == "1" ]]; then
  race_args=(-race)
  race_suffix="-race"
fi
out="logs/${label}/sqlite-${segment}${race_suffix}"
mkdir -p "$out"
export GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
# Avoid test cache: the log must describe a fresh execution.
started_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
started_seconds="$(date +%s)"
set +e
# An external wall-clock limit also bounds compilation and test startup.
# Exit 124 is reported explicitly, never as a successful test run.
timeout "${SQLITE_SEGMENT_WALL_TIMEOUT:-240s}" go test "${race_args[@]}" -json -count="${SQLITE_SEGMENT_COUNT:-1}" -timeout="${SQLITE_SEGMENT_TIMEOUT:-120s}" -run "$pattern" ./cmd/scavium-faucet/internal/store/sqlite > "$out/test.jsonl" 2> "$out/stderr.log"
status=$?
set -e
finished_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
elapsed_seconds="$(( $(date +%s) - started_seconds ))"
{ printf "segment=%s\nstarted_at=%s\nfinished_at=%s\nelapsed_seconds=%s\nwall_timeout=%s\ngo_timeout=%s\nrace=%s\ncount=%s\nexit=%s\n" "$segment" "$started_at" "$finished_at" "$elapsed_seconds" "${SQLITE_SEGMENT_WALL_TIMEOUT:-240s}" "${SQLITE_SEGMENT_TIMEOUT:-120s}" "${SQLITE_SEGMENT_RACE:-0}" "${SQLITE_SEGMENT_COUNT:-1}" "$status"; } > "$out/run-metadata.txt"
python3 - "$out/test.jsonl" "$out/summary.txt" "$status" <<'PY'
import json,sys
from collections import Counter
counts=Counter()
fail=[]
slow=[]
package_errors=[]
active=set()
last_output={}
with open(sys.argv[1],encoding='utf-8') as f:
    for line in f:
        try: entry=json.loads(line)
        except json.JSONDecodeError: continue
        if entry.get('Test') and entry.get('Action') == 'run': active.add(entry['Test'])
        if entry.get('Test') and entry.get('Action') == 'output': last_output[entry['Test']]=entry.get('Output','').strip()
        if entry.get('Test') and entry.get('Action') in ('pass','fail','skip'): active.discard(entry['Test'])
        if not entry.get('Test') and entry.get('Action') == 'fail': package_errors.append(entry.get('Package','unknown'))
        if entry.get('Test') and entry.get('Action') in ('pass','fail','skip'):
            counts[entry['Action']]+=1
            if entry['Action']=='fail': fail.append(entry['Test'])
            if entry['Action']=='pass': slow.append((entry.get('Elapsed',0),entry['Test']))
with open(sys.argv[2],'w',encoding='utf-8') as f:
    if sys.argv[3] == '124': f.write('WALL_TIMEOUT: execution or compilation exceeded configured limit\n')
    f.write(f'exit={sys.argv[3]} pass={counts["pass"]} fail={counts["fail"]} skip={counts["skip"]}\n')
    for test in fail: f.write('FAIL '+test+'\n')
    for pkg in package_errors: f.write('PACKAGE_FAIL '+pkg+'\n')
    for test in sorted(active): f.write('UNFINISHED '+test+'\n')
    for test in fail: f.write('LAST_OUTPUT '+test+': '+last_output.get(test,'')[:500]+'\n')
    for seconds,test in sorted(slow,reverse=True)[:10]: f.write(f'SLOW {seconds:.3f}s {test}\n')
print(open(sys.argv[2],encoding='utf-8').read(),end='')
PY
exit "$status"
