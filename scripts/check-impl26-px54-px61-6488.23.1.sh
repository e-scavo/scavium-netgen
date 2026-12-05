#!/usr/bin/env bash
# Corte6488.23.1: recovery test-harness regression after operator's flaky .23 run.
# Only local temporary SQLite, synthetic RPC and SIGKILL child processes.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOPROXY="${GOPROXY:-off}"
printf '==> 6488.23.1: SIGKILL child readiness and startup-failure diagnostics (5 repeats)\n'
go test -count=5 -timeout=120s \
  -run '^(TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses|TestBroadcast2915SIGKILLChildStartupFailure6488_23_1)$' \
  ./cmd/scavium-faucet/internal/store/sqlite
printf '==> 6488.23.1: rerunning full previous focal matrix\n'
bash scripts/check-impl26-px54-px61-6488.23.sh
printf 'PASS: 6488.23.1 tests; no production DB, payouts, RPC broadcast, or VPS changes\n'
