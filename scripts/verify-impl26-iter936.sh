#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter936 offline modules ==='
go mod verify
printf '%s\n' '=== Iter936 focused review authorization, inventory, chronology ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview936|TestReview935|TestReview934|TestReview931|TestManualReviewRecordsUncertainObservationWithoutPayoutMutation272|TestManualReviewInventoryPaginationAndNoMutation280' -timeout 300s
printf '%s\n' '=== Iter936 race regression ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestReview936|TestReview935|TestReview934' -timeout 300s
printf '%s\n' '=== Iter936 multiprocess fencing and recovery ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestFencedRecovery813SimultaneousSubprocesses|TestFencedRecovery812SubprocessRestartAndStaleOwner|TestFencedRecovery811TwoHandlesExactlyOneConfirmation' -timeout 300s
printf '%s\n' '=== Iter936 vet ==='
go vet ./...
printf '%s\n' '=== Iter936 complete suite ==='
go test -count=1 ./... -timeout 900s
