#!/usr/bin/env bash
# Impl26: run the very large SQLite test package in bounded, deterministic batches.
# This complements verify-go-tests.sh; it never replaces the full-suite acceptance.
set -Eeuo pipefail
implementation="${1:-impl26.3613}"
[[ "$implementation" =~ ^[A-Za-z0-9._-]+$ ]] || { echo 'invalid implementation label' >&2; exit 2; }
chunk="${SQLITE_SHARD_SIZE:-75}"
[[ "$chunk" =~ ^[1-9][0-9]*$ ]] || { echo 'SQLITE_SHARD_SIZE must be a positive integer' >&2; exit 2; }
per_timeout="${SQLITE_SHARD_TIMEOUT:-600s}"
package='./cmd/scavium-faucet/internal/store/sqlite'
root="logs/${implementation}-sqlite-shards"
if [[ -e "$root" ]]; then root="${root}-$(date -u +%Y%m%dT%H%M%SZ)-$$"; fi
mkdir -p "$root"
go version > "$root/environment.log"
go env GOTOOLCHAIN GOMODCACHE GOPROXY GOSUMDB >> "$root/environment.log"
if ! go test "$package" -list '^Test' > "$root/list.log" 2>&1; then
  echo 'Could not enumerate SQLite tests; see list.log' >&2
  exit 1
fi
awk '/^Test[^[:space:]]*$/ {print}' "$root/list.log" > "$root/tests.txt"
if [[ ! -s "$root/tests.txt" ]]; then echo 'No tests found' >&2; exit 1; fi
python3 - "$root" "$chunk" <<'PY'
import json, pathlib, sys
root = pathlib.Path(sys.argv[1]); n = int(sys.argv[2])
tests = root.joinpath('tests.txt').read_text().splitlines()
for offset in range(0, len(tests), n):
    batch = tests[offset:offset+n]
    # Go regexp alternation: exact top-level names, subtests remain included.
    pattern = '^(' + '|'.join(batch) + ')$'
    (root / f'shard-{offset//n+1:04d}.pattern').write_text(pattern)
(root/'manifest.json').write_text(json.dumps({'test_count':len(tests),'shard_size':n,'shard_count':(len(tests)+n-1)//n},indent=2)+'\n')
PY
failures=0
printf 'shard\texit\tseconds\n' > "$root/results.tsv"
for pattern_file in "$root"/shard-*.pattern; do
  shard="${pattern_file##*/}"; shard="${shard%.pattern}"
  started="$(date +%s)"
  if go test "$package" -count=1 -timeout="$per_timeout" -run "$(cat "$pattern_file")" > "$root/$shard.log" 2>&1; then rc=0; else rc=$?; failures=$((failures+1)); fi
  elapsed=$(( $(date +%s) - started ))
  printf '%s\t%s\t%s\n' "$shard" "$rc" "$elapsed" | tee -a "$root/results.tsv"
done
if command -v zip >/dev/null 2>&1; then zip -q -r "$root.zip" "$root"; fi
printf 'Tests: %s; failed shards: %s; logs: %s\n' "$(wc -l < "$root/tests.txt")" "$failures" "$root"
if (( failures > 0 )); then exit 1; fi
