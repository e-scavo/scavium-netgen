#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter941 real process death inside RPC (10 repetitions) ==='
go test -count=10 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery941' -timeout 300s
printf '%s\n' '=== Iter941 process crash race ==='
go test -race -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run '^TestRecovery941' -timeout 300s
printf '%s\n' '=== Iter941 related process and ambiguous RPC regressions ==='
go test -count=2 ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery939|TestRecovery938|TestRecovery937' -timeout 300s
go test -count=5 ./cmd/scavium-faucet/internal/chain -run 'TestSender940' -timeout 180s
printf '%s\n' '=== Iter941 module verification and vet ==='
go mod verify
go vet ./...
printf '%s\n' '=== Iter941 full suite ==='
go test -count=1 ./... -timeout 900s
