#!/usr/bin/env bash
# Offline acceptance of real SQLite subprocess, SIGKILL and signed-recovery boundaries.
# Uses actual child processes in the Go test binary, not mocked queue adapters.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOPROXY=off GOSUMDB=off
pkg=./cmd/scavium-faucet/internal/store/sqlite
# 1942: process isolation and stale fencing
# 1943: concurrent signed reconciliation
# 1944: SIGKILL before and after durable commit
# 1945: crash handover and replay protection
# 1946: fault-injected restart and recovery
regex='^(TestFencedRecovery812SubprocessRestartAndStaleOwner|TestFencedRecovery813SimultaneousSubprocesses|TestIter1662SIGKILLDuringSQLiteTransaction|TestIter1663SIGKILLAfterBudgetCommit|TestRecovery815DurableCommitWithLostAcknowledgement|TestRecovery939ProcessCrashLeaseTakeoverAndExactlyOnce|TestFence1080RestartAfterProductionResolutionFault)$'
go test -count=1 -timeout=180s "$pkg" -run "$regex" -v
