#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Impl26 cumulative 944 and 946-952 ==='
go test -count=10 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(944ProductionSQLiteJournalCrashAndRecovery|946CompetingSuccessorsAfterAmbiguousCrash|947PhysicalCrashCompetingSuccessors|948CorruptSignedJournalCompetingSuccessorsFailClosed|949OrphanedReceiptCompetingSuccessors|950ChainMismatchCompetingSuccessors|951SequentialUncertaintyAcrossReopens|952ResolvedHistorySurvivesStaleSuccessors)$'
printf '%s\n' '=== Vet ==='
go vet ./cmd/scavium-faucet/internal/store/sqlite
