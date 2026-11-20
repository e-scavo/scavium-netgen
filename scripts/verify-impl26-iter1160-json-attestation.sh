#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
LOGDIR="${SCAVIUM_SQLITE_LOGDIR:-/tmp/scavium-impl26-sqlite-1159}"
SHARDS="${SCAVIUM_SQLITE_SHARDS:-16}"
python3 - "$LOGDIR" "$SHARDS" <<'PY'
import json, pathlib, re, sys
root=pathlib.Path(sys.argv[1]); count=int(sys.argv[2]); names=(root/'tests.txt').read_text().splitlines()
if not names or len(names)!=len(set(names)) or any(not re.fullmatch(r'Test\w+',n) for n in names):
    raise SystemExit('FAIL invalid inventory')
seen=[]
for i in range(count):
    regex=(root/f'shard-{i:02d}.regex').read_text()
    assigned={n for n in names if re.fullmatch(regex,n)}
    started=[]; passed=[]; failed=[]; package_ok=False
    with (root/f'shard-{i:02d}.jsonl').open() as stream:
        for lineno,line in enumerate(stream,1):
            try: event=json.loads(line)
            except json.JSONDecodeError: raise SystemExit(f'FAIL shard {i} non-JSON line {lineno}')
            action=event.get('Action'); name=event.get('Test','')
            if name and '/' not in name and name.startswith('Test'):
                if action=='run': started.append(name)
                if action=='pass': passed.append(name)
                if action=='fail': failed.append(name)
                if action=='skip': raise SystemExit(f'FAIL shard {i} skipped {name}')
            if not name and action=='pass' and event.get('Package')=='scavium-netgen/cmd/scavium-faucet/internal/store/sqlite':
                package_ok=True
    if failed or len(started)!=len(set(started)) or len(passed)!=len(set(passed)):
        raise SystemExit(f'FAIL shard {i} duplicate/failing tests')
    if set(started)!=assigned or set(passed)!=assigned or not package_ok:
        raise SystemExit(f'FAIL shard {i} execution mismatch: expected {len(assigned)}, started {len(started)}, passed {len(passed)}, package={package_ok}')
    seen.extend(passed)
if len(seen)!=len(names) or set(seen)!=set(names): raise SystemExit('FAIL inventory mismatch')
summary=f'PASS {len(names)} unique SQLite tests actually ran and passed across {count} shards; no skips or omissions'
(root/'json-coverage-summary.txt').write_text(summary+'\n')
print(summary)
PY
