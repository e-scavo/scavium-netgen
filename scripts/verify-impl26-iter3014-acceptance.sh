#!/usr/bin/env bash
# Iter3014: repeatable local acceptance of the controlled-RPC payment pipeline.
# Does not claim external EVM certification or the 46 formal E2E contracts.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to the offline module cache}"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
out="${1:-logs/impl26.3014}"
mkdir -p "$out"
run() {
  local label="$1"; shift
  printf '%s\n' "RUN $label" | tee "$out/$label.log"
  if "$@" >> "$out/$label.log" 2>&1; then
    printf '%s\n' "PASS $label" | tee -a "$out/summary.txt"
  else
    printf '%s\n' "FAIL $label" | tee -a "$out/summary.txt"
    return 1
  fi
}
: > "$out/summary.txt"
# Impl26/3058: go test -run can exit successfully with zero matching tests.
# Capture machine-readable events and certify exact named controlled-RPC witnesses.
run_json_witness() {
  local label="$1" stage="$2" pattern="$3"
  local raw="$out/$label.jsonl"
  printf '%s\n' "RUN $label" | tee "$out/$label.log"
  if go test -json -count=3 -timeout=900s -run "$pattern" ./cmd/scavium-faucet/internal/store/sqlite > "$raw" 2> "$out/$label.stderr" &&
     python3 scripts/verify-impl26-iter3056-controlled-rpc-json.py "$raw" --stage "$stage" --output "$out/$label.witness.json" >> "$out/$label.log" 2>&1; then
    printf '%s\n' "PASS $label" | tee -a "$out/summary.txt"
  else
    printf '%s\n' "FAIL $label" | tee -a "$out/summary.txt"
    return 1
  fi
}
run_json_witness sqlite-rpc-reorg canonical 'TestCanonicalRPC297|TestCanonicalCycle2942|TestCanonical3013|TestCanonical3019'
run_json_witness sqlite-worker-watcher pipeline 'Test(Sender2983|Watcher2999|Watcher3000|Worker2986|FullCycle3002)'
run chain-suite go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain
run worker-suite go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/worker
run vet go vet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/store/sqlite
printf '%s\n' 'Controlled-RPC acceptance completed; external EVM and 46 E2E remain uncertified.' | tee -a "$out/summary.txt"
