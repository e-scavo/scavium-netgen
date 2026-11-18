#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter937 physical restart, fence handover and ambiguous RPC (20 repetitions) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery937FenceHandoverAndSecondRPCFailureFailClosed$' -timeout 180s
printf '%s\n' '=== Iter937 prior multiprocess and recovery regressions ==='
go test -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFencedRecovery812SubprocessRestartAndStaleOwner|TestRecovery913RestartedRPCUncertaintyThenCanonical|TestRecovery914FailClosedEvidenceMatrixAcrossPhysicalReopen' -timeout 900s
printf '%s\n' '=== Iter937 module integrity ==='
go mod verify
printf '%s\n' '=== Iter937 static analysis ==='
go vet ./...
printf '%s\n' '=== Iter937 race regression ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery937FenceHandoverAndSecondRPCFailureFailClosed$' -timeout 300s
printf '%s\n' '=== Iter937 full suite ==='
go test -count=1 ./... -timeout 900s
