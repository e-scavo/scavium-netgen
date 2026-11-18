#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Impl26 cumulative 944, 946-955 ==='
go test -count=5 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(944ProductionSQLiteJournalCrashAndRecovery|946CompetingSuccessorsAfterAmbiguousCrash|947PhysicalCrashCompetingSuccessors|948CorruptSignedJournalCompetingSuccessorsFailClosed|949OrphanedReceiptCompetingSuccessors|950ChainMismatchCompetingSuccessors|951SequentialUncertaintyAcrossReopens|952ResolvedHistorySurvivesStaleSuccessors|953ReadOnlyInspectionRejectsInvalidBoundaries|954SuccessiveFinalityReorgAndCanonicalRecovery|955ConcurrentUncertaintyThenCanonicalSuccessors)$'
printf '%s\n' '=== New tests race ==='
go test -race -count=2 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(953|954|955)'
printf '%s\n' '=== Vet ==='
go vet ./cmd/scavium-faucet/internal/store/sqlite
