#!/usr/bin/env bash
# Impl26/3061: named offline process-kill and SQLite commit-boundary witnesses.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to offline cache}"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
out="${1:-logs/impl26.3061}"
# Impl26/3094: reject symlinked ancestors before creating/writing evidence.
# Checking only the final directory misses e.g. logs/link/subdir.
check_output_ancestors() {
  local path="$1" part prefix=""
  [[ "$path" == /* ]] && prefix="/"
  local -a components
  IFS='/' read -r -a components <<< "$path"
  for part in "${components[@]}"; do
    [[ -z "$part" || "$part" == "." ]] && continue
    if [[ "$part" == ".." ]]; then
      echo 'parent traversal is not valid for crash evidence output' >&2
      return 2
    fi
    if [[ "$prefix" == "/" ]]; then prefix="/$part";
    elif [[ -z "$prefix" ]]; then prefix="$part";
    else prefix="$prefix/$part"; fi
    if [[ -L "$prefix" ]]; then
      echo "unsafe symlink in crash evidence ancestor: $prefix" >&2
      return 2
    fi
  done
}
check_output_ancestors "$out"
mkdir -p "$out"
# Impl26/3087: evidence from an interrupted invocation must never be mistaken
# for the current attempt. Remove the previous pair before starting Go.
# Avoid following a preexisting symlink when publishing fresh evidence.
if [[ -L "$out" ]]; then
  echo 'unsafe symlink in crash evidence output' >&2
  exit 2
fi
# Revoke any prior PASS before checking the remaining output paths.
if [[ -e "$out/crash.witness.json" && ! -f "$out/crash.witness.json" && ! -L "$out/crash.witness.json" ]]; then
  echo 'unsafe non-file crash manifest' >&2
  exit 2
fi
rm -f "$out/crash.witness.json"
if [[ -L "$out/crash.jsonl" || -L "$out/crash.stderr" ]]; then
  echo 'unsafe symlink in crash evidence output' >&2
  exit 2
fi
if [[ ( -e "$out/crash.jsonl" && ! -f "$out/crash.jsonl" ) || ( -e "$out/crash.stderr" && ! -f "$out/crash.stderr" ) ]]; then
  echo 'unsafe non-file crash evidence' >&2
  exit 2
fi
rm -f "$out/crash.jsonl" "$out/crash.stderr" "$out/crash.witness.json"
# Impl26/3078: never allow a previous successful witness to survive a new
# failed/interrupted attempt in the same output directory.
rm -f "$out/crash.witness.json"
# Impl26/3072: opt-in race instrumentation and repetitions, with the same
# exact-name witness parser used by the non-race run. The runner is not a
# power-loss or external-chain certification.
count="${IMPL26_COUNT:-1}"
case "$count" in ''|*[!0-9]*) echo 'IMPL26_COUNT must be a positive integer' >&2; exit 2;; esac
if (( count < 1 || count > 20 )); then echo 'IMPL26_COUNT must be 1..20' >&2; exit 2; fi
race="${IMPL26_RACE:-0}"
case "$race" in 0) flags=();; 1) flags=(-race);; *) echo 'IMPL26_RACE must be 0 or 1' >&2; exit 2;; esac
profile="${IMPL26_PROFILE:-core}"
case "$profile" in core|extended|combined) ;; *) echo 'IMPL26_PROFILE must be core, extended or combined' >&2; exit 2;; esac
if [[ "$profile" == combined ]]; then
  # Impl26/3079: one Go invocation proves all twelve distinct witnesses under
  # the same package process, race instrumentation and repeat count.
  pattern='^(TestVersionedPrepare2596And2597CrashBoundary|TestJournal2661And2662KilledPrepareCommitBoundaries|TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses|TestFence2913MultiProcessSingleWinner|TestFence2914CrossProcessReleaseAndSuccessor|TestAck2425CrashBeforeAndAfterCommitConverges|TestAck2427IndependentRecoveryAfterUncommittedWriterSIGKILL|TestAck2602VersionedCrashInsideCommitBoundaries|TestAck2301To2303RealSIGKILLAfterProductionAckCommit|TestAck2304To2306SIGKILLInsideProductionAck|TestBroadcast2720SIGKILLBeforeAndAfterConfirmationCommit|TestBroadcast2932SIGKILLFencedReconcilerAndIndependentObserver)$'
elif [[ "$profile" == extended ]]; then
  pattern='^(TestAck2427IndependentRecoveryAfterUncommittedWriterSIGKILL|TestAck2602VersionedCrashInsideCommitBoundaries|TestAck2301To2303RealSIGKILLAfterProductionAckCommit|TestAck2304To2306SIGKILLInsideProductionAck|TestBroadcast2720SIGKILLBeforeAndAfterConfirmationCommit|TestBroadcast2932SIGKILLFencedReconcilerAndIndependentObserver)$'
else
pattern='^(TestVersionedPrepare2596And2597CrashBoundary|TestJournal2661And2662KilledPrepareCommitBoundaries|TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses|TestFence2913MultiProcessSingleWinner|TestFence2914CrossProcessReleaseAndSuccessor|TestAck2425CrashBeforeAndAfterCommitConverges)$'
fi
# Impl26/3088: a failing or interrupted Go invocation cannot publish PASS.
# The trap also handles an error in the JSONL validator or publication step.
completed=0
cleanup_incomplete() {
  if (( completed == 0 )); then
    rm -f "$out/crash.witness.json"
  fi
}
trap cleanup_incomplete EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
go test "${flags[@]}" -json -count="$count" -timeout=900s -run "$pattern" ./cmd/scavium-faucet/internal/store/sqlite > "$out/crash.jsonl" 2> "$out/crash.stderr"
python3 scripts/verify-impl26-iter3060-crash-witness.py "$out/crash.jsonl" --profile "$profile" --repetitions "$count" --race "$race" --output "$out/crash.witness.json"

completed=1
