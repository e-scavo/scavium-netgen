#!/usr/bin/env bash
# Focused offline 6488.23 milestone regressions, no network sends or VPS access.
# Go test subprocesses SIGKILL only their own temporary child processes.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOPROXY="${GOPROXY:-off}"

printf '==> PX5.4: real Linux SIGKILL of local worker successor processes (3 repeats)\n'
go test -count=3 -timeout=180s \
  -run '^TestPX54Process6488_23' ./cmd/scavium-faucet/internal/app

printf '==> PX5.4: historical SIGKILL, signed ACK, startup/failover and reorg\n'
go test -count=2 -timeout=240s \
  -run '^(TestAck2301To2303RealSIGKILLAfterProductionAckCommit|TestCanonicalLease2951IndependentProcessSIGKILL|TestWorker3215AmbiguousHTTPRPCReconcileAfterRestart|TestBroadcast2915SIGKILLRetainsDurableBarrierAcrossProcesses|TestFullCycle3002WorkerJournalAckWatcherReorgRestart|TestFencedRecovery816ReorgAfterObservationThenRecover)$' \
  ./cmd/scavium-faucet/internal/store/sqlite

printf '==> PX5.2/PX6.1: existing payment, exact quarantines, dual RPC agreement/rejection\n'
python3 -m unittest -q scripts/test-verify-scavium-faucet-confirmed-e2e.py

printf '==> Prior PX5.4/6.1 focused regression matrix\n'
bash scripts/check-impl26-px54-restart-6488.22.sh
printf 'PASS: offline PX5.4/PX6.1 focused matrix; no transfer, signer, or VPS changes\n'
