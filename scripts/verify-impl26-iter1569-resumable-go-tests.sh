#!/usr/bin/env bash
# Impl26/1569: bounded, resumable package-by-package offline acceptance.
# A package is reusable only after its JSON evidence was verified. A partial
# package log is never treated as PASS; a final aggregate is mandatory.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
mode="${1:-normal}"
case "$mode" in normal) flags=();; race) flags=(-race);; *) echo 'usage: script [normal|race]' >&2; exit 2;; esac
logdir="${SCAVIUM_RESUMABLE_LOGDIR:-/tmp/scavium-impl26-iter1569}/$mode"
mkdir -p "$logdir/packages"
# Only one runner may own this mode/log directory. Without a lock two runs
# can overwrite the same package evidence and manufacture an aggregate PASS.
exec 9>"$logdir/runner.lock"
if ! flock -n 9; then
  echo "FAIL $mode: acceptance already running for $logdir" >&2
  exit 1
fi
# A previous complete aggregate must not survive a later failed or interrupted run.
# Keep verified per-package evidence for resumption, but revoke global PASS now.
rm -f "$logdir/full.jsonl"
# Go toolchain identity is part of the evidence, not merely the source tree.
# Impl26/3046: reuse the strict full-acceptance source inventory. The previous
# resumable digest used Path.is_file()/read_bytes(), which followed symlinks and
# did not reject nonregular entries. Reusing the canonical fingerprint also
# binds cached package evidence to the package inventory and Go environment.
snapshot_digest() {
  python3 scripts/verify-impl26-iter1580-acceptance-snapshot.py
}

source_digest=$(snapshot_digest)
if [ "$(cat "$logdir/source.sha256" 2>/dev/null || :)" != "$source_digest" ]; then
  rm -f "$logdir/packages/"*.jsonl "$logdir/full.jsonl"
  printf '%s\n' "$source_digest" > "$logdir/source.sha256"
fi
go list ./... > "$logdir/expected-packages.txt"
: > "$logdir/current-packages.txt"
python3 scripts/verify-impl26-iter1397-acceptance-json-test.py
index=0
while IFS= read -r pkg; do
  index=$((index+1))
  file=$(printf '%s/packages/%04d.jsonl' "$logdir" "$index")
  single="$logdir/single-package.txt"
  printf '%s\n' "$pkg" > "$single"
  if [ -s "$file" ] && python3 scripts/verify-impl26-iter1397-acceptance-json.py "$file" --packages-file "$single" --allow-no-tests >/dev/null 2>&1; then
    echo "REUSE $mode $pkg"
    continue
  fi
  rm -f "$file"
  echo "RUN $mode $pkg"
  # Preserve partial output on failure for diagnosis; it will never be reused.
  if ! go test "${flags[@]}" -json -count=1 -timeout=900s "$pkg" > "$file"; then
    echo "FAIL $mode $pkg; incomplete evidence: $file" >&2
    exit 1
  fi
  python3 scripts/verify-impl26-iter1397-acceptance-json.py "$file" --packages-file "$single" --allow-no-tests
done < "$logdir/expected-packages.txt"
# Assemble privately: a failed parser, source drift, or changed inventory
# must never leave a publicly visible complete aggregate.
aggregate="$logdir/full.jsonl.pending.$$"
trap 'rm -f "$aggregate"' EXIT
: > "$aggregate"
for ((i=1;i<=index;i++)); do
  file=$(printf '%s/packages/%04d.jsonl' "$logdir" "$i")
  cat "$file" >> "$aggregate"
done
python3 scripts/verify-impl26-iter1397-acceptance-json.py "$aggregate" --packages-file "$logdir/expected-packages.txt"
if [ "$(snapshot_digest)" != "$source_digest" ]; then
  rm -f "$logdir/source.sha256"
  echo "FAIL $mode: source or Go environment changed during acceptance" >&2
  exit 1
fi
go list ./... > "$logdir/final-packages.txt"
if ! cmp -s "$logdir/expected-packages.txt" "$logdir/final-packages.txt"; then
  rm -f "$logdir/source.sha256"
  echo "FAIL $mode: package inventory changed during acceptance" >&2
  exit 1
fi
# Atomic publication only after every validation succeeds.
mv -f "$aggregate" "$logdir/full.jsonl"
trap - EXIT
echo "PASS complete $mode package evidence: $logdir/full.jsonl"
