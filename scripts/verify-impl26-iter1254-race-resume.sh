#!/usr/bin/env bash
# Resume identity-attested SQLite race shards without silently accepting partial JSON.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOMODCACHE="${GOMODCACHE:-${HOME}/.cache/scavium-go-mod}"
OUT="${SCAVIUM_ITER1254_OUT:-/mnt/data/scavium-impl26-1252}"
START="${SCAVIUM_ITER1254_START:-2}"
END="${SCAVIUM_ITER1254_END:-16}"
[[ "$START" =~ ^[0-9]+$ && "$END" =~ ^[0-9]+$ ]] || { echo 'invalid shard range' >&2; exit 2; }
(( START >= 0 && START < END && END <= 16 )) || { echo 'invalid shard bounds' >&2; exit 2; }
mkdir -p "$OUT"
indices=()
for ((i=START;i<END;i++)); do
  regex="$OUT/shards/$(printf 'shard-%02d.regex' "$i")"
  [[ -s "$regex" ]] || { echo "missing shard inventory: $regex" >&2; exit 2; }
  log="$OUT/race-$i.jsonl"
  if [[ -s "$log" ]] && python3 scripts/attest-impl26-iter1252-race-shards.py "$OUT/shards" "$OUT" "$i" >/dev/null; then
    echo "REUSE shard $i (identity-attested)"
  else
    echo "RUN shard $i"
    tmp="$log.partial"
    rm -f "$tmp"
    go test -race -json -count=1 -timeout=180s ./cmd/scavium-faucet/internal/store/sqlite -run "$(cat "$regex")" > "$tmp"
    mv "$tmp" "$log"
    python3 scripts/attest-impl26-iter1252-race-shards.py "$OUT/shards" "$OUT" "$i"
  fi
  indices+=("$i")
done
python3 scripts/attest-impl26-iter1252-race-shards.py "$OUT/shards" "$OUT" "${indices[@]}"
