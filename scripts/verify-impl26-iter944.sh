#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Impl26 iter944: production sender + SQLite crash boundary ==='
go test -count=30 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender944ProductionSQLiteJournalCrashAndRecovery$'
go test -race -count=3 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender944ProductionSQLiteJournalCrashAndRecovery$'
printf '%s\n' '=== Prior sender and recovery regressions ==='
go test -count=3 -timeout 180s ./cmd/scavium-faucet/internal/chain -run 'TestSender943CrashInsideProductionSendAfterDurablePreparation|TestSender940'
go test -count=3 -timeout 180s ./cmd/scavium-faucet/internal/store/sqlite -run 'TestRecovery942InitialBroadcastCrashAndAmbiguousRestart|TestRecovery941|TestRecovery939'
printf '%s\n' '=== Dependency and static checks ==='
go mod verify
go vet ./...
printf '%s\n' '=== Full project tests ==='
go test -count=1 -timeout 300s ./...
