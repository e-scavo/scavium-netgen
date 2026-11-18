#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Iter940 ambiguous accepted broadcast (30 repetitions) ==='
go test -count=30 ./cmd/scavium-faucet/internal/chain -run 'TestSender940|TestJournal526|TestSender533' -timeout 180s
printf '%s\n' '=== Iter940 sender race (3 repetitions) ==='
go test -race -count=3 ./cmd/scavium-faucet/internal/chain -run 'TestSender940|TestJournal526|TestSender533' -timeout 180s
printf '%s\n' '=== Iter940 complete chain package ==='
go test -count=1 ./cmd/scavium-faucet/internal/chain -timeout 180s
printf '%s\n' '=== Iter940 dependency verification ==='
go mod verify
printf '%s\n' '=== Iter940 vet ==='
go vet ./...
printf '%s\n' '=== Iter940 full suite ==='
go test -count=1 ./... -timeout 900s
