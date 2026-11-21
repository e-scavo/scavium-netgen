#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
: "${GOMODCACHE:=${HOME}/.cache/scavium-go-mod}"
export GOMODCACHE
SHARDS="${SCAVIUM_SQLITE_SHARDS:-16}"
LOGDIR="${SCAVIUM_SQLITE_LOGDIR:-/tmp/scavium-impl26-sqlite-1157}"
mkdir -p "$LOGDIR"
SCAVIUM_SQLITE_SHARDS="$SHARDS" SCAVIUM_SQLITE_START=0 SCAVIUM_SQLITE_END="$SHARDS" SCAVIUM_SQLITE_LOGDIR="$LOGDIR" bash scripts/verify-impl26-iter1155-sharded-sqlite.sh
python3 - "$LOGDIR" "$SHARDS" <<'PY'
import pathlib, re, sys
root = pathlib.Path(sys.argv[1]); count = int(sys.argv[2]); names = (root/'tests.txt').read_text().splitlines()
if not names or len(names) != len(set(names)) or any(not re.fullmatch(r'Test\w+', n) for n in names):
    raise SystemExit('FAIL: invalid, empty or duplicate test inventory')
seen = []
for i in range(count):
    pattern = (root/f'shard-{i:02d}.regex').read_text()
    assigned = [n for n in names if re.fullmatch(pattern, n)]
    if not assigned and pattern != '^$': raise SystemExit(f'FAIL: empty shard {i} has nonempty selector')
    log = (root/f'shard-{i:02d}.log').read_text()
    if not re.search(r'^ok\s+scavium-netgen/cmd/scavium-faucet/internal/store/sqlite\b', log, re.M):
        raise SystemExit(f'FAIL: shard {i} has no Go PASS result')
    seen.extend(assigned)
if len(seen) != len(names) or set(seen) != set(names) or len(seen) != len(set(seen)):
    raise SystemExit('FAIL: test selectors do not partition inventory exactly once')
(root/'coverage-summary.txt').write_text(f'PASS {len(names)} top-level tests, {count} shards, no duplicates or omissions\n')
print((root/'coverage-summary.txt').read_text().strip())
PY
