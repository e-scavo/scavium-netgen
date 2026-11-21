#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOMODCACHE="${GOMODCACHE:-${HOME}/.cache/scavium-go-mod}"
OUT="${SCAVIUM_ITER1253_OUT:-/mnt/data/scavium-impl26-1253}"
mkdir -p "$OUT/shards"
SCAVIUM_SQLITE_START=0 SCAVIUM_SQLITE_END=0 SCAVIUM_SQLITE_LOGDIR="$OUT/shards" bash scripts/verify-impl26-iter1155-sharded-sqlite.sh
: "${SCAVIUM_ITER1253_START:=0}"
: "${SCAVIUM_ITER1253_END:=16}"
indices=()
for ((i=SCAVIUM_ITER1253_START;i<SCAVIUM_ITER1253_END;i++)); do
    regex="$(cat "$OUT/shards/$(printf 'shard-%02d.regex' "$i")")"
    go test -race -json -count=1 -timeout=300s ./cmd/scavium-faucet/internal/store/sqlite -run "$regex" > "$OUT/race-$i.jsonl"
    indices+=("$i")
    python3 scripts/attest-impl26-iter1252-race-shards.py "$OUT/shards" "$OUT" "${indices[@]}"
done
