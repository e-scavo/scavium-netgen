#!/usr/bin/env bash
set -euo pipefail
# Run from the repository root with Go >= 1.24.
cd "$(dirname "$0")/.."
mkdir -p test-artifacts
set -o pipefail
pkg=./cmd/scavium-faucet/internal/store/sqlite
# Isolate the previously failing cases before running the costly full suite.
go test -count=1 "$pkg" -run '^(TestFencedRecovery818RejectsChainIDDriftAcrossInspections|TestFencedRecovery818CancellationBetweenCanonicalReads|TestCancellationFaultCounter820CountsOnlyChainID|TestConfirmedPreflight446FenceExcludesOtherProcess|TestWatcher648RejectsMalformedJournalBeyondPageAndAfterRestart)$' -timeout 180s -v 2>&1 | tee test-artifacts/impl26-827-targeted.log
# The previous global 300s timeout expired while SQLite was syncing a journal.
# This longer per-package timeout diagnoses duration; it is not a waiver of failures.
go test -count=1 ./... -timeout 900s 2>&1 | tee test-artifacts/impl26-827-full.log
go test -race -count=1 ./... -timeout 900s 2>&1 | tee test-artifacts/impl26-827-race.log
