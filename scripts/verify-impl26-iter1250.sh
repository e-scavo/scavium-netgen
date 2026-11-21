#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
export GOMODCACHE="${GOMODCACHE:-${HOME}/.cache/scavium-go-mod}"
LOGDIR="${SCAVIUM_ITER1250_LOGDIR:-/mnt/data/scavium-impl26-1250}"
mkdir -p "$LOGDIR"
# Fresh execution: old JSON logs are not sufficient evidence for this revision.
go test -json -count=1 -timeout=600s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi} > "$LOGDIR/functional.jsonl"
python3 scripts/attest-impl26-iter1231.py "$LOGDIR/functional.jsonl" "$LOGDIR/functional.md"
mkdir -p "$LOGDIR/negative"
python3 scripts/test-attest-impl26-iter1234.py "$LOGDIR/functional.jsonl" "$LOGDIR/negative"
# Race-check all four functional packages rather than only a few selected cases.
go test -race -count=1 -timeout=600s ./cmd/scavium-faucet/internal/{admin,chain,faucet,httpapi}
# Recheck critical SQLite proof invariants against current source.
go test -race -count=3 -timeout=300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery122[045]'
go test -run '^$' ./...
echo 'PASS iter1250'
