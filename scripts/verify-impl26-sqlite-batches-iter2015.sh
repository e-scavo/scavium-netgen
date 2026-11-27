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
# Impl26/3098: optional race and evidence-safe resume for the full SQLite suite.
# RACE=1 BATCH_RESUME=1 BATCH_LOG_DIR=logs/impl26.sqlite-full ...
RACE="${RACE:-0}"
BATCH_RESUME="${BATCH_RESUME:-0}"
case "$RACE" in 0) race_flags=();; 1) race_flags=(-race);; *) echo 'RACE must be 0 or 1' >&2; exit 2;; esac
case "$BATCH_RESUME" in 0|1) ;; *) echo 'BATCH_RESUME must be 0 or 1' >&2; exit 2;; esac
if [[ "$BATCH_RESUME" == 1 && -z "${BATCH_LOG_DIR:-}" ]]; then
  echo 'BATCH_RESUME requires BATCH_LOG_DIR' >&2; exit 2
fi
# Iter2026: optional durable per-batch evidence, never a substitute for exit status.
BATCH_LOG_DIR="${BATCH_LOG_DIR:-}"
if [[ -n "$BATCH_LOG_DIR" ]]; then
  # Do not silently follow a redirected log directory.
  [[ ! -L "$BATCH_LOG_DIR" ]] || { echo 'BATCH_LOG_DIR symlink rejected' >&2; exit 2; }
  mkdir -p "$BATCH_LOG_DIR"
fi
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
printf 'Iter2015/3098: %d SQLite tests, batch size %d, timeout %s, race=%s\n' "${#tests[@]}" "$BATCH_SIZE" "$TEST_TIMEOUT" "$RACE"
# A resume marker is valid only for exactly this discovered test list, source
# tree, toolchain and flags. Hash both production and test Go files: changing
# a dependency in this package must invalidate old PASS markers.
if [[ -n "$BATCH_LOG_DIR" ]]; then
  source_fingerprint=$(find cmd/scavium-faucet/internal -type f -name '*.go' -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1)
  run_fingerprint=$(printf '%s\n%s\n%s\n%s\n%s\n%s\n%s\n' "$(printf '%s\n' "${tests[@]}")" "$source_fingerprint" "$(go version)" "$(sha256sum go.mod go.sum)" "$RACE" "$TEST_TIMEOUT" "$(sha256sum "${BASH_SOURCE[0]}")" | sha256sum | cut -d' ' -f1)
  # Iter3107: an in-flight edit must invalidate a successful Go process.
  # Otherwise the PASS marker could describe a different source tree.
  printf '%s\n' "$run_fingerprint" > "$BATCH_LOG_DIR/run-fingerprint.txt"
fi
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
    marker="$BATCH_LOG_DIR/$batch_id.pass"
    log_file="$BATCH_LOG_DIR/$batch_id.log"
    # Impl26/3103: a PASS marker is meaningful only together with its original
    # complete log. Reject missing/tampered logs rather than silently skipping.
    if [[ "$BATCH_RESUME" == 1 && -f "$marker" && ! -L "$marker" && -f "$log_file" && ! -L "$log_file" ]]; then
      log_hash=$(sha256sum "$log_file" | cut -d' ' -f1)
      expected="PASS $batch_id $run_fingerprint $log_hash"
      if [[ "$(cat "$marker")" == "$expected" ]]; then
        printf 'SKIP verified batch %s (matching fingerprint and log SHA-256)\n' "$batch_id"
        continue
      fi
    fi
    if [[ -L "$marker" || -L "$marker.tmp" || -L "$BATCH_LOG_DIR/$batch_id.log" ]]; then
      echo "unsafe symlink in batch evidence $batch_id" >&2; exit 2
    fi
    rm -f "$marker"
    if ! go test "${race_flags[@]}" -count=1 -timeout "$TEST_TIMEOUT" "$pkg" -run "$regex" > "$BATCH_LOG_DIR/$batch_id.log" 2>&1; then
      cat "$BATCH_LOG_DIR/$batch_id.log" >&2
      echo "FAIL batch $batch_id (see $BATCH_LOG_DIR/$batch_id.log)" >&2
      failed=$((failed+1))
      if [[ $CONTINUE_ON_FAILURE == 0 ]]; then exit 1; fi
      continue
    fi
    cat "$BATCH_LOG_DIR/$batch_id.log"
    # Iter3107: recheck the tree after Go exits. A successful test of an old
    # source snapshot is not proof for a source tree changed during execution.
    current_source_fingerprint=$(find cmd/scavium-faucet/internal -type f -name '*.go' -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -d' ' -f1)
    if [[ "$current_source_fingerprint" != "$source_fingerprint" ]]; then
      echo "FAIL batch $batch_id: source changed during execution; PASS revoked" >&2
      failed=$((failed+1))
      if [[ $CONTINUE_ON_FAILURE == 0 ]]; then exit 1; fi
      continue
    fi
    # Atomic publication: an interrupted batch cannot leave a partial PASS.
    # Impl26/3104: publish only if the recorded output is from this successful
    # invocation, and bind its digest to the marker for later resume checks.
    log_hash=$(sha256sum "$log_file" | cut -d' ' -f1)
    expected="PASS $batch_id $run_fingerprint $log_hash"
    printf '%s\n' "$expected" > "$marker.tmp"
    mv -f "$marker.tmp" "$marker"
  else
    if ! go test "${race_flags[@]}" -count=1 -timeout "$TEST_TIMEOUT" "$pkg" -run "$regex"; then
      failed=$((failed+1))
      if [[ $CONTINUE_ON_FAILURE == 0 ]]; then exit 1; fi
      continue
    fi
  fi
  printf 'PASS batch %d-%d\n' "$((start+1))" "$((start+${#group[@]}))"
done
if (( failed > 0 )); then printf "Failed batches: %d\n" "$failed" >&2; exit 1; fi
printf 'Iter3099: selected SQLite batches PASS (range %d-%d of %d; full certification requires all ranges)\n' "$START_INDEX" "$END_INDEX" "${#tests[@]}"
