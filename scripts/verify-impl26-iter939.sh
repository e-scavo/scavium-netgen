#!/usr/bin/env bash
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local
printf '%s\n' '=== Iter939 subprocess crash and fence takeover (20 repetitions) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery939' -timeout 300s
printf '%s\n' '=== Iter939 cross-process and independent-handle regressions ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestFencedRecovery81[23]|TestRecovery93[789])' -timeout 300s
printf '%s\n' '=== Offline module integrity and static analysis ==='
go mod verify
go vet ./...
printf '%s\n' '=== Focused race regression ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^(TestRecovery939|TestRecovery938)' -timeout 300s
printf '%s\n' '=== Full suite ==='
go test -count=1 ./... -timeout 900s
