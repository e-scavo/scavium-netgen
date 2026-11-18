#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter938 independent SQLite connections: 20 repetitions ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery938' -timeout 300s
printf '%s\n' '=== Iter938 cross-connection race: 3 repetitions ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery938' -timeout 300s
printf '%s\n' '=== Iter937 handover regression ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery937' -timeout 300s
printf '%s\n' '=== Offline modules and static analysis ==='
go mod verify
go vet ./...
printf '%s\n' '=== Full suite ==='
go test -count=1 ./... -timeout 900s
