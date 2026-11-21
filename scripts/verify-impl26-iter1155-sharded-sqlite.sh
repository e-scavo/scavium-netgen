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
LOGDIR="${SCAVIUM_SQLITE_LOGDIR:-/tmp/scavium-impl26-sqlite-1155}"
mkdir -p "$LOGDIR"
NAMES="$LOGDIR/tests.txt"
go test -list '^Test' ./cmd/scavium-faucet/internal/store/sqlite | grep '^Test' > "$NAMES"
python3 - "$NAMES" "$SHARDS" "$LOGDIR" <<'PY'
import hashlib, pathlib, sys
names = pathlib.Path(sys.argv[1]).read_text().splitlines()
count = int(sys.argv[2]); folder = pathlib.Path(sys.argv[3])
if count < 1: raise SystemExit('shard count must be positive')
groups = [[] for _ in range(count)]
for name in names:
    groups[int(hashlib.sha256(name.encode()).hexdigest(), 16) % count].append(name)
for index, group in enumerate(groups):
    (folder / f'shard-{index:02d}.regex').write_text('^(' + '|'.join(group) + ')$' if group else '^$')
print(f'{len(names)} tests assigned across {count} deterministic shards')
PY
fail=0
for ((i=START;i<END;i++)); do
  printf 'Shard %d/%d\n' "$i" "$SHARDS"
  regex="$(cat "$LOGDIR/$(printf 'shard-%02d.regex' "$i")")"
  if go test -count=1 -timeout="$TIMEOUT" ./cmd/scavium-faucet/internal/store/sqlite -run "$regex" > "$LOGDIR/$(printf 'shard-%02d.log' "$i")" 2>&1; then
    printf 'PASS shard %d\n' "$i"
  else
    printf 'FAIL shard %d (see %s)\n' "$i" "$LOGDIR"
    fail=1
  fi
done
exit "$fail"
