#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Impl26 iter948: physical crash + independent successors + corrupt journal ==='
go test -count=20 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(944ProductionSQLiteJournalCrashAndRecovery|946CompetingSuccessorsAfterAmbiguousCrash|947PhysicalCrashCompetingSuccessors|948CorruptSignedJournalCompetingSuccessorsFailClosed)$'
printf '%s\n' '=== Static checks ==='
go vet ./cmd/scavium-faucet/internal/store/sqlite
