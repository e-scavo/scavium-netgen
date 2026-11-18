#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Impl26 iter946: competing SQLite successors ==='
go test -count=10 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender946CompetingSuccessorsAfterAmbiguousCrash$'
printf '%s\n' '=== Prior crash boundary regression ==='
go test -count=3 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender944ProductionSQLiteJournalCrashAndRecovery$'
printf '%s\n' '=== Static checks ==='
go vet ./cmd/scavium-faucet/internal/store/sqlite
