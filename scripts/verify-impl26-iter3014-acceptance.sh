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
run sqlite-rpc-reorg go test -count=3 -timeout=180s -run 'TestCanonicalRPC297|TestCanonical301|TestCanonicalCycle2942|TestCanonical3013' ./cmd/scavium-faucet/internal/store/sqlite
run sqlite-worker-watcher go test -count=3 -timeout=180s -run 'Test.*(2983|2984|2985|2986|2987|2992|2993|2994|2995|2996|2997|2998|2999|3000|3001|3002|3003|3004)' ./cmd/scavium-faucet/internal/store/sqlite
run chain-suite go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/chain
run worker-suite go test -count=1 -timeout=180s ./cmd/scavium-faucet/internal/worker
run vet go vet ./cmd/scavium-faucet/internal/chain ./cmd/scavium-faucet/internal/worker ./cmd/scavium-faucet/internal/store/sqlite
printf '%s\n' 'Controlled-RPC acceptance completed; external EVM and 46 E2E remain uncertified.' | tee -a "$out/summary.txt"
