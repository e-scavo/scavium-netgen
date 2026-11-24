#!/usr/bin/env bash
# Iter2015: bounded SQLite test batches to isolate long-running regressions.
# Usage: BATCH_SIZE=60 TEST_TIMEOUT=180s bash scripts/verify-impl26-sqlite-batches-iter2015.sh
set -euo pipefail
cd "$(dirname "$0")/.."
BATCH_SIZE="${BATCH_SIZE:-60}"
# Iter2016: resume a bounded interval without repeating earlier completed groups.
START_INDEX="${START_INDEX:-1}"
END_INDEX="${END_INDEX:-0}"
TEST_TIMEOUT="${TEST_TIMEOUT:-180s}"
# Iter2026: optional durable per-batch evidence, never a substitute for exit status.
BATCH_LOG_DIR="${BATCH_LOG_DIR:-}"
if [[ -n "$BATCH_LOG_DIR" ]]; then mkdir -p "$BATCH_LOG_DIR"; fi
case "$BATCH_SIZE" in ''|*[!0-9]*) echo 'BATCH_SIZE must be a positive integer' >&2; exit 2;; esac
for val in "$START_INDEX" "$END_INDEX"; do
  case "$val" in ''|*[!0-9]*) echo "START_INDEX/END_INDEX must be nonnegative integers" >&2; exit 2;; esac
done
if (( START_INDEX < 1 )); then echo "START_INDEX must be >= 1" >&2; exit 2; fi
if (( BATCH_SIZE < 1 )); then echo 'BATCH_SIZE must be positive' >&2; exit 2; fi
pkg='./cmd/scavium-faucet/internal/store/sqlite'
# Iter2018: capture discovery status explicitly; process substitution hid go test failures.
listing=$(go test "$pkg" -list '^Test') || { echo 'SQLite test discovery failed' >&2; exit 1; }
mapfile -t tests < <(printf '%s\n' "$listing" | grep '^Test' || true)
if (( ${#tests[@]} == 0 )); then echo 'No SQLite tests discovered' >&2; exit 1; fi
if (( END_INDEX == 0 || END_INDEX > ${#tests[@]} )); then END_INDEX=${#tests[@]}; fi
if (( START_INDEX > END_INDEX )); then echo "START_INDEX exceeds END_INDEX" >&2; exit 2; fi
printf 'Iter2015/2016: %d SQLite tests, batch size %d, timeout %s\n' "${#tests[@]}" "$BATCH_SIZE" "$TEST_TIMEOUT"
CONTINUE_ON_FAILURE=${CONTINUE_ON_FAILURE:-0}
case "$CONTINUE_ON_FAILURE" in 0|1) ;; *) echo "CONTINUE_ON_FAILURE must be 0 or 1" >&2; exit 2;; esac
failed=0
for ((start=START_INDEX-1; start<END_INDEX; start+=BATCH_SIZE)); do
  count=$((END_INDEX-start))
  if (( count > BATCH_SIZE )); then count=$BATCH_SIZE; fi
  group=("${tests[@]:start:count}")
  regex='^('
  for name in "${group[@]}"; do
    if [[ "$regex" != '^(' ]]; then regex+='|'; fi
    regex+="$name"
  done
  regex+=')$'
  printf 'Batch %d-%d of %d: ' "$((start+1))" "$((start+${#group[@]}))" "${#tests[@]}"
  # Iter2019: emit a durable completed-range marker only after go test succeeds.
  if [[ -n "$BATCH_LOG_DIR" ]]; then
    # Each range has a unique log. A PASS marker is written only after the
    # complete go test process exits successfully, not when output looks OK.
    batch_id="$((start+1))-$((start+${#group[@]}))"
    rm -f "$BATCH_LOG_DIR/$batch_id.pass"
    if ! go test -count=1 -timeout "$TEST_TIMEOUT" "$pkg" -run "$regex" > "$BATCH_LOG_DIR/$batch_id.log" 2>&1; then
      cat "$BATCH_LOG_DIR/$batch_id.log" >&2
      echo "FAIL batch $batch_id (see $BATCH_LOG_DIR/$batch_id.log)" >&2
      failed=$((failed+1))
      if [[ $CONTINUE_ON_FAILURE == 0 ]]; then exit 1; fi
      continue
    fi
    cat "$BATCH_LOG_DIR/$batch_id.log"
    printf 'PASS batch %s\n' "$batch_id" > "$BATCH_LOG_DIR/$batch_id.pass"
  else
    if ! go test -count=1 -timeout "$TEST_TIMEOUT" "$pkg" -run "$regex"; then
      failed=$((failed+1))
      if [[ $CONTINUE_ON_FAILURE == 0 ]]; then exit 1; fi
      continue
    fi
  fi
  printf 'PASS batch %d-%d\n' "$((start+1))" "$((start+${#group[@]}))"
done
if (( failed > 0 )); then printf "Failed batches: %d\n" "$failed" >&2; exit 1; fi
printf 'Iter2015: all SQLite batches PASS\n'
