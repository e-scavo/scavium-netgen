#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter942 initial broadcast boundary crash (20 repetitions) ==='
go test -count=20 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery942' -timeout 300s
printf '%s\n' '=== Iter942 related crash and ambiguous RPC regressions ==='
go test -count=3 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery94(1|2)' -timeout 300s
go test -count=5 ./cmd/scavium-faucet/internal/chain -run '^TestSender940' -timeout 180s
printf '%s\n' '=== Iter942 offline module verification and vet ==='
go mod verify
go vet ./...
printf '%s\n' '=== Iter942 race ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery942' -timeout 300s
printf '%s\n' '=== Iter942 full suite ==='
go test -count=1 ./... -timeout 900s
