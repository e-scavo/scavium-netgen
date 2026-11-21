#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
SHARDS="${SCAVIUM_SQLITE_SHARDS:-16}"
START="${SCAVIUM_SQLITE_START:-0}"
END="${SCAVIUM_SQLITE_END:-$SHARDS}"
TIMEOUT="${SCAVIUM_SQLITE_TIMEOUT:-180s}"
LOGDIR="${SCAVIUM_SQLITE_LOGDIR:-/tmp/scavium-impl26-sqlite-1159}"
if ! [[ "$SHARDS" =~ ^[0-9]+$ && "$START" =~ ^[0-9]+$ && "$END" =~ ^[0-9]+$ ]] || (( SHARDS < 1 || START > END || END > SHARDS )); then
  echo 'invalid shard bounds' >&2; exit 2
fi
mkdir -p "$LOGDIR"
# Never overwrite an inventory when resuming from a nonzero shard.
if (( START == 0 )); then
  go test -list '^Test' ./cmd/scavium-faucet/internal/store/sqlite | grep '^Test' > "$LOGDIR/tests.txt"
  python3 - "$LOGDIR" "$SHARDS" <<'PY'
import hashlib, pathlib, re, sys
root=pathlib.Path(sys.argv[1]); count=int(sys.argv[2]); names=(root/'tests.txt').read_text().splitlines()
if not names or len(names)!=len(set(names)) or any(not re.fullmatch(r'Test\w+',n) for n in names):
    raise SystemExit('invalid SQLite test inventory')
groups=[[] for _ in range(count)]
for name in names: groups[int(hashlib.sha256(name.encode()).hexdigest(),16)%count].append(name)
for i,group in enumerate(groups):
    (root/f'shard-{i:02d}.regex').write_text('^('+'|'.join(group)+')$' if group else '^$')
print(f'Inventory: {len(names)} tests / {count} shards')
PY
else
  test -s "$LOGDIR/tests.txt" || { echo 'missing prior inventory' >&2; exit 2; }
  test -f "$LOGDIR/shard-00.regex" || { echo 'missing prior selectors' >&2; exit 2; }
fi
fail=0
for ((i=START;i<END;i++)); do
  regex_file="$LOGDIR/$(printf 'shard-%02d.regex' "$i")"
  log_file="$LOGDIR/$(printf 'shard-%02d.jsonl' "$i")"
  test -f "$regex_file" || { echo "missing $regex_file" >&2; exit 2; }
  echo "SQLite JSON shard $i/$SHARDS"
  if go test -json -count=1 -timeout="$TIMEOUT" ./cmd/scavium-faucet/internal/store/sqlite -run "$(cat "$regex_file")" > "$log_file" 2>&1; then
    echo "PASS shard $i"
  else
    echo "FAIL shard $i: $log_file" >&2
    fail=1
  fi
done
exit "$fail"
