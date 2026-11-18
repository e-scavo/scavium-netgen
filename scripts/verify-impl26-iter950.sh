#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' '=== Impl26 946-950 cumulative crash, concurrent successor, reorg and chain-ID regressions ==='
go test -count=10 -timeout 300s ./cmd/scavium-faucet/internal/store/sqlite -run '^TestSender(944ProductionSQLiteJournalCrashAndRecovery|946CompetingSuccessorsAfterAmbiguousCrash|947PhysicalCrashCompetingSuccessors|948CorruptSignedJournalCompetingSuccessorsFailClosed|949OrphanedReceiptCompetingSuccessors|950ChainMismatchCompetingSuccessors)$'
printf '%s\n' '=== Static checks ==='
go vet ./cmd/scavium-faucet/internal/store/sqlite
